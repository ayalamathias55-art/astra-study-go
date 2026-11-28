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
		{
			DayNumber: 1,
			Topic:     "Límites",
			Objective: "Ejercicios 1-10",
			Content:   "Explicación de límites.",
			Questions: []domain.QuizQuestionInput{
				{Question: "lim x->0 sin(x)/x?", Options: []string{"0", "1", "inf", "-1"}, CorrectIndex: 1, Explanation: "Límite notable igual a 1."},
			},
		},
		{DayNumber: 2, Topic: "Derivadas", Objective: "Regla de la cadena", Content: "Explicación de derivadas."},
	}); err != nil {
		t.Fatalf("ReplaceStudyPlan falló: %v", err)
	}

	detail, err := repo.GetExamDetail(ctx, examID)
	if err != nil {
		t.Fatalf("GetExamDetail falló: %v", err)
	}
	if len(detail.Sessions) != 2 || detail.Summary.ProgressPercent != 0 || detail.Sessions[0].Quiz == nil {
		t.Fatalf("detalle inesperado: %+v", detail)
	}

	// Responder el quiz del día 1 marca automáticamente el bloque como completado
	blockQuiz := detail.Sessions[0].Quiz
	if _, err := repo.SubmitQuiz(ctx, blockQuiz.ID, map[int64]int{blockQuiz.Questions[0].ID: 1}); err != nil {
		t.Fatalf("SubmitQuiz de bloque falló: %v", err)
	}
	detail, err = repo.GetExamDetail(ctx, examID)
	if err != nil {
		t.Fatalf("GetExamDetail post-bloque falló: %v", err)
	}
	if detail.Summary.ProgressPercent != 50 || !detail.Sessions[0].Completed {
		t.Fatalf("esperaba 50%% de progreso y sesión 1 completada, obtuvo %d%%", detail.Summary.ProgressPercent)
	}

	quizID, err := repo.SaveQuiz(ctx, examID, 0, true, "Examen Final", []domain.QuizQuestionInput{
		{Question: "d/dx(x^2)?", Options: []string{"x", "2x", "x^2", "2"}, CorrectIndex: 1, Explanation: "Potencia"},
	})
	if err != nil {
		t.Fatalf("SaveQuiz falló: %v", err)
	}

	detail, err = repo.GetExamDetail(ctx, examID)
	if err != nil || detail.FinalQuiz == nil {
		t.Fatalf("GetExamDetail post-final falló: err=%v final=%v", err, detail.FinalQuiz)
	}
	qID := detail.FinalQuiz.Questions[0].ID

	if _, err := repo.SubmitQuiz(ctx, quizID, map[int64]int{qID: 1}); err != nil {
		t.Fatalf("SubmitQuiz falló: %v", err)
	}
	detail, err = repo.GetExamDetail(ctx, examID)
	if err != nil {
		t.Fatalf("GetExamDetail post-submit falló: %v", err)
	}
	if !detail.FinalQuiz.Submitted || detail.FinalQuiz.Score != 1 {
		t.Fatalf("examen final no evaluado correctamente: %+v", detail.FinalQuiz)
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
