package toon

// TOONDocument represents a parsed TOON document (workflow or agent)
type TOONDocument struct {
	Type     DocType // workflow or agent
	Metadata Metadata
	Sections map[string]string // section name -> content
	Steps    []StepDefinition
}

// DocType represents the type of TOON document
type DocType string

const (
	TypeWorkflow DocType = "workflow"
	TypeAgent    DocType = "agent"
	TypeTask     DocType = "task"
)

// Metadata represents TOON document metadata
type Metadata struct {
	ID          string
	Name        string
	Version     string
	Category    string
	Priority    string
	Description string
	Author      string
}

// StepDefinition represents a workflow step definition
type StepDefinition struct {
	Name         string
	Action       string
	Output       string
	Dependencies []string
	Tools        []string
}

// Section names constants
const (
	SectionDescription    = "description"
	SectionWorkflowSteps  = "workflow_steps"
	SectionSuccessCriteria = "success_criteria"
	SectionErrorHandling  = "error_handling"
	SectionIntegration    = "integration_with_workflows"
	SectionExpertise      = "expertise"
	SectionToolUsage      = "tool_usage"
)
