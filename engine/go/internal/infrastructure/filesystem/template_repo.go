package filesystem

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/eonexus/specops-v2/engine/go/internal/domain/template"
)

// templateCacheEntry stores cached template data with metadata
type templateCacheEntry struct {
	template    template.Template
	cachedAt    time.Time
	fileModTime time.Time
}

// TemplateRepository implements template.Repository using the filesystem
type TemplateRepository struct {
	specOpsRoot string
	cache       sync.Map // map[string]*templateCacheEntry
	cacheTTL    time.Duration
	maxCacheSize int
}

// NewTemplateRepository creates a new filesystem-based template repository
func NewTemplateRepository(specOpsRoot string) *TemplateRepository {
	return &TemplateRepository{
		specOpsRoot: specOpsRoot,
		cache:       sync.Map{},
		cacheTTL:    5 * time.Minute, // 5 minute cache TTL
		maxCacheSize: 50,              // Max 50 cached templates
	}
}

// templatesPath returns the path to templates directory
func (r *TemplateRepository) templatesPath() string {
	return filepath.Join(r.specOpsRoot, "modules", "core", "templates", "projects")
}

// List lists all available templates
func (r *TemplateRepository) List() ([]template.Template, error) {
	var templates []template.Template

	templatesDir := r.templatesPath()

	entries, err := os.ReadDir(templatesDir)
	if err != nil {
		return nil, fmt.Errorf("failed to read templates directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		if !strings.HasSuffix(entry.Name(), ".template.md") {
			continue
		}

		// Extract template ID from filename
		id := strings.TrimSuffix(entry.Name(), ".template.md")

		templates = append(templates, template.Template{
			ID:          id,
			Name:        r.humanizeName(id),
			Description: fmt.Sprintf("Template for %s project", id),
			FilePath:    filepath.Join(templatesDir, entry.Name()),
		})
	}

	return templates, nil
}

// humanizeName converts kebab-case to Human Readable
func (r *TemplateRepository) humanizeName(kebab string) string {
	words := strings.Split(kebab, "-")
	for i, word := range words {
		if len(word) > 0 {
			words[i] = strings.ToUpper(word[:1]) + word[1:]
		}
	}
	return strings.Join(words, " ")
}

// Get retrieves a specific template by ID (with caching)
func (r *TemplateRepository) Get(id string) (*template.Template, error) {
	// Check cache first
	if cached, ok := r.cache.Load(id); ok {
		entry := cached.(*templateCacheEntry)

		// Validate cache entry
		if r.isTemplateCacheValid(entry) {
			// Return copy of cached template
			tmplCopy := entry.template
			return &tmplCopy, nil
		}

		// Cache invalid, remove it
		r.cache.Delete(id)
	}

	// Cache miss or invalid - load from filesystem
	templatesDir := r.templatesPath()
	templatePath := filepath.Join(templatesDir, id+".template.md")

	// Check if file exists
	fileInfo, err := os.Stat(templatePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, template.ErrTemplateNotFound
		}
		return nil, fmt.Errorf("failed to stat template file: %w", err)
	}

	// Create template object
	tmpl := template.Template{
		ID:          id,
		Name:        r.humanizeName(id),
		Description: fmt.Sprintf("Template for %s project", id),
		FilePath:    templatePath,
	}

	// Update cache
	entry := &templateCacheEntry{
		template:    tmpl,
		cachedAt:    time.Now(),
		fileModTime: fileInfo.ModTime(),
	}
	r.cache.Store(id, entry)

	return &tmpl, nil
}

// isTemplateCacheValid checks if a cached template entry is still valid
func (r *TemplateRepository) isTemplateCacheValid(entry *templateCacheEntry) bool {
	// Check TTL
	if time.Since(entry.cachedAt) > r.cacheTTL {
		return false
	}

	// Check file modification time
	fileInfo, err := os.Stat(entry.template.FilePath)
	if err != nil {
		return false
	}

	return fileInfo.ModTime().Equal(entry.fileModTime)
}

