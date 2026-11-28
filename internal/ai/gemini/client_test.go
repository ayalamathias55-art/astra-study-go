package gemini

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"astra-study-go/internal/domain"
)

func TestClientGenerateStudyPlan(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-goog-api-key") != "test-key" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"message":"invalid key"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"candidates": [{
				"content": {
					"parts": [{
						"text": "[{\"day_number\":1,\"topic\":\"Tema 1\",\"objective\":\"Leer capítulo 1\"}]"
					}]
				}
			}]
		}`))
	}))
	defer srv.Close()

	client := NewClient("test-key", "gemini-2.5-flash").WithBaseURL(srv.URL)
	sessions, err := client.GenerateStudyPlan(context.Background(), "Historia", "2026-12-20", "Revolución Industrial")
	if err != nil {
		t.Fatalf("GenerateStudyPlan falló: %v", err)
	}
	if len(sessions) != 1 || sessions[0].Topic != "Tema 1" {
		t.Fatalf("sesiones inesperadas: %+v", sessions)
	}
}

func TestClientErrors(t *testing.T) {
	t.Parallel()

	t.Run("sin api key", func(t *testing.T) {
		t.Parallel()
		c := NewClient("", "")
		_, err := c.GenerateQuiz(context.Background(), "Bio", "Célula", 5)
		if !errors.Is(err, domain.ErrAIUnavailable) {
			t.Fatalf("esperaba ErrAIUnavailable, obtuvo %v", err)
		}
	})

	t.Run("json malformado", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"no es json"}]}}]}`))
		}))
		defer srv.Close()

		c := NewClient("k", "m").WithBaseURL(srv.URL)
		_, err := c.GenerateFlashcards(context.Background(), "Bio", "Célula", 4)
		if !errors.Is(err, domain.ErrAIUnavailable) {
			t.Fatalf("esperaba ErrAIUnavailable, obtuvo %v", err)
		}
	})
}
