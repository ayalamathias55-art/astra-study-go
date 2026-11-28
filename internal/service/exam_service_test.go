package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"astra-study-go/internal/domain"
)

type mockRepo struct {
	exams       map[int64]domain.ExamDetail
	nextID      int64
	planSaved   bool
	cardsSaved  bool
	quizSavedID int64
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		exams:  make(map[int64]domain.ExamDetail),
		nextID: 1,
	}
}

func (m *mockRepo) CreateExam(_ context.Context, title, examDate, notes string) (int64, error) {
	id := m.nextID
	m.nextID++
	m.exams[id] = domain.ExamDetail{
		Summary: domain.ExamSummary{
			Exam: domain.Exam{ID: id, Title: title, ExamDate: examDate, Notes: notes},
		},
	}
	return id, nil
}

func (m *mockRepo) ListExams(_ context.Context) ([]domain.ExamSummary, error) {
	var out []domain.ExamSummary
	for _, e := range m.exams {
		out = append(out, e.Summary)
	}
	return out, nil
}

func (m *mockRepo) GetExamDetail(_ context.Context, examID int64) (domain.ExamDetail, error) {
	d, ok := m.exams[examID]
	if !ok {
		return domain.ExamDetail{}, domain.ErrNotFound
	}
	return d, nil
}

func (m *mockRepo) ReplaceStudyPlan(_ context.Context, _ int64, _ []domain.StudySessionInput) error {
	m.planSaved = true
	return nil
}

func (m *mockRepo) ToggleSession(_ context.Context, _ int64) (int64, error) { return 1, nil }

func (m *mockRepo) SaveQuiz(_ context.Context, _, _ int64, _ bool, _ string, _ []domain.QuizQuestionInput) (int64, error) {
	m.quizSavedID = 10
	return 10, nil
}

func (m *mockRepo) SubmitQuiz(_ context.Context, _ int64, _ map[int64]int) (int64, error) {
	return 1, nil
}

func (m *mockRepo) SaveFlashcards(_ context.Context, _ int64, _ []domain.FlashcardInput) error {
	m.cardsSaved = true
	return nil
}

func (m *mockRepo) ToggleFlashcard(_ context.Context, _ int64) (int64, error) { return 1, nil }

type mockAI struct {
	err error
}

func (m *mockAI) GenerateStudyPlan(_ context.Context, _, _, _ string) ([]domain.StudySessionInput, error) {
	if m.err != nil {
		return nil, m.err
	}
	return []domain.StudySessionInput{{DayNumber: 1, Topic: "Cinemática", Objective: "Repasar MRU"}}, nil
}

func (m *mockAI) GenerateQuiz(_ context.Context, _, _ string, _ int) ([]domain.QuizQuestionInput, error) {
	if m.err != nil {
		return nil, m.err
	}
	return []domain.QuizQuestionInput{{
		Question:     "¿Unidad de fuerza?",
		Options:      []string{"Newton", "Joule", "Watt", "Pascal"},
		CorrectIndex: 0,
		Explanation:  "La fuerza se mide en Newtons.",
	}}, nil
}

func (m *mockAI) GenerateFlashcards(_ context.Context, _, _ string, _ int) ([]domain.FlashcardInput, error) {
	if m.err != nil {
		return nil, m.err
	}
	return []domain.FlashcardInput{{Front: "F = m * a", Back: "Segunda ley de Newton"}}, nil
}

func TestCreateExamValidation(t *testing.T) {
	t.Parallel()

	fixedNow := func() time.Time { return time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC) }

	tests := []struct {
		name     string
		title    string
		examDate string
		notes    string
		wantErr  error
	}{
		{name: "válido", title: "Física I", examDate: "2026-12-10", notes: "Leyes de Newton", wantErr: nil},
		{name: "sin título", title: "  ", examDate: "2026-12-10", notes: "Temario", wantErr: domain.ErrInvalidInput},
		{name: "sin apuntes", title: "Física", examDate: "2026-12-10", notes: "", wantErr: domain.ErrInvalidInput},
		{name: "fecha malformada", title: "Física", examDate: "10-12-2026", notes: "Temario", wantErr: domain.ErrInvalidInput},
		{name: "fecha en el pasado", title: "Física", examDate: "2026-11-20", notes: "Temario", wantErr: domain.ErrInvalidInput},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := newMockRepo()
			svc := NewExamService(repo, &mockAI{})
			svc.now = fixedNow

			id, err := svc.CreateExam(context.Background(), tc.title, tc.examDate, tc.notes)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("esperaba error %v, obtuvo %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("no esperaba error, obtuvo: %v", err)
			}
			if id <= 0 {
				t.Fatalf("esperaba id > 0, obtuvo %d", id)
			}
		})
	}
}

func TestGenerateStudyPlanAndQuiz(t *testing.T) {
	t.Parallel()

	repo := newMockRepo()
	ai := &mockAI{}
	svc := NewExamService(repo, ai)
	svc.now = func() time.Time { return time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC) }

	examID, err := svc.CreateExam(context.Background(), "Química", "2026-12-15", "Enlaces químicos")
	if err != nil {
		t.Fatalf("CreateExam falló: %v", err)
	}

	if err := svc.GenerateStudyPlan(context.Background(), examID); err != nil {
		t.Fatalf("GenerateStudyPlan falló: %v", err)
	}
	if !repo.planSaved {
		t.Fatal("esperaba que se guardara el plan")
	}

	quizID, err := svc.GenerateQuiz(context.Background(), examID, 5)
	if err != nil || quizID != 10 {
		t.Fatalf("GenerateQuiz falló: quizID=%d err=%v", quizID, err)
	}

	if err := svc.GenerateFlashcards(context.Background(), examID, 8); err != nil {
		t.Fatalf("GenerateFlashcards falló: %v", err)
	}
	if !repo.cardsSaved {
		t.Fatal("esperaba que se guardaran las flashcards")
	}
}
