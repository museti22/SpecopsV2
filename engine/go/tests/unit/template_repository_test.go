package unit

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eonexus/specops-v2/engine/go/internal/domain/template"
	"github.com/eonexus/specops-v2/engine/go/internal/infrastructure/filesystem"
)

func TestTemplateRepository_List(t *testing.T) {
	// Create temporary specOpsRoot with templates directory
	tmpDir := t.TempDir()
	templatesDir := filepath.Join(tmpDir, "modules", "core", "templates", "projects")
	os.MkdirAll(templatesDir, 0755)

	// Copy test fixture
	fixturesPath, _ := filepath.Abs("../../tests/fixtures")
	fixtureContent, err := os.ReadFile(filepath.Join(fixturesPath, "sample-template.template.md"))
	if err != nil {
		t.Fatalf("Failed to read fixture: %v", err)
	}

	// Create test template file
	templatePath := filepath.Join(templatesDir, "test-template.template.md")
	if err := os.WriteFile(templatePath, fixtureContent, 0644); err != nil {
		t.Fatalf("Failed to write test template: %v", err)
	}

	// Create repository
	repo := filesystem.NewTemplateRepository(tmpDir)

	// Test List
	templates, err := repo.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(templates) != 1 {
		t.Errorf("List() returned %d templates, want 1", len(templates))
	}

	if len(templates) > 0 {
		tmpl := templates[0]
		if tmpl.ID != "test-template" {
			t.Errorf("Template ID = %v, want test-template", tmpl.ID)
		}
		if tmpl.Name != "Test Template" {
			t.Errorf("Template Name = %v, want Test Template", tmpl.Name)
		}
		if tmpl.Description != "Template for test-template project" {
			t.Errorf("Template Description = %v, want 'Template for test-template project'", tmpl.Description)
		}
	}
}

func TestTemplateRepository_List_EmptyDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	templatesDir := filepath.Join(tmpDir, "modules", "core", "templates", "projects")
	os.MkdirAll(templatesDir, 0755)

	repo := filesystem.NewTemplateRepository(tmpDir)

	templates, err := repo.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(templates) != 0 {
		t.Errorf("List() returned %d templates, want 0", len(templates))
	}
}

func TestTemplateRepository_Get(t *testing.T) {
	tmpDir := t.TempDir()
	templatesDir := filepath.Join(tmpDir, "modules", "core", "templates", "projects")
	os.MkdirAll(templatesDir, 0755)

	fixturesPath, _ := filepath.Abs("../../tests/fixtures")
	fixtureContent, err := os.ReadFile(filepath.Join(fixturesPath, "sample-template.template.md"))
	if err != nil {
		t.Fatalf("Failed to read fixture: %v", err)
	}

	templatePath := filepath.Join(templatesDir, "test-template.template.md")
	os.WriteFile(templatePath, fixtureContent, 0644)

	repo := filesystem.NewTemplateRepository(tmpDir)

	// Test Get existing template
	tmpl, err := repo.Get("test-template")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if tmpl.ID != "test-template" {
		t.Errorf("Template ID = %v, want test-template", tmpl.ID)
	}
	if tmpl.Name != "Test Template" {
		t.Errorf("Template Name = %v, want Test Template", tmpl.Name)
	}
	if tmpl.Description != "Template for test-template project" {
		t.Errorf("Template Description = %v, want 'Template for test-template project'", tmpl.Description)
	}

	// Test Get non-existent template
	_, err = repo.Get("nonexistent")
	if !errors.Is(err, template.ErrTemplateNotFound) {
		t.Errorf("Get(nonexistent) error = %v, want %v", err, template.ErrTemplateNotFound)
	}
}

func TestTemplateRepository_ExtractVariables(t *testing.T) {
	tmpDir := t.TempDir()
	templatesDir := filepath.Join(tmpDir, "modules", "core", "templates", "projects")
	os.MkdirAll(templatesDir, 0755)

	fixturesPath, _ := filepath.Abs("../../tests/fixtures")
	fixtureContent, err := os.ReadFile(filepath.Join(fixturesPath, "sample-template.template.md"))
	if err != nil {
		t.Fatalf("Failed to read fixture: %v", err)
	}

	templatePath := filepath.Join(templatesDir, "test-template.template.md")
	os.WriteFile(templatePath, fixtureContent, 0644)

	repo := filesystem.NewTemplateRepository(tmpDir)

	// Test ExtractVariables
	variables, err := repo.ExtractVariables("test-template")
	if err != nil {
		t.Fatalf("ExtractVariables() error = %v", err)
	}

	// Should extract: project_name, author, version
	expectedVars := map[string]bool{
		"project_name": false,
		"author":       false,
		"version":      false,
	}

	for _, v := range variables {
		if _, ok := expectedVars[v.Name]; ok {
			expectedVars[v.Name] = true
		}
	}

	for name, found := range expectedVars {
		if !found {
			t.Errorf("Variable %s not found in extracted variables", name)
		}
	}

	// Test with non-existent template
	_, err = repo.ExtractVariables("nonexistent")
	if !errors.Is(err, template.ErrTemplateNotFound) {
		t.Errorf("ExtractVariables(nonexistent) error = %v, want %v", err, template.ErrTemplateNotFound)
	}
}

