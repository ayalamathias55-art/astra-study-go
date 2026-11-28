# Reglas del Proyecto Go (Anti-Vibe Coding)

Este proyecto está desarrollado en **Go (Golang)** bajo una metodología de ingeniería estructurada. Queda estrictamente prohibido generar código improvisado sin especificaciones ni diseño previo.

> Consulta siempre [OWNER.md](./OWNER.md) para conocer quién es el dueño del proyecto, el modelo de interacción y la política de trabajo por etapas y respaldo en Git.

## Reglas Obligatorias para Todo Agente

1. **Prohibido codear sin Spec:** Antes de implementar una funcionalidad nueva, debe existir `SPEC.md` con objetivos, criterios de aceptación, casos borde y alcance delimitado.
2. **Contratos e interfaces primero:** Definir estructuras (`struct`), interfaces (en el paquete consumidor) y contratos de API antes de implementar la lógica.
3. **Manejo explícito de errores:** Prohibido ignorar errores (`_ = fn()` sin justificación documentada) o usar `panic` para flujo normal. Envolver errores con contexto (`fmt.Errorf("...: %w", err)`).
4. **Concurrencia segura y `context.Context`:** Toda operación I/O, consulta a BD o llamada de red debe recibir `ctx context.Context` como primer parámetro y respetar cancelaciones/timeouts.
5. **Go idiomático y simple:** Evitar sobreingeniería, abstracciones prematuras y dependencias externas innecesarias; priorizar la librería estándar cuando sea suficiente.
6. **Validación en fronteras:** Validar toda entrada externa (JSON HTTP, flags CLI, variables de entorno, archivos) antes de pasarla al dominio.
7. **Pruebas obligatorias:** Ninguna tarea está terminada sin *table-driven tests* que cubran camino feliz, errores y casos borde, ejecutados con `go test -race ./...`.
8. **Seguridad y verificación real:** Prohibido hardcodear secretos. Verificar siempre con `gofmt`, `go vet ./...`, `golangci-lint` (si está configurado) y `go test -race ./...` tras el último cambio.
