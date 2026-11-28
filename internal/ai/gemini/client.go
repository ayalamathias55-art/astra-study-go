package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"astra-study-go/internal/domain"
)

const defaultBaseURL = "https://generativelanguage.googleapis.com"

// Client implementa domain.StudyGenerator usando la API REST de Google Gemini.
type Client struct {
	apiKey     string
	model      string
	baseURL    string
	httpClient *http.Client
}

// NewClient crea un cliente de Gemini con timeout explícito.
func NewClient(apiKey, model string) *Client {
	if strings.TrimSpace(model) == "" {
		model = "gemini-3-flash-preview"
	}
	return &Client{
		apiKey:  strings.TrimSpace(apiKey),
		model:   strings.TrimSpace(model),
		baseURL: defaultBaseURL,
		httpClient: &http.Client{
			Timeout: 120 * time.Second,
		},
	}
}

// WithBaseURL permite sobreescribir la URL base (útil para pruebas con httptest).
func (c *Client) WithBaseURL(url string) *Client {
	c.baseURL = strings.TrimRight(url, "/")
	return c
}

type generateRequest struct {
	Contents         []contentPart    `json:"contents"`
	GenerationConfig generationConfig `json:"generationConfig"`
}

type contentPart struct {
	Parts []textPart `json:"parts"`
}

type textPart struct {
	Text string `json:"text"`
}

type generationConfig struct {
	ResponseMimeType string `json:"responseMimeType"`
}

