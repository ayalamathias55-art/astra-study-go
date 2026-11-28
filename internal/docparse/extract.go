package docparse

import (
	"bytes"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"astra-study-go/internal/domain"
	"github.com/ledongthuc/pdf"
)

const maxFileBytes = 10 << 20 // 10 MB

// ExtractText extrae texto legible de archivos .pdf, .txt o .md.
func ExtractText(filename string, r io.Reader) (string, error) {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(filename)))
	data, err := io.ReadAll(io.LimitReader(r, maxFileBytes+1))
	if err != nil {
		return "", fmt.Errorf("error leyendo el archivo: %w", err)
	}
	if len(data) > maxFileBytes {
		return "", fmt.Errorf("%w: el archivo supera el límite de 10 MB", domain.ErrInvalidInput)
	}

	switch ext {
	case ".txt", ".md":
		text := strings.TrimSpace(string(data))
		if text == "" {
			return "", fmt.Errorf("%w: el archivo de texto está vacío", domain.ErrInvalidInput)
		}
		return text, nil
	case ".pdf":
		return extractPDF(data)
	default:
		return "", fmt.Errorf("%w: formato no soportado (%s); usa .pdf, .txt o .md", domain.ErrInvalidInput, ext)
	}
}

func extractPDF(data []byte) (string, error) {
	reader, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return "", fmt.Errorf("%w: no se pudo leer el PDF (puede estar dañado o cifrado)", domain.ErrInvalidInput)
	}

	var buf strings.Builder
	plainReader, err := reader.GetPlainText()
	if err != nil {
		return "", fmt.Errorf("%w: error extrayendo texto del PDF", domain.ErrInvalidInput)
	}
	if _, err := io.Copy(&buf, io.LimitReader(plainReader, 2<<20)); err != nil {
		return "", fmt.Errorf("%w: error leyendo contenido del PDF", domain.ErrInvalidInput)
	}

	text := strings.TrimSpace(buf.String())
	if text == "" {
		return "", fmt.Errorf("%w: el PDF no contiene texto seleccionable (si es escaneado, pega el temario manualmente)", domain.ErrInvalidInput)
	}
	return text, nil
}
