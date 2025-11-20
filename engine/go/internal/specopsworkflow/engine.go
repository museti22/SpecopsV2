package specopsworkflow

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/eonexus/specops-v2/engine/go/internal/domain/state"
)

// Engine coordinates schema, plan, and state to produce next step.
type Engine struct {
	Schema     *Schema
	Plan       *Plan
	ProjectDir string
}

// StepInstruction guides the LLM.
type StepInstruction struct {
	ID          string
	Title       string
	Description string
	Artifacts   []string
	GateID      string
	EpicID      string
	StoryID     string
	PhaseID     string
	StoryStep   string
	Completed   bool
}

// NewEngine builds engine from disk files.
func NewEngine(projectDir string, schemaPath string) (*Engine, error) {
	schema, err := LoadSchema(schemaPath)
	if err != nil {
		return nil, err
	}
	plan, err := LoadPlan(projectDir)
	if err != nil {
		return nil, err
	}
	return &Engine{
		Schema:     schema,
		Plan:       plan,
		ProjectDir: projectDir,
	}, nil
}

// Next computes next instruction and updates state.
func (e *Engine) Next(st *state.SpecWorkflowState) (*StepInstruction, *state.SpecWorkflowState, error) {
	if st == nil {
		st = e.newState()
	}
	if st.Completed {
		return &StepInstruction{
			ID:          "specops.complete",
			Title:       "SpecOps workflow completed",
			Description: "All phases and loops completed.",
			Completed:   true,
		}, st, nil
	}
	// mark last step done
	if st.LastStep != nil {
		e.markCompleted(st, st.LastStep)
		st.LastStep = nil
	}

	step, err := e.nextPhaseStep(st)
	if err != nil {
		return nil, nil, err
	}
	if step != nil {
		st.LastStep = &state.SpecStepContext{
			PhaseID:  e.phaseID(st),
			OutputID: step.phaseOutputID(),
			GateID:   step.GateID,
		}
		return step, st, nil
	}

	step, err = e.nextImplementationStep(st)
	if err != nil {
		return nil, nil, err
	}
	if step == nil {
		st.Completed = true
		return &StepInstruction{
			ID:          "specops.complete",
			Title:       "SpecOps workflow completed",
			Description: "All epics and stories delivered.",
			Completed:   true,
		}, st, nil
	}
	ctx := &state.SpecStepContext{
		EpicID:    step.EpicID,
		StoryID:   step.StoryID,
		StoryStep: step.StoryStep,
		GateID:    step.GateID,
	}
	st.LastStep = ctx
	return step, st, nil
}

func (e *Engine) newState() *state.SpecWorkflowState {
	progress := &state.SpecWorkflowState{
		PhaseStatuses: make(map[string]*state.SpecPhaseProgress),
		EpicStatuses:  e.initEpicProgress(),
	}
	for _, phase := range e.Schema.Phases {
		progress.PhaseStatuses[phase.ID] = &state.SpecPhaseProgress{
			Outputs: make(map[string]bool),
			Gates:   make(map[string]string),
		}
	}
	if !e.Plan.IncludeDiscovery {
		// move to first non-discovery phase
		for i, phase := range e.Schema.Phases {
			if phase.ID == "discovery" {
				progress.PhaseStatuses[phase.ID].Outputs = map[string]bool{}
				progress.PhaseStatuses[phase.ID].Gates = map[string]string{}
				continue
			}
			progress.PhaseIndex = i
			break
		}
	}
	return progress
}

func (e *Engine) initEpicProgress() []*state.SpecEpicProgress {
	var result []*state.SpecEpicProgress
	for _, epic := range e.Plan.Epics {
		prog := &state.SpecEpicProgress{
			ID:    epic.ID,
			Gates: make(map[string]string),
		}
		for _, story := range epic.Stories {
			prog.Stories = append(prog.Stories, &state.SpecStoryProgress{
				ID:    story.ID,
				Gates: make(map[string]string),
			})
		}
		result = append(result, prog)
	}
	return result
}

