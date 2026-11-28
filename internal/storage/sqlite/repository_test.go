package sqlite

import (
	"context"
	"errors"
	"testing"

	"astra-study-go/internal/domain"
)

func TestRepositoryLifecycle(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	db, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("Open(:memory:) falló: %v", err)
	}
	defer func() { _ = db.Close() }()

	repo := NewRepository(db)

	examID, err := repo.CreateExam(ctx, "Matemática", "2026-12-20", "Derivadas e integrales")
	if err != nil {
		t.Fatalf("CreateExam falló: %v", err)
	}

	if err := repo.ReplaceStudyPlan(ctx, examID, []domain.StudySessionInput{
		{DayNumber: 1, Topic: "Límites", Objective: "Ejercicios 1-10"},
		{DayNumber: 2, Topic: "Derivadas", Objective: "Regla de la cadena"},
	}); err != nil {
		t.Fatalf("ReplaceStudyPlan falló: %v", err)
	}

	detail, err := repo.GetExamDetail(ctx, examID)
	if err != nil {
		t.Fatalf("GetExamDetail falló: %v", err)
	}
	if len(detail.Sessions) != 2 || detail.Summary.ProgressPercent != 0 {
		t.Fatalf("detalle inesperado: %+v", detail)
	}

	if _, err := repo.ToggleSession(ctx, detail.Sessions[0].ID); err != nil {
		t.Fatalf("ToggleSession falló: %v", err)
	}
	detail, err = repo.GetExamDetail(ctx, examID)
	if err != nil {
		t.Fatalf("GetExamDetail post-toggle falló: %v", err)
	}
	if detail.Summary.ProgressPercent != 50 {
		t.Fatalf("esperaba 50%% de progreso, obtuvo %d%%", detail.Summary.ProgressPercent)
	}

	quizID, err := repo.SaveQuiz(ctx, examID, "Quiz 1", []domain.QuizQuestionInput{
		{Question: "d/dx(x^2)?", Options: []string{"x", "2x", "x^2", "2"}, CorrectIndex: 1, Explanation: "Potencia"},
	})
	if err != nil {
		t.Fatalf("SaveQuiz falló: %v", err)
	}

	detail, err = repo.GetExamDetail(ctx, examID)
	if err != nil {
		t.Fatalf("GetExamDetail post-quiz falló: %v", err)
	}
	qID := detail.Quizzes[0].Questions[0].ID

	if _, err := repo.SubmitQuiz(ctx, quizID, map[int64]int{qID: 1}); err != nil {
		t.Fatalf("SubmitQuiz falló: %v", err)
	}
	detail, err = repo.GetExamDetail(ctx, examID)
	if err != nil {
		t.Fatalf("GetExamDetail post-submit falló: %v", err)
	}
	if !detail.Quizzes[0].Submitted || detail.Quizzes[0].Score != 1 {
		t.Fatalf("quiz no evaluado correctamente: %+v", detail.Quizzes[0])
	}

	if err := repo.SaveFlashcards(ctx, examID, []domain.FlashcardInput{{Front: "Derivada de sin(x)", Back: "cos(x)"}}); err != nil {
		t.Fatalf("SaveFlashcards falló: %v", err)
	}
	detail, err = repo.GetExamDetail(ctx, examID)
	if err != nil || len(detail.Flashcards) != 1 {
		t.Fatalf("flashcards inesperadas: err=%v len=%d", err, len(detail.Flashcards))
	}
	if _, err := repo.ToggleFlashcard(ctx, detail.Flashcards[0].ID); err != nil {
		t.Fatalf("ToggleFlashcard falló: %v", err)
	}

	if _, err := repo.GetExamDetail(ctx, 9999); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("esperaba ErrNotFound para ID inexistente, obtuvo %v", err)
	}
}
