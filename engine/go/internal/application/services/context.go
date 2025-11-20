package services

import (
	"fmt"

	"github.com/eonexus/specops-v2/engine/go/internal/domain/config"
	"github.com/eonexus/specops-v2/engine/go/internal/domain/state"
)

// ContextService handles context operations
type ContextService struct {
	configRepo config.Repository
	stateRepo  state.Repository
}

// NewContextService creates a new context service
func NewContextService(
	configRepo config.Repository,
	stateRepo state.Repository,
) *ContextService {
	return &ContextService{
		configRepo: configRepo,
		stateRepo:  stateRepo,
	}
}

// ContextInfo represents project context information
type ContextInfo struct {
	ProjectName  string
	ProjectType  string
	SpecOpsRoot  string
	WorkflowID   string
	CurrentStep  string
	Completed    []string
	Pending      []string
	StartedAt    string
	LastUpdate   string
	HasState     bool
}

// GetContext retrieves the current project context
func (s *ContextService) GetContext() (*ContextInfo, error) {
	cfg, err := s.configRepo.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	info := &ContextInfo{
		ProjectName: cfg.Project.Name,
		ProjectType: cfg.Project.Type,
		SpecOpsRoot: cfg.SpecOpsRoot,
		HasState:    false,
	}

	// Load state if exists
	st, err := s.stateRepo.Load()
	if err == nil {
		info.HasState = true
		info.WorkflowID = st.Workflow.ID
		info.CurrentStep = st.Workflow.CurrentStep
		info.Completed = st.Workflow.CompletedSteps
		info.Pending = st.Workflow.PendingSteps
		info.StartedAt = st.Workflow.StartedAt.Format("2006-01-02 15:04")
		info.LastUpdate = st.Workflow.LastTransition.Format("2006-01-02 15:04")
	}

	return info, nil
}