func (e *Engine) nextPhaseStep(st *state.SpecWorkflowState) (*StepInstruction, error) {
	if st.PhaseIndex >= len(e.Schema.Phases) {
		return nil, nil
	}
	for st.PhaseIndex < len(e.Schema.Phases) {
		phase := e.Schema.Phases[st.PhaseIndex]
		if phase.ID == "discovery" && !e.Plan.IncludeDiscovery {
			st.PhaseIndex++
			continue
		}
		status := st.PhaseStatuses[phase.ID]
		for _, out := range phase.Outputs {
			if !status.Outputs[out] {
				return e.phaseOutputStep(phase.ID, out, phaseOutputDescription(phase.ID, out)), nil
			}
		}
		// conditional outputs
		if phase.ID == "planning" && e.Plan.HasUI {
			if !status.Outputs["ux"] {
				return e.phaseOutputStep(phase.ID, "ux", "Design UX artifacts for UI components"), nil
			}
		}
		if phase.ID == "solutioning" && e.Plan.IncludeTestDesign {
			if !status.Outputs["test_design"] {
				return e.phaseOutputStep(phase.ID, "test_design", "Create test design plan"), nil
			}
		}
		// gates
		for _, gate := range phase.Gates {
			if status.Gates[gate] != "pass" {
				if status.Gates[gate] == "fail" {
					return e.phaseGateStep(phase.ID, gate, true), nil
				}
				// check file
				status.Gates[gate] = readGateStatus(e.ProjectDir, gate, "")
				if status.Gates[gate] != "pass" {
					return e.phaseGateStep(phase.ID, gate, false), nil
				}
			}
		}
		// phase done
		st.PhaseIndex++
	}
	return nil, nil
}

func (e *Engine) phaseOutputStep(phaseID, outputID, extra string) *StepInstruction {
	desc := fmt.Sprintf("Generate %s for phase %s and store under .specops/artifacts/%s/%s", outputID, phaseID, phaseID, outputID)
	if extra != "" {
		desc += ". " + extra
	}
	return &StepInstruction{
		ID:          fmt.Sprintf("%s.%s", phaseID, outputID),
		Title:       fmt.Sprintf("%s → %s", strings.Title(phaseID), outputID),
		Description: desc,
		PhaseID:     phaseID,
	}
}

func phaseOutputDescription(phaseID, outputID string) string {
	switch outputID {
	case "business_overview":
		return "Ejecuta el workflow `brainstorming` (modules/creative) para describir objetivos, usuarios, métricas y riesgos. Guarda el resultado en `.specops/artifacts/discovery/business_overview.toon`."
	case "research":
		return "Documenta la investigación (entrevistas, benchmark) ejecutando los agentes creativos. Resume hallazgos en `.specops/artifacts/discovery/research.toon`."
	case "product_brief":
		return "Construye el product brief (visión, métricas, stakeholders). Usa plantillas de storytelling/product-brief y guarda en `.specops/artifacts/discovery/product_brief.toon`."
	case "prd":
		return "Redacta el PRD completo usando los workflows estratégicos (requirements). Incluye features, casos de uso y criterios de aceptación."
	case "ux":
		return "Diseña UX/UI básica (wireframes, flujos). Referencia `modules/creative/ux` si aplica. Guarda notas o links en `.specops/artifacts/planning/ux.toon`."
	case "architecture":
		return "Ejecuta `architecture.toon` (modules/core) para definir capas, componentes y decisiones. Guarda en `.specops/artifacts/solutioning/architecture.toon`."
	case "epics":
		return "Usa `create-epics.toon` para enumerar épicas. El resultado alimenta `/.specops/workplan.json`."
	case "stories_skeleton":
		return "Genera los esqueletos de historias (`create-stories.toon`). Define IDs, títulos y criterios iniciales."
	case "implementation_readiness":
		return "Completa el checklist para asegurarse de que hay ambientes, credenciales y tooling listos."
	case "test_design":
		return "Si aplica, define el test design (tipos de pruebas, matrices, herramientas)."
	case "sprint_plan":
		return "Planifica el sprint para la épica: objetivo, alcance, métricas. Documenta en `.specops/artifacts/epics/<epic>/sprint_plan.toon`."
	case "epic_context":
		return "Describe el contexto detallado de la épica (riesgos, dependencias, stakeholders)."
	case "retrospective":
		return "Después de completar todas las historias de la épica, registra insights en `.specops/artifacts/epics/<epic>/retrospective.toon`."
	default:
		return ""
	}
}

