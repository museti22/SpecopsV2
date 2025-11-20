# SpecOps-CLI Playbook

Principios clave:
1. **CLI = Jefe de Obra**  
   - `specops` decide el workflow, los steps, los gates.  
   - Es quien escribe `.specops/state.json` y `.specops/current-step.txt`.

2. **TOON = Fuente de Verdad**  
   - Los workflows, fases y loops se extraen únicamente de los TOON (`*.toon`).  
   - Cualquier cambio operativo se hace editando TOON y el CLI sólo los organiza; nunca crea contenido por sí mismo.

3. **LLM = Albañil Inteligente**  
   - El CLI le asigna la tarea exacta (desde `.specops/current-step.txt`).  
   - El LLM analiza el prompt/brief, descompone en features/historias, redacta artefactos, implementa código, etc.  
   - El CLI nunca “piensa” ni descompone; sólo coordina.
   - Registra artefactos y resultados.  
   - Llama otra vez a `specops next` para avanzar.

4. **Pipeline Declarativo (Ej. BMAD)**  
   - Fases: Discovery (opt), Planning, Solutioning, Implementation.  
   - Loops: Épicas → Historias (con gates y repeticiones).  
   - Artefactos se guardan en `.specops/artifacts/<fase>/...`.

5. **Gates y Validaciones**  
   - PRD, Arquitectura, Story context, Code review, Visual/E2E (Chrome DevTools MCP).  
   - El CLI bloquea avance si un gate falla; el LLM corrige y reintenta.

6. **Documentación**  
   - Roadmap en `docs/SPECOPS-ROADMAP.md`.  
   - Playbook (este archivo) como referencia rápida para contributors.

Uso esperado:
1. `specops init` → prepara proyecto & config.  
2. `specops plan --idea "..."` → registra la idea, crea el scaffold del workplan y deja lista la carpeta `.specops/`.  
3. `specops next --workflow specops-creative-kickoff` → ejecuta los workflows creativos/estratégicos (brainstorming → product brief → PRD → UX) guiados por el CLI.  
4. Ajustar `/.specops/workplan.json` con las épicas e historias derivadas del planning (el CLI crea un borrador que el LLM perfecciona durante el kickoff).  
5. El CLI carga el pipeline desde `specops/spec-workflow.toon` (TOON interno).  
6. `specops next --workflow specops` → fases y loops declarativos (solutioning + implementation, incluye gate `visual_e2e`).  
7. Usa `specops git start --story <id>` y `specops git finish --story <id>` para automatizar la creación/merge de ramas `feature/<story>` sobre `develop`.  
8. Para cada gate, crea `.specops/gates/[scope]/[gate].json` con `{"status":"pass"}` cuando se apruebe (usa `"fail"` para forzar rework).  
9. `specops validate` / `specops verify` → scripts de verificación (tests, QA, E2E, visual).  
10. Artefactos se almacenan según el TOON; LLM sigue instrucciones desde current-step.

### Flujo “App de facturas” (Ejemplo)
1. **SpecOps Creative Kickoff** (`specops-creative-kickoff` workflow) guía brainstorming/product brief/PRD/UX y entrega artefactos en `.specops/artifacts/**`.  
2. **Solutioning** (arquitectura, épicas, stories) con los workflows de `modules/core`.  
3. **Workplan**: registrar épicas/historias en `/.specops/workplan.json`.  
4. **SpecOps pipeline**: planning/solutioning gates, loop de épicas (`sprint_plan`, `epic_context`, `retrospective`) y loop de historias (`story`, `story_context`, `develop_story`, `code_review`, `visual_e2e`).  
5. **Verificaciones y sincronización**: QA/E2E/visual (Chrome DevTools MCP) + `specops git finish` para marcar completado.

Mantener este playbook actualizado en cada iteración.
