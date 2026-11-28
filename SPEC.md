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

### RF-02: Plan de Estudio por Bloques Diarios con Explicación y Preguntas
- **Dado** un examen guardado con temario y fecha futura,
- **Cuando** el usuario pulsa "Generar Plan de Estudio",
- **Entonces** el backend genera bloques por día; cada bloque contiene:
  1. **Material de estudio desarrollado** (explicación clara del tema de ese día).
  2. **Preguntas de comprobación** específicas de ese bloque.

### RF-03: Evaluar Bloque Diario y Explicar Errores
- **Dado** un bloque diario con sus preguntas,
- **Cuando** el usuario envía sus respuestas,
- **Entonces** el sistema muestra el puntaje, marca cuáles preguntas estuvieron **bien** y cuáles **mal**, explica **por qué estaba mal** en cada fallo, y marca ese bloque/día como completado.

### RF-04: Examen Final Integrador al Terminar Todos los Bloques
- **Dado** que el usuario completó todos los bloques diarios del plan,
- **Cuando** llega al final del último bloque,
- **Entonces** se desbloquea el **Examen Final de Todo** (integrador de todos los temas), con evaluación y explicación de errores.

### RF-05: Generar y Repasar *Flashcards*
- **Dado** un examen o tema específico,
- **Cuando** el usuario solicita flashcards,
- **Entonces** el sistema genera tarjetas interactivas (frente/dorso) y permite marcar cada tarjeta como "Aprendida" o "Repasar luego".

### RF-06: Descargar Plan de Estudio en PDF (Extra)
- **Dado** un examen con plan generado,
- **Cuando** el usuario pulsa "Descargar Plan en PDF",
- **Entonces** se descarga un PDF dividido por días con la guía de estudio.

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
