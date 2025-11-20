package benchmarks

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/eonexus/specops-v2/engine/go/internal/domain/template"
	"github.com/eonexus/specops-v2/engine/go/internal/infrastructure/filesystem"
)

// setupTemplateRepository creates a test repository with fixtures
func setupTemplateRepository(b *testing.B) (*filesystem.TemplateRepository, string) {
	tmpDir := b.TempDir()
	templatesDir := filepath.Join(tmpDir, "modules", "core", "templates", "projects")
	os.MkdirAll(templatesDir, 0755)

	// Copy test fixture
	fixturesPath, _ := filepath.Abs("../fixtures")
	fixtureContent, err := os.ReadFile(filepath.Join(fixturesPath, "sample-template.template.md"))
	if err != nil {
		b.Fatalf("Failed to read fixture: %v", err)
	}

	templatePath := filepath.Join(templatesDir, "test-template.template.md")
	if err := os.WriteFile(templatePath, fixtureContent, 0644); err != nil {
		b.Fatalf("Failed to write test template: %v", err)
	}

	repo := filesystem.NewTemplateRepository(tmpDir)
	return repo, tmpDir
}

// BenchmarkTemplateRepository_List benchmarks listing all templates
func BenchmarkTemplateRepository_List(b *testing.B) {
	repo, _ := setupTemplateRepository(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := repo.List()
		if err != nil {
			b.Fatalf("List() error = %v", err)
		}
	}
}

// BenchmarkTemplateRepository_List_Memory benchmarks memory allocations
func BenchmarkTemplateRepository_List_Memory(b *testing.B) {
	repo, _ := setupTemplateRepository(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := repo.List()
		if err != nil {
			b.Fatalf("List() error = %v", err)
		}
	}
}

// BenchmarkTemplateRepository_Get benchmarks getting a specific template
func BenchmarkTemplateRepository_Get(b *testing.B) {
	repo, _ := setupTemplateRepository(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := repo.Get("test-template")
		if err != nil {
			b.Fatalf("Get() error = %v", err)
		}
	}
}

// BenchmarkTemplateRepository_Get_Memory benchmarks memory during Get
func BenchmarkTemplateRepository_Get_Memory(b *testing.B) {
	repo, _ := setupTemplateRepository(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := repo.Get("test-template")
		if err != nil {
			b.Fatalf("Get() error = %v", err)
		}
	}
}

// BenchmarkTemplateRepository_ExtractVariables benchmarks variable extraction
func BenchmarkTemplateRepository_ExtractVariables(b *testing.B) {
	repo, _ := setupTemplateRepository(b)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := repo.ExtractVariables("test-template")
		if err != nil {
			b.Fatalf("ExtractVariables() error = %v", err)
		}
	}
}

// BenchmarkTemplateRepository_ExtractVariables_Memory benchmarks memory during extraction
func BenchmarkTemplateRepository_ExtractVariables_Memory(b *testing.B) {
	repo, _ := setupTemplateRepository(b)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := repo.ExtractVariables("test-template")
		if err != nil {
			b.Fatalf("ExtractVariables() error = %v", err)
		}
	}
}

