package services

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/eonexus/specops-v2/engine/go/internal/domain/config"
	"github.com/eonexus/specops-v2/engine/go/internal/domain/state"
	"github.com/eonexus/specops-v2/engine/go/internal/domain/workflow"
	"github.com/eonexus/specops-v2/engine/go/internal/infrastructure/toon"
	"github.com/eonexus/specops-v2/engine/go/internal/specopsworkflow"
)

// WorkflowService handles workflow operations
type WorkflowService struct {
	workflowRepo  workflow.Repository
	stateRepo     state.Repository
	configRepo    config.Repository
	contextWriter *toon.ContextWriter
	projectDir    string
}

// NewWorkflowService creates a new workflow service
func NewWorkflowService(
	workflowRepo workflow.Repository,
	stateRepo state.Repository,
	configRepo config.Repository,
	projectDir string,
) *WorkflowService {
	return &WorkflowService{
		workflowRepo:  workflowRepo,
		stateRepo:     stateRepo,
		configRepo:    configRepo,
		contextWriter: toon.NewContextWriter(),
		projectDir:    projectDir,
	}
}

// NextStep calculates and transitions to the next step in the workflow
func (s *WorkflowService) NextStep(workflowID string) (*workflow.Step, error) {
	if workflowID == "specops" {
		return s.nextSpecOpsStep()
	}
	// If workflowID is empty, use default from config
	if workflowID == "" {
		cfg, err := s.configRepo.Load()
		if err != nil {
			return nil, fmt.Errorf("failed to load config: %w", err)
		}
		workflowID = cfg.DefaultWorkflow
	}

	// Load workflow
	wf, err := s.workflowRepo.FindByID(workflowID)
	if err != nil {
		return nil, fmt.Errorf("failed to load workflow: %w", err)
	}

	// Load or create state
	st, err := s.stateRepo.Load()
	if err != nil {
		if err == state.ErrStateNotFound {
			// Create new state
			stepIDs := make([]string, len(wf.Steps))
			for i, step := range wf.Steps {
				stepIDs[i] = step.ID
			}
			st = state.NewProjectState(workflowID, stepIDs)
		} else {
			return nil, fmt.Errorf("failed to load state: %w", err)
		}
	}

	// Find next step
	var nextStep *workflow.Step
	if st.Workflow.CurrentStep == "" {
		// First step
		if len(wf.Steps) > 0 {
			nextStep = &wf.Steps[0]
		}
	} else {
		// Find current step index
		currentIdx := -1
		for i, step := range wf.Steps {
			if step.ID == st.Workflow.CurrentStep {
				currentIdx = i
				break
			}
		}

		// Get next step
		if currentIdx >= 0 && currentIdx < len(wf.Steps)-1 {
			nextStep = &wf.Steps[currentIdx+1]
		}
	}

	if nextStep == nil {
		return nil, fmt.Errorf("no next step available (workflow completed)")
	}

	// Transition to next step
	st.TransitionTo(nextStep.ID)

	// Save state
	if err := s.stateRepo.Save(st); err != nil {
		return nil, fmt.Errorf("failed to save state: %w", err)
	}

	// Save current step for LLMs (simple text format)
	description := fmt.Sprintf("Workflow: %s\nDescription: %s\nDependencies: %v",
		wf.Name, nextStep.Description, nextStep.Dependencies)
	if err := s.stateRepo.SaveCurrentStep(nextStep.ID, description); err != nil {
		return nil, fmt.Errorf("failed to save current step: %w", err)
	}

	// Save rich TOON context for LLMs (structured format)
	if err := s.saveAIContext(st, wf, nextStep); err != nil {
		// Log but don't fail - AI context is supplementary
		fmt.Printf("Warning: failed to save AI context: %v\n", err)
	}

	// Add checkpoint
	st.AddCheckpoint(nextStep.ID, nil)
	if err := s.stateRepo.Save(st); err != nil {
		return nil, fmt.Errorf("failed to save checkpoint: %w", err)
	}

	return nextStep, nil
}

// SkipStep skips the current step
func (s *WorkflowService) SkipStep() error {
	st, err := s.stateRepo.Load()
	if err != nil {
		return fmt.Errorf("failed to load state: %w", err)
	}

	if st.Workflow.CurrentStep == "" {
		return fmt.Errorf("no current step to skip")
	}

	// Just call NextStep to move forward
	_, err = s.NextStep(st.Workflow.ID)
	return err
}

