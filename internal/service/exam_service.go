package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"astra-study-go/internal/domain"
)

// ExamService coordina las reglas de negocio de exámenes, planes, quizzes y flashcards.
type ExamService struct {
	repo domain.ExamRepository
	ai   domain.StudyGenerator
	now  func() time.Time
}

// NewExamService crea una instancia de ExamService.
func NewExamService(repo domain.ExamRepository, ai domain.StudyGenerator) *ExamService {
	return &ExamService{
		repo: repo,
		ai:   ai,
		now:  time.Now,
	}
}

// CreateExam valida los datos y crea un nuevo examen.
func (s *ExamService) CreateExam(ctx context.Context, title, examDate, notes string) (int64, error) {
	title = strings.TrimSpace(title)
	examDate = strings.TrimSpace(examDate)
	notes = strings.TrimSpace(notes)

	if title == "" {
		return 0, fmt.Errorf("%w: el nombre del examen es obligatorio", domain.ErrInvalidInput)
	}
	if notes == "" {
		return 0, fmt.Errorf("%w: los apuntes o temario son obligatorios", domain.ErrInvalidInput)
	}
	parsedDate, err := time.Parse("2006-01-02", examDate)
	if err != nil {
		return 0, fmt.Errorf("%w: la fecha del examen debe tener formato YYYY-MM-DD", domain.ErrInvalidInput)
	}

	today := time.Date(s.now().Year(), s.now().Month(), s.now().Day(), 0, 0, 0, 0, time.UTC)
	if parsedDate.Before(today) {
		return 0, fmt.Errorf("%w: la fecha del examen no puede estar en el pasado", domain.ErrInvalidInput)
	}

	id, err := s.repo.CreateExam(ctx, title, examDate, notes)
	if err != nil {
		return 0, fmt.Errorf("error creando examen: %w", err)
	}
	return id, nil
}

// ListExams devuelve todos los exámenes con su progreso.
func (s *ExamService) ListExams(ctx context.Context) ([]domain.ExamSummary, error) {
	exams, err := s.repo.ListExams(ctx)
	if err != nil {
		return nil, fmt.Errorf("error listando exámenes: %w", err)
	}
	return exams, nil
}

// GetExamDetail devuelve el detalle completo de un examen.
func (s *ExamService) GetExamDetail(ctx context.Context, examID int64) (domain.ExamDetail, error) {
	if examID <= 0 {
		return domain.ExamDetail{}, fmt.Errorf("%w: ID de examen inválido", domain.ErrInvalidInput)
	}
	detail, err := s.repo.GetExamDetail(ctx, examID)
	if err != nil {
		return domain.ExamDetail{}, fmt.Errorf("error obteniendo detalle de examen: %w", err)
	}
	return detail, nil
}

// GenerateStudyPlan solicita a la IA un plan de estudio y lo guarda para el examen.
func (s *ExamService) GenerateStudyPlan(ctx context.Context, examID int64) error {
	detail, err := s.GetExamDetail(ctx, examID)
	if err != nil {
		return err
	}

	sessions, err := s.ai.GenerateStudyPlan(ctx, detail.Summary.Title, detail.Summary.ExamDate, detail.Summary.Notes)
	if err != nil {
		return fmt.Errorf("error generando plan de estudio: %w", err)
	}

	if err := s.repo.ReplaceStudyPlan(ctx, examID, sessions); err != nil {
		return fmt.Errorf("error guardando plan de estudio: %w", err)
	}
	return nil
}

// ToggleSession cambia el estado completado de una sesión de estudio.
func (s *ExamService) ToggleSession(ctx context.Context, sessionID int64) (int64, error) {
	if sessionID <= 0 {
		return 0, fmt.Errorf("%w: ID de sesión inválido", domain.ErrInvalidInput)
	}
	examID, err := s.repo.ToggleSession(ctx, sessionID)
	if err != nil {
		return 0, fmt.Errorf("error cambiando estado de sesión: %w", err)
	}
	return examID, nil
}

