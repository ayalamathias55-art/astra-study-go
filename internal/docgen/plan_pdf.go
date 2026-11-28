package docgen

import (
	"bytes"
	"fmt"
	"strings"

	"astra-study-go/internal/domain"
	"github.com/go-pdf/fpdf"
)

// BuildStudyPlanPDF genera un único PDF dividido por días con el contenido de estudio.
func BuildStudyPlanPDF(detail domain.ExamDetail) ([]byte, error) {
	if len(detail.Sessions) == 0 {
		return nil, fmt.Errorf("%w: el examen no tiene sesiones de estudio generadas", domain.ErrInvalidInput)
	}

	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(18, 18, 18)
	pdf.SetAutoPageBreak(true, 18)
	tr := pdf.UnicodeTranslatorFromDescriptor("")

	// Portada / Resumen del plan
	pdf.AddPage()
	pdf.SetFont("Helvetica", "B", 20)
	pdf.MultiCell(0, 10, tr("Plan de Estudio: "+detail.Summary.Title), "", "L", false)
	pdf.Ln(3)

	pdf.SetFont("Helvetica", "", 11)
	pdf.CellFormat(0, 7, tr("Fecha del examen: "+detail.Summary.ExamDate), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 7, tr(fmt.Sprintf("Total de días/sesiones: %d", len(detail.Sessions))), "", 1, "L", false, 0, "")
	pdf.Ln(6)

	pdf.SetFont("Helvetica", "B", 13)
	pdf.CellFormat(0, 8, tr("Índice por días"), "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 11)
	for _, s := range detail.Sessions {
		line := fmt.Sprintf("Día %d: %s", s.DayNumber, s.Topic)
		pdf.MultiCell(0, 6, tr(line), "", "L", false)
	}

	// Una sección (página nueva) por cada día de estudio
	for _, s := range detail.Sessions {
		pdf.AddPage()
		pdf.SetFont("Helvetica", "B", 16)
		pdf.MultiCell(0, 9, tr(fmt.Sprintf("Día %d: %s", s.DayNumber, s.Topic)), "", "L", false)
		pdf.Ln(2)

		pdf.SetFont("Helvetica", "B", 11)
		pdf.CellFormat(0, 7, tr("Objetivo:"), "", 1, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 11)
		pdf.MultiCell(0, 6, tr(s.Objective), "", "L", false)
		pdf.Ln(4)

		pdf.SetFont("Helvetica", "B", 11)
		pdf.CellFormat(0, 7, tr("Qué estudiar hoy:"), "", 1, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 11)
		body := strings.TrimSpace(s.Content)
		if body == "" {
			body = s.Objective
		}
		pdf.MultiCell(0, 6, tr(body), "", "L", false)
	}

	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, fmt.Errorf("error generando PDF del plan: %w", err)
	}
	return buf.Bytes(), nil
}
