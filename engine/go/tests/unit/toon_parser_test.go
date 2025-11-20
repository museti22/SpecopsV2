package unit

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/eonexus/specops-v2/engine/go/internal/infrastructure/toon"
)

func TestParser_ParseWorkflow(t *testing.T) {
	parser := toon.NewParser()

	// Read test fixture
	fixturesPath, _ := filepath.Abs("../../tests/fixtures")
	content, err := os.ReadFile(filepath.Join(fixturesPath, "sample-workflow.toon"))
	if err != nil {
		t.Fatalf("Failed to read test fixture: %v", err)
	}

	doc, err := parser.Parse(string(content))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	// Test document type
	if doc.Type != toon.TypeWorkflow {
		t.Errorf("Type = %v, want %v", doc.Type, toon.TypeWorkflow)
	}

	// Test metadata
	tests := []struct {
		name     string
		got      string
		expected string
	}{
		{"ID", doc.Metadata.ID, "test-workflow"},
		{"Name", doc.Metadata.Name, "Test Workflow"},
		{"Version", doc.Metadata.Version, "2.0.0"},
		{"Category", doc.Metadata.Category, "testing"},
		{"Priority", doc.Metadata.Priority, "MEDIUM"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Errorf("%s = %v, want %v", tt.name, tt.got, tt.expected)
			}
		})
	}
}

func TestParser_ParseAgent(t *testing.T) {
	parser := toon.NewParser()

	fixturesPath, _ := filepath.Abs("../../tests/fixtures")
	content, err := os.ReadFile(filepath.Join(fixturesPath, "sample-agent.toon"))
	if err != nil {
		t.Fatalf("Failed to read test fixture: %v", err)
	}

	doc, err := parser.Parse(string(content))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	// Test document type
	if doc.Type != toon.TypeAgent {
		t.Errorf("Type = %v, want %v", doc.Type, toon.TypeAgent)
	}

	// Test metadata
	if doc.Metadata.ID != "test-agent" {
		t.Errorf("ID = %v, want test-agent", doc.Metadata.ID)
	}
	if doc.Metadata.Name != "Test Agent" {
		t.Errorf("Name = %v, want Test Agent", doc.Metadata.Name)
	}
	if doc.Metadata.Version != "1.0.0" {
		t.Errorf("Version = %v, want 1.0.0", doc.Metadata.Version)
	}

	// Test that sections were parsed
	if _, ok := doc.Sections["description"]; !ok {
		t.Error("description section not found")
	}
	if _, ok := doc.Sections["responsibilities"]; !ok {
		t.Error("responsibilities section not found")
	}
	if _, ok := doc.Sections["tools"]; !ok {
		t.Error("tools section not found")
	}
}

func TestParser_ParseSections(t *testing.T) {
	parser := toon.NewParser()

	fixturesPath, _ := filepath.Abs("../../tests/fixtures")
	content, err := os.ReadFile(filepath.Join(fixturesPath, "sample-workflow.toon"))
	if err != nil {
		t.Fatalf("Failed to read test fixture: %v", err)
	}

	doc, err := parser.Parse(string(content))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	// Test that all expected sections exist
	expectedSections := []string{
		"description",
		"workflow_steps",
		"success_criteria",
		"error_handling",
		"integration_with_workflows",
		"variables",
	}

	for _, section := range expectedSections {
		t.Run(section, func(t *testing.T) {
			if _, ok := doc.Sections[section]; !ok {
				t.Errorf("Section %s not found", section)
			}
		})
	}

	// Test section content is not empty
	if desc := doc.Sections["description"]; desc == "" {
		t.Error("description section is empty")
	}
}

func TestParser_ParseSteps(t *testing.T) {
	parser := toon.NewParser()

	fixturesPath, _ := filepath.Abs("../../tests/fixtures")
	content, err := os.ReadFile(filepath.Join(fixturesPath, "sample-workflow.toon"))
	if err != nil {
		t.Fatalf("Failed to read test fixture: %v", err)
	}

	doc, err := parser.Parse(string(content))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	// Test steps were parsed
	if len(doc.Steps) != 2 {
		t.Errorf("Steps count = %d, want 2", len(doc.Steps))
	}

	// Test first step
	if len(doc.Steps) > 0 {
		step := doc.Steps[0]
		if step.Name != "Validate Input" {
			t.Errorf("Step[0].Name = %v, want Validate Input", step.Name)
		}
		if step.Output != "validation_result" {
			t.Errorf("Step[0].Output = %v, want validation_result", step.Output)
		}
		if len(step.Tools) < 1 {
			t.Error("Step[0] should have tools defined")
		}
	}

	// Test second step
	if len(doc.Steps) > 1 {
		step := doc.Steps[1]
		if step.Name != "Process Data" {
			t.Errorf("Step[1].Name = %v, want Process Data", step.Name)
		}
		if step.Output != "processed_data" {
			t.Errorf("Step[1].Output = %v, want processed_data", step.Output)
		}
	}
}