// Generate generates a project from a template
func (r *TemplateRepository) Generate(options template.TemplateOptions) (*template.GeneratedProject, error) {
	// 1. Load template
	tmpl, err := r.Get(options.TemplateName)
	if err != nil {
		return nil, fmt.Errorf("failed to load template: %w", err)
	}

	// 2. Read template content
	content, err := os.ReadFile(tmpl.FilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read template file: %w", err)
	}

	// 3. Extract required variables
	templateVars := r.extractVariablesFromContent(string(content))

	// 4. Prepare variable map with defaults and provided values
	variables := r.prepareVariables(templateVars, options)

	// 5. Replace variables in content
	processedContent := r.replaceVariables(string(content), variables)

	// 6. Parse template to extract files
	files, err := r.parseTemplateFiles(processedContent, options.OutputDir)
	if err != nil {
		return nil, fmt.Errorf("failed to parse template files: %w", err)
	}

	// 7. Create output directory
	projectPath := filepath.Join(options.OutputDir, options.ProjectName)
	if err := os.MkdirAll(projectPath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create project directory: %w", err)
	}

	// 8. Write all generated files (in parallel for better performance)
	generatedFiles, err := r.writeFilesParallel(projectPath, files)
	if err != nil {
		return nil, err
	}

	return &template.GeneratedProject{
		Name:  options.ProjectName,
		Path:  projectPath,
		Files: generatedFiles,
	}, nil
}

// writeFilesParallel writes multiple files in parallel using worker pools
func (r *TemplateRepository) writeFilesParallel(projectPath string, files []template.GeneratedFile) ([]template.GeneratedFile, error) {
	if len(files) == 0 {
		return []template.GeneratedFile{}, nil
	}

	// For small number of files (< 5), sequential is faster due to overhead
	if len(files) < 5 {
		return r.writeFilesSequential(projectPath, files)
	}

	// Use worker pool for parallel file writing
	numWorkers := min(len(files), 4) // Max 4 concurrent file writes
	jobs := make(chan template.GeneratedFile, len(files))
	results := make(chan writeResult, len(files))

	// Start workers
	var wg sync.WaitGroup
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go r.fileWriter(projectPath, jobs, results, &wg)
	}

	// Send jobs
	for _, file := range files {
		jobs <- file
	}
	close(jobs)

	// Wait for all workers to finish
	wg.Wait()
	close(results)

	// Collect results
	generatedFiles := make([]template.GeneratedFile, 0, len(files))
	for result := range results {
		if result.err != nil {
			return nil, result.err
		}
		generatedFiles = append(generatedFiles, result.file)
	}

	return generatedFiles, nil
}

// writeResult stores the result of a file write operation
type writeResult struct {
	file template.GeneratedFile
	err  error
}

// fileWriter is a worker that writes files from the jobs channel
func (r *TemplateRepository) fileWriter(projectPath string, jobs <-chan template.GeneratedFile, results chan<- writeResult, wg *sync.WaitGroup) {
	defer wg.Done()

	for file := range jobs {
		fullPath := filepath.Join(projectPath, file.Path)

		// Create parent directories
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			results <- writeResult{
				file: file,
				err:  fmt.Errorf("failed to create directory for %s: %w", file.Path, err),
			}
			continue
		}

		// Write file
		if err := os.WriteFile(fullPath, []byte(file.Content), 0644); err != nil {
			results <- writeResult{
				file: file,
				err:  fmt.Errorf("failed to write file %s: %w", file.Path, err),
			}
			continue
		}

		results <- writeResult{file: file, err: nil}
	}
}

