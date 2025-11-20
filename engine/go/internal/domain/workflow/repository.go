package workflow

import "errors"

var (
	// ErrWorkflowNotFound is returned when a workflow is not found
	ErrWorkflowNotFound = errors.New("workflow not found")

	// ErrInvalidWorkflow is returned when a workflow is invalid
	ErrInvalidWorkflow = errors.New("invalid workflow")

	// ErrWorkflowValidation is returned when workflow validation fails
	ErrWorkflowValidation = errors.New("workflow validation failed")
)

// Repository defines the interface for workflow persistence
type Repository interface {
	// FindByID retrieves a workflow by its ID
	FindByID(id string) (*Workflow, error)

	// FindAll retrieves all workflows
	FindAll() ([]*Workflow, error)

	// Validate validates a workflow structure
	Validate(workflow *Workflow) error

	// List returns a list of available workflow IDs and names
	List() ([]WorkflowInfo, error)
}

// WorkflowInfo represents basic workflow information for listings
type WorkflowInfo struct {
	ID          string
	Name        string
	Description string
	Category    string
	Priority    Priority
}
