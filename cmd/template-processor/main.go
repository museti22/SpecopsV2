package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"specops-v2/internal/templates"
)

const (
	defaultVersionsFile = "install/config/versions.toon"
)

func main() {
	// Command line flags
	inputFile := flag.String("input", "", "Input template file")
	outputFile := flag.String("output", "", "Output file (default: input without .template suffix)")
	inputDir := flag.String("input-dir", "", "Input directory with templates")
	outputDir := flag.String("output-dir", "", "Output directory")
	versionsFile := flag.String("versions", defaultVersionsFile, "Path to versions.toon file")
	validate := flag.Bool("validate", false, "Validate template without processing")
	listVars := flag.Bool("list-vars", false, "List all available variables")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "SpecOps v2 Template Processor\n\n")
		fmt.Fprintf(os.Stderr, "Usage:\n")
		fmt.Fprintf(os.Stderr, "  Process single file:\n")
		fmt.Fprintf(os.Stderr, "    %s -input template.md [-output output.md]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  Process directory:\n")
		fmt.Fprintf(os.Stderr, "    %s -input-dir templates/ -output-dir output/\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  Validate template:\n")
		fmt.Fprintf(os.Stderr, "    %s -input template.md -validate\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  List available variables:\n")
		fmt.Fprintf(os.Stderr, "    %s -list-vars\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	// Create processor
	processor, err := templates.NewProcessor(*versionsFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to load versions: %v\n", err)
		os.Exit(1)
	}

	// List variables mode
	if *listVars {
		fmt.Println("Available template variables:")
		fmt.Println()
		for _, varName := range processor.GetAvailableVariables() {
			fmt.Printf("  {{%s}}\n", varName)
		}
		return
	}

	// Directory processing mode
	if *inputDir != "" {
		if *outputDir == "" {
			fmt.Fprintf(os.Stderr, "Error: -output-dir is required when using -input-dir\n")
			os.Exit(1)
		}

		fmt.Printf("Processing templates in: %s\n", *inputDir)
		if err := processor.ProcessDirectory(*inputDir, *outputDir); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("\n✓ All templates processed successfully!")
		return
	}

	// Single file processing mode
	if *inputFile == "" {
		flag.Usage()
		os.Exit(1)
	}

	// Read input file
	content, err := os.ReadFile(*inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Failed to read input file: %v\n", err)
		os.Exit(1)
	}

	// Validate mode
	if *validate {
		unknownVars := processor.ValidateTemplate(string(content))
		if len(unknownVars) == 0 {
			fmt.Println("✓ Template is valid - all variables are defined")
		} else {
			fmt.Println("✗ Template has unknown variables:")
			for _, varName := range unknownVars {
				fmt.Printf("  - {{%s}}\n", varName)
			}
			os.Exit(1)
		}
		return
	}

	// Determine output file
	output := *outputFile
	if output == "" {
		// Remove .template suffix
		output = *inputFile
		output = filepath.Base(output)
		output = removeTemplateSuffix(output)
	}

	// Process file
	if err := processor.ProcessFile(*inputFile, output); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ Template processed: %s → %s\n", *inputFile, output)
}

func removeTemplateSuffix(filename string) string {
	if ext := filepath.Ext(filename); ext == ".md" || ext == ".toon" {
		base := filename[:len(filename)-len(ext)]
		if filepath.Ext(base) == ".template" {
			return base[:len(base)-9] + ext // Remove ".template"
		}
	}
	return filename
}
