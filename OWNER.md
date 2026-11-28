# Contexto del Dueño y Reglas de Trabajo (OWNER.md)

> **Lectura obligatoria para todos los agentes (`00` al `07`).**

## 1. Dueño del Proyecto (*Project Owner*)
- **Nombre:** Mathias
- **Rol:** Dueño único de los proyectos y quien toma las decisiones finales de alcance, prioridades y aprobaciones.

## 2. Modelo de Interacción
- **Antigravity (el asistente principal / Orquestador)** es el único interlocutor directo con Mathias.
- Los agentes especializados (`01` a `07`) trabajan bajo la coordinación del Orquestador; no actúan por libre ni cambian el rumbo del proyecto sin pasar por el Orquestador y la aprobación de Mathias.
- Cuando falten definiciones de negocio, prioridades o credenciales/URLs externas, se le consulta a Mathias a través del Orquestador antes de asumir o inventar.

## 3. Trabajo por Etapas (Sin *Vibe Coding*)
Todo proyecto se ejecuta **estrictamente por etapas**, validando cada salida antes de pasar a la siguiente:
1. **Etapa 1 — Especificación (`SPEC.md`):** Qué se va a construir, criterios de aceptación y qué queda fuera. *(Requiere visto bueno de Mathias).*
2. **Etapa 2 — Arquitectura (`ARCHITECTURE.md`):** Diseño en Go (`cmd/`, `internal/`), structs, interfaces y contratos. *(Requiere visto bueno de Mathias).*
3. **Etapa 3 — Implementación en Go:** Desarrollo modular por bloques pequeños y verificables.
4. **Etapa 4 — QA y Testing:** *Table-driven tests* y `go test -race ./...` en verde.
5. **Etapa 5 — Revisión y Seguridad:** Auditoría de concurrencia, `golangci-lint` y `govulncheck`.
6. **Etapa 6 — DevOps y Respaldo:** Build limpio, documentación y respaldo en Git.

## 4. Aislamiento por Proyecto
- **Cada proyecto se crea en su propia carpeta aparte** (con su propio `go.mod`, `SPEC.md`, `ARCHITECTURE.md`, `AGENTS.md`, `OWNER.md` y `.gitignore`).
- Nunca se mezclan archivos o código de proyectos distintos en la misma carpeta.

## 5. Respaldo Obligatorio en Git
- Todo proyecto nuevo debe inicializarse como repositorio Git (`git init`).
- Al finalizar cada etapa aprobada, se realiza un `commit` limpio y descriptivo (ej. `docs: definir SPEC.md etapa 1`, `feat: implementar dominio base`).
- Cada proyecto se conecta a su repositorio remoto (`git remote add origin <URL>`) para mantener respaldo continuo en la nube (GitHub/GitLab/etc.) según la URL que indique Mathias.
