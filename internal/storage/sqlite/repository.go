package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"astra-study-go/internal/domain"
)

// Repository implementa domain.ExamRepository sobre SQLite.
type Repository struct {
	db *sql.DB
}

// NewRepository crea una instancia de Repository.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// CreateExam inserta un nuevo examen y devuelve su ID.
func (r *Repository) CreateExam(ctx context.Context, title, examDate, notes string) (int64, error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT INTO exams (title, exam_date, notes) VALUES (?, ?, ?)`,
		title, examDate, notes,
	)
	if err != nil {
		return 0, fmt.Errorf("error insertando examen: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("error obteniendo ID de examen: %w", err)
	}
	return id, nil
}

// ListExams devuelve todos los exámenes con su resumen de progreso.
func (r *Repository) ListExams(ctx context.Context) ([]domain.ExamSummary, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT
			e.id, e.title, e.exam_date, e.notes, e.created_at,
			COUNT(s.id) AS total_sessions,
			COALESCE(SUM(CASE WHEN s.completed = 1 THEN 1 ELSE 0 END), 0) AS completed_sessions
		FROM exams e
		LEFT JOIN study_sessions s ON s.exam_id = e.id
		GROUP BY e.id
		ORDER BY e.exam_date ASC, e.id DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("error listando exámenes: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var exams []domain.ExamSummary
	for rows.Next() {
		var item domain.ExamSummary
		if err := rows.Scan(
			&item.ID, &item.Title, &item.ExamDate, &item.Notes, &item.CreatedAt,
			&item.TotalSessions, &item.CompletedSessions,
		); err != nil {
			return nil, fmt.Errorf("error escaneando examen: %w", err)
		}
		if item.TotalSessions > 0 {
			item.ProgressPercent = (item.CompletedSessions * 100) / item.TotalSessions
		}
		exams = append(exams, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterando exámenes: %w", err)
	}
	return exams, nil
}

// GetExamDetail devuelve el detalle completo de un examen: resumen, sesiones, quizzes y flashcards.
func (r *Repository) GetExamDetail(ctx context.Context, examID int64) (domain.ExamDetail, error) {
	var detail domain.ExamDetail

	err := r.db.QueryRowContext(ctx,
		`SELECT id, title, exam_date, notes, created_at FROM exams WHERE id = ?`,
		examID,
	).Scan(&detail.Summary.ID, &detail.Summary.Title, &detail.Summary.ExamDate, &detail.Summary.Notes, &detail.Summary.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ExamDetail{}, domain.ErrNotFound
		}
		return domain.ExamDetail{}, fmt.Errorf("error consultando examen %d: %w", examID, err)
	}

	sessions, err := r.listSessions(ctx, examID)
	if err != nil {
		return domain.ExamDetail{}, err
	}
	detail.Sessions = sessions
	detail.Summary.TotalSessions = len(sessions)
	for _, s := range sessions {
		if s.Completed {
			detail.Summary.CompletedSessions++
		}
	}
	if detail.Summary.TotalSessions > 0 {
		detail.Summary.ProgressPercent = (detail.Summary.CompletedSessions * 100) / detail.Summary.TotalSessions
		detail.AllBlocksDone = detail.Summary.CompletedSessions == detail.Summary.TotalSessions
	}

	allQuizzes, err := r.listQuizzes(ctx, examID)
	if err != nil {
		return domain.ExamDetail{}, err
	}

	sessionIdxByID := make(map[int64]int, len(detail.Sessions))
	for i, s := range detail.Sessions {
		sessionIdxByID[s.ID] = i
	}

	for i := range allQuizzes {
		q := allQuizzes[i]
		if q.SessionID > 0 {
			if idx, ok := sessionIdxByID[q.SessionID]; ok {
				qCopy := q
				detail.Sessions[idx].Quiz = &qCopy
			}
			continue
		}
		if q.IsFinal && detail.FinalQuiz == nil {
			qCopy := q
			detail.FinalQuiz = &qCopy
			continue
		}
		detail.Quizzes = append(detail.Quizzes, q)
	}

	cards, err := r.listFlashcards(ctx, examID)
	if err != nil {
		return domain.ExamDetail{}, err
	}
	detail.Flashcards = cards

	return detail, nil
}

func (r *Repository) listSessions(ctx context.Context, examID int64) ([]domain.StudySession, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, exam_id, day_number, topic, objective, content, completed
		 FROM study_sessions WHERE exam_id = ? ORDER BY day_number ASC, id ASC`,
		examID,
	)
	if err != nil {
		return nil, fmt.Errorf("error listando sesiones: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var sessions []domain.StudySession
	for rows.Next() {
		var s domain.StudySession
		var completed int
		if err := rows.Scan(&s.ID, &s.ExamID, &s.DayNumber, &s.Topic, &s.Objective, &s.Content, &completed); err != nil {
			return nil, fmt.Errorf("error escaneando sesión: %w", err)
		}
		s.Completed = completed == 1
		sessions = append(sessions, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterando sesiones: %w", err)
	}
	return sessions, nil
}

func (r *Repository) listQuizzes(ctx context.Context, examID int64) ([]domain.Quiz, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, exam_id, session_id, is_final, title, score, total_questions, submitted, created_at
		 FROM quizzes WHERE exam_id = ? ORDER BY id DESC`,
		examID,
	)
	if err != nil {
		return nil, fmt.Errorf("error listando quizzes: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var quizzes []domain.Quiz
	for rows.Next() {
		var q domain.Quiz
		var isFinal, submitted int
		if err := rows.Scan(&q.ID, &q.ExamID, &q.SessionID, &isFinal, &q.Title, &q.Score, &q.TotalQuestions, &submitted, &q.CreatedAt); err != nil {
			return nil, fmt.Errorf("error escaneando quiz: %w", err)
		}
		q.IsFinal = isFinal == 1
		q.Submitted = submitted == 1
		quizzes = append(quizzes, q)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterando quizzes: %w", err)
	}

	for i := range quizzes {
		qs, err := r.listQuizQuestions(ctx, quizzes[i].ID)
		if err != nil {
			return nil, err
		}
		quizzes[i].Questions = qs
	}
	return quizzes, nil
}

func (r *Repository) listQuizQuestions(ctx context.Context, quizID int64) ([]domain.QuizQuestion, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, quiz_id, question, options_json, correct_index, selected_index, explanation
		 FROM quiz_questions WHERE quiz_id = ? ORDER BY id ASC`,
		quizID,
	)
	if err != nil {
		return nil, fmt.Errorf("error listando preguntas del quiz %d: %w", quizID, err)
	}
	defer func() { _ = rows.Close() }()

	var questions []domain.QuizQuestion
	for rows.Next() {
		var q domain.QuizQuestion
		var optionsJSON string
		if err := rows.Scan(&q.ID, &q.QuizID, &q.Question, &optionsJSON, &q.CorrectIndex, &q.SelectedIndex, &q.Explanation); err != nil {
			return nil, fmt.Errorf("error escaneando pregunta: %w", err)
		}
		if err := json.Unmarshal([]byte(optionsJSON), &q.Options); err != nil {
			return nil, fmt.Errorf("error decodificando opciones de pregunta %d: %w", q.ID, err)
		}
		questions = append(questions, q)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterando preguntas: %w", err)
	}
	return questions, nil
}

func (r *Repository) listFlashcards(ctx context.Context, examID int64) ([]domain.Flashcard, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, exam_id, front, back, mastered
		 FROM flashcards WHERE exam_id = ? ORDER BY id DESC`,
		examID,
	)
	if err != nil {
		return nil, fmt.Errorf("error listando flashcards: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var cards []domain.Flashcard
	for rows.Next() {
		var c domain.Flashcard
		var mastered int
		if err := rows.Scan(&c.ID, &c.ExamID, &c.Front, &c.Back, &mastered); err != nil {
			return nil, fmt.Errorf("error escaneando flashcard: %w", err)
		}
		c.Mastered = mastered == 1
		cards = append(cards, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterando flashcards: %w", err)
	}
	return cards, nil
}

// ReplaceStudyPlan reemplaza las sesiones de estudio (y sus quizzes de bloque) en una transacción.
func (r *Repository) ReplaceStudyPlan(ctx context.Context, examID int64, sessions []domain.StudySessionInput) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("error iniciando transacción de plan: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM quizzes WHERE exam_id = ? AND session_id > 0`, examID); err != nil {
		return fmt.Errorf("error limpiando quizzes de bloques anteriores: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM study_sessions WHERE exam_id = ?`, examID); err != nil {
		return fmt.Errorf("error limpiando plan anterior: %w", err)
	}

	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO study_sessions (exam_id, day_number, topic, objective, content, completed) VALUES (?, ?, ?, ?, ?, 0)`,
	)
	if err != nil {
		return fmt.Errorf("error preparando inserción de sesiones: %w", err)
	}
	defer func() { _ = stmt.Close() }()

	for _, s := range sessions {
		res, err := stmt.ExecContext(ctx, examID, s.DayNumber, s.Topic, s.Objective, s.Content)
		if err != nil {
			return fmt.Errorf("error insertando sesión día %d: %w", s.DayNumber, err)
		}
		if len(s.Questions) > 0 {
			sessionID, err := res.LastInsertId()
			if err != nil {
				return fmt.Errorf("error obteniendo ID de sesión día %d: %w", s.DayNumber, err)
			}
			quizTitle := fmt.Sprintf("Comprobación Día %d — %s", s.DayNumber, s.Topic)
			if _, err := insertQuizTx(ctx, tx, examID, sessionID, false, quizTitle, s.Questions); err != nil {
				return err
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error confirmando plan de estudio: %w", err)
	}
	return nil
}

// ToggleSession invierte el estado completado de una sesión y devuelve el examID dueño.
func (r *Repository) ToggleSession(ctx context.Context, sessionID int64) (int64, error) {
	var examID int64
	err := r.db.QueryRowContext(ctx, `SELECT exam_id FROM study_sessions WHERE id = ?`, sessionID).Scan(&examID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, domain.ErrNotFound
		}
		return 0, fmt.Errorf("error buscando sesión %d: %w", sessionID, err)
	}

	if _, err := r.db.ExecContext(ctx,
		`UPDATE study_sessions SET completed = CASE WHEN completed = 1 THEN 0 ELSE 1 END WHERE id = ?`,
		sessionID,
	); err != nil {
		return 0, fmt.Errorf("error actualizando sesión %d: %w", sessionID, err)
	}
	return examID, nil
}

// SaveQuiz guarda un nuevo quiz y sus preguntas en una transacción.
func (r *Repository) SaveQuiz(ctx context.Context, examID, sessionID int64, isFinal bool, title string, questions []domain.QuizQuestionInput) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("error iniciando transacción de quiz: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	quizID, err := insertQuizTx(ctx, tx, examID, sessionID, isFinal, title, questions)
	if err != nil {
		return 0, err
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("error confirmando quiz: %w", err)
	}
	return quizID, nil
}

func insertQuizTx(ctx context.Context, tx *sql.Tx, examID, sessionID int64, isFinal bool, title string, questions []domain.QuizQuestionInput) (int64, error) {
	finalInt := 0
	if isFinal {
		finalInt = 1
	}
	res, err := tx.ExecContext(ctx,
		`INSERT INTO quizzes (exam_id, session_id, is_final, title, total_questions) VALUES (?, ?, ?, ?, ?)`,
		examID, sessionID, finalInt, title, len(questions),
	)
	if err != nil {
		return 0, fmt.Errorf("error insertando quiz: %w", err)
	}
	quizID, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("error obteniendo ID del quiz: %w", err)
	}

	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO quiz_questions (quiz_id, question, options_json, correct_index, selected_index, explanation)
		 VALUES (?, ?, ?, ?, -1, ?)`,
	)
	if err != nil {
		return 0, fmt.Errorf("error preparando inserción de preguntas: %w", err)
	}
	defer func() { _ = stmt.Close() }()

	for _, q := range questions {
		optBytes, err := json.Marshal(q.Options)
		if err != nil {
			return 0, fmt.Errorf("error serializando opciones: %w", err)
		}
		if _, err := stmt.ExecContext(ctx, quizID, q.Question, string(optBytes), q.CorrectIndex, q.Explanation); err != nil {
			return 0, fmt.Errorf("error insertando pregunta: %w", err)
		}
	}
	return quizID, nil
}