// writeFilesSequential writes files sequentially (for small file counts)
func (r *TemplateRepository) writeFilesSequential(projectPath string, files []template.GeneratedFile) ([]template.GeneratedFile, error) {
	generatedFiles := make([]template.GeneratedFile, 0, len(files))

	for _, file := range files {
		fullPath := filepath.Join(projectPath, file.Path)

		// Create parent directories
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			return nil, fmt.Errorf("failed to create directory for %s: %w", file.Path, err)
		}

		// Write file
		if err := os.WriteFile(fullPath, []byte(file.Content), 0644); err != nil {
			return nil, fmt.Errorf("failed to write file %s: %w", file.Path, err)
		}

		generatedFiles = append(generatedFiles, file)
	}

	return generatedFiles, nil
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ExtractVariables extracts variables from a template
func (r *TemplateRepository) ExtractVariables(templateID string) ([]template.Variable, error) {
	tmpl, err := r.Get(templateID)
	if err != nil {
		return nil, err
	}

	content, err := os.ReadFile(tmpl.FilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read template: %w", err)
	}

	contentStr := string(content)

	// Extract all variables using regex pattern {{variable_name}}
	varMap := r.extractVariablesFromContent(contentStr)

	// Convert map to slice
	variables := make([]template.Variable, 0, len(varMap))
	for name, variable := range varMap {
		variable.Name = name
		variables = append(variables, variable)
	}

	return variables, nil
}

// extractVariablesFromContent extracts all {{variable}} patterns from content
func (r *TemplateRepository) extractVariablesFromContent(content string) map[string]template.Variable {
	// Regex pattern to match {{variable_name}}
	// Pattern: {{([a-zA-Z_][a-zA-Z0-9_]*)}}
	pattern := `\{\{([a-zA-Z_][a-zA-Z0-9_]*)\}\}`
	re := regexp.MustCompile(pattern)

	// Find all matches
	matches := re.FindAllStringSubmatch(content, -1)

	// Use map to deduplicate variables
	varMap := make(map[string]template.Variable)

	for _, match := range matches {
		if len(match) >= 2 {
			varName := match[1]

			// Skip if already processed
			if _, exists := varMap[varName]; exists {
				continue
			}

			// Create variable with metadata based on common names
			variable := r.createVariableWithMetadata(varName)
			varMap[varName] = variable
		}
	}

	return varMap
}

// createVariableWithMetadata creates a Variable with description and defaults based on common patterns
func (r *TemplateRepository) createVariableWithMetadata(name string) template.Variable {
	variable := template.Variable{
		Name:     name,
		Required: true, // Most variables are required
	}

	// Add metadata for common variable names
	switch name {
	case "project_name":
		variable.Description = "Name of the project (kebab-case recommended)"
		variable.Default = "my-project"
	case "timestamp":
		variable.Description = "Timestamp of project generation"
		variable.Default = time.Now().Format(time.RFC3339)
		variable.Required = false // Auto-generated
	case "author":
		variable.Description = "Project author name"
		variable.Default = ""
	case "version":
		variable.Description = "Project version"
		variable.Default = "1.0.0"
	case "description":
		variable.Description = "Project description"
		variable.Default = ""
	case "port":
		variable.Description = "Server port"
		variable.Default = "8080"
	case "database_name":
		variable.Description = "Database name"
		variable.Default = ""
	default:
		variable.Description = fmt.Sprintf("Value for %s", name)
		variable.Default = ""
	}

	return variable
}

// replaceVariables replaces all {{variable}} patterns in content with their values
func (r *TemplateRepository) replaceVariables(content string, variables map[string]string) string {
	result := content

	// Replace each variable
	for name, value := range variables {
		// Pattern: {{variable_name}}
		pattern := fmt.Sprintf("{{%s}}", name)
		result = strings.ReplaceAll(result, pattern, value)
	}

	return result
}

// prepareVariables merges template variables with provided options
func (r *TemplateRepository) prepareVariables(templateVars map[string]template.Variable, options template.TemplateOptions) map[string]string {
	variables := make(map[string]string)

	// Start with defaults from template variables
	for name, variable := range templateVars {
		if variable.Default != "" {
			variables[name] = variable.Default
		}
	}

	// Override with provided variables
	for name, value := range options.Variables {
		variables[name] = value
	}

	// Ensure critical variables are set
	if options.ProjectName != "" {
		variables["project_name"] = options.ProjectName
	}

	// Auto-generate timestamp if not provided
	if _, exists := variables["timestamp"]; !exists {
		variables["timestamp"] = time.Now().Format(time.RFC3339)
	}

	return variables
}

