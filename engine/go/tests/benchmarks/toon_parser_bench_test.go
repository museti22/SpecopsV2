package benchmarks

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eonexus/specops-v2/engine/go/internal/infrastructure/toon"
)

// BenchmarkParser_ParseWorkflow benchmarks parsing a typical workflow
func BenchmarkParser_ParseWorkflow(b *testing.B) {
	parser := toon.NewParser()

	// Load test fixture
	fixturesPath, _ := filepath.Abs("../fixtures")
	content, err := os.ReadFile(filepath.Join(fixturesPath, "sample-workflow.toon"))
	if err != nil {
		b.Fatalf("Failed to read test fixture: %v", err)
	}

	contentStr := string(content)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(contentStr)
		if err != nil {
			b.Fatalf("Parse() error = %v", err)
		}
	}
}

// BenchmarkParser_ParseAgent benchmarks parsing an agent
func BenchmarkParser_ParseAgent(b *testing.B) {
	parser := toon.NewParser()

	fixturesPath, _ := filepath.Abs("../fixtures")
	content, err := os.ReadFile(filepath.Join(fixturesPath, "sample-agent.toon"))
	if err != nil {
		b.Fatalf("Failed to read test fixture: %v", err)
	}

	contentStr := string(content)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(contentStr)
		if err != nil {
			b.Fatalf("Parse() error = %v", err)
		}
	}
}

// BenchmarkParser_ParseLargeWorkflow benchmarks parsing a large workflow with many steps
func BenchmarkParser_ParseLargeWorkflow(b *testing.B) {
	parser := toon.NewParser()

	// Generate a large workflow with 50 steps
	content := `@specops/workflow
version: 2.0.0
id: large-workflow
name: Large Workflow
category: testing

@description
Large workflow for benchmarking performance.

@workflow_steps
`

	for i := 1; i <= 50; i++ {
		content += fmt.Sprintf("\nstep_%d:\n", i)
		content += fmt.Sprintf("  name: Step %d\n", i)
		content += "  action: |\n"
		content += "    Perform some action here.\n"
		content += fmt.Sprintf("    This is step %d of the workflow.\n", i)
		content += fmt.Sprintf("  output: step_%d_result\n", i)
		content += "  tool_usage:\n"
		content += "    - Read: Read files\n"
		content += "    - Write: Write results\n"
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(content)
		if err != nil {
			b.Fatalf("Parse() error = %v", err)
		}
	}
}

// BenchmarkParser_ToWorkflow benchmarks converting document to workflow
func BenchmarkParser_ToWorkflow(b *testing.B) {
	parser := toon.NewParser()

	fixturesPath, _ := filepath.Abs("../fixtures")
	content, err := os.ReadFile(filepath.Join(fixturesPath, "sample-workflow.toon"))
	if err != nil {
		b.Fatalf("Failed to read test fixture: %v", err)
	}

	doc, err := parser.Parse(string(content))
	if err != nil {
		b.Fatalf("Parse() error = %v", err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.ToWorkflow(doc)
		if err != nil {
			b.Fatalf("ToWorkflow() error = %v", err)
		}
	}
}

// BenchmarkParser_ParseWorkflow_Memory benchmarks memory allocations during parsing
func BenchmarkParser_ParseWorkflow_Memory(b *testing.B) {
	parser := toon.NewParser()

	fixturesPath, _ := filepath.Abs("../fixtures")
	content, err := os.ReadFile(filepath.Join(fixturesPath, "sample-workflow.toon"))
	if err != nil {
		b.Fatalf("Failed to read test fixture: %v", err)
	}

	contentStr := string(content)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(contentStr)
		if err != nil {
			b.Fatalf("Parse() error = %v", err)
		}
	}
}

