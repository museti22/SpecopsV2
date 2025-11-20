package toon

import (
	"bufio"
	"fmt"
	"strings"
	"sync"

	"github.com/eonexus/specops-v2/engine/go/internal/domain/workflow"
)

// Parser parses TOON documents
type Parser struct{}

// parserPool is a sync.Pool for reusing parser instances
var parserPool = sync.Pool{
	New: func() interface{} {
		return &Parser{}
	},
}

// NewParser creates a new TOON parser (use GetParser/PutParser for pooled instances)
func NewParser() *Parser {
	return &Parser{}
}

// GetParser retrieves a parser from the pool
func GetParser() *Parser {
	return parserPool.Get().(*Parser)
}

// PutParser returns a parser to the pool for reuse
func PutParser(p *Parser) {
	// No need to reset state as Parser has no fields
	parserPool.Put(p)
}

// Parse parses a TOON document from string content
func (p *Parser) Parse(content string) (*TOONDocument, error) {
	doc := &TOONDocument{
		Sections: make(map[string]string),
		Steps:    []StepDefinition{},
	}

	scanner := bufio.NewScanner(strings.NewReader(content))
	var currentSection string
	var sectionContent strings.Builder

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		trimmedLine := strings.TrimSpace(line)

		// Skip empty lines and comments
		if trimmedLine == "" || strings.HasPrefix(trimmedLine, "#") {
			continue
		}

		// Detect document type only once (the first declaration wins)
		if doc.Type == "" {
			switch trimmedLine {
			case "@specops/workflow", "@workflow":
				doc.Type = TypeWorkflow
				continue
			case "@specops/agent", "@agent":
				doc.Type = TypeAgent
				continue
			case "@specops/task", "@task":
				doc.Type = TypeTask
				continue
			}
		}

		// Extract metadata fields (only before we enter any sections)
		if currentSection == "" && strings.Contains(trimmedLine, ":") && !strings.HasPrefix(trimmedLine, "@") {
			parts := strings.SplitN(trimmedLine, ":", 2)
			if len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(parts[1])

				switch strings.ToLower(key) {
				case "id":
					doc.Metadata.ID = value
				case "name":
					doc.Metadata.Name = value
				case "version":
					doc.Metadata.Version = value
				case "category":
					doc.Metadata.Category = value
				case "priority":
					doc.Metadata.Priority = value
				case "author":
					doc.Metadata.Author = value
				}
			}
		}

		// Detect sections
		if strings.HasPrefix(trimmedLine, "@") {
			// Save previous section
			if currentSection != "" {
				appendSection(doc, currentSection, sectionContent.String())
				sectionContent.Reset()
			}

			// Start new section
			sectionName := strings.TrimPrefix(trimmedLine, "@")
			sectionName = strings.TrimSpace(sectionName)
			currentSection = sectionName
			continue
		}

		// Add content to current section
		if currentSection != "" {
			if sectionContent.Len() > 0 {
				sectionContent.WriteString("\n")
			}
			sectionContent.WriteString(line)
		}
	}

	// Save last section
	if currentSection != "" {
		appendSection(doc, currentSection, sectionContent.String())
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error scanning document: %w", err)
	}

	// Parse steps if this is a workflow
	if doc.Type == TypeWorkflow {
		if stepsContent, ok := doc.Sections[SectionWorkflowSteps]; ok {
			steps, err := p.parseSteps(stepsContent)
			if err != nil {
				return nil, fmt.Errorf("error parsing steps: %w", err)
			}
			doc.Steps = steps
		}
	}

	// Extract description
	if desc, ok := doc.Sections[SectionDescription]; ok {
		doc.Metadata.Description = strings.TrimSpace(desc)
	}

	return doc, nil
}

// appendSection appends content to an existing section, preserving previous data.
func appendSection(doc *TOONDocument, name, content string) {
	if content == "" {
		return
	}
	if existing, ok := doc.Sections[name]; ok && existing != "" {
		doc.Sections[name] = existing + "\n" + content
		return
	}
	doc.Sections[name] = content
}

