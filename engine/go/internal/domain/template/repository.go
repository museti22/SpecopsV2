package template

import "errors"

var (
	// ErrTemplateNotFound is returned when template is not found
	ErrTemplateNotFound = errors.New("template not found")

	// ErrInvalidTemplate is returned when template is invalid
	ErrInvalidTemplate = errors.New("invalid template")

	// ErrTemplateGeneration is returned when template generation fails
	ErrTemplateGeneration = errors.New("template generation failed")
)

// Repository defines the interface for template operations
type Repository interface {
	// List lists all available templates
	List() ([]Template, error)

	// Get retrieves a specific template by ID
	Get(id string) (*Template, error)

	// Generate generates a project from a template
	Generate(options TemplateOptions) (*GeneratedProject, error)

	// ExtractVariables extracts variables from a template
	ExtractVariables(templateID string) ([]Variable, error)
}