func phaseGateDescription(phaseID, gateID string, failed bool) string {
	switch gateID {
	case "validate_prd":
		if failed {
			return "El PRD fue rechazado. Atiende los comentarios de stakeholders y actualiza `.specops/gates/validate_prd.json` con `status:\"pass\"` cuando esté listo."
		}
		return "Realiza la revisión formal del PRD con stakeholders. Documenta en `.specops/gates/validate_prd.json` con `status:\"pass\"` o `\"fail\"`."
	case "validate_architecture":
		if failed {
			return "La arquitectura requiere ajustes. Aplica feedback (ADR, diagramas) y actualiza el gate a `pass`."
		}
		return "Revisa la arquitectura (diagramas, ADR) y registra el resultado (`pass|fail`) en `.specops/gates/validate_architecture.json`."
	default:
		if failed {
			return fmt.Sprintf("Gate %s falló. Corrige los hallazgos y actualiza %s con status \"pass\".", gateID, gateFilePath("", gateID))
		}
		return fmt.Sprintf("Ejecuta el gate %s para la fase %s y actualiza %s con status \"pass\" o \"fail\".", gateID, phaseID, gateFilePath("", gateID))
	}
}

func (e *Engine) phaseGateStep(phaseID, gateID string, failed bool) *StepInstruction {
	desc := phaseGateDescription(phaseID, gateID, false)
	if failed {
		desc = phaseGateDescription(phaseID, gateID, true)
	}
	return &StepInstruction{
		ID:          fmt.Sprintf("%s.%s", phaseID, gateID),
		Title:       fmt.Sprintf("%s gate", gateID),
		Description: desc,
		PhaseID:     phaseID,
		GateID:      gateID,
	}
}

func (e *Engine) nextImplementationStep(st *state.SpecWorkflowState) (*StepInstruction, error) {
	if st.CurrentEpicIndex >= len(st.EpicStatuses) {
		return nil, nil
	}
	epic := st.EpicStatuses[st.CurrentEpicIndex]
	loop := e.Schema.Loops.Epics
	if !epic.SprintPlanDone {
		epic.SprintPlanDone = true
		return &StepInstruction{
			ID:          fmt.Sprintf("%s.sprint_plan", epic.ID),
			Title:       fmt.Sprintf("Epic %s sprint plan", epic.ID),
			Description: fmt.Sprintf("Create sprint plan for epic %s in .specops/artifacts/epics/%s/sprint_plan.toon", epic.ID, epic.ID),
			EpicID:      epic.ID,
		}, nil
	}
	if !epic.EpicContextDone {
		epic.EpicContextDone = true
		return &StepInstruction{
			ID:          fmt.Sprintf("%s.epic_context", epic.ID),
			Title:       fmt.Sprintf("Epic %s context", epic.ID),
			Description: fmt.Sprintf("Document epic context for %s", epic.ID),
			EpicID:      epic.ID,
		}, nil
	}
	for _, gate := range loop.Gates {
		if epic.Gates[gate] != "pass" {
			if epic.Gates[gate] == "fail" {
				return e.epicGateStep(epic.ID, gate, true), nil
			}
			epic.Gates[gate] = readGateStatus(e.ProjectDir, gate, epic.ID)
			if epic.Gates[gate] != "pass" {
				return e.epicGateStep(epic.ID, gate, false), nil
			}
		}
	}
	// stories
	if st.CurrentStoryIndex < len(epic.Stories) {
		return e.storyStep(st, epic, epic.Stories[st.CurrentStoryIndex])
	}
	// retrospective event
	if !epic.RetrospectiveDone {
		epic.RetrospectiveDone = true
		return &StepInstruction{
			ID:          fmt.Sprintf("%s.retrospective", epic.ID),
			Title:       fmt.Sprintf("Epic %s retrospective", epic.ID),
			Description: fmt.Sprintf("Run retrospective for epic %s and store notes.", epic.ID),
			EpicID:      epic.ID,
		}, nil
	}
	// next epic
	st.CurrentEpicIndex++
	st.CurrentStoryIndex = 0
	st.StoryStepIndex = 0
	return e.nextImplementationStep(st)
}

