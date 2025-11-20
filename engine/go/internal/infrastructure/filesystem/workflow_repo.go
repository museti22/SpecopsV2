package filesystem

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/eonexus/specops-v2/engine/go/internal/domain/workflow"
	"github.com/eonexus/specops-v2/engine/go/internal/infrastructure/toon"
)

// WorkflowRepository implements workflow.Repository using the filesystem
type WorkflowRepository struct {
	specOpsRoot string
	validator   *toon.Validator
}

// NewWorkflowRepository creates a new filesystem-based workflow repository
func NewWorkflowRepository(specOpsRoot string) *WorkflowRepository {
	return &WorkflowRepository{
		specOpsRoot: specOpsRoot,
		validator:   toon.NewValidator(),
	}
}

// FindByID retrieves a workflow by its ID
func (r *WorkflowRepository) FindByID(id string) (*workflow.Workflow, error) {
	// Try direct path first
	directPath := filepath.Join(r.specOpsRoot, "modules", "core", "workflows", id+".toon")
	if _, err := os.Stat(directPath); err == nil {
		return r.loadWorkflow(directPath)
	}

	// Fallback: search recursively
	var foundPath string
	err := filepath.Walk(filepath.Join(r.specOpsRoot, "modules"), func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		if strings.HasSuffix(path, id+".toon") {
			foundPath = path
			return filepath.SkipDir
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to search for workflow: %w", err)
	}

	if foundPath == "" {
		return nil, workflow.ErrWorkflowNotFound
	}

	return r.loadWorkflow(foundPath)
}

// loadWorkflow loads and parses a workflow from a file
func (r *WorkflowRepository) loadWorkflow(path string) (*workflow.Workflow, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read workflow file: %w", err)
	}

	// Use pooled parser for better performance
	parser := toon.GetParser()
	defer toon.PutParser(parser)

	wf, err := parser.ParseWorkflow(string(content))
	if err != nil {
		return nil, fmt.Errorf("failed to parse workflow: %w", err)
	}

	if wf.ID == "" {
		wf.ID = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	if wf.Name == "" {
		wf.Name = wf.ID
	}

	return wf, nil
}

// FindAll retrieves all workflows
func (r *WorkflowRepository) FindAll() ([]*workflow.Workflow, error) {
	var workflows []*workflow.Workflow

	files, err := r.workflowFiles()
	if err != nil {
		return nil, fmt.Errorf("failed to discover workflows: %w", err)
	}

	for _, path := range files {
		wf, err := r.loadWorkflow(path)
		if err != nil {
			// Log error but continue
			fmt.Fprintf(os.Stderr, "Warning: failed to load workflow %s: %v\n", path, err)
			continue
		}

		workflows = append(workflows, wf)
	}

	return workflows, nil
}

// Validate validates a workflow structure
func (r *WorkflowRepository) Validate(wf *workflow.Workflow) error {
	// Basic validation
	if wf.ID == "" {
		return workflow.ErrInvalidWorkflow
	}

	if wf.Name == "" {
		return workflow.ErrInvalidWorkflow
	}

	return nil
}

// List returns a list of available workflow IDs and names
func (r *WorkflowRepository) List() ([]workflow.WorkflowInfo, error) {
	files, err := r.workflowFiles()
	if err != nil {
		return nil, fmt.Errorf("failed to discover workflows: %w", err)
	}

	var infos []workflow.WorkflowInfo

	for _, path := range files {
		wf, err := r.loadWorkflow(path)
		if err != nil {
			continue
		}

		infos = append(infos, workflow.WorkflowInfo{
			ID:          wf.ID,
			Name:        wf.Name,
			Description: wf.Description,
			Category:    wf.Category,
			Priority:    wf.Priority,
		})
	}

	return infos, nil
}

// workflowFiles returns every workflow file inside modules/**/workflows/*.toon
func (r *WorkflowRepository) workflowFiles() ([]string, error) {
	var files []string
	root := filepath.Join(r.specOpsRoot, "modules")

	if _, err := os.Stat(root); err != nil {
		return nil, err
	}

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		if !strings.HasSuffix(path, ".toon") {
			return nil
		}

		if filepath.Base(filepath.Dir(path)) != "workflows" {
			return nil
		}

		files = append(files, path)
		return nil
	})

	if err != nil {
		return nil, err
	}

	sort.Strings(files)
	return files, nil
}