// GenerateQuiz genera un cuestionario de práctica con IA y lo persiste.
func (s *ExamService) GenerateQuiz(ctx context.Context, examID int64, count int) (int64, error) {
	detail, err := s.GetExamDetail(ctx, examID)
	if err != nil {
		return 0, err
	}
	if count <= 0 || count > 20 {
		count = 5
	}

	questions, err := s.ai.GenerateQuiz(ctx, detail.Summary.Title, detail.Summary.Notes, count)
	if err != nil {
		return 0, fmt.Errorf("error generando quiz: %w", err)
	}

	quizTitle := fmt.Sprintf("Quiz #%d — %s", len(detail.Quizzes)+1, detail.Summary.Title)
	quizID, err := s.repo.SaveQuiz(ctx, examID, 0, false, quizTitle, questions)
	if err != nil {
		return 0, fmt.Errorf("error guardando quiz: %w", err)
	}
	return quizID, nil
}

// GenerateFinalExam genera el examen final integrador una vez completados todos los bloques diarios.
func (s *ExamService) GenerateFinalExam(ctx context.Context, examID int64) (int64, error) {
	detail, err := s.GetExamDetail(ctx, examID)
	if err != nil {
		return 0, err
	}
	if !detail.AllBlocksDone {
		return 0, fmt.Errorf("%w: primero debes completar todos los bloques diarios antes del examen final", domain.ErrInvalidInput)
	}

	questions, err := s.ai.GenerateQuiz(ctx, detail.Summary.Title+" (Examen Final Integrador)", detail.Summary.Notes, 10)
	if err != nil {
		return 0, fmt.Errorf("error generando examen final: %w", err)
	}

	quizTitle := fmt.Sprintf("Examen Final — %s", detail.Summary.Title)
	quizID, err := s.repo.SaveQuiz(ctx, examID, 0, true, quizTitle, questions)
	if err != nil {
		return 0, fmt.Errorf("error guardando examen final: %w", err)
	}
	return quizID, nil
}

// SubmitQuiz evalúa las respuestas de un cuestionario y guarda el resultado.
func (s *ExamService) SubmitQuiz(ctx context.Context, quizID int64, answers map[int64]int) (int64, error) {
	if quizID <= 0 {
		return 0, fmt.Errorf("%w: ID de quiz inválido", domain.ErrInvalidInput)
	}
	examID, err := s.repo.SubmitQuiz(ctx, quizID, answers)
	if err != nil {
		return 0, fmt.Errorf("error enviando quiz: %w", err)
	}
	return examID, nil
}

// GenerateFlashcards genera tarjetas de repaso con IA y las guarda.
func (s *ExamService) GenerateFlashcards(ctx context.Context, examID int64, count int) error {
	detail, err := s.GetExamDetail(ctx, examID)
	if err != nil {
		return err
	}
	if count <= 0 || count > 30 {
		count = 8
	}

	cards, err := s.ai.GenerateFlashcards(ctx, detail.Summary.Title, detail.Summary.Notes, count)
	if err != nil {
		return fmt.Errorf("error generando flashcards: %w", err)
	}

	if err := s.repo.SaveFlashcards(ctx, examID, cards); err != nil {
		return fmt.Errorf("error guardando flashcards: %w", err)
	}
	return nil
}

// ToggleFlashcard cambia el estado de dominio de una flashcard.
func (s *ExamService) ToggleFlashcard(ctx context.Context, cardID int64) (int64, error) {
	if cardID <= 0 {
		return 0, fmt.Errorf("%w: ID de flashcard inválido", domain.ErrInvalidInput)
	}
	examID, err := s.repo.ToggleFlashcard(ctx, cardID)
	if err != nil {
		return 0, fmt.Errorf("error cambiando estado de flashcard: %w", err)
	}
	return examID, nil
}