func (e *Engine) epicGateStep(epicID, gate string, failed bool) *StepInstruction {
	desc := epicGateDescription(epicID, gate, false)
	if failed {
		desc = epicGateDescription(epicID, gate, true)
	}
	return &StepInstruction{
		ID:          fmt.Sprintf("%s.%s", epicID, gate),
		Title:       fmt.Sprintf("Validate epic %s", epicID),
		Description: desc,
		EpicID:      epicID,
		GateID:      gate,
	}
}

func epicGateDescription(epicID, gate string, failed bool) string {
	switch gate {
	case "validate_epic":
		if failed {
			return fmt.Sprintf("La épica %s no pasó la revisión. Ajusta scope/riesgos y actualiza `.specops/gates/%s/%s.json` con `status:\"pass\"`.", epicID, epicID, gate)
		}
		return fmt.Sprintf("Revisa la épica %s con stakeholders (scope, dependencias, riesgos). Registra `pass|fail` en `.specops/gates/%s/%s.json`.", epicID, epicID, gate)
	default:
		if failed {
			return fmt.Sprintf("Gate %s de la épica %s falló. Corrige y marca `pass` en %s.", gate, epicID, gateFilePath(epicID, gate))
		}
		return fmt.Sprintf("Ejecuta gate %s para la épica %s y documenta resultado en %s.", gate, epicID, gateFilePath(epicID, gate))
	}
}

func (e *Engine) storyStep(st *state.SpecWorkflowState, epic *state.SpecEpicProgress, story *state.SpecStoryProgress) (*StepInstruction, error) {
	steps := e.Schema.Loops.Stories.Steps
	if story.Completed {
		st.CurrentStoryIndex++
		st.StoryStepIndex = 0
		return e.nextImplementationStep(st)
	}
	if st.StoryStepIndex >= len(steps) {
		st.StoryStepIndex = len(steps) - 1
	}
	stepID := steps[st.StoryStepIndex]
	switch stepID {
	case "create_story":
		desc := fmt.Sprintf("Write story spec for %s (e.g., .specops/artifacts/stories/%s/story.toon)", story.ID, story.ID)
		st.StoryStepIndex++
		return &StepInstruction{ID: fmt.Sprintf("%s.create_story", story.ID), Title: fmt.Sprintf("Story %s - definition", story.ID), Description: desc, EpicID: epic.ID, StoryID: story.ID, StoryStep: stepID}, nil
	case "validate_story":
		return e.storyGateStep(epic.ID, story.ID, "validate_story", story.Gates["validate_story"] == "fail"), nil
	case "generate_story_context":
		st.StoryStepIndex++
		return &StepInstruction{ID: fmt.Sprintf("%s.context", story.ID), Title: fmt.Sprintf("Story %s context", story.ID), Description: fmt.Sprintf("Generate story context for %s.", story.ID), EpicID: epic.ID, StoryID: story.ID, StoryStep: stepID}, nil
	case "validate_story_context":
		return e.storyGateStep(epic.ID, story.ID, "validate_story_context", story.Gates["validate_story_context"] == "fail"), nil
	case "story_ready":
		st.StoryStepIndex++
		return &StepInstruction{ID: fmt.Sprintf("%s.story_ready", story.ID), Title: fmt.Sprintf("Story %s ready gate", story.ID), Description: "Confirma que la historia cuenta con contexto completo, dependencias y criterios claros antes de desarrollar.", EpicID: epic.ID, StoryID: story.ID, StoryStep: stepID}, nil
	case "develop_story":
		st.StoryStepIndex++
		desc := "Crea rama `feature/" + story.ID + "`, implementa código y pruebas según los artefactos de la historia, actualiza documentación y deja todo listo para code review. Usa `develop` como base, ejecuta tests automatizados y deja evidencia."
		return &StepInstruction{ID: fmt.Sprintf("%s.develop", story.ID), Title: fmt.Sprintf("Develop %s", story.ID), Description: desc, EpicID: epic.ID, StoryID: story.ID, StoryStep: stepID}, nil
	case "code_review":
		return e.storyGateStep(epic.ID, story.ID, "code_review", story.Gates["code_review"] == "fail"), nil
	case "visual_e2e":
		return e.storyGateStep(epic.ID, story.ID, "visual_e2e", story.Gates["visual_e2e"] == "fail"), nil
	case "story_done":
		story.Completed = true
		st.CurrentStoryIndex++
		st.StoryStepIndex = 0
		doneDesc := "Code review aprobado. Haz merge de la rama `feature/" + story.ID + "` hacia `develop`, cierra tareas y marca la historia como completada."
		return &StepInstruction{ID: fmt.Sprintf("%s.done", story.ID), Title: fmt.Sprintf("Story %s done", story.ID), Description: doneDesc, EpicID: epic.ID, StoryID: story.ID, StoryStep: stepID}, nil
	default:
		st.StoryStepIndex++
		return &StepInstruction{ID: fmt.Sprintf("%s.%s", story.ID, stepID), Title: stepID, Description: stepID, EpicID: epic.ID, StoryID: story.ID, StoryStep: stepID}, nil
	}
}