// SubmitQuiz evalúa las respuestas enviadas, calcula el puntaje y marca el quiz como enviado.
func (r *Repository) SubmitQuiz(ctx context.Context, quizID int64, answers map[int64]int) (int64, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("error iniciando transacción de envío de quiz: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	var examID, sessionID int64
	err = tx.QueryRowContext(ctx, `SELECT exam_id, session_id FROM quizzes WHERE id = ?`, quizID).Scan(&examID, &sessionID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, domain.ErrNotFound
		}
		return 0, fmt.Errorf("error buscando quiz %d: %w", quizID, err)
	}

	rows, err := tx.QueryContext(ctx, `SELECT id, correct_index FROM quiz_questions WHERE quiz_id = ?`, quizID)
	if err != nil {
		return 0, fmt.Errorf("error consultando preguntas de quiz %d: %w", quizID, err)
	}
	type qCheck struct {
		id           int64
		correctIndex int
	}
	var checks []qCheck
	for rows.Next() {
		var c qCheck
		if err := rows.Scan(&c.id, &c.correctIndex); err != nil {
			_ = rows.Close()
			return 0, fmt.Errorf("error escaneando pregunta: %w", err)
		}
		checks = append(checks, c)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return 0, fmt.Errorf("error iterando preguntas: %w", err)
	}
	_ = rows.Close()

	score := 0
	for _, c := range checks {
		selected, ok := answers[c.id]
		if !ok {
			selected = -1
		}
		if selected == c.correctIndex {
			score++
		}
		if _, err := tx.ExecContext(ctx,
			`UPDATE quiz_questions SET selected_index = ? WHERE id = ?`,
			selected, c.id,
		); err != nil {
			return 0, fmt.Errorf("error guardando respuesta de pregunta %d: %w", c.id, err)
		}
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE quizzes SET score = ?, submitted = 1 WHERE id = ?`,
		score, quizID,
	); err != nil {
		return 0, fmt.Errorf("error actualizando puntaje de quiz %d: %w", quizID, err)
	}

	if sessionID > 0 {
		if _, err := tx.ExecContext(ctx,
			`UPDATE study_sessions SET completed = 1 WHERE id = ?`,
			sessionID,
		); err != nil {
			return 0, fmt.Errorf("error marcando sesión %d como completada: %w", sessionID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("error confirmando envío de quiz: %w", err)
	}
	return examID, nil
}

// SaveFlashcards inserta un lote de flashcards para un examen.
func (r *Repository) SaveFlashcards(ctx context.Context, examID int64, cards []domain.FlashcardInput) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("error iniciando transacción de flashcards: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.PrepareContext(ctx,
		`INSERT INTO flashcards (exam_id, front, back, mastered) VALUES (?, ?, ?, 0)`,
	)
	if err != nil {
		return fmt.Errorf("error preparando inserción de flashcards: %w", err)
	}
	defer func() { _ = stmt.Close() }()

	for _, c := range cards {
		if _, err := stmt.ExecContext(ctx, examID, c.Front, c.Back); err != nil {
			return fmt.Errorf("error insertando flashcard: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("error confirmando flashcards: %w", err)
	}
	return nil
}

// ToggleFlashcard invierte el estado de dominio de una flashcard y devuelve el examID dueño.
func (r *Repository) ToggleFlashcard(ctx context.Context, cardID int64) (int64, error) {
	var examID int64
	err := r.db.QueryRowContext(ctx, `SELECT exam_id FROM flashcards WHERE id = ?`, cardID).Scan(&examID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, domain.ErrNotFound
		}
		return 0, fmt.Errorf("error buscando flashcard %d: %w", cardID, err)
	}

	if _, err := r.db.ExecContext(ctx,
		`UPDATE flashcards SET mastered = CASE WHEN mastered = 1 THEN 0 ELSE 1 END WHERE id = ?`,
		cardID,
	); err != nil {
		return 0, fmt.Errorf("error actualizando flashcard %d: %w", cardID, err)
	}
	return examID, nil
}
