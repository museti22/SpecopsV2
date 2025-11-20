package services

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/eonexus/specops-v2/engine/go/internal/domain/config"
	"github.com/eonexus/specops-v2/engine/go/internal/specopsworkflow"
)

// PlanningService handles initial planning artifacts.
type PlanningService struct {
	configRepo config.Repository
	projectDir string
}

// NewPlanningService creates a planning service.
func NewPlanningService(configRepo config.Repository, projectDir string) *PlanningService {
	return &PlanningService{
		configRepo: configRepo,
		projectDir: projectDir,
	}
}

// PlanningOptions is configuration for bootstrapping planning artifacts.
type PlanningOptions struct {
	Idea              string
	IncludeDiscovery  bool
	HasUI             bool
	IncludeTestDesign bool
	Epics             []string
	Stories           []string
}

// Bootstrap creates prompt + workplan scaffold.
func (s *PlanningService) Bootstrap(opts PlanningOptions) (string, error) {
	if strings.TrimSpace(opts.Idea) == "" {
		return "", fmt.Errorf("idea prompt is required")
	}
	if len(opts.Epics) == 0 {
		opts.Epics = []string{"epic-001"}
	}
	if len(opts.Stories) == 0 {
		opts.Stories = []string{"story-001"}
	}

	if err := s.writeIdea(opts.Idea); err != nil {
		return "", err
	}

	if err := s.writeWorkplan(opts); err != nil {
		return "", err
	}

	return filepath.Join(".specops", "workplan.json"), nil
}

func (s *PlanningService) writeIdea(idea string) error {
	ideaDir := filepath.Join(s.projectDir, ".specops", "prompts")
	if err := os.MkdirAll(ideaDir, 0755); err != nil {
		return fmt.Errorf("failed to create prompts directory: %w", err)
	}
	ideaPath := filepath.Join(ideaDir, "idea.md")
	content := fmt.Sprintf("# Project Idea\n\n%s\n", strings.TrimSpace(idea))
	if err := os.WriteFile(ideaPath, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write idea file: %w", err)
	}
	return nil
}

func (s *PlanningService) writeWorkplan(opts PlanningOptions) error {
	plan := &specopsworkflow.Plan{
		IncludeDiscovery:  opts.IncludeDiscovery,
		HasUI:             opts.HasUI,
		IncludeTestDesign: opts.IncludeTestDesign,
	}
	for _, epicID := range opts.Epics {
		epic := specopsworkflow.PlanEpic{
			ID: epicID,
		}
		for _, storyID := range opts.Stories {
			story := specopsworkflow.PlanStory{
				ID: normalizeStoryID(epicID, storyID),
			}
			epic.Stories = append(epic.Stories, story)
		}
		plan.Epics = append(plan.Epics, epic)
	}

	data, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal workplan: %w", err)
	}

	workplanPath := filepath.Join(s.projectDir, ".specops", "workplan.json")
	if err := os.MkdirAll(filepath.Dir(workplanPath), 0755); err != nil {
		return fmt.Errorf("failed to create .specops directory: %w", err)
	}
	if err := os.WriteFile(workplanPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write workplan: %w", err)
	}
	return nil
}

func normalizeStoryID(epicID, storyID string) string {
	cleanStory := strings.TrimSpace(storyID)
	if cleanStory == "" {
		cleanStory = "story-001"
	}
	if strings.Contains(cleanStory, epicID) {
		return cleanStory
	}
	if strings.HasPrefix(cleanStory, "story-") {
		return fmt.Sprintf("%s-%s", epicID, cleanStory)
	}
	return fmt.Sprintf("%s-%s", epicID, cleanStory)
}