func TestTemplateRepository_Generate(t *testing.T) {
	tmpDir := t.TempDir()
	templatesDir := filepath.Join(tmpDir, "modules", "core", "templates", "projects")
	os.MkdirAll(templatesDir, 0755)

	fixturesPath, _ := filepath.Abs("../../tests/fixtures")
	fixtureContent, err := os.ReadFile(filepath.Join(fixturesPath, "sample-template.template.md"))
	if err != nil {
		t.Fatalf("Failed to read fixture: %v", err)
	}

	templatePath := filepath.Join(templatesDir, "test-template.template.md")
	os.WriteFile(templatePath, fixtureContent, 0644)

	repo := filesystem.NewTemplateRepository(tmpDir)

	// Create output directory
	outputDir := t.TempDir()

	// Test Generate
	options := template.TemplateOptions{
		TemplateName: "test-template",
		ProjectName:  "my-test-project",
		OutputDir:    outputDir,
		Variables: map[string]string{
			"project_name": "my-test-project",
			"author":       "Test Author",
			"version":      "1.0.0",
		},
	}

	project, err := repo.Generate(options)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	// Verify project metadata
	if project.Name != "my-test-project" {
		t.Errorf("Project Name = %v, want my-test-project", project.Name)
	}

	expectedPath := filepath.Join(outputDir, "my-test-project")
	if project.Path != expectedPath {
		t.Errorf("Project Path = %v, want %v", project.Path, expectedPath)
	}

	// Verify files were generated
	expectedFiles := []string{
		"main.go",
		"README.md",
		"config.yaml",
	}

	if len(project.Files) != len(expectedFiles) {
		t.Errorf("Generated %d files, want %d", len(project.Files), len(expectedFiles))
	}

	// Verify file content has variables replaced
	for _, genFile := range project.Files {
		if genFile.Path == "main.go" {
			if !strings.Contains(genFile.Content, "my-test-project") {
				t.Error("main.go should contain replaced project_name")
			}
			if !strings.Contains(genFile.Content, "Test Author") {
				t.Error("main.go should contain replaced author")
			}
			if strings.Contains(genFile.Content, "{{project_name}}") {
				t.Error("main.go should not contain unreplaced variables")
			}
		}
	}

	// Verify files were actually written to disk
	projectDir := filepath.Join(outputDir, "my-test-project")
	mainGoPath := filepath.Join(projectDir, "main.go")
	if _, err := os.Stat(mainGoPath); os.IsNotExist(err) {
		t.Error("main.go was not written to disk")
	}

	readmePath := filepath.Join(projectDir, "README.md")
	if _, err := os.Stat(readmePath); os.IsNotExist(err) {
		t.Error("README.md was not written to disk")
	}
}

func TestTemplateRepository_Generate_NonExistentTemplate(t *testing.T) {
	tmpDir := t.TempDir()
	templatesDir := filepath.Join(tmpDir, "modules", "core", "templates", "projects")
	os.MkdirAll(templatesDir, 0755)

	repo := filesystem.NewTemplateRepository(tmpDir)
	outputDir := t.TempDir()

	options := template.TemplateOptions{
		TemplateName: "nonexistent",
		ProjectName:  "test",
		OutputDir:    outputDir,
	}

	_, err := repo.Generate(options)
	if !errors.Is(err, template.ErrTemplateNotFound) {
		t.Errorf("Generate(nonexistent) error = %v, want %v", err, template.ErrTemplateNotFound)
	}
}

func TestTemplateRepository_Generate_MissingVariables(t *testing.T) {
	tmpDir := t.TempDir()
	templatesDir := filepath.Join(tmpDir, "modules", "core", "templates", "projects")
	os.MkdirAll(templatesDir, 0755)

	fixturesPath, _ := filepath.Abs("../../tests/fixtures")
	fixtureContent, err := os.ReadFile(filepath.Join(fixturesPath, "sample-template.template.md"))
	if err != nil {
		t.Fatalf("Failed to read fixture: %v", err)
	}

	templatePath := filepath.Join(templatesDir, "test-template.template.md")
	os.WriteFile(templatePath, fixtureContent, 0644)

	repo := filesystem.NewTemplateRepository(tmpDir)
	outputDir := t.TempDir()

	// Generate without providing all required variables
	options := template.TemplateOptions{
		TemplateName: "test-template",
		ProjectName:  "test",
		OutputDir:    outputDir,
		Variables:    map[string]string{}, // Empty variables
	}

	project, err := repo.Generate(options)
	if err != nil {
		t.Fatalf("Generate() error = %v", err)
	}

	// Should still generate, but with unreplaced variables
	// Check if any file contains unreplaced variable markers
	hasUnreplacedVars := false
	for _, file := range project.Files {
		if strings.Contains(file.Content, "{{") && strings.Contains(file.Content, "}}") {
			hasUnreplacedVars = true
			break
		}
	}

	if !hasUnreplacedVars {
		t.Log("Warning: Expected some unreplaced variables, but none found")
	}
}

func TestTemplateRepository_VariableMetadata(t *testing.T) {
	tmpDir := t.TempDir()
	templatesDir := filepath.Join(tmpDir, "modules", "core", "templates", "projects")
	os.MkdirAll(templatesDir, 0755)

	fixturesPath, _ := filepath.Abs("../../tests/fixtures")
	fixtureContent, err := os.ReadFile(filepath.Join(fixturesPath, "sample-template.template.md"))
	if err != nil {
		t.Fatalf("Failed to read fixture: %v", err)
	}

	templatePath := filepath.Join(templatesDir, "test-template.template.md")
	os.WriteFile(templatePath, fixtureContent, 0644)

	repo := filesystem.NewTemplateRepository(tmpDir)

	variables, err := repo.ExtractVariables("test-template")
	if err != nil {
		t.Fatalf("ExtractVariables() error = %v", err)
	}

	// Check that variables have metadata (description, default value, etc.)
	for _, v := range variables {
		if v.Name == "" {
			t.Error("Variable should have a name")
		}
		// Description and default values are optional but should be set for common vars
		if v.Name == "project_name" {
			if v.Description == "" {
				t.Log("Note: project_name variable missing description")
			}
		}
	}
}
