package templates

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Processor handles template variable replacement
type Processor struct {
	versions    *Versions
	variableMap map[string]string
}

// NewProcessor creates a new template processor
func NewProcessor(versionsPath string) (*Processor, error) {
	versions, err := LoadVersions(versionsPath)
	if err != nil {
		return nil, err
	}

	return &Processor{
		versions:    versions,
		variableMap: versions.ToMap(),
	}, nil
}

// ProcessString replaces template variables in a string
// Variables format: {{VARIABLE_NAME}}
func (p *Processor) ProcessString(content string) string {
	result := content

	// Replace all {{VARIABLE_NAME}} occurrences
	for key, value := range p.variableMap {
		placeholder := fmt.Sprintf("{{%s}}", key)
		result = strings.ReplaceAll(result, placeholder, value)
	}

	return result
}

// ProcessFile reads a template file, processes it, and writes to output
func (p *Processor) ProcessFile(inputPath, outputPath string) error {
	// Read input file
	content, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("failed to read input file: %w", err)
	}

	// Process content
	processed := p.ProcessString(string(content))

	// Create output directory if needed
	outputDir := filepath.Dir(outputPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Write output file
	if err := os.WriteFile(outputPath, []byte(processed), 0644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	return nil
}

// ProcessDirectory processes all template files in a directory
func (p *Processor) ProcessDirectory(inputDir, outputDir string) error {
	return filepath.Walk(inputDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		// Only process template files
		if !strings.HasSuffix(path, ".template.md") &&
		   !strings.HasSuffix(path, ".template.toon") {
			return nil
		}

		// Calculate relative path
		relPath, err := filepath.Rel(inputDir, path)
		if err != nil {
			return err
		}

		// Remove .template suffix for output
		outputFileName := strings.TrimSuffix(relPath, ".template.md")
		outputFileName = strings.TrimSuffix(outputFileName, ".template.toon")
		outputPath := filepath.Join(outputDir, outputFileName)

		// Process file
		if err := p.ProcessFile(path, outputPath); err != nil {
			return fmt.Errorf("failed to process %s: %w", path, err)
		}

		fmt.Printf("✓ Processed: %s → %s\n", relPath, outputFileName)
		return nil
	})
}

// ValidateTemplate checks if a template has any unprocessed variables
func (p *Processor) ValidateTemplate(content string) []string {
	// Find all {{VARIABLE_NAME}} patterns
	varRegex := regexp.MustCompile(`\{\{([A-Z_]+)\}\}`)
	matches := varRegex.FindAllStringSubmatch(content, -1)

	var unknownVars []string
	for _, match := range matches {
		if len(match) > 1 {
			varName := match[1]
			// Check if this variable exists in our map
			if _, exists := p.variableMap[varName]; !exists {
				unknownVars = append(unknownVars, varName)
			}
		}
	}

	return unknownVars
}

// GetAvailableVariables returns list of all available template variables
func (p *Processor) GetAvailableVariables() []string {
	var vars []string
	for key := range p.variableMap {
		vars = append(vars, key)
	}
	return vars
}
