package services

import (
	"fmt"

	"github.com/eonexus/specops-v2/engine/go/internal/domain/version"
	"github.com/eonexus/specops-v2/engine/go/internal/infrastructure/script"
)

// VersionService handles version operations
type VersionService struct {
	versionRepo  version.Repository
	scriptRunner *script.Runner
}

// NewVersionService creates a new version service
func NewVersionService(
	versionRepo version.Repository,
	scriptRunner *script.Runner,
) *VersionService {
	return &VersionService{
		versionRepo:  versionRepo,
		scriptRunner: scriptRunner,
	}
}

// Check checks installed versions against official versions
func (s *VersionService) Check() ([]version.VersionCheck, error) {
	return s.versionRepo.CheckInstalled()
}

// List lists all official versions
func (s *VersionService) List() ([]version.Version, error) {
	return s.versionRepo.LoadOfficial()
}

// Get retrieves a specific version
func (s *VersionService) Get(name string) (*version.Version, error) {
	return s.versionRepo.Get(name)
}

// Sync synchronizes versions
func (s *VersionService) Sync() error {
	result, err := s.scriptRunner.RunValidateVersions()
	if err != nil {
		return fmt.Errorf("failed to run version validation: %w", err)
	}
	if !result.Success {
		return fmt.Errorf(
			"version validation failed (exit %d)\nstdout:\n%s\nstderr:\n%s",
			result.ExitCode,
			result.Stdout,
			result.Stderr,
		)
	}
	return nil
}
