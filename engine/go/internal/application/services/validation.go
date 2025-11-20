package services

import (
	"fmt"
	"strings"

	"github.com/eonexus/specops-v2/engine/go/internal/domain/config"
	"github.com/eonexus/specops-v2/engine/go/internal/domain/knowledge"
	"github.com/eonexus/specops-v2/engine/go/internal/domain/version"
	"github.com/eonexus/specops-v2/engine/go/internal/domain/workflow"
	"github.com/eonexus/specops-v2/engine/go/internal/infrastructure/script"
)

// ValidationService handles validation operations
type ValidationService struct {
	workflowRepo  workflow.Repository
	versionRepo   version.Repository
	knowledgeRepo knowledge.Repository
	configRepo    config.Repository
	scriptRunner  *script.Runner
}

// NewValidationService creates a new validation service
func NewValidationService(
	workflowRepo workflow.Repository,
	versionRepo version.Repository,
	knowledgeRepo knowledge.Repository,
	configRepo config.Repository,
	scriptRunner *script.Runner,
) *ValidationService {
	return &ValidationService{
		workflowRepo:  workflowRepo,
		versionRepo:   versionRepo,
		knowledgeRepo: knowledgeRepo,
		configRepo:    configRepo,
		scriptRunner:  scriptRunner,
	}
}

// ValidationReport represents the result of a validation
type ValidationReport struct {
	Valid    bool
	Errors   []string
	Warnings []string
	Summary  string
}

// ValidateAll validates everything
func (s *ValidationService) ValidateAll() (*ValidationReport, error) {
	report := &ValidationReport{
		Valid:    true,
		Errors:   []string{},
		Warnings: []string{},
	}

	// Validate workflows
	wfReport, err := s.ValidateWorkflows()
	if err != nil {
		return nil, fmt.Errorf("workflow validation failed: %w", err)
	}
	s.mergeReports(report, wfReport)

	// Validate versions
	versionsReport, err := s.ValidateVersions()
	if err != nil {
		return nil, fmt.Errorf("version validation failed: %w", err)
	}
	s.mergeReports(report, versionsReport)

	// Validate knowledge base
	kbReport, err := s.ValidateKnowledge()
	if err != nil {
		return nil, fmt.Errorf("knowledge base validation failed: %w", err)
	}
	s.mergeReports(report, kbReport)

	// Generate summary
	report.Summary = s.generateSummary(report)

	return report, nil
}

// ValidateWorkflows validates all workflows
func (s *ValidationService) ValidateWorkflows() (*ValidationReport, error) {
	report := &ValidationReport{
		Valid:    true,
		Errors:   []string{},
		Warnings: []string{},
	}

	workflows, err := s.workflowRepo.FindAll()
	if err != nil {
		return nil, fmt.Errorf("failed to load workflows: %w", err)
	}

	for _, wf := range workflows {
		if err := s.workflowRepo.Validate(wf); err != nil {
			report.Valid = false
			report.Errors = append(report.Errors, fmt.Sprintf("Workflow %s: %v", wf.ID, err))
		}

		// Additional validation
		if len(wf.Steps) == 0 {
			report.Warnings = append(report.Warnings, fmt.Sprintf("Workflow %s has no steps", wf.ID))
		}
	}

	report.Summary = fmt.Sprintf("Validated %d workflows", len(workflows))
	return report, nil
}

// ValidateVersions validates versions using validate_versions.sh
func (s *ValidationService) ValidateVersions() (*ValidationReport, error) {
	report := &ValidationReport{
		Valid:    true,
		Errors:   []string{},
		Warnings: []string{},
	}

	result, err := s.scriptRunner.RunValidateVersions()
	if err != nil {
		return nil, fmt.Errorf("failed to run version validation: %w", err)
	}

	if !result.Success {
		report.Valid = false
		report.Errors = append(report.Errors, "Version validation failed")
		if result.Stderr != "" {
			report.Errors = append(report.Errors, result.Stderr)
		}
	}

	report.Summary = "Version validation completed"
	return report, nil
}

// ValidateKnowledge validates knowledge base using validate_kb.sh
func (s *ValidationService) ValidateKnowledge() (*ValidationReport, error) {
	report := &ValidationReport{
		Valid:    true,
		Errors:   []string{},
		Warnings: []string{},
	}

	if err := s.knowledgeRepo.Validate(); err != nil {
		report.Valid = false
		report.Errors = append(report.Errors, fmt.Sprintf("Knowledge base validation failed: %v", err))
	}

	report.Summary = "Knowledge base validation completed"
	return report, nil
}

// mergeReports merges a sub-report into the main report
func (s *ValidationService) mergeReports(main, sub *ValidationReport) {
	if !sub.Valid {
		main.Valid = false
	}
	main.Errors = append(main.Errors, sub.Errors...)
	main.Warnings = append(main.Warnings, sub.Warnings...)
}

// generateSummary generates a summary of the validation
func (s *ValidationService) generateSummary(report *ValidationReport) string {
	var parts []string

	if report.Valid {
		parts = append(parts, "✅ All validations passed")
	} else {
		parts = append(parts, fmt.Sprintf("❌ %d error(s) found", len(report.Errors)))
	}

	if len(report.Warnings) > 0 {
		parts = append(parts, fmt.Sprintf("⚠️ %d warning(s)", len(report.Warnings)))
	}

	return strings.Join(parts, ", ")
}
