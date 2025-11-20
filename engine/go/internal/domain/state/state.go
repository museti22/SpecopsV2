package state

import "time"

// ProjectState represents the current state of a project's workflow execution
type ProjectState struct {
	Workflow     WorkflowState      `json:"workflow"`
	Metadata     StateMetadata      `json:"metadata"`
	Checkpoints  []Checkpoint       `json:"checkpoints"`
	History      []ExecutionHistory `json:"history,omitempty"`
	SpecWorkflow *SpecWorkflowState `json:"spec_workflow,omitempty"`
}

// WorkflowState represents the state of the current workflow
type WorkflowState struct {
	ID             string    `json:"id"`
	CurrentStep    string    `json:"current_step"`
	CompletedSteps []string  `json:"completed_steps"`
	PendingSteps   []string  `json:"pending_steps"`
	StartedAt      time.Time `json:"started_at"`
	LastTransition time.Time `json:"last_transition"`
}

// StateMetadata contains metadata about the state
type StateMetadata struct {
	TotalExecutions int                    `json:"total_executions"`
	LastError       *ErrorInfo             `json:"last_error,omitempty"`
	CustomData      map[string]interface{} `json:"custom_data,omitempty"`
}

// Checkpoint represents a saved checkpoint in workflow execution
type Checkpoint struct {
	Step      string            `json:"step"`
	Timestamp time.Time         `json:"timestamp"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

// ExecutionHistory represents a completed workflow execution
type ExecutionHistory struct {
	ID            string    `json:"id"`
	WorkflowID    string    `json:"workflow_id"`
	StartedAt     time.Time `json:"started_at"`
	CompletedAt   time.Time `json:"completed_at"`
	Status        string    `json:"status"` // completed, failed, cancelled
	StepsExecuted []string  `json:"steps_executed"`
}

// ErrorInfo contains information about the last error
type ErrorInfo struct {
	Message   string    `json:"message"`
	Step      string    `json:"step"`
	Timestamp time.Time `json:"timestamp"`
}

// NewProjectState creates a new project state with default values
func NewProjectState(workflowID string, steps []string) *ProjectState {
	now := time.Now()
	return &ProjectState{
		Workflow: WorkflowState{
			ID:             workflowID,
			CurrentStep:    "",
			CompletedSteps: []string{},
			PendingSteps:   steps,
			StartedAt:      now,
			LastTransition: now,
		},
		Metadata: StateMetadata{
			TotalExecutions: 0,
			CustomData:      make(map[string]interface{}),
		},
		Checkpoints: []Checkpoint{},
		History:     []ExecutionHistory{},
	}
}

// TransitionTo moves the workflow to the next step
func (s *ProjectState) TransitionTo(nextStep string) {
	if s.Workflow.CurrentStep != "" {
		s.Workflow.CompletedSteps = append(s.Workflow.CompletedSteps, s.Workflow.CurrentStep)
	}

	s.Workflow.CurrentStep = nextStep
	s.Workflow.LastTransition = time.Now()

	// Remove next step from pending
	pending := []string{}
	for _, step := range s.Workflow.PendingSteps {
		if step != nextStep {
			pending = append(pending, step)
		}
	}
	s.Workflow.PendingSteps = pending
}

// AddCheckpoint adds a checkpoint to the state
func (s *ProjectState) AddCheckpoint(step string, metadata map[string]string) {
	s.Checkpoints = append(s.Checkpoints, Checkpoint{
		Step:      step,
		Timestamp: time.Now(),
		Metadata:  metadata,
	})
}

// SetError records an error in the state
func (s *ProjectState) SetError(step, message string) {
	s.Metadata.LastError = &ErrorInfo{
		Message:   message,
		Step:      step,
		Timestamp: time.Now(),
	}
}

// ClearError clears the last error
func (s *ProjectState) ClearError() {
	s.Metadata.LastError = nil
}

// SpecWorkflowState tracks progress of the SpecOps declarative workflow.
type SpecWorkflowState struct {
	PhaseIndex        int                           `json:"phase_index"`
	PhaseStatuses     map[string]*SpecPhaseProgress `json:"phase_statuses,omitempty"`
	CurrentEpicIndex  int                           `json:"current_epic_index"`
	EpicStatuses      []*SpecEpicProgress           `json:"epic_statuses,omitempty"`
	CurrentStoryIndex int                           `json:"current_story_index"`
	StoryStepIndex    int                           `json:"story_step_index"`
	LastStep          *SpecStepContext              `json:"last_step,omitempty"`
	Completed         bool                          `json:"completed"`
}

// SpecPhaseProgress keeps track of outputs and gates per phase.
type SpecPhaseProgress struct {
	Outputs map[string]bool   `json:"outputs,omitempty"`
	Gates   map[string]string `json:"gates,omitempty"`
}

// SpecEpicProgress stores status for each epic loop.
type SpecEpicProgress struct {
	ID                string               `json:"id"`
	SprintPlanDone    bool                 `json:"sprint_plan_done"`
	EpicContextDone   bool                 `json:"epic_context_done"`
	RetrospectiveDone bool                 `json:"retrospective_done"`
	Gates             map[string]string    `json:"gates,omitempty"`
	Stories           []*SpecStoryProgress `json:"stories,omitempty"`
}

// SpecStoryProgress stores status for each story in an epic loop.
type SpecStoryProgress struct {
	ID        string            `json:"id"`
	StepIndex int               `json:"step_index"`
	Gates     map[string]string `json:"gates,omitempty"`
	Completed bool              `json:"completed"`
}

// SpecStepContext captures metadata of the last dispatched step.
type SpecStepContext struct {
	PhaseID   string `json:"phase_id,omitempty"`
	OutputID  string `json:"output_id,omitempty"`
	GateID    string `json:"gate_id,omitempty"`
	EpicID    string `json:"epic_id,omitempty"`
	StoryID   string `json:"story_id,omitempty"`
	StoryStep string `json:"story_step,omitempty"`
}