// parseTemplateFiles parses template content and extracts file definitions
// Files are defined as:
//   1. # path/to/file.ext followed by ```language code block ``` (explicit format)
//   2. @section_name followed by ```language code block ``` (section format with mapping)
func (r *TemplateRepository) parseTemplateFiles(content string, baseDir string) ([]template.GeneratedFile, error) {
	var files []template.GeneratedFile

	lines := strings.Split(content, "\n")
	var currentFilePath string
	var currentFileContent strings.Builder
	var inCodeBlock bool

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		// Check for explicit file path (# path/to/file.ext)
		// Must contain path separators or file extensions to avoid matching markdown headers
		if strings.HasPrefix(line, "# ") && !inCodeBlock {
			filePath := strings.TrimSpace(line[2:])

			// Validate that it looks like a file path (contains / or . or ends with known extension)
			if r.isValidFilePath(filePath) {
				// Save previous file if exists
				if currentFilePath != "" && currentFileContent.Len() > 0 {
					files = append(files, template.GeneratedFile{
						Path:    currentFilePath,
						Content: strings.TrimSpace(currentFileContent.String()),
					})
					currentFileContent.Reset()
				}

				currentFilePath = filePath
				continue
			}
		}

		// Check for section name (@section_name)
		if strings.HasPrefix(trimmedLine, "@") && !inCodeBlock {
			// Save previous file if exists
			if currentFilePath != "" && currentFileContent.Len() > 0 {
				files = append(files, template.GeneratedFile{
					Path:    currentFilePath,
					Content: strings.TrimSpace(currentFileContent.String()),
				})
				currentFileContent.Reset()
			}

			// Extract section name and map to file path
			sectionName := strings.TrimPrefix(trimmedLine, "@")
			sectionName = strings.TrimSpace(sectionName)

			// Map section name to file path
			filePath := r.mapSectionToFilePath(sectionName)
			if filePath != "" {
				currentFilePath = filePath
			} else {
				// Not a file section, reset current file
				currentFilePath = ""
			}
			continue
		}

		// Check for code block start/end (handles ```language and plain ```)
		if strings.HasPrefix(trimmedLine, "```") {
			inCodeBlock = !inCodeBlock
			continue
		}

		// Collect code block content
		if inCodeBlock && currentFilePath != "" {
			if currentFileContent.Len() > 0 {
				currentFileContent.WriteString("\n")
			}
			currentFileContent.WriteString(line)
		}
	}

	// Save last file if exists
	if currentFilePath != "" && currentFileContent.Len() > 0 {
		files = append(files, template.GeneratedFile{
			Path:    currentFilePath,
			Content: strings.TrimSpace(currentFileContent.String()),
		})
	}

	return files, nil
}

// isValidFilePath checks if a string looks like a valid file path
func (r *TemplateRepository) isValidFilePath(path string) bool {
	// Trim spaces
	path = strings.TrimSpace(path)

	// Empty path is not valid
	if path == "" {
		return false
	}

	// Paths starting with special characters (except . or /) are likely not file paths
	// Examples: "- Health Check", "* Item", "1. First"
	if len(path) > 0 {
		firstChar := path[0]
		if firstChar == '-' || firstChar == '*' || firstChar == '+' || firstChar == '>' {
			return false
		}
	}

	// URLs and other special content (contains :// or multiple colons)
	if strings.Contains(path, "://") || strings.Count(path, ":") > 1 {
		return false
	}

	// Known filenames without extensions
	knownFiles := []string{"README", "Makefile", "Dockerfile", "LICENSE", "CHANGELOG"}
	for _, known := range knownFiles {
		if strings.EqualFold(path, known) || strings.HasPrefix(strings.ToUpper(path), known) {
			return true
		}
	}

	// Must contain either path separator or file extension
	// Check for path separator (/ for Unix-style paths)
	if strings.Contains(path, "/") {
		// Make sure it's not a URL or markdown list item
		if !strings.Contains(path, "://") && !strings.HasPrefix(path, "- ") {
			return true
		}
	}

	// Check for file extension (.xxx)
	// Must have extension at end or before path separator
	if strings.Contains(path, ".") {
		parts := strings.Split(path, "/")
		lastName := parts[len(parts)-1]
		// Check if last part has extension (e.g., "file.go", "config.json")
		if strings.Contains(lastName, ".") && !strings.HasPrefix(lastName, ".") {
			return true
		}
	}

	return false
}