// ResetWorkflow resets the workflow to the beginning
func (s *WorkflowService) ResetWorkflow() error {
	if err := s.stateRepo.Clear(); err != nil {
		return fmt.Errorf("failed to clear state: %w", err)
	}
	return nil
}

// GetCurrentState returns the current workflow state
func (s *WorkflowService) GetCurrentState() (*state.ProjectState, error) {
	st, err := s.stateRepo.Load()
	if err != nil {
		if err == state.ErrStateNotFound {
			return nil, nil // No state yet
		}
		return nil, fmt.Errorf("failed to load state: %w", err)
	}
	return st, nil
}

// ListWorkflows returns all available workflows
func (s *WorkflowService) ListWorkflows() ([]workflow.WorkflowInfo, error) {
	return s.workflowRepo.List()
}

// GetWorkflow retrieves a specific workflow
func (s *WorkflowService) GetWorkflow(id string) (*workflow.Workflow, error) {
	return s.workflowRepo.FindByID(id)
}

// saveAIContext writes rich TOON-formatted context for LLMs
func (s *WorkflowService) saveAIContext(st *state.ProjectState, wf *workflow.Workflow, currentStep *workflow.Step) error {
	// Get project directory from config
	cfg, err := s.configRepo.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Determine project directory (where .specops lives)
	// This is a bit tricky - we need the actual project directory, not specops root
	// For now, assume current directory or use a default
	projectDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get working directory: %w", err)
	}

	// Ensure .specops/ai directory exists
	aiDir := filepath.Join(projectDir, ".specops", "ai")
	if err := os.MkdirAll(aiDir, 0755); err != nil {
		return fmt.Errorf("failed to create .specops/ai directory: %w", err)
	}

	// Generate TOON context
	toonContent := s.contextWriter.WriteCurrentContext(st, wf, currentStep)

	// Write to file
	contextPath := filepath.Join(aiDir, "current-context.toon")
	if err := os.WriteFile(contextPath, []byte(toonContent), 0644); err != nil {
		return fmt.Errorf("failed to write TOON context: %w", err)
	}

	// Also save the specops root for reference
	_ = cfg // cfg is available if needed

	return nil
}

func (s *WorkflowService) nextSpecOpsStep() (*workflow.Step, error) {
	st, err := s.stateRepo.Load()
	if err != nil {
		if err == state.ErrStateNotFound {
			st = state.NewProjectState("specops", []string{})
		} else {
			return nil, fmt.Errorf("failed to load state: %w", err)
		}
	}
	cfg, err := s.configRepo.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}
	schemaPath := filepath.Join(cfg.SpecOpsRoot, "specops", "spec-workflow.toon")
	engine, err := specopsworkflow.NewEngine(s.projectDir, schemaPath)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize spec workflow engine: %w", err)
	}
	inst, progress, err := engine.Next(st.SpecWorkflow)
	if err != nil {
		return nil, fmt.Errorf("spec workflow error: %w", err)
	}
	st.SpecWorkflow = progress
	if err := s.stateRepo.Save(st); err != nil {
		return nil, fmt.Errorf("failed to save state: %w", err)
	}

	if inst.Completed {
		desc := "SpecOps workflow completed."
		if err := s.stateRepo.SaveCurrentStep(inst.ID, desc); err != nil {
			return nil, fmt.Errorf("failed to save current step: %w", err)
		}
		return &workflow.Step{
			ID:          inst.ID,
			Name:        inst.Title,
			Description: inst.Description,
			Action:      inst.Description,
		}, nil
	}

	title := inst.Title
	if title == "" {
		title = inst.ID
	}
	desc := inst.Description
	if inst.PhaseID != "" {
		desc = fmt.Sprintf("[Phase: %s] %s", inst.PhaseID, desc)
	}
	if inst.EpicID != "" {
		desc = fmt.Sprintf("[Epic: %s] %s", inst.EpicID, desc)
	}
	if inst.StoryID != "" {
		desc = fmt.Sprintf("[Story: %s] %s", inst.StoryID, desc)
	}

	step := &workflow.Step{
		ID:          inst.ID,
		Name:        title,
		Description: inst.Description,
		Action:      inst.Description,
	}
	if err := s.stateRepo.SaveCurrentStep(inst.ID, desc); err != nil {
		return nil, fmt.Errorf("failed to save current step: %w", err)
	}
	return step, nil
}