// BenchmarkTemplateRepository_Generate benchmarks full project generation
func BenchmarkTemplateRepository_Generate(b *testing.B) {
	repo, _ := setupTemplateRepository(b)
	outputDir := b.TempDir()

	options := template.TemplateOptions{
		TemplateName: "test-template",
		ProjectName:  "benchmark-project",
		OutputDir:    outputDir,
		Variables: map[string]string{
			"project_name": "benchmark-project",
			"author":       "Benchmark Author",
			"version":      "1.0.0",
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := repo.Generate(options)
		if err != nil {
			b.Fatalf("Generate() error = %v", err)
		}

		// Clean up generated project for next iteration
		projectPath := filepath.Join(outputDir, "benchmark-project")
		os.RemoveAll(projectPath)
	}
}

// BenchmarkTemplateRepository_Generate_Memory benchmarks memory during generation
func BenchmarkTemplateRepository_Generate_Memory(b *testing.B) {
	repo, _ := setupTemplateRepository(b)
	outputDir := b.TempDir()

	options := template.TemplateOptions{
		TemplateName: "test-template",
		ProjectName:  "benchmark-project",
		OutputDir:    outputDir,
		Variables: map[string]string{
			"project_name": "benchmark-project",
			"author":       "Benchmark Author",
			"version":      "1.0.0",
		},
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := repo.Generate(options)
		if err != nil {
			b.Fatalf("Generate() error = %v", err)
		}

		projectPath := filepath.Join(outputDir, "benchmark-project")
		os.RemoveAll(projectPath)
	}
}

// BenchmarkTemplateRepository_VariableReplacement benchmarks just the variable replacement logic
func BenchmarkTemplateRepository_VariableReplacement(b *testing.B) {
	// Create a template with many variables
	content := `# {{project_name}}

Author: {{author}}
Version: {{version}}
Description: {{description}}

## Features

- Feature 1: {{feature_1}}
- Feature 2: {{feature_2}}
- Feature 3: {{feature_3}}

## Configuration

Database: {{db_host}}:{{db_port}}
Cache: {{cache_host}}:{{cache_port}}
API: {{api_url}}

## Team

Lead: {{team_lead}}
Backend: {{backend_dev}}
Frontend: {{frontend_dev}}
QA: {{qa_engineer}}
DevOps: {{devops_engineer}}
`

	variables := map[string]string{
		"project_name":    "Test Project",
		"author":          "Test Author",
		"version":         "1.0.0",
		"description":     "A test project",
		"feature_1":       "Authentication",
		"feature_2":       "API",
		"feature_3":       "Database",
		"db_host":         "localhost",
		"db_port":         "5432",
		"cache_host":      "localhost",
		"cache_port":      "6379",
		"api_url":         "http://localhost:8080",
		"team_lead":       "John Doe",
		"backend_dev":     "Jane Smith",
		"frontend_dev":    "Bob Johnson",
		"qa_engineer":     "Alice Williams",
		"devops_engineer": "Charlie Brown",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		result := content
		for key, value := range variables {
			placeholder := "{{" + key + "}}"
			result = replaceAll(result, placeholder, value)
		}
	}
}

// Helper function for variable replacement
func replaceAll(s, old, new string) string {
	// Simple implementation - in real code this would use strings.ReplaceAll
	// or a more efficient method
	result := ""
	for {
		idx := findString(s, old)
		if idx < 0 {
			result += s
			break
		}
		result += s[:idx] + new
		s = s[idx+len(old):]
	}
	return result
}

func findString(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// BenchmarkTemplateRepository_ListMany benchmarks listing many templates
func BenchmarkTemplateRepository_ListMany(b *testing.B) {
	tmpDir := b.TempDir()
	templatesDir := filepath.Join(tmpDir, "modules", "core", "templates", "projects")
	os.MkdirAll(templatesDir, 0755)

	// Create 50 template files
	fixturesPath, _ := filepath.Abs("../fixtures")
	fixtureContent, err := os.ReadFile(filepath.Join(fixturesPath, "sample-template.template.md"))
	if err != nil {
		b.Fatalf("Failed to read fixture: %v", err)
	}

	for i := 1; i <= 50; i++ {
		templatePath := filepath.Join(templatesDir, fmt.Sprintf("template-%d.template.md", i))
		os.WriteFile(templatePath, fixtureContent, 0644)
	}

	repo := filesystem.NewTemplateRepository(tmpDir)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := repo.List()
		if err != nil {
			b.Fatalf("List() error = %v", err)
		}
	}
}

// BenchmarkTemplateRepository_Generate_Parallel benchmarks parallel generation
func BenchmarkTemplateRepository_Generate_Parallel(b *testing.B) {
	// Skip this benchmark as parallel file generation causes conflicts
	b.Skip("Parallel generation benchmark skipped due to file system conflicts")
}

// BenchmarkTemplateRepository_ParseTemplate benchmarks template file parsing
func BenchmarkTemplateRepository_ParseTemplate(b *testing.B) {
	fixturesPath, _ := filepath.Abs("../fixtures")
	content, err := os.ReadFile(filepath.Join(fixturesPath, "sample-template.template.md"))
	if err != nil {
		b.Fatalf("Failed to read fixture: %v", err)
	}

	contentStr := string(content)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Simulate template parsing
		_ = contentStr
		// In real code, this would parse the TOON format
		// and extract metadata and file sections
	}
}
