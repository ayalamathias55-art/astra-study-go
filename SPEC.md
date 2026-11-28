# Especificación Técnica — Astra Study Go (`SPEC.md`)

> **Etapa 1:** Definición del producto. Pendiente de aprobación por el dueño (**Mathias**) antes de pasar a Arquitectura (`ARCHITECTURE.md`).

## 1. Resumen y Objetivo
Aplicación web en **Go** inspirada en **Astra AI**, enfocada en ayudar a estudiantes a preparar exámenes mediante **planes de estudio personalizados, cuestionarios (*quizzes*) y tarjetas de repaso (*flashcards*)** generados con **Google Gemini API** a partir de los temas o apuntes que ingrese el usuario.

---

## 2. Alcance de la Versión 1 (v1)

### In-Scope (Lo que SÍ entra en v1)
1. **Gestión de Materias / Exámenes:**
   - Crear un examen o materia con: nombre, fecha del examen y temario/apuntes en texto (o archivo `.txt` / `.md` / `.pdf` simple).
2. **Generador de Plan de Estudio (con Gemini):**
   - A partir del temario y la fecha del examen, generar un plan dividido en sesiones o días de estudio con objetivos claros por tema.
   - Marcar sesiones como completadas para ver el porcentaje de progreso.
3. **Generador de Cuestionarios (*Quizzes*):**
   - Generar preguntas de opción múltiple sobre un tema o examen.
   - Responder el cuestionario en pantalla, obtener puntaje inmediato y ver la explicación de cada respuesta correcta/incorrecta.
4. **Tarjetas de Repaso (*Flashcards*):**
   - Generar tarjetas (Pregunta/Concepto adelante, Respuesta/Explicación atrás) para repasar rápido.
   - Botón para voltear la tarjeta y marcar si ya se domina o si requiere más repaso.
5. **Persistencia Local:**
   - Guardar exámenes, planes, quizzes, flashcards y progreso en una base de datos local (sin perder datos al cerrar el servidor).

### Out-of-Scope (Lo que NO entra en v1 — para evitar *vibe coding*)
- Autenticación multiusuario con cuentas en la nube (v1 es para uso personal/local del dueño).
- App móvil nativa iOS/Android (se usa desde el navegador web de PC o celular).
- Escaneo de fotos escritas a mano con cámara (*Snap & Solve*) y chat socrático en tiempo real (quedan para v2).
- Pagos o suscripciones.

---

## 3. Requisitos Funcionales y Criterios de Aceptación

### RF-01: Crear un Examen / Proyecto de Estudio
- **Dado** que el usuario está en la pantalla principal,
- **Cuando** ingresa el nombre del examen (ej. "Física I"), la fecha del examen y pega sus apuntes o adjunta un archivo `.pdf`, `.txt` o `.md` (máx. 10 MB),
- **Entonces** el sistema extrae el texto del archivo (si se adjuntó), guarda el examen y lo muestra en la lista con `0%` de progreso.

### RF-02: Generar Plan de Estudio con IA
- **Dado** un examen guardado con temario y fecha futura,
- **Cuando** el usuario pulsa "Generar Plan de Estudio",
- **Entonces** el backend consulta a Gemini API, valida el formato estructurado del plan (día, tema, objetivo y contenido desarrollado de estudio), lo guarda en base de datos y muestra las sesiones ordenadas por día.

### RF-06: Descargar Plan de Estudio en PDF
- **Dado** un examen que ya tiene un plan de estudio generado,
- **Cuando** el usuario pulsa "Descargar Plan en PDF",
- **Entonces** el sistema genera un único documento PDF dividido por días con el tema, objetivo y desarrollo completo de lo que debe estudiar en cada jornada.

### RF-03: Seguir el Progreso del Plan
- **Dado** un plan de estudio con varias sesiones,
- **Cuando** el usuario marca o desmarca una sesión como completada,
- **Entonces** el progreso del examen se recalcula y se persiste inmediatamente.

### RF-04: Generar y Responder Cuestionario (*Quiz*)
- **Dado** un examen o tema específico,
- **Cuando** el usuario solicita un quiz (ej. 5 preguntas),
- **Entonces** el sistema genera preguntas de opción múltiple con 4 opciones, permite responderlas, calcula el puntaje final y muestra la explicación de cada pregunta.

### RF-05: Generar y Repasar *Flashcards*
- **Dado** un examen o tema específico,
- **Cuando** el usuario solicita flashcards,
- **Entonces** el sistema genera tarjetas interactivas (frente/dorso) y permite marcar cada tarjeta como "Aprendida" o "Repasar luego".

---

## 4. Casos Borde y Manejo de Errores Esperado
- **Temario vacío o fecha en el pasado:** Mostrar mensaje claro de validación sin llamar a la API de Gemini.
- **Falta `GEMINI_API_KEY` o cuota agotada / sin internet:** Devolver error claro y amigable en pantalla ("No se pudo conectar con Gemini, verifica tu clave o conexión") sin cerrar ni romper la app.
- **Respuesta malformada de Gemini:** Reintentar o rechazar la respuesta inválida sin guardar datos corruptos en la base de datos.
- **Doble clic al generar:** Deshabilitar el botón mientras Gemini procesa para evitar generar planes o quizzes duplicados.

---

## 5. Requisitos No Funcionales
- **Lenguaje:** Go 1.27+ (backend HTTP + plantillas HTML limpias y responsivas para PC/celular).
- **Seguridad:** La `GEMINI_API_KEY` solo vive en el servidor (`.env`), nunca expuesta en el navegador.
- **Calidad:** `go test -race ./...`, `golangci-lint` y `govulncheck` en verde al cerrar cada etapa.
