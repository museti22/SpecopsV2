# SpecOps v2 - Makefile

.PHONY: help build-template-processor process-templates validate-versions validate-templates clean

# Default target
help:
	@echo "SpecOps v2 - Available Commands:"
	@echo ""
	@echo "  make build-template-processor   Build the template processor"
	@echo "  make process-templates          Process all templates with current versions"
	@echo "  make validate-versions          Validate version consistency"
	@echo "  make validate-templates         Validate all template files"
	@echo "  make clean                      Clean build artifacts"
	@echo ""

# Build template processor
build-template-processor:
	@echo "Building template processor..."
	@go build -o bin/template-processor cmd/template-processor/main.go
	@echo "✓ Built: bin/template-processor"

# Process all templates
process-templates: build-template-processor
	@echo "Processing templates..."
	@./bin/template-processor -input-dir modules/core/templates/projects \
		-output-dir .build/templates
	@echo "✓ Templates processed to .build/templates/"

# Validate versions
validate-versions:
	@./scripts/validate-versions.sh

# Validate templates
validate-templates: build-template-processor
	@echo "Validating templates..."
	@for file in modules/core/templates/projects/*.template.md; do \
		echo "Checking $$file..."; \
		./bin/template-processor -input $$file -validate || exit 1; \
	done
	@echo "✓ All templates are valid"

# Clean build artifacts
clean:
	@echo "Cleaning..."
	@rm -rf bin/
	@rm -rf .build/
	@echo "✓ Clean complete"
