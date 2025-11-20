package toon

import (
	"fmt"
	"strings"
	"time"

	"github.com/eonexus/specops-v2/engine/go/internal/domain/state"
	"github.com/eonexus/specops-v2/engine/go/internal/domain/workflow"
)

// ContextWriter generates TOON-formatted context for LLMs
type ContextWriter struct{}

// NewContextWriter creates a new context writer
func NewContextWriter() *ContextWriter {
	return &ContextWriter{}
}

// WriteCurrentContext generates a TOON file with current project context for LLMs
func (w *ContextWriter) WriteCurrentContext(
	st *state.ProjectState,
	wf *workflow.Workflow,
	currentStep *workflow.Step,
) string {
	var buf strings.Builder

	// Extract project name and type from custom data if available
	projectName := "project"
	projectType := "unknown"
	if st.Metadata.CustomData != nil {
		if name, ok := st.Metadata.CustomData["project_name"].(string); ok {
			projectName = name
		}
		if ptype, ok := st.Metadata.CustomData["project_type"].(string); ok {
			projectType = ptype
		}
	}

	// Header
	buf.WriteString("@specops/context\n")
	buf.WriteString("version: 1.0.0\n")
	buf.WriteString(fmt.Sprintf("updated_at: %s\n", time.Now().Format(time.RFC3339)))
	buf.WriteString(fmt.Sprintf("project: %s\n", projectName))
	buf.WriteString(fmt.Sprintf("workflow_id: %s\n\n", st.Workflow.ID))

	// Project info
	buf.WriteString("@project_info\n")
	buf.WriteString(fmt.Sprintf("name: %s\n", projectName))
	if projectType != "unknown" {
		buf.WriteString(fmt.Sprintf("type: %s\n", projectType))
	}
	buf.WriteString("\n")

	// Workflow status
	buf.WriteString("@workflow_status\n")
	buf.WriteString(fmt.Sprintf("id: %s\n", wf.ID))
	buf.WriteString(fmt.Sprintf("name: %s\n", wf.Name))
	buf.WriteString(fmt.Sprintf("version: %s\n", wf.Version))
	buf.WriteString("status: in_progress\n")
	buf.WriteString(fmt.Sprintf("started_at: %s\n", st.Workflow.StartedAt.Format(time.RFC3339)))
	buf.WriteString(fmt.Sprintf("current_step: %s\n\n", st.Workflow.CurrentStep))

	// Current step details
	buf.WriteString("@current_step\n")
	buf.WriteString(fmt.Sprintf("id: %s\n", currentStep.ID))
	buf.WriteString(fmt.Sprintf("name: %s\n", currentStep.Name))
	buf.WriteString(fmt.Sprintf("order: %d\n", currentStep.Order))
	buf.WriteString("status: in_progress\n")

	if currentStep.Description != "" {
		buf.WriteString("description: |\n")
		for _, line := range strings.Split(currentStep.Description, "\n") {
			buf.WriteString(fmt.Sprintf("  %s\n", line))
		}
	}

	if currentStep.Action != "" {
		buf.WriteString("\naction: |\n")
		for _, line := range strings.Split(currentStep.Action, "\n") {
			buf.WriteString(fmt.Sprintf("  %s\n", line))
		}
	}

	// Dependencies
	if len(currentStep.Dependencies) > 0 {
		buf.WriteString("\ndependencies:\n")
		for _, dep := range currentStep.Dependencies {
			// Check if dependency is completed
			status := "pending"
			for _, completed := range st.Workflow.CompletedSteps {
				if completed == dep {
					status = "completed"
					break
				}
			}
			buf.WriteString(fmt.Sprintf("  - %s: %s\n", dep, status))
		}
	}

	// Tools available
	if len(currentStep.ToolUsage) > 0 {
		buf.WriteString("\ntools_available:\n")
		for _, tool := range currentStep.ToolUsage {
			buf.WriteString(fmt.Sprintf("  - %s: %s\n", tool.Name, tool.Description))
		}
	}

	// Output
	if currentStep.Output != "" {
		buf.WriteString(fmt.Sprintf("\noutput: %s\n", currentStep.Output))
	}

	buf.WriteString("\n")

	// Progress tracking
	buf.WriteString("@progress_tracking\n")

	if len(st.Workflow.CompletedSteps) > 0 {
		buf.WriteString("completed_steps:\n")
		for _, stepID := range st.Workflow.CompletedSteps {
			buf.WriteString(fmt.Sprintf("  - %s\n", stepID))
		}
	}

	buf.WriteString("\npending_steps:\n")
	buf.WriteString(fmt.Sprintf("  - %s: in_progress\n", currentStep.ID))
	for _, stepID := range st.Workflow.PendingSteps {
		if stepID != currentStep.ID {
			buf.WriteString(fmt.Sprintf("  - %s: pending\n", stepID))
		}
	}

	buf.WriteString("\n")

	// Next actions (extracted from action field if available)
	buf.WriteString("@next_actions\n")
	buf.WriteString("Read this current step carefully and execute the actions described above.\n")
	buf.WriteString("Follow the workflow step instructions and use the available tools.\n")
	buf.WriteString("\n")

	// Metadata
	buf.WriteString("@metadata\n")
	buf.WriteString(fmt.Sprintf("total_steps: %d\n", len(wf.Steps)))
	buf.WriteString(fmt.Sprintf("completed: %d\n", len(st.Workflow.CompletedSteps)))
	buf.WriteString(fmt.Sprintf("pending: %d\n", len(st.Workflow.PendingSteps)))

	if len(st.Workflow.CompletedSteps) > 0 && len(wf.Steps) > 0 {
		progress := float64(len(st.Workflow.CompletedSteps)) / float64(len(wf.Steps)) * 100
		buf.WriteString(fmt.Sprintf("progress_percentage: %.1f\n", progress))
	}

	return buf.String()
}

// WriteSimpleContext generates a simpler TOON context (for when full workflow not available)
func (w *ContextWriter) WriteSimpleContext(stepID, stepDescription string) string {
	var buf strings.Builder

	buf.WriteString("@specops/context\n")
	buf.WriteString("version: 1.0.0\n")
	buf.WriteString(fmt.Sprintf("updated_at: %s\n\n", time.Now().Format(time.RFC3339)))

	buf.WriteString("@current_step\n")
	buf.WriteString(fmt.Sprintf("id: %s\n", stepID))
	buf.WriteString("description: |\n")
	for _, line := range strings.Split(stepDescription, "\n") {
		buf.WriteString(fmt.Sprintf("  %s\n", line))
	}

	return buf.String()
}
