package docparse

import (
	"errors"
	"strings"
	"testing"

	"astra-study-go/internal/domain"
)

func TestExtractText(t *testing.T) {
	t.Parallel()

	t.Run("txt válido", func(t *testing.T) {
		t.Parallel()
		got, err := ExtractText("apuntes.txt", strings.NewReader("Tema 1: Cinemática"))
		if err != nil {
			t.Fatalf("ExtractText falló: %v", err)
		}
		if got != "Tema 1: Cinemática" {
			t.Fatalf("esperaba 'Tema 1: Cinemática', obtuvo %q", got)
		}
	})

	t.Run("extensión no soportada", func(t *testing.T) {
		t.Parallel()
		_, err := ExtractText("foto.png", strings.NewReader("abc"))
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("esperaba ErrInvalidInput, obtuvo %v", err)
		}
	})

	t.Run("pdf inválido", func(t *testing.T) {
		t.Parallel()
		_, err := ExtractText("apuntes.pdf", strings.NewReader("no es un pdf"))
		if !errors.Is(err, domain.ErrInvalidInput) {
			t.Fatalf("esperaba ErrInvalidInput, obtuvo %v", err)
		}
	})
}