type generateResponse struct {
	Candidates []struct {
		Content struct {
			Parts []struct {
				Text string `json:"text"`
			} `json:"parts"`
		} `json:"content"`
	} `json:"candidates"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// GenerateStudyPlan genera un plan de estudio estructurado en sesiones diarias.
func (c *Client) GenerateStudyPlan(ctx context.Context, title, examDate, notes string) ([]domain.StudySessionInput, error) {
	prompt := fmt.Sprintf(`Eres un tutor experto en planificación y enseñanza.
Genera un plan de estudio completo en español para el examen "%s" cuya fecha es %s.
Basate en estos apuntes/temario:
---
%s
---
Devuelve EXCLUSIVAMENTE un array JSON válido de sesiones ordenadas por día, con este formato exacto:
[
  {
    "day_number": 1,
    "topic": "Nombre del tema",
    "objective": "Objetivo concreto de la jornada",
    "content": "Explicación didáctica y clara de lo que el estudiante debe estudiar ese día: conceptos clave, definiciones, ideas principales y ejemplos.",
    "questions": [
      {
        "question": "Pregunta de comprobación sobre el tema de este día",
        "options": ["Opción A", "Opción B", "Opción C", "Opción D"],
        "correct_index": 0,
        "explanation": "Explicación clara de cuál es la respuesta correcta y por qué las otras opciones son incorrectas."
      }
    ]
  }
]
Genera entre 3 y 6 días realistas. Cada día debe tener exactamente 3 preguntas en "questions" basadas en su "content".`, title, examDate, notes)

	raw, err := c.callJSON(ctx, prompt)
	if err != nil {
		return nil, err
	}

	var sessions []domain.StudySessionInput
	if err := json.Unmarshal([]byte(raw), &sessions); err != nil {
		return nil, fmt.Errorf("%w: respuesta de plan inválida: %v", domain.ErrAIUnavailable, err)
	}
	if len(sessions) == 0 {
		return nil, fmt.Errorf("%w: Gemini devolvió un plan vacío", domain.ErrAIUnavailable)
	}
	for i, s := range sessions {
		if s.DayNumber <= 0 || strings.TrimSpace(s.Topic) == "" || strings.TrimSpace(s.Objective) == "" {
			return nil, fmt.Errorf("%w: sesión %d incompleta", domain.ErrAIUnavailable, i+1)
		}
		if strings.TrimSpace(s.Content) == "" {
			sessions[i].Content = s.Objective
		}
		var validQs []domain.QuizQuestionInput
		for _, q := range s.Questions {
			if strings.TrimSpace(q.Question) != "" && len(q.Options) == 4 && q.CorrectIndex >= 0 && q.CorrectIndex < 4 && strings.TrimSpace(q.Explanation) != "" {
				validQs = append(validQs, q)
			}
		}
		sessions[i].Questions = validQs
	}
	return sessions, nil
}

// GenerateQuiz genera preguntas de opción múltiple con 4 opciones y explicación.
func (c *Client) GenerateQuiz(ctx context.Context, title, notes string, count int) ([]domain.QuizQuestionInput, error) {
	if count <= 0 {
		count = 5
	}
	prompt := fmt.Sprintf(`Eres un profesor universitario creando un cuestionario de práctica en español para "%s".
Basate exclusivamente en estos apuntes/temario:
---
%s
---
Genera %d preguntas de opción múltiple con exactamente 4 opciones cada una.
Devuelve EXCLUSIVAMENTE un array JSON válido con este formato exacto:
[
  {
    "question": "Enunciado claro de la pregunta",
    "options": ["Opción A", "Opción B", "Opción C", "Opción D"],
    "correct_index": 0,
    "explanation": "Explicación clara de por qué esa opción es la correcta"
  }
]`, title, notes, count)

	raw, err := c.callJSON(ctx, prompt)
	if err != nil {
		return nil, err
	}

	var questions []domain.QuizQuestionInput
	if err := json.Unmarshal([]byte(raw), &questions); err != nil {
		return nil, fmt.Errorf("%w: respuesta de quiz inválida: %v", domain.ErrAIUnavailable, err)
	}
	if len(questions) == 0 {
		return nil, fmt.Errorf("%w: Gemini devolvió un quiz vacío", domain.ErrAIUnavailable)
	}
	for i, q := range questions {
		if strings.TrimSpace(q.Question) == "" || len(q.Options) != 4 || q.CorrectIndex < 0 || q.CorrectIndex >= 4 || strings.TrimSpace(q.Explanation) == "" {
			return nil, fmt.Errorf("%w: pregunta %d con formato inválido", domain.ErrAIUnavailable, i+1)
		}
	}
	return questions, nil
}

// GenerateFlashcards genera tarjetas de repaso frente/dorso.
func (c *Client) GenerateFlashcards(ctx context.Context, title, notes string, count int) ([]domain.FlashcardInput, error) {
	if count <= 0 {
		count = 8
	}
	prompt := fmt.Sprintf(`Eres un tutor creando tarjetas de repaso (flashcards) en español para "%s".
Basate en estos apuntes/temario:
---
%s
---
Genera %d flashcards concisas y útiles para memorizar conceptos clave.
Devuelve EXCLUSIVAMENTE un array JSON válido con este formato exacto:
[
  {"front": "Pregunta o concepto clave", "back": "Respuesta clara y concisa"}
]`, title, notes, count)

	raw, err := c.callJSON(ctx, prompt)
	if err != nil {
		return nil, err
	}

	var cards []domain.FlashcardInput
	if err := json.Unmarshal([]byte(raw), &cards); err != nil {
		return nil, fmt.Errorf("%w: respuesta de flashcards inválida: %v", domain.ErrAIUnavailable, err)
	}
	if len(cards) == 0 {
		return nil, fmt.Errorf("%w: Gemini devolvió flashcards vacías", domain.ErrAIUnavailable)
	}
	for i, card := range cards {
		if strings.TrimSpace(card.Front) == "" || strings.TrimSpace(card.Back) == "" {
			return nil, fmt.Errorf("%w: flashcard %d incompleta", domain.ErrAIUnavailable, i+1)
		}
	}
	return cards, nil
}

func (c *Client) callJSON(ctx context.Context, prompt string) (string, error) {
	if c.apiKey == "" {
		return "", fmt.Errorf("%w: falta configurar GEMINI_API_KEY en .env", domain.ErrAIUnavailable)
	}
	const maxPromptRunes = 45000
	if runes := []rune(prompt); len(runes) > maxPromptRunes {
		prompt = string(runes[:maxPromptRunes]) + "\n[Texto truncado por extensión]"
	}

	payload := generateRequest{
		Contents: []contentPart{
			{Parts: []textPart{{Text: prompt}}},
		},
		GenerationConfig: generationConfig{
			ResponseMimeType: "application/json",
		},
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("error serializando petición a Gemini: %w", err)
	}

	modelsToTry := []string{c.model}
	if c.baseURL == defaultBaseURL && c.model != "gemini-3.1-flash-lite-preview" {
		modelsToTry = append(modelsToTry, "gemini-3.1-flash-lite-preview")
	}

	var lastErr error
	for _, model := range modelsToTry {
		text, err := c.callModelJSON(ctx, model, bodyBytes)
		if err == nil {
			return text, nil
		}
		lastErr = err
	}
	return "", lastErr
}

func (c *Client) callModelJSON(ctx context.Context, model string, bodyBytes []byte) (string, error) {
	endpoint := fmt.Sprintf("%s/v1beta/models/%s:generateContent", c.baseURL, model)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return "", fmt.Errorf("error creando petición HTTP a Gemini: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", c.apiKey)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("%w: error de red al conectar con Gemini: %v", domain.ErrAIUnavailable, err)
	}
	defer func() { _ = resp.Body.Close() }()

	respBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", fmt.Errorf("%w: error leyendo respuesta de Gemini: %v", domain.ErrAIUnavailable, err)
	}

	var parsed generateResponse
	if err := json.Unmarshal(respBytes, &parsed); err != nil {
		return "", fmt.Errorf("%w: respuesta HTTP %d no es JSON válido", domain.ErrAIUnavailable, resp.StatusCode)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		msg := fmt.Sprintf("HTTP %d", resp.StatusCode)
		if parsed.Error != nil && parsed.Error.Message != "" {
			msg = parsed.Error.Message
		}
		return "", fmt.Errorf("%w: %s", domain.ErrAIUnavailable, msg)
	}

	if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("%w: Gemini no devolvió contenido", domain.ErrAIUnavailable)
	}

	text := strings.TrimSpace(parsed.Candidates[0].Content.Parts[0].Text)
	text = strings.TrimPrefix(text, "```json")
	text = strings.TrimPrefix(text, "```")
	text = strings.TrimSuffix(text, "```")
	return strings.TrimSpace(text), nil
}
