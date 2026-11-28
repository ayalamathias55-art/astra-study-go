package docgen

import (
	"bytes"
	"errors"
	"testing"

	"astra-study-go/internal/domain"
)

func TestBuildStudyPlanPDF(t *testing.T) {
	t.Parallel()

	t.Run("sin sesiones devuelve ErrInvalidInput", func(t *testing.T) {
		t.Parallel()
		_, err := BuildStudyPlanPDF(domain.ExamDetail{})
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("esperaba ErrInvalidInput, obtuvo %v", err)
		}
	})

	t.Run("genera PDF válido dividido por días", func(t *testing.T) {
		t.Parallel()
		detail := domain.ExamDetail{
			Summary: domain.ExamSummary{
				Exam: domain.Exam{ID: 1, Title: "Psicología Clínica", ExamDate: "2026-12-03"},
			},
			Sessions: []domain.StudySession{
				{DayNumber: 1, Topic: "Psicoanálisis", Objective: "Comprender conceptos base", Content: "Repaso de inconsciente, pulsión y transferencia."},
				{DayNumber: 2, Topic: "Terapia Cognitiva", Objective: "Distorsiones cognitivas", Content: "Modelo ABC de Ellis y reestructuración cognitiva."},
			},
		}

		pdfBytes, err := BuildStudyPlanPDF(detail)
		if err != nil {
			t.Fatalf("BuildStudyPlanPDF falló: %v", err)
		}
		if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
			t.Fatalf("se esperaba cabecera %%PDF-, obtuvo %q", string(pdfBytes[:8]))
		}
	})
}
