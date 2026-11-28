package domain

import "time"

// Exam representa un examen o materia a preparar.
type Exam struct {
	ID        int64
	Title     string
	ExamDate  string // Formato YYYY-MM-DD
	Notes     string
	CreatedAt time.Time
}

// ExamSummary resume un examen junto con su porcentaje de progreso.
type ExamSummary struct {
	Exam
	TotalSessions     int
	CompletedSessions int
	ProgressPercent   int
}

// StudySession representa una sesión (bloque diario) dentro de un plan de estudio.
type StudySession struct {
	ID        int64
	ExamID    int64
	DayNumber int
	Topic     string
	Objective string
	Content   string
	Completed bool
	Quiz      *Quiz // Cuestionario propio de este bloque diario (opcional)
}

// Quiz representa un cuestionario de práctica asociado a un examen o sesión.
type Quiz struct {
	ID             int64
	ExamID         int64
	SessionID      int64 // 0 si es quiz general o examen final
	IsFinal        bool
	Title          string
	Score          int
	TotalQuestions int
	Submitted      bool
	CreatedAt      time.Time
	Questions      []QuizQuestion
}

// QuizQuestion representa una pregunta de opción múltiple dentro de un quiz.
type QuizQuestion struct {
	ID            int64
	QuizID        int64
	Question      string
	Options       []string
	CorrectIndex  int
	SelectedIndex int // -1 si aún no fue respondida
	Explanation   string
}

// Flashcard representa una tarjeta de repaso frente/dorso.
type Flashcard struct {
	ID       int64
	ExamID   int64
	Front    string
	Back     string
	Mastered bool
}

// ExamDetail agrupa toda la información de un examen para la vista de detalle.
type ExamDetail struct {
	Summary       ExamSummary
	Sessions      []StudySession
	Quizzes       []Quiz
	FinalQuiz     *Quiz
	AllBlocksDone bool
	Flashcards    []Flashcard
}

// StudySessionInput es el contrato de salida de la IA para una sesión de estudio.
type StudySessionInput struct {
	DayNumber int                 `json:"day_number"`
	Topic     string              `json:"topic"`
	Objective string              `json:"objective"`
	Content   string              `json:"content"`
	Questions []QuizQuestionInput `json:"questions"`
}

// QuizQuestionInput es el contrato de salida de la IA para una pregunta de quiz.
type QuizQuestionInput struct {
	Question     string   `json:"question"`
	Options      []string `json:"options"`
	CorrectIndex int      `json:"correct_index"`
	Explanation  string   `json:"explanation"`
}

// FlashcardInput es el contrato de salida de la IA para una flashcard.
type FlashcardInput struct {
	Front string `json:"front"`
	Back  string `json:"back"`
}
