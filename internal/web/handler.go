package web

import (
	"embed"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"astra-study-go/internal/docgen"
	"astra-study-go/internal/docparse"
	"astra-study-go/internal/domain"
	"astra-study-go/internal/service"
)

//go:embed templates/*.html templates/*.css
var templateFS embed.FS

// Handler expone las rutas HTTP de la interfaz web.
type Handler struct {
	svc       *service.ExamService
	logger    *slog.Logger
	indexTmpl *template.Template
	examTmpl  *template.Template
	staticFS  http.Handler
}

// NewHandler prepara las plantillas embebidas y devuelve el Handler listo para servir.
func NewHandler(svc *service.ExamService, logger *slog.Logger) (*Handler, error) {
	funcs := template.FuncMap{
		"addOne": func(i int) int { return i + 1 },
	}

	indexTmpl, err := template.New("layout").Funcs(funcs).ParseFS(templateFS, "templates/layout.html", "templates/index.html")
	if err != nil {
		return nil, fmt.Errorf("error parseando plantilla index: %w", err)
	}

	examTmpl, err := template.New("layout").Funcs(funcs).ParseFS(templateFS, "templates/layout.html", "templates/exam.html")
	if err != nil {
		return nil, fmt.Errorf("error parseando plantilla exam: %w", err)
	}

	subFS, err := fs.Sub(templateFS, "templates")
	if err != nil {
		return nil, fmt.Errorf("error creando subFS estático: %w", err)
	}

	return &Handler{
		svc:       svc,
		logger:    logger,
		indexTmpl: indexTmpl,
		examTmpl:  examTmpl,
		staticFS:  http.StripPrefix("/static/", http.FileServer(http.FS(subFS))),
	}, nil
}

// Routes registra todas las rutas de la aplicación en un ServeMux estándar.
func (h *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", h.staticFS)
	mux.HandleFunc("GET /{$}", h.handleHome)
	mux.HandleFunc("POST /exams", h.handleCreateExam)
	mux.HandleFunc("GET /exams/{id}", h.handleExamDetail)
	mux.HandleFunc("POST /exams/{id}/plan", h.handleGeneratePlan)
	mux.HandleFunc("GET /exams/{id}/plan.pdf", h.handleDownloadPlanPDF)
	mux.HandleFunc("POST /exams/{id}/final-exam", h.handleGenerateFinalExam)
	mux.HandleFunc("POST /sessions/{id}/toggle", h.handleToggleSession)
	mux.HandleFunc("POST /exams/{id}/quiz", h.handleGenerateQuiz)
	mux.HandleFunc("POST /quizzes/{id}/submit", h.handleSubmitQuiz)
	mux.HandleFunc("POST /exams/{id}/flashcards", h.handleGenerateFlashcards)
	mux.HandleFunc("POST /flashcards/{id}/toggle", h.handleToggleFlashcard)
	return mux
}

type indexViewData struct {
	PageTitle  string
	ErrorMsg   string
	SuccessMsg string
	Exams      []domain.ExamSummary
}

type examViewData struct {
	PageTitle  string
	ErrorMsg   string
	SuccessMsg string
	Detail     domain.ExamDetail
}

func (h *Handler) handleHome(w http.ResponseWriter, r *http.Request) {
	exams, err := h.svc.ListExams(r.Context())
	if err != nil {
		h.logger.Error("error listando exámenes", "error", err)
		http.Error(w, "Error interno al cargar exámenes", http.StatusInternalServerError)
		return
	}
	h.render(w, h.indexTmpl, indexViewData{
		PageTitle:  "Inicio",
		ErrorMsg:   r.URL.Query().Get("err"),
		SuccessMsg: r.URL.Query().Get("ok"),
		Exams:      exams,
	})
}

func (h *Handler) handleCreateExam(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(12 << 20); err != nil {
			h.redirectWithError(w, r, "/", "El archivo o formulario supera el tamaño permitido (máx. 10 MB)")
			return
		}
	} else if err := r.ParseForm(); err != nil {
		h.redirectWithError(w, r, "/", "Formulario inválido")
		return
	}

	notes := strings.TrimSpace(r.FormValue("notes"))
	if file, header, err := r.FormFile("notes_file"); err == nil {
		defer func() { _ = file.Close() }()
		if header != nil && header.Filename != "" {
			extracted, extractErr := docparse.ExtractText(header.Filename, file)
			if extractErr != nil {
				h.redirectWithError(w, r, "/", userFriendlyError(extractErr))
				return
			}
			if notes != "" {
				notes = notes + "\n\n" + extracted
			} else {
				notes = extracted
			}
		}
	}

	id, err := h.svc.CreateExam(r.Context(), r.FormValue("title"), r.FormValue("exam_date"), notes)
	if err != nil {
		h.redirectWithError(w, r, "/", userFriendlyError(err))
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/exams/%d?ok=%s", id, url.QueryEscape("Examen creado correctamente")), http.StatusSeeOther)
}

