package filesystem

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/eonexus/specops-v2/engine/go/internal/domain/state"
	"github.com/eonexus/specops-v2/engine/go/internal/infrastructure/toon"
)

const (
	stateFile       = "state.json"
	historyFile     = "history.json"
	currentStepFile = "current-step.txt"
	aiContextFile   = "current-context.toon" // TOON format for LLMs
)

// StateRepository implements state.Repository using the filesystem
type StateRepository struct {
	basePath      string
	contextWriter *toon.ContextWriter
}

// NewStateRepository creates a new filesystem-based state repository
func NewStateRepository(basePath string) *StateRepository {
	return &StateRepository{
		basePath:      basePath,
		contextWriter: toon.NewContextWriter(),
	}
}

// statePath returns the full path to state.json
func (r *StateRepository) statePath() string {
	return filepath.Join(r.basePath, specopsDir, stateFile)
}

// historyPath returns the full path to history.json
func (r *StateRepository) historyPath() string {
	return filepath.Join(r.basePath, specopsDir, historyFile)
}

// currentStepPath returns the full path to current-step.txt
func (r *StateRepository) currentStepPath() string {
	return filepath.Join(r.basePath, specopsDir, currentStepFile)
}

// aiContextPath returns the full path to current-context.toon
func (r *StateRepository) aiContextPath() string {
	return filepath.Join(r.basePath, specopsDir, "ai", aiContextFile)
}

// Load loads the current project state
func (r *StateRepository) Load() (*state.ProjectState, error) {
	path := r.statePath()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, state.ErrStateNotFound
		}
		return nil, fmt.Errorf("failed to read state file: %w", err)
	}

	var st state.ProjectState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("failed to parse state file: %w", err)
	}

	return &st, nil
}

// Save saves the project state
func (r *StateRepository) Save(st *state.ProjectState) error {
	// Ensure .specops directory exists
	specopsPath := filepath.Join(r.basePath, specopsDir)
	if err := os.MkdirAll(specopsPath, 0755); err != nil {
		return fmt.Errorf("failed to create .specops directory: %w", err)
	}

	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	path := r.statePath()
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write state file: %w", err)
	}

	return nil
}

// Exists checks if state file exists
func (r *StateRepository) Exists() bool {
	_, err := os.Stat(r.statePath())
	return err == nil
}

// Clear removes the state file
func (r *StateRepository) Clear() error {
	path := r.statePath()
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove state file: %w", err)
	}
	return nil
}

// SaveCurrentStep saves the current step to both text and TOON formats
// - current-step.txt: Simple text format (legacy, kept for compatibility)
// - ai/current-context.toon: Rich TOON format for LLMs (recommended)
func (r *StateRepository) SaveCurrentStep(step string, description string) error {
	// Ensure .specops directory exists
	specopsPath := filepath.Join(r.basePath, specopsDir)
	if err := os.MkdirAll(specopsPath, 0755); err != nil {
		return fmt.Errorf("failed to create .specops directory: %w", err)
	}

	// 1. Write simple text format (for backward compatibility)
	textContent := fmt.Sprintf("Step: %s\n%s", step, description)
	textPath := r.currentStepPath()
	if err := os.WriteFile(textPath, []byte(textContent), 0644); err != nil {
		return fmt.Errorf("failed to write current-step file: %w", err)
	}

	// 2. Write TOON format for LLMs (better structured context)
	// Ensure .specops/ai directory exists
	aiPath := filepath.Join(r.basePath, specopsDir, "ai")
	if err := os.MkdirAll(aiPath, 0755); err != nil {
		return fmt.Errorf("failed to create .specops/ai directory: %w", err)
	}

	// Generate simple TOON context (when full workflow state not available)
	toonContent := r.contextWriter.WriteSimpleContext(step, description)
	toonPath := r.aiContextPath()
	if err := os.WriteFile(toonPath, []byte(toonContent), 0644); err != nil {
		return fmt.Errorf("failed to write TOON context file: %w", err)
	}

	return nil
}

// SaveAIContext saves full workflow context in TOON format for LLMs
// This is called when full workflow state is available (richer than SaveCurrentStep)
func (r *StateRepository) SaveAIContext(st *state.ProjectState, wf interface{}, currentStep interface{}) error {
	// Ensure .specops/ai directory exists
	aiPath := filepath.Join(r.basePath, specopsDir, "ai")
	if err := os.MkdirAll(aiPath, 0755); err != nil {
		return fmt.Errorf("failed to create .specops/ai directory: %w", err)
	}

	// Generate rich TOON context with full workflow information
	// Note: We'd need to import workflow types here, but to avoid circular deps
	// we'll handle this at the service layer for now
	// This method signature allows the service to pass the necessary data

	return nil
}

// LoadHistory loads execution history
func (r *StateRepository) LoadHistory() ([]state.ExecutionHistory, error) {
	path := r.historyPath()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return []state.ExecutionHistory{}, nil
		}
		return nil, fmt.Errorf("failed to read history file: %w", err)
	}

	var history []state.ExecutionHistory
	if err := json.Unmarshal(data, &history); err != nil {
		return nil, fmt.Errorf("failed to parse history file: %w", err)
	}

	return history, nil
}

// SaveHistory saves execution history
func (r *StateRepository) SaveHistory(history []state.ExecutionHistory) error {
	// Ensure .specops directory exists
	specopsPath := filepath.Join(r.basePath, specopsDir)
	if err := os.MkdirAll(specopsPath, 0755); err != nil {
		return fmt.Errorf("failed to create .specops directory: %w", err)
	}

	data, err := json.MarshalIndent(history, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal history: %w", err)
	}

	path := r.historyPath()
	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write history file: %w", err)
	}

	return nil
}
