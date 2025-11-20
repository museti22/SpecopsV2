package services

import (
	"github.com/eonexus/specops-v2/engine/go/internal/domain/template"
)

// TemplateService handles template operations
type TemplateService struct {
	templateRepo template.Repository
}

// NewTemplateService creates a new template service
func NewTemplateService(templateRepo template.Repository) *TemplateService {
	return &TemplateService{
		templateRepo: templateRepo,
	}
}

// List lists all available templates
func (s *TemplateService) List() ([]template.Template, error) {
	return s.templateRepo.List()
}

// Get retrieves a specific template by ID
func (s *TemplateService) Get(id string) (*template.Template, error) {
	return s.templateRepo.Get(id)
}

// ExtractVariables extracts variables from a template
func (s *TemplateService) ExtractVariables(templateID string) ([]template.Variable, error) {
	return s.templateRepo.ExtractVariables(templateID)
}

// Generate generates a project from a template
func (s *TemplateService) Generate(options template.TemplateOptions) (*template.GeneratedProject, error) {
	return s.templateRepo.Generate(options)
}