func (h *Handler) handleExamDetail(w http.ResponseWriter, r *http.Request) {
	examID, ok := parseID(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	detail, err := h.svc.GetExamDetail(r.Context(), examID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		h.logger.Error("error cargando detalle de examen", "exam_id", examID, "error", err)
		http.Error(w, "Error interno al cargar el examen", http.StatusInternalServerError)
		return
	}
	h.render(w, h.examTmpl, examViewData{
		PageTitle:  detail.Summary.Title,
		ErrorMsg:   r.URL.Query().Get("err"),
		SuccessMsg: r.URL.Query().Get("ok"),
		Detail:     detail,
	})
}

func (h *Handler) handleGeneratePlan(w http.ResponseWriter, r *http.Request) {
	examID, ok := parseID(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	target := fmt.Sprintf("/exams/%d", examID)
	if err := h.svc.GenerateStudyPlan(r.Context(), examID); err != nil {
		h.logger.Warn("fallo generando plan de estudio", "exam_id", examID, "error", err)
		h.redirectWithError(w, r, target, userFriendlyError(err))
		return
	}
	h.redirectWithOK(w, r, target, "Plan de estudio generado con Gemini")
}

func (h *Handler) handleDownloadPlanPDF(w http.ResponseWriter, r *http.Request) {
	examID, ok := parseID(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	detail, err := h.svc.GetExamDetail(r.Context(), examID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			http.NotFound(w, r)
			return
		}
		h.logger.Error("error cargando examen para PDF", "exam_id", examID, "error", err)
		http.Error(w, "Error interno al generar PDF", http.StatusInternalServerError)
		return
	}

	pdfBytes, err := docgen.BuildStudyPlanPDF(detail)
	if err != nil {
		h.redirectWithError(w, r, fmt.Sprintf("/exams/%d", examID), userFriendlyError(err))
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="plan-estudio-%d.pdf"`, examID))
	if _, writeErr := w.Write(pdfBytes); writeErr != nil {
		h.logger.Error("error enviando PDF", "exam_id", examID, "error", writeErr)
	}
}

func (h *Handler) handleGenerateFinalExam(w http.ResponseWriter, r *http.Request) {
	examID, ok := parseID(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	target := fmt.Sprintf("/exams/%d", examID)
	if _, err := h.svc.GenerateFinalExam(r.Context(), examID); err != nil {
		h.logger.Warn("fallo generando examen final", "exam_id", examID, "error", err)
		h.redirectWithError(w, r, target, userFriendlyError(err))
		return
	}
	h.redirectWithOK(w, r, target, "Examen final generado con éxito")
}

func (h *Handler) handleToggleSession(w http.ResponseWriter, r *http.Request) {
	sessionID, ok := parseID(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	examID, err := h.svc.ToggleSession(r.Context(), sessionID)
	if err != nil {
		h.redirectWithError(w, r, "/", userFriendlyError(err))
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/exams/%d", examID), http.StatusSeeOther)
}

func (h *Handler) handleGenerateQuiz(w http.ResponseWriter, r *http.Request) {
	examID, ok := parseID(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	target := fmt.Sprintf("/exams/%d", examID)
	if _, err := h.svc.GenerateQuiz(r.Context(), examID, 5); err != nil {
		h.logger.Warn("fallo generando quiz", "exam_id", examID, "error", err)
		h.redirectWithError(w, r, target, userFriendlyError(err))
		return
	}
	h.redirectWithOK(w, r, target, "Cuestionario generado con éxito")
}

func (h *Handler) handleSubmitQuiz(w http.ResponseWriter, r *http.Request) {
	quizID, ok := parseID(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		h.redirectWithError(w, r, "/", "Respuestas inválidas")
		return
	}

	answers := make(map[int64]int)
	for key, vals := range r.PostForm {
		if !strings.HasPrefix(key, "q_") || len(vals) == 0 {
			continue
		}
		qID, err := strconv.ParseInt(strings.TrimPrefix(key, "q_"), 10, 64)
		if err != nil {
			continue
		}
		optIdx, err := strconv.Atoi(vals[0])
		if err != nil {
			continue
		}
		answers[qID] = optIdx
	}

	examID, err := h.svc.SubmitQuiz(r.Context(), quizID, answers)
	if err != nil {
		h.redirectWithError(w, r, "/", userFriendlyError(err))
		return
	}
	h.redirectWithOK(w, r, fmt.Sprintf("/exams/%d", examID), "Cuestionario evaluado")
}

func (h *Handler) handleGenerateFlashcards(w http.ResponseWriter, r *http.Request) {
	examID, ok := parseID(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	target := fmt.Sprintf("/exams/%d", examID)
	if err := h.svc.GenerateFlashcards(r.Context(), examID, 8); err != nil {
		h.logger.Warn("fallo generando flashcards", "exam_id", examID, "error", err)
		h.redirectWithError(w, r, target, userFriendlyError(err))
		return
	}
	h.redirectWithOK(w, r, target, "Flashcards generadas con éxito")
}

func (h *Handler) handleToggleFlashcard(w http.ResponseWriter, r *http.Request) {
	cardID, ok := parseID(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	examID, err := h.svc.ToggleFlashcard(r.Context(), cardID)
	if err != nil {
		h.redirectWithError(w, r, "/", userFriendlyError(err))
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/exams/%d", examID), http.StatusSeeOther)
}

func (h *Handler) render(w http.ResponseWriter, tmpl *template.Template, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		h.logger.Error("error renderizando plantilla", "error", err)
	}
}

func (h *Handler) redirectWithError(w http.ResponseWriter, r *http.Request, target, msg string) {
	http.Redirect(w, r, target+"?err="+url.QueryEscape(msg), http.StatusSeeOther)
}

func (h *Handler) redirectWithOK(w http.ResponseWriter, r *http.Request, target, msg string) {
	http.Redirect(w, r, target+"?ok="+url.QueryEscape(msg), http.StatusSeeOther)
}

func parseID(raw string) (int64, bool) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func userFriendlyError(err error) string {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		return err.Error()
	case errors.Is(err, domain.ErrAIUnavailable):
		return "No se pudo generar contenido con Gemini: " + err.Error()
	case errors.Is(err, domain.ErrNotFound):
		return "El elemento solicitado no existe."
	default:
		return "Ocurrió un error inesperado. Intenta nuevamente."
	}
}