func (e *Engine) storyGateStep(epicID, storyID, gate string, failed bool) *StepInstruction {
	desc := storyGateDescription(storyID, gate, false)
	if failed {
		desc = storyGateDescription(storyID, gate, true)
	}
	return &StepInstruction{
		ID:          fmt.Sprintf("%s.%s", storyID, gate),
		Title:       fmt.Sprintf("Story %s gate %s", storyID, gate),
		Description: desc,
		EpicID:      epicID,
		StoryID:     storyID,
		GateID:      gate,
		StoryStep:   gate,
	}
}

func storyGateDescription(storyID, gate string, failed bool) string {
	switch gate {
	case "validate_story":
		if failed {
			return fmt.Sprintf("La historia %s no cumple definición. Ajusta título/criterios y actualiza %s con status \"pass\".", storyID, gateFilePath(storyID, gate))
		}
		return fmt.Sprintf("Revisa la historia %s (criterios, impacto). Registra `pass|fail` en %s.", storyID, gateFilePath(storyID, gate))
	case "validate_story_context":
		if failed {
			return fmt.Sprintf("El contexto de la historia %s es insuficiente. Completa dependencias, flujos, archivos y marca `pass`.", storyID)
		}
		return fmt.Sprintf("Confirma que el contexto de la historia %s está completo (archivos, ADR, riesgos). Actualiza %s.", storyID, gateFilePath(storyID, gate))
	case "code_review":
		if failed {
			return fmt.Sprintf("Code review de %s falló. Aplica feedback y vuelve a ejecutar el gate, actualizando %s.", storyID, gateFilePath(storyID, gate))
		}
		return fmt.Sprintf("Solicita code review para %s. Documenta si pasó (`pass`) o si requiere cambios (`fail`) en %s.", storyID, gateFilePath(storyID, gate))
	case "visual_e2e":
		if failed {
			return fmt.Sprintf("La verificación visual/E2E de %s falló. Reproduce casos en Chrome DevTools MCP, captura evidencia y actualiza %s con `status:\"pass\"` cuando todos los tests pasen.", storyID, gateFilePath(storyID, gate))
		}
		return fmt.Sprintf("Abre Chrome DevTools MCP y ejecuta las suites visuales/E2E de la historia %s (por ejemplo, workflows de `modules/core/workflows/e2e-verification.toon`). Guarda el reporte/screenshot y regístralo en %s con `{ \"status\": \"pass\", \"notes\": \"...\", \"mcp_runner\": \"chrome-devtools\" }`.", storyID, gateFilePath(storyID, gate))
	default:
		if failed {
			return fmt.Sprintf("Gate %s de la historia %s falló. Corrige issues y actualiza el archivo con status `pass`.", gate, storyID)
		}
		return fmt.Sprintf("Ejecuta gate %s para historia %s y registra el resultado (`pass`/`fail`).", gate, storyID)
	}
}

