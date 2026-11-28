package domain

import "context"

// ExamRepository define las operaciones de persistencia de exámenes y materiales de estudio.
type ExamRepository interface {
	CreateExam(ctx context.Context, title, examDate, notes string) (int64, error)
	ListExams(ctx context.Context) ([]ExamSummary, error)
	GetExamDetail(ctx context.Context, examID int64) (ExamDetail, error)
	ReplaceStudyPlan(ctx context.Context, examID int64, sessions []StudySessionInput) error
	ToggleSession(ctx context.Context, sessionID int64) (examID int64, err error)
	SaveQuiz(ctx context.Context, examID, sessionID int64, isFinal bool, title string, questions []QuizQuestionInput) (int64, error)
	SubmitQuiz(ctx context.Context, quizID int64, answers map[int64]int) (examID int64, err error)
	SaveFlashcards(ctx context.Context, examID int64, cards []FlashcardInput) error
	ToggleFlashcard(ctx context.Context, cardID int64) (examID int64, err error)
}

// StudyGenerator define las operaciones de generación de contenido educativo mediante IA.
type StudyGenerator interface {
	GenerateStudyPlan(ctx context.Context, title, examDate, notes string) ([]StudySessionInput, error)
	GenerateQuiz(ctx context.Context, title, notes string, count int) ([]QuizQuestionInput, error)
	GenerateFlashcards(ctx context.Context, title, notes string, count int) ([]FlashcardInput, error)
}
