//go:build ignore

package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/eonexus/specops-v2/engine/go/internal/infrastructure/filesystem"
)

func main() {
	// Find SpecOps root
	specOpsRoot, err := findSpecOpsRoot()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// Create template repository
	repo := filesystem.NewTemplateRepository(specOpsRoot)

	// Read api-only template
	templatePath := filepath.Join(specOpsRoot, "modules", "core", "templates", "projects", "api-only.template.md")
	content, err := os.ReadFile(templatePath)
	if err != nil {
		fmt.Printf("Error reading template: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Parsing template...")
	fmt.Println("==================")

	// Use reflection to access private method for debugging
	// This is a simplified version of what the parser does
	files, err := debugParseTemplateFiles(string(content), repo)
	if err != nil {
		fmt.Printf("Parse error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("\nFound %d files:\n", len(files))
	fmt.Println("==================")
	for i, file := range files {
		fmt.Printf("%d. %s (%d bytes)\n", i+1, file.Path, len(file.Content))
	}
}

// Simplified debug version of parseTemplateFiles
func debugParseTemplateFiles(content string, repo *filesystem.TemplateRepository) ([]struct{ Path, Content string }, error) {
	// This will call the actual method through the repo
	// For now, just return empty to test
	fmt.Println("Debug: Would parse template content")
	return []struct{ Path, Content string }{}, nil
}

func findSpecOpsRoot() (string, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	dir := cwd
	for {
		versionsPath := filepath.Join(dir, "install", "config", "versions.toon")
		if _, err := os.Stat(versionsPath); err == nil {
			return dir, nil
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return "", fmt.Errorf("could not find SpecOps root")
}
