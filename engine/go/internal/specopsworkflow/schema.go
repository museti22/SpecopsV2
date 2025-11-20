package specopsworkflow

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Schema represents the declarative pipeline definition parsed from .toon.
type Schema struct {
	Phases []Phase
	Loops  Loops
	Events Events
}

type Phase struct {
	ID              string
	Optional        bool
	Required        bool
	Outputs         []string
	OptionalOutputs []string
	Gates           []string
	Conditions      map[string]PhaseCondition
}

type PhaseCondition struct {
	Generate []string
}

type Loops struct {
	Epics   EpicLoop
	Stories StoriesLoop
}

type EpicLoop struct {
	Outputs []string
	Gates   []string
}

type StoriesLoop struct {
	Steps    []string
	RepeatIf map[string]string
}

type Events struct {
	EpicCompleted EpicCompletedEvent
}

type EpicCompletedEvent struct {
	Outputs             []string
	ContinueIfMoreEpics bool
}

// LoadSchema parses the TOON schema from disk.
func LoadSchema(path string) (*Schema, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	schema := &Schema{
		Phases: []Phase{},
	}
	scanner := bufio.NewScanner(file)
	var current string
	var currentID string

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if strings.HasPrefix(line, "@specops/") {
			continue
		}
		if strings.HasPrefix(strings.ToLower(line), "version:") && current == "" {
			continue
		}

		switch {
		case strings.HasPrefix(line, "@phase"):
			current = "phase"
			currentID = extractID(line)
			schema.Phases = append(schema.Phases, Phase{
				ID:         currentID,
				Conditions: make(map[string]PhaseCondition),
			})
			continue
		case strings.HasPrefix(line, "@loop"):
			current = "loop"
			currentID = extractID(line)
			continue
		case strings.HasPrefix(line, "@event"):
			current = "event"
			currentID = extractID(line)
			continue
		}

		key, value := parseAttr(line)
		switch current {
		case "phase":
			phase := &schema.Phases[len(schema.Phases)-1]
			switch key {
			case "optional":
				phase.Optional = parseBool(value)
			case "required":
				phase.Required = parseBool(value)
			case "outputs":
				phase.Outputs = parseList(value)
			case "optional_outputs":
				phase.OptionalOutputs = parseList(value)
			case "gates":
				phase.Gates = parseList(value)
			case "has_ui_outputs":
				phase.Conditions["has_ui"] = PhaseCondition{Generate: parseList(value)}
			case "test_mode":
				phase.Conditions["test_mode"] = PhaseCondition{Generate: parseList(value)}
			}
		case "loop":
			switch currentID {
			case "epics":
				switch key {
				case "outputs":
					schema.Loops.Epics.Outputs = parseList(value)
				case "gates":
					schema.Loops.Epics.Gates = parseList(value)
				}
			case "stories":
				switch key {
				case "steps":
					schema.Loops.Stories.Steps = parseList(value)
				case "repeat_if":
					schema.Loops.Stories.RepeatIf = parseKVMap(value)
				}
			}
		case "event":
			if currentID == "epic_completed" {
				switch key {
				case "outputs":
					schema.Events.EpicCompleted.Outputs = parseList(value)
				case "continue_if_more_epics":
					schema.Events.EpicCompleted.ContinueIfMoreEpics = parseBool(value)
				}
			}
		default:
			return nil, fmt.Errorf("unknown block context for line: %s", line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return schema, nil
}

func extractID(line string) string {
	start := strings.Index(line, "[")
	end := strings.Index(line, "]")
	if start == -1 || end == -1 || end <= start+1 {
		return ""
	}
	content := line[start+1 : end]
	parts := strings.Split(content, "=")
	if len(parts) == 2 {
		return strings.Trim(parts[1], "\"' ")
	}
	return ""
}

func parseAttr(line string) (string, string) {
	parts := strings.SplitN(line, ":", 2)
	if len(parts) != 2 {
		return strings.TrimSpace(line), ""
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
}

func parseBool(value string) bool {
	v := strings.ToLower(strings.TrimSpace(value))
	if v == "true" || v == "yes" || v == "1" {
		return true
	}
	if v == "false" || v == "no" || v == "0" {
		return false
	}
	b, err := strconv.ParseBool(v)
	return err == nil && b
}

func parseList(value string) []string {
	if value == "" {
		return nil
	}
	parts := strings.Split(value, ",")
	var result []string
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

func parseKVMap(value string) map[string]string {
	result := make(map[string]string)
	if value == "" {
		return result
	}
	pairs := strings.Split(value, ",")
	for _, pair := range pairs {
		parts := strings.SplitN(strings.TrimSpace(pair), "=", 2)
		if len(parts) == 2 {
			result[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}
	return result
}
