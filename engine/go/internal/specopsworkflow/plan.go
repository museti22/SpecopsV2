package specopsworkflow

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Plan describes the planned epics/stories and options.
type Plan struct {
	IncludeDiscovery  bool       `json:"include_discovery"`
	HasUI             bool       `json:"has_ui"`
	IncludeTestDesign bool       `json:"include_test_design"`
	Epics             []PlanEpic `json:"epics"`
}

type PlanEpic struct {
	ID      string      `json:"id"`
	Stories []PlanStory `json:"stories"`
}

type PlanStory struct {
	ID string `json:"id"`
}

// LoadPlan reads .specops/workplan.json .
func LoadPlan(projectDir string) (*Plan, error) {
	path := filepath.Join(projectDir, ".specops", "workplan.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read workplan (%s): %w", path, err)
	}
	var plan Plan
	if err := json.Unmarshal(data, &plan); err != nil {
		return nil, fmt.Errorf("invalid workplan JSON: %w", err)
	}
	if len(plan.Epics) == 0 {
		return nil, fmt.Errorf("workplan must declare at least one epic")
	}
	return &plan, nil
}