// mapSectionToFilePath maps template section names to file paths
func (r *TemplateRepository) mapSectionToFilePath(section string) string {
	// Common section name to file path mappings
	sectionMap := map[string]string{
		// Backend files
		"backend_main_go":           "cmd/api/main.go",
		"main_go":                   "cmd/api/main.go",
		"server_go":                 "internal/presentation/http/server.go",
		"routes_go":                 "internal/presentation/http/routes.go",
		"middleware_go":             "internal/presentation/http/middleware.go",

		// Configuration files
		"docker_compose":            "docker-compose.yml",
		"dockerfile":                "Dockerfile",
		"dockerfile_backend":        "docker/Dockerfile.backend",
		"dockerfile_frontend":       "docker/Dockerfile.frontend",
		"makefile":                  "Makefile",
		"env_example":               ".env.example",
		"gitignore":                 ".gitignore",

		// Documentation
		"readme":                    "README.md",
		"readme_template":           "README.md",
		"contributing":              "CONTRIBUTING.md",
		"license":                   "LICENSE",
		"changelog":                 "CHANGELOG.md",

		// Frontend files
		"frontend_main":             "frontend/src/main.ts",
		"app_svelte":                "frontend/src/App.svelte",
		"layout_svelte":             "frontend/src/routes/+layout.svelte",
		"page_svelte":               "frontend/src/routes/+page.svelte",

		// Database
		"migration_001":             "migrations/001_initial.sql",
		"schema_sql":                "migrations/schema.sql",

		// Package files
		"package_json":              "package.json",
		"go_mod":                    "go.mod",
		"tsconfig_json":             "tsconfig.json",
		"vite_config":               "vite.config.ts",
		"tailwind_config":           "tailwind.config.js",
	}

	// Direct lookup
	if path, ok := sectionMap[section]; ok {
		return path
	}

	// Try lowercase version
	if path, ok := sectionMap[strings.ToLower(section)]; ok {
		return path
	}

	// Pattern matching for common conventions
	lower := strings.ToLower(section)

	// @readme_xxx → README.md
	if strings.HasPrefix(lower, "readme") {
		return "README.md"
	}

	// @dockerfile_xxx → docker/Dockerfile.xxx
	if strings.HasPrefix(lower, "dockerfile_") {
		suffix := strings.TrimPrefix(lower, "dockerfile_")
		return "docker/Dockerfile." + suffix
	}

	// @xxx_go → internal/xxx.go (generic Go file)
	if strings.HasSuffix(lower, "_go") && !strings.Contains(lower, "_test") {
		name := strings.TrimSuffix(lower, "_go")
		return "internal/" + name + ".go"
	}

	// @xxx_svelte → frontend/src/xxx.svelte
	if strings.HasSuffix(lower, "_svelte") {
		name := strings.TrimSuffix(lower, "_svelte")
		return "frontend/src/" + name + ".svelte"
	}

	// @xxx_sql → migrations/xxx.sql
	if strings.HasSuffix(lower, "_sql") {
		name := strings.TrimSuffix(lower, "_sql")
		return "migrations/" + name + ".sql"
	}

	// @xxx_json → xxx.json
	if strings.HasSuffix(lower, "_json") {
		name := strings.TrimSuffix(lower, "_json")
		return name + ".json"
	}

	// @xxx_yml or @xxx_yaml → xxx.yml
	if strings.HasSuffix(lower, "_yml") || strings.HasSuffix(lower, "_yaml") {
		name := strings.TrimSuffix(strings.TrimSuffix(lower, "_yaml"), "_yml")
		return name + ".yml"
	}

	// Section doesn't map to a file
	return ""
}
