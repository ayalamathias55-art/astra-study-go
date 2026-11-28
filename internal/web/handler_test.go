package web

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"astra-study-go/internal/domain"
	"astra-study-go/internal/service"
	"astra-study-go/internal/storage/sqlite"
)

type stubAI struct{}

func (s *stubAI) GenerateStudyPlan(_ context.Context, _, _, _ string) ([]domain.StudySessionInput, error) {
	return []domain.StudySessionInput{{DayNumber: 1, Topic: "Tema 1", Objective: "Objetivo 1"}}, nil
}
func (s *stubAI) GenerateQuiz(_ context.Context, _, _ string, _ int) ([]domain.QuizQuestionInput, error) {
	return []domain.QuizQuestionInput{{Question: "P1", Options: []string{"A", "B", "C", "D"}, CorrectIndex: 0, Explanation: "Exp"}}, nil
}
func (s *stubAI) GenerateFlashcards(_ context.Context, _, _ string, _ int) ([]domain.FlashcardInput, error) {
	return []domain.FlashcardInput{{Front: "F", Back: "B"}}, nil
}

func TestWebRoutes(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	db, err := sqlite.Open(ctx, ":memory:")
	if err != nil {
		t.Fatalf("Open falló: %v", err)
	}
	defer func() { _ = db.Close() }()

	svc := service.NewExamService(sqlite.NewRepository(db), &stubAI{})
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	h, err := NewHandler(svc, logger)
	if err != nil {
		t.Fatalf("NewHandler falló: %v", err)
	}
	router := h.Routes()

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "Astra Study Go") {
		t.Fatalf("GET / falló: code=%d", rec.Code)
	}

	form := url.Values{}
	form.Set("title", "Biología")
	form.Set("exam_date", "2026-12-25")
	form.Set("notes", "Genética mendeliana")
	postReq := httptest.NewRequest(http.MethodPost, "/exams", strings.NewReader(form.Encode()))
	postReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	postRec := httptest.NewRecorder()
	router.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusSeeOther {
		t.Fatalf("POST /exams esperaba 303, obtuvo %d", postRec.Code)
	}

	notFoundReq := httptest.NewRequest(http.MethodGet, "/exams/9999", nil)
	notFoundRec := httptest.NewRecorder()
	router.ServeHTTP(notFoundRec, notFoundReq)
	if notFoundRec.Code != http.StatusNotFound {
		t.Fatalf("GET /exams/9999 esperaba 404, obtuvo %d", notFoundRec.Code)
	}

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("title", "Química con Archivo")
	_ = mw.WriteField("exam_date", "2026-12-28")
	fw, err := mw.CreateFormFile("notes_file", "temario.txt")
	if err != nil {
		t.Fatalf("CreateFormFile falló: %v", err)
	}
	_, _ = fw.Write([]byte("Tabla periódica y enlaces"))
	_ = mw.Close()

	mpReq := httptest.NewRequest(http.MethodPost, "/exams", &body)
	mpReq.Header.Set("Content-Type", mw.FormDataContentType())
	mpRec := httptest.NewRecorder()
	router.ServeHTTP(mpRec, mpReq)
	if mpRec.Code != http.StatusSeeOther || !strings.Contains(mpRec.Header().Get("Location"), "/exams/") {
		t.Fatalf("POST /exams multipart falló: code=%d loc=%s", mpRec.Code, mpRec.Header().Get("Location"))
	}

	planReq := httptest.NewRequest(http.MethodPost, "/exams/1/plan", nil)
	planRec := httptest.NewRecorder()
	router.ServeHTTP(planRec, planReq)
	if planRec.Code != http.StatusSeeOther {
		t.Fatalf("POST /exams/1/plan esperaba 303, obtuvo %d", planRec.Code)
	}

	pdfReq := httptest.NewRequest(http.MethodGet, "/exams/1/plan.pdf", nil)
	pdfRec := httptest.NewRecorder()
	router.ServeHTTP(pdfRec, pdfReq)
	if pdfRec.Code != http.StatusOK || pdfRec.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("GET /exams/1/plan.pdf falló: code=%d ct=%s", pdfRec.Code, pdfRec.Header().Get("Content-Type"))
	}
}
