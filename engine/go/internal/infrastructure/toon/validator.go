package toon

import (
	"errors"
	"fmt"
)

var (
	// ErrEmptyDocument is returned when document is empty
	ErrEmptyDocument = errors.New("document is empty")

	// ErrMissingType is returned when document type is not specified
	ErrMissingType = errors.New("missing document type (@workflow, @agent, or @task)")

	// ErrMissingID is returned when document ID is not specified
	ErrMissingID = errors.New("missing document ID")

	// ErrMissingName is returned when document name is not specified
	ErrMissingName = errors.New("missing document name")

	// ErrMissingSteps is returned when workflow has no steps
	ErrMissingSteps = errors.New("workflow has no steps defined")

	// ErrInvalidStep is returned when a step is invalid
	ErrInvalidStep = errors.New("invalid step")
)

// ValidationResult represents the result of a TOON validation
type ValidationResult struct {
	Valid    bool
	Errors   []ValidationError
	Warnings []ValidationWarning
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string
	Message string
}

// ValidationWarning represents a validation warning
type ValidationWarning struct {
	Field   string
	Message string
}

// Validator validates TOON documents
type Validator struct{}

// NewValidator creates a new TOON validator
func NewValidator() *Validator {
	return &Validator{}
}

// Validate validates a TOON document
func (v *Validator) Validate(doc *TOONDocument) *ValidationResult {
	result := &ValidationResult{
		Valid:    true,
		Errors:   []ValidationError{},
		Warnings: []ValidationWarning{},
	}

	// Check document type
	if doc.Type == "" {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:   "type",
			Message: ErrMissingType.Error(),
		})
	}

	// Check required metadata
	if doc.Metadata.ID == "" {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:   "id",
			Message: ErrMissingID.Error(),
		})
	}

	if doc.Metadata.Name == "" {
		result.Valid = false
		result.Errors = append(result.Errors, ValidationError{
			Field:   "name",
			Message: ErrMissingName.Error(),
		})
	}

	// Check version
	if doc.Metadata.Version == "" {
		result.Warnings = append(result.Warnings, ValidationWarning{
			Field:   "version",
			Message: "version not specified",
		})
	}

	// Check description
	if doc.Metadata.Description == "" {
		result.Warnings = append(result.Warnings, ValidationWarning{
			Field:   "description",
			Message: "description not provided",
		})
	}

	// Workflow-specific validation
	if doc.Type == TypeWorkflow {
		if len(doc.Steps) == 0 {
			result.Valid = false
			result.Errors = append(result.Errors, ValidationError{
				Field:   "workflow_steps",
				Message: ErrMissingSteps.Error(),
			})
		}

		// Validate each step
		for i, step := range doc.Steps {
			if step.Name == "" {
				result.Valid = false
				result.Errors = append(result.Errors, ValidationError{
					Field:   fmt.Sprintf("steps[%d].name", i),
					Message: "step name is empty",
				})
			}

			if step.Action == "" {
				result.Warnings = append(result.Warnings, ValidationWarning{
					Field:   fmt.Sprintf("steps[%d].action", i),
					Message: "step action not provided",
				})
			}
		}
	}

	return result
}

// ValidateQuick performs a quick validation (just checks minimum requirements)
func (v *Validator) ValidateQuick(content string) error {
	if content == "" {
		return ErrEmptyDocument
	}

	// Use pooled parser for better performance
	parser := GetParser()
	defer PutParser(parser)

	doc, err := parser.Parse(content)
	if err != nil {
		return fmt.Errorf("parse error: %w", err)
	}

	if doc.Type == "" {
		return ErrMissingType
	}

	if doc.Metadata.ID == "" {
		return ErrMissingID
	}

	if doc.Type == TypeWorkflow && len(doc.Steps) == 0 {
		return ErrMissingSteps
	}

	return nil
}

// IsValid checks if a validation result is valid
func (r *ValidationResult) IsValid() bool {
	return r.Valid
}

// HasErrors checks if there are any errors
func (r *ValidationResult) HasErrors() bool {
	return len(r.Errors) > 0
}

// HasWarnings checks if there are any warnings
func (r *ValidationResult) HasWarnings() bool {
	return len(r.Warnings) > 0
}

// Error returns a combined error message
func (r *ValidationResult) Error() string {
	if !r.HasErrors() {
		return ""
	}

	msg := "validation errors:\n"
	for _, err := range r.Errors {
		msg += fmt.Sprintf("  - %s: %s\n", err.Field, err.Message)
	}
	return msg
}
