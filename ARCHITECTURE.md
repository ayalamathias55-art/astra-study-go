# Arquitectura del Sistema — Astra Study Go (`ARCHITECTURE.md`)

> **Etapa 2:** Diseño técnico y contratos en Go. Basado en [SPEC.md](./SPEC.md).

## 1. Stack Tecnológico y Justificación
- **Lenguaje:** Go 1.27+
- **Servidor Web y UI:** `net/http` estándar (routing con métodos y parámetros `{id}`) + `html/template` + archivos estáticos embebidos con `embed.FS`. Cero dependencias de Node.js/npm; toda la app compila a un único binario.
- **Base de Datos:** SQLite mediante `modernc.org/sqlite` (driver puro en Go, compatible con `CGO_ENABLED=0`).
- **IA Generativa:** Cliente HTTP estándar (`net/http`) contra la API REST de Google Gemini (`generateContent` con `responseMimeType: "application/json"` para obtener planes, quizzes y flashcards estructurados).
- **Logging:** `log/slog` (estructurado en JSON).

---

## 2. Árbol de Paquetes
```text
astra-study-go/
├── cmd/
│   └── server/
│       └── main.go              # Punto de entrada, wiring y graceful shutdown
├── internal/
│   ├── config/
│   │   └── config.go            # Carga y validación de variables de entorno
│   ├── domain/
│   │   ├── models.go            # Structs: Exam, StudySession, Quiz, Flashcard
│   │   ├── errors.go            # Errores de dominio (ErrNotFound, ErrInvalidInput, etc.)
│   │   └── ports.go             # Interfaces: ExamRepository, StudyGenerator
│   ├── service/
│   │   ├── exam_service.go      # Casos de uso y validaciones de negocio
│   │   └── exam_service_test.go # Table-driven tests unitarios con mocks
│   ├── storage/
│   │   └── sqlite/
│   │       ├── migrations/      # Scripts SQL embebidos (001_init.sql)
│   │       ├── db.go            # Conexión y ejecución de migraciones
│   │       ├── repository.go    # Implementación de ExamRepository
│   │       └── repository_test.go
│   ├── ai/
│   │   └── gemini/
│   │       ├── client.go        # Implementación de StudyGenerator vía REST API
│   │       └── client_test.go   # Tests con httptest.Server
│   └── web/
│       ├── templates/           # Plantillas HTML + CSS embebidos
│       ├── handler.go           # Handlers HTTP y renderizado
│       └── handler_test.go      # Tests HTTP con httptest
├── go.mod
├── Makefile
├── .golangci.yml
├── SPEC.md
├── ARCHITECTURE.md
├── AGENTS.md
└── OWNER.md
```

---

## 3. Modelo de Datos (SQLite)
1. **`exams`**: `id`, `title`, `exam_date`, `notes`, `created_at`
2. **`study_sessions`**: `id`, `exam_id` (FK), `day_number`, `topic`, `objective`, `completed` (bool), `created_at`
3. **`quizzes`**: `id`, `exam_id` (FK), `title`, `score`, `total_questions`, `submitted`, `created_at`
4. **`quiz_questions`**: `id`, `quiz_id` (FK), `question`, `options_json`, `correct_index`, `selected_index`, `explanation`
5. **`flashcards`**: `id`, `exam_id` (FK), `front`, `back`, `mastered` (bool), `created_at`

---

## 4. Contratos Públicos (Interfaces Go y Rutas HTTP)

### Interfaces en `internal/domain/ports.go`
- `ExamRepository`: `CreateExam`, `ListExams`, `GetExamDetail`, `SaveStudyPlan`, `ToggleSession`, `SaveQuiz`, `SubmitQuiz`, `SaveFlashcards`, `ToggleFlashcard` (todos reciben `ctx context.Context` como primer parámetro).
- `StudyGenerator`:
  - `GenerateStudyPlan(ctx context.Context, title, examDate, notes string) ([]StudySessionInput, error)`
  - `GenerateQuiz(ctx context.Context, title, notes string, count int) ([]QuizQuestionInput, error)`
  - `GenerateFlashcards(ctx context.Context, title, notes string, count int) ([]FlashcardInput, error)`

### Rutas HTTP
- `GET /` — Panel principal con lista de exámenes y progreso (`%`).
- `POST /exams` — Crear nuevo examen.
- `GET /exams/{id}` — Vista de detalle del examen (plan de estudio, quizzes y flashcards).
- `POST /exams/{id}/plan` — Generar plan de estudio con Gemini.
- `POST /sessions/{id}/toggle` — Marcar/desmarcar sesión de estudio como completada.
- `POST /exams/{id}/quiz` — Generar cuestionario (5 preguntas) con Gemini.
- `POST /quizzes/{id}/submit` — Enviar respuestas y ver puntaje + explicaciones.
- `POST /exams/{id}/flashcards` — Generar flashcards (8 tarjetas) con Gemini.
- `POST /flashcards/{id}/toggle` — Marcar flashcard como aprendida o pendiente.

---

## 5. Estrategia de Errores, Seguridad y Concurrencia
- **Errores:** Todo error se envuelve con `fmt.Errorf("...: %w", err)`. Las vistas HTML muestran alertas amigables en español sin exponer trazas internas.
- **Timeouts:** El cliente Gemini usa un `http.Client` con timeout explícito (`30s`) y respeta `ctx.Done()`.
- **Seguridad:** `GEMINI_API_KEY` leída únicamente desde entorno; consultas SQL 100% parametrizadas; `html/template` escapa HTML automáticamente contra XSS.
