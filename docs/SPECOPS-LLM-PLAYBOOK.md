# SpecOps LLM Playbook

## Roles
- **CLI (Jefe de obra)**: coordina workflows, escribe estado en `.specops/`, asigna pasos y gates.
- **TOON (Tablón)**: define cada paso/artefacto. Si cambian reglas, se edita el TOON.
- **LLM (Albañil)**: ejecuta UNA tarea a la vez, siguiendo la instrucción del CLI.

## Flujo completo (ejemplo “app de facturas”)
1. `specops init` → Configura el proyecto.
2. `specops plan --idea "..."` → Registra la idea y crea el scaffold del workplan.
3. `specops next --workflow specops-creative-kickoff` → El CLI guía los workflows creativos/estratégicos:
   - Brainstorming e investigación: usa `modules/creative/workflows/brainstorming.toon` para `business_overview` y `research`.
   - Product brief: ejecuta `modules/core/workflows/product-brief.toon`.
   - PRD y UX: utiliza los workflows de estrategia/UX, guarda artefactos y prepara gates.
4. `specops next --workflow specops` → El CLI coordina el pipeline declarativo:
   - Planning → Solutioning → Implementation con loops de épicas e historias (incluye gate `visual_e2e` antes de marcar la historia como done).
   - Actualiza `/.specops/workplan.json`, exige gates y guarda instrucciones en `.specops/current-step.txt`.
5. Validaciones/gates: PRD, Arquitectura, Story Ready, Code Review, QA/E2E, etc. El LLM actualiza `.specops/gates/<scope>/<gate>.json` con `{ "status": "pass|fail", "notes": "..." }`.
6. Git: cada historia/feature se implementa en una rama `feature/<story-id>` basada en `develop`. Usa `specops git start --story <id>` para crearla y `specops git finish --story <id>` para mergearla; nunca trabajes directo en `main`.

## Cómo debe actuar el LLM
1. Lee `.specops/current-step.txt` y comprende la instrucción (qué workflow, qué archivo generar, qué gate actualizar).
2. Ejecuta el paso exactamente como se indica (si dice “ejecuta brainstorming”, produce ese documento; si dice “develop_story”, crea la rama, codifica y prueba).
3. Guarda los outputs en las rutas indicadas (`.specops/artifacts/...`, `source code`, `docs`, etc.).
4. Si el paso es un gate, actualiza el archivo correspondiente con `status": "pass|fail"` y notas (para `visual_e2e`, adjunta evidencia de Chrome DevTools MCP: screenshots, HAR, video).
5. Cuando termines, vuelve a correr `specops next --workflow <workflow-actual>` (primero `specops-creative-kickoff`, luego `specops`) para obtener el siguiente paso.

## Convenciones Git
- Rama base: `develop`.
- Para cada historia, crea una rama `feature/<story-id>`.
- Commits: `feat: ...`, `fix: ...`, `chore: ...` según el tipo de cambio.
- Flujo típico: `git checkout develop`, `git checkout -b feature/<story-id>`, implementar, `go test` / `npm test`, `git commit`, `git push origin feature/<story-id>`, solicitar code review, una vez aprobado mergear en `develop`.
- Puedes automatizar la creación/merge de ramas con `specops git start --story <id>` y `specops git finish --story <id>`.
- El CLI nunca hace estos pasos por ti; sólo te ordena cuándo hacerlo.

Mantén este playbook a la vista cada vez que ejecutes `specops next`. Cada instrucción describe exactamente qué agente/persona debes “ser” (product manager, arquitecto, developer, QA, DevOps). Si un gate falla, corrige el paso y actualiza el archivo del gate antes de avanzar.
