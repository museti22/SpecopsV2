package services

import (
	"fmt"

	"github.com/eonexus/specops-v2/engine/go/internal/domain/config"
	"github.com/eonexus/specops-v2/engine/go/internal/domain/template"
)

// ConfigRepositoryFactory creates config repositories for arbitrary paths
type ConfigRepositoryFactory func(basePath string) config.Repository

// InitService handles project initialization
type InitService struct {
	templateRepo      template.Repository
	configRepo        config.Repository
	configRepoFactory ConfigRepositoryFactory
}

// NewInitService creates a new init service
func NewInitService(
	templateRepo template.Repository,
	configRepo config.Repository,
	factory ConfigRepositoryFactory,
) *InitService {
	return &InitService{
		templateRepo:      templateRepo,
		configRepo:        configRepo,
		configRepoFactory: factory,
	}
}

// InitOptions represents options for project initialization
type InitOptions struct {
	ProjectName  string
	ProjectType  string
	Stack        config.StackConfig
	SpecOpsRoot  string
	TemplateName string
	ProjectDir   string
}

// InitProject initializes a new project
func (s *InitService) InitProject(opts InitOptions) error {
	targetRepo := s.configRepo
	if opts.ProjectDir != "" {
		if s.configRepoFactory == nil {
			return fmt.Errorf("config repository factory not provided")
		}
		targetRepo = s.configRepoFactory(opts.ProjectDir)
	}

	// Create config
	cfg := config.NewConfig()
	cfg.Project.Name = opts.ProjectName
	cfg.Project.Type = opts.ProjectType
	cfg.Project.Stack = opts.Stack
	cfg.SpecOpsRoot = opts.SpecOpsRoot

	// Save config
	if err := targetRepo.Init(cfg); err != nil {
		return fmt.Errorf("failed to init config: %w", err)
	}

	// TODO: Generate project from template
	// This would use templateRepo.Generate()

	return nil
}

// ListTemplates lists available templates
func (s *InitService) ListTemplates() ([]template.Template, error) {
	return s.templateRepo.List()
}
