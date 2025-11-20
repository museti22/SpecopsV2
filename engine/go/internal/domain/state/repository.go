package state

import "errors"

var (
	// ErrStateNotFound is returned when state file is not found
	ErrStateNotFound = errors.New("state not found")

	// ErrInvalidState is returned when state is invalid
	ErrInvalidState = errors.New("invalid state")
)

// Repository defines the interface for state persistence
type Repository interface {
	// Load loads the current project state
	Load() (*ProjectState, error)

	// Save saves the project state
	Save(state *ProjectState) error

	// Exists checks if state file exists
	Exists() bool

	// Clear removes the state file
	Clear() error

	// SaveCurrentStep saves the current step to a plain text file for LLMs
	SaveCurrentStep(step string, description string) error

	// LoadHistory loads execution history
	LoadHistory() ([]ExecutionHistory, error)

	// SaveHistory saves execution history
	SaveHistory(history []ExecutionHistory) error
}