func TestParser_ToWorkflow(t *testing.T) {
	parser := toon.NewParser()

	fixturesPath, _ := filepath.Abs("../../tests/fixtures")
	content, err := os.ReadFile(filepath.Join(fixturesPath, "sample-workflow.toon"))
	if err != nil {
		t.Fatalf("Failed to read test fixture: %v", err)
	}

	doc, err := parser.Parse(string(content))
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	wf, err := parser.ToWorkflow(doc)
	if err != nil {
		t.Fatalf("ToWorkflow() error = %v", err)
	}

	// Test workflow properties
	if wf.ID != "test-workflow" {
		t.Errorf("Workflow.ID = %v, want test-workflow", wf.ID)
	}
	if wf.Name != "Test Workflow" {
		t.Errorf("Workflow.Name = %v, want Test Workflow", wf.Name)
	}
	if wf.Category != "testing" {
		t.Errorf("Workflow.Category = %v, want testing", wf.Category)
	}

	// Test steps were converted
	if len(wf.Steps) != 2 {
		t.Errorf("Workflow.Steps count = %d, want 2", len(wf.Steps))
	}

	// Test step order
	if len(wf.Steps) > 0 {
		if wf.Steps[0].Order != 1 {
			t.Errorf("Steps[0].Order = %d, want 1", wf.Steps[0].Order)
		}
	}
	if len(wf.Steps) > 1 {
		if wf.Steps[1].Order != 2 {
			t.Errorf("Steps[1].Order = %d, want 2", wf.Steps[1].Order)
		}
	}
}

func TestParser_ParseWorkflow_Convenience(t *testing.T) {
	parser := toon.NewParser()

	fixturesPath, _ := filepath.Abs("../../tests/fixtures")
	content, err := os.ReadFile(filepath.Join(fixturesPath, "sample-workflow.toon"))
	if err != nil {
		t.Fatalf("Failed to read test fixture: %v", err)
	}

	wf, err := parser.ParseWorkflow(string(content))
	if err != nil {
		t.Fatalf("ParseWorkflow() error = %v", err)
	}

	if wf.ID != "test-workflow" {
		t.Errorf("Workflow.ID = %v, want test-workflow", wf.ID)
	}
	if len(wf.Steps) != 2 {
		t.Errorf("Workflow.Steps count = %d, want 2", len(wf.Steps))
	}
}

func TestParser_ParseEmptyDocument(t *testing.T) {
	parser := toon.NewParser()

	doc, err := parser.Parse("")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if doc.Type != "" {
		t.Errorf("Empty document should have empty type, got %v", doc.Type)
	}
}

func TestParser_ParseInvalidWorkflow(t *testing.T) {
	parser := toon.NewParser()

	content := `@specops/agent
id: test-agent
name: Test Agent
version: 1.0.0`

	doc, err := parser.Parse(content)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	// Should fail to convert agent to workflow
	_, err = parser.ToWorkflow(doc)
	if err == nil {
		t.Error("ToWorkflow() should fail for agent document")
	}
}

func TestParser_MetadataExtraction(t *testing.T) {
	parser := toon.NewParser()

	content := `@specops/workflow
version: 1.0.0
id: metadata-test
name: Metadata Test Workflow
category: testing
priority: HIGH
author: Test Author

@description
Test description for metadata extraction.
`

	doc, err := parser.Parse(content)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	tests := []struct {
		name     string
		got      string
		expected string
	}{
		{"ID", doc.Metadata.ID, "metadata-test"},
		{"Name", doc.Metadata.Name, "Metadata Test Workflow"},
		{"Version", doc.Metadata.Version, "1.0.0"},
		{"Category", doc.Metadata.Category, "testing"},
		{"Priority", doc.Metadata.Priority, "HIGH"},
		{"Author", doc.Metadata.Author, "Test Author"},
		{"Description", doc.Metadata.Description, "Test description for metadata extraction."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.expected {
				t.Errorf("%s = %q, want %q", tt.name, tt.got, tt.expected)
			}
		})
	}
}

func TestParser_CommentsAreIgnored(t *testing.T) {
	parser := toon.NewParser()

	content := `@specops/workflow
# This is a comment
id: comment-test
# Another comment
name: Comment Test

@description
# Comment in description section
This is the actual description.
# More comments
With multiple lines.
`

	doc, err := parser.Parse(content)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	if doc.Metadata.ID != "comment-test" {
		t.Errorf("ID = %v, want comment-test", doc.Metadata.ID)
	}

	// Description should not include comment lines
	desc := doc.Metadata.Description
	if desc == "" {
		t.Error("Description should not be empty")
	}
}