// parseSteps parses workflow steps from content
func (p *Parser) parseSteps(content string) ([]StepDefinition, error) {
	steps := []StepDefinition{}
	scanner := bufio.NewScanner(strings.NewReader(content))

	var currentStep *StepDefinition
	var currentField string
	var fieldContent strings.Builder

	for scanner.Scan() {
		line := scanner.Text()
		trimmedLine := strings.TrimSpace(line)

		// Skip empty lines
		if trimmedLine == "" {
			continue
		}

		// Detect step name (ends with : and not indented)
		// Step names are at the first level (no indentation or minimal indentation)
		if strings.HasSuffix(trimmedLine, ":") && !strings.HasPrefix(line, "  ") {
			// Save previous step
			if currentStep != nil {
				if currentField != "" {
					p.assignStepField(currentStep, currentField, fieldContent.String())
					fieldContent.Reset()
				}
				steps = append(steps, *currentStep)
			}

			// Start new step
			stepName := strings.TrimSuffix(trimmedLine, ":")
			currentStep = &StepDefinition{
				Name: stepName,
			}
			currentField = ""
			continue
		}

		// Detect field (name:, action:, output:, etc.)
		if strings.Contains(trimmedLine, ":") && strings.HasPrefix(line, "  ") {
			parts := strings.SplitN(trimmedLine, ":", 2)
			if len(parts) == 2 {
				// Save previous field
				if currentField != "" {
					p.assignStepField(currentStep, currentField, fieldContent.String())
					fieldContent.Reset()
				}

				currentField = strings.TrimSpace(parts[0])
				fieldValue := strings.TrimSpace(parts[1])
				if fieldValue != "" && fieldValue != "|" {
					fieldContent.WriteString(fieldValue)
				}
				continue
			}
		}

		// Add content to current field
		if currentField != "" && currentStep != nil {
			if fieldContent.Len() > 0 {
				fieldContent.WriteString("\n")
			}
			fieldContent.WriteString(strings.TrimSpace(line))
		}
	}

	// Save last step
	if currentStep != nil {
		if currentField != "" {
			p.assignStepField(currentStep, currentField, fieldContent.String())
		}
		steps = append(steps, *currentStep)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return steps, nil
}

// assignStepField assigns a field value to a step
func (p *Parser) assignStepField(step *StepDefinition, field, value string) {
	value = strings.TrimSpace(value)
	switch strings.ToLower(field) {
	case "name":
		step.Name = value
	case "action":
		step.Action = value
	case "output":
		step.Output = value
	case "dependencies":
		step.Dependencies = strings.Split(value, ",")
		for i, dep := range step.Dependencies {
			step.Dependencies[i] = strings.TrimSpace(dep)
		}
	case "tool_usage", "tools":
		step.Tools = strings.Split(value, ",")
		for i, tool := range step.Tools {
			step.Tools[i] = strings.TrimSpace(tool)
		}
	}
}

// ToWorkflow converts a TOON document to a domain Workflow
func (p *Parser) ToWorkflow(doc *TOONDocument) (*workflow.Workflow, error) {
	if doc.Type != TypeWorkflow {
		return nil, fmt.Errorf("document is not a workflow")
	}

	wf := &workflow.Workflow{
		ID:          doc.Metadata.ID,
		Name:        doc.Metadata.Name,
		Description: doc.Metadata.Description,
		Category:    doc.Metadata.Category,
		Version:     doc.Metadata.Version,
		Steps:       []workflow.Step{},
		Metadata: workflow.Metadata{
			Author: doc.Metadata.Author,
		},
	}

	// Set priority
	switch strings.ToUpper(doc.Metadata.Priority) {
	case "HIGH":
		wf.Priority = workflow.PriorityHigh
	case "MEDIUM":
		wf.Priority = workflow.PriorityMedium
	case "LOW":
		wf.Priority = workflow.PriorityLow
	default:
		wf.Priority = workflow.PriorityMedium
	}

	// Convert steps
	for i, stepDef := range doc.Steps {
		step := workflow.Step{
			ID:           stepDef.Name,
			Name:         stepDef.Name,
			Order:        i + 1,
			Description:  stepDef.Action,
			Action:       stepDef.Action,
			Dependencies: stepDef.Dependencies,
			Output:       stepDef.Output,
			ToolUsage:    []workflow.Tool{},
		}

		// Convert tools
		for _, toolName := range stepDef.Tools {
			step.ToolUsage = append(step.ToolUsage, workflow.Tool{
				Name: toolName,
			})
		}

		wf.Steps = append(wf.Steps, step)
	}

	return wf, nil
}

// ParseWorkflow is a convenience method that parses and converts to Workflow in one step
func (p *Parser) ParseWorkflow(content string) (*workflow.Workflow, error) {
	doc, err := p.Parse(content)
	if err != nil {
		return nil, fmt.Errorf("failed to parse TOON document: %w", err)
	}

	wf, err := p.ToWorkflow(doc)
	if err != nil {
		return nil, fmt.Errorf("failed to convert to workflow: %w", err)
	}

	return wf, nil
}