// BenchmarkParser_ParseSections benchmarks section parsing specifically
func BenchmarkParser_ParseSections(b *testing.B) {
	parser := toon.NewParser()

	// Create content with many sections
	content := `@specops/workflow
version: 2.0.0
id: section-test
name: Section Test

@description
Testing section parsing performance.

@prerequisites
- Go 1.25.4
- Node.js 24.11.1
- Docker

@workflow_steps

step_1:
  name: First Step
  action: Do something

@success_criteria
criteria_1: Everything works

@error_handling
error_1:
  action: Handle error
  retry: true

@integration_with_workflows
Called by: workflow-a
Calls: workflow-b

@variables
var1: value1
var2: value2
var3: value3
`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(content)
		if err != nil {
			b.Fatalf("Parse() error = %v", err)
		}
	}
}

// BenchmarkParser_MetadataExtraction benchmarks metadata field extraction
func BenchmarkParser_MetadataExtraction(b *testing.B) {
	parser := toon.NewParser()

	content := `@specops/workflow
version: 2.0.0
id: metadata-test
name: Metadata Test Workflow
category: testing
priority: HIGH
author: Test Author
requires: dep1, dep2, dep3
triggers: event1, event2
output_format: json
execution_mode: parallel

@description
Testing metadata extraction performance.
`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(content)
		if err != nil {
			b.Fatalf("Parse() error = %v", err)
		}
	}
}

// BenchmarkParser_StepParsing benchmarks step parsing with tools
func BenchmarkParser_StepParsing(b *testing.B) {
	parser := toon.NewParser()

	content := `@specops/workflow
version: 2.0.0
id: step-test
name: Step Test

@workflow_steps

validate_input:
  name: Validate Input
  action: |
    Validate all input parameters.
    Check for required fields.
    Verify data types.
  output: validation_result
  tool_usage:
    - Glob: Search for configuration files
    - Read: Read validation rules
    - Grep: Search for patterns
  conditions:
    - input_exists: true
    - format_valid: true
  error_handling:
    - Invalid input: Stop and report
    - Missing required: Prompt user

process_data:
  name: Process Data
  action: |
    Process validated input.
    Transform data.
    Apply business rules.
  output: processed_data
  tool_usage:
    - Edit: Update configuration
    - Write: Write processed results
  depends_on:
    - validate_input
`

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(content)
		if err != nil {
			b.Fatalf("Parse() error = %v", err)
		}
	}
}

// BenchmarkParser_CommentHandling benchmarks parsing with many comments
func BenchmarkParser_CommentHandling(b *testing.B) {
	parser := toon.NewParser()

	var builder strings.Builder
	builder.WriteString("@specops/workflow\n")
	builder.WriteString("# Comment 1\n")
	builder.WriteString("version: 2.0.0\n")
	builder.WriteString("# Comment 2\n")
	builder.WriteString("id: comment-test\n")
	builder.WriteString("# Comment 3\n")
	builder.WriteString("name: Comment Test\n\n")
	builder.WriteString("@description\n")

	// Add many comment lines
	for i := 1; i <= 100; i++ {
		builder.WriteString(fmt.Sprintf("# This is comment line %d\n", i))
	}

	builder.WriteString("This is the actual description.\n")

	content := builder.String()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parser.Parse(content)
		if err != nil {
			b.Fatalf("Parse() error = %v", err)
		}
	}
}

// BenchmarkParser_ParseWorkflow_Parallel benchmarks parallel parsing
func BenchmarkParser_ParseWorkflow_Parallel(b *testing.B) {
	fixturesPath, _ := filepath.Abs("../fixtures")
	content, err := os.ReadFile(filepath.Join(fixturesPath, "sample-workflow.toon"))
	if err != nil {
		b.Fatalf("Failed to read test fixture: %v", err)
	}

	contentStr := string(content)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		parser := toon.NewParser()
		for pb.Next() {
			_, err := parser.Parse(contentStr)
			if err != nil {
				b.Fatalf("Parse() error = %v", err)
			}
		}
	})
}
