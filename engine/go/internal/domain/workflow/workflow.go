package workflow

import "time"

// Workflow represents a SpecOps workflow (e.g., dev-story, architecture)
type Workflow struct {
	ID          string
	Name        string
	Description string
	Category    string
	Version     string
	Priority    Priority
	Steps       []Step
	Metadata    Metadata
}

// Step represents a single step in a workflow
type Step struct {
	ID           string
	Name         string
	Order        int
	Description  string
	Action       string
	Dependencies []string
	ToolUsage    []Tool
	Output       string
}

// Tool represents a tool used in a workflow step
type Tool struct {
	Name        string
	Description string
}

// Priority represents workflow priority level
type Priority string

const (
	PriorityHigh   Priority = "HIGH"
	PriorityMedium Priority = "MEDIUM"
	PriorityLow    Priority = "LOW"
)

// Metadata represents workflow metadata
type Metadata struct {
	Author      string
	UpdatedAt   time.Time
	Integration Integration
}

// Integration represents workflow integration information
type Integration struct {
	CalledBy []string
	Calls    []string
}

// SuccessCriteria represents success criteria for a workflow
type SuccessCriteria struct {
	Name        string
	Description string
}

// ErrorHandling represents error handling configuration
type ErrorHandling struct {
	ErrorType string
	Action    string
	Retry     bool
}