func (e *Engine) markCompleted(st *state.SpecWorkflowState, ctx *state.SpecStepContext) {
	if ctx == nil {
		return
	}
	if ctx.PhaseID != "" {
		if st.PhaseStatuses == nil {
			st.PhaseStatuses = make(map[string]*state.SpecPhaseProgress)
		}
		progress := st.PhaseStatuses[ctx.PhaseID]
		if progress == nil {
			progress = &state.SpecPhaseProgress{
				Outputs: make(map[string]bool),
				Gates:   make(map[string]string),
			}
			st.PhaseStatuses[ctx.PhaseID] = progress
		}
		if progress.Outputs == nil {
			progress.Outputs = make(map[string]bool)
		}
		if progress.Gates == nil {
			progress.Gates = make(map[string]string)
		}
		if ctx.OutputID != "" {
			progress.Outputs[ctx.OutputID] = true
		}
		if ctx.GateID != "" {
			status := readGateStatus(e.ProjectDir, ctx.GateID, "")
			progress.Gates[ctx.GateID] = status
			if status == "fail" {
				// remain on gate
				st.PhaseIndex = st.PhaseIndex
			}
		}
		return
	}
	if ctx.StoryID != "" {
		epic := st.EpicStatuses[st.CurrentEpicIndex]
		if st.CurrentStoryIndex >= len(epic.Stories) {
			st.CurrentStoryIndex = len(epic.Stories) - 1
		}
		if st.CurrentStoryIndex < 0 {
			return
		}
		story := epic.Stories[st.CurrentStoryIndex]
		if story.Gates == nil {
			story.Gates = make(map[string]string)
		}
		if ctx.GateID != "" {
			key := ctx.GateID
			status := readGateStatus(e.ProjectDir, key, ctx.StoryID)
			story.Gates[key] = status
			if ctx.GateID == "code_review" && status == "fail" {
				// repeat develop + review
				st.StoryStepIndex = e.storyStepIndex("develop_story")
				return
			}
			if status != "pass" {
				// block progress
				st.StoryStepIndex = e.storyStepIndex(ctx.StoryStep)
				return
			}
			st.StoryStepIndex++
			return
		}
		st.StoryStepIndex++
		return
	}
	if ctx.EpicID != "" {
		epic := st.EpicStatuses[st.CurrentEpicIndex]
		if epic.Gates == nil {
			epic.Gates = make(map[string]string)
		}
		if ctx.GateID != "" {
			status := readGateStatus(e.ProjectDir, ctx.GateID, ctx.EpicID)
			epic.Gates[ctx.GateID] = status
			if status != "pass" {
				return
			}
		}
	}
}

func (e *Engine) phaseID(st *state.SpecWorkflowState) string {
	if st.PhaseIndex >= len(e.Schema.Phases) {
		return ""
	}
	return e.Schema.Phases[st.PhaseIndex].ID
}

func (e *Engine) storyStepIndex(name string) int {
	for i, step := range e.Schema.Loops.Stories.Steps {
		if step == name {
			return i
		}
	}
	return 0
}

type gateFile struct {
	Status string `json:"status"`
	Notes  string `json:"notes"`
}

func readGateStatus(projectDir, gateID, scope string) string {
	path := gateFilePath(scope, gateID)
	if projectDir != "" {
		path = filepath.Join(projectDir, path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "pending"
	}
	var gf gateFile
	if err := json.Unmarshal(data, &gf); err != nil {
		return "pending"
	}
	if gf.Status == "" {
		return "pending"
	}
	return strings.ToLower(gf.Status)
}

func gateFilePath(scope, gateID string) string {
	if scope == "" {
		return filepath.Join(".specops", "gates", fmt.Sprintf("%s.json", gateID))
	}
	return filepath.Join(".specops", "gates", scope, fmt.Sprintf("%s.json", gateID))
}

func (s *StepInstruction) phaseOutputID() string {
	if s == nil || s.PhaseID == "" {
		return ""
	}
	tokens := strings.Split(s.ID, ".")
	if len(tokens) == 2 {
		return tokens[1]
	}
	return ""
}
