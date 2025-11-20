#!/usr/bin/env bash
# SpecOps v2 Template Processor
# Processes .template files replacing {{PLACEHOLDERS}} with actual versions from versions.toon

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m'

# Get script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SPECOPS_ROOT="$(dirname "$SCRIPT_DIR")"

# Default values
VERSIONS_FILE="$SPECOPS_ROOT/install/config/versions.toon"
TEMPLATE_DIR="$SPECOPS_ROOT/modules/core/templates"
OUTPUT_DIR=""
DRY_RUN=false
VERBOSE=false

# Version variables (loaded from versions.toon)
declare -A VERSIONS

# Parse arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        --versions-file)
            VERSIONS_FILE="$2"
            shift 2
            ;;
        --template-dir)
            TEMPLATE_DIR="$2"
            shift 2
            ;;
        --output-dir)
            OUTPUT_DIR="$2"
            shift 2
            ;;
        --dry-run)
            DRY_RUN=true
            shift
            ;;
        --verbose)
            VERBOSE=true
            shift
            ;;
        --help)
            echo "SpecOps v2 Template Processor"
            echo ""
            echo "Usage: ./template-processor.sh [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  --versions-file PATH    Path to versions.toon (default: install/config/versions.toon)"
            echo "  --template-dir PATH     Directory with .template files (default: modules/core/templates)"
            echo "  --output-dir PATH       Output directory (default: same as template)"
            echo "  --dry-run               Show what would be done without making changes"
            echo "  --verbose               Show detailed processing information"
            echo "  --help                  Show this help message"
            exit 0
            ;;
        *)
            echo -e "${RED}Unknown option: $1${NC}"
            exit 1
            ;;
    esac
done

# Load versions from versions.toon
load_versions() {
    if [ ! -f "$VERSIONS_FILE" ]; then
        echo -e "${RED}❌ versions.toon not found at $VERSIONS_FILE${NC}"
        exit 1
    fi

    echo -e "${CYAN}📚 Loading versions from $VERSIONS_FILE${NC}"

    # Parse @template_placeholders section
    in_placeholders_section=false
    while IFS= read -r line; do
        # Detect section start
        if [[ "$line" == "@template_placeholders" ]]; then
            in_placeholders_section=true
            continue
        fi

        # Detect section end (next @ annotation or empty line)
        if [[ "$line" =~ ^@ ]] && [[ "$line" != "@template_placeholders" ]] && [ "$in_placeholders_section" = true ]; then
            break
        fi

        # Parse key: value pairs in section
        if [ "$in_placeholders_section" = true ] && [[ "$line" =~ ^([A-Z_]+):[[:space:]]*\"(.+)\" ]]; then
            key="${BASH_REMATCH[1]}"
            value="${BASH_REMATCH[2]}"
            VERSIONS[$key]="$value"
            [ "$VERBOSE" = true ] && echo -e "  ${GREEN}✓${NC} $key = $value"
        fi
    done < "$VERSIONS_FILE"

    echo -e "${GREEN}✅ Loaded ${#VERSIONS[@]} version variables${NC}"
    echo ""
}

# Process a template file
process_template() {
    local template_file="$1"
    local output_file="${template_file%.template}"

    if [ -n "$OUTPUT_DIR" ]; then
        local basename="$(basename "$output_file")"
        output_file="$OUTPUT_DIR/$basename"
    fi

    if [ "$VERBOSE" = true ]; then
        echo -e "${CYAN}Processing:${NC} $template_file"
        echo -e "${CYAN}Output to:${NC} $output_file"
    else
        echo -e "${CYAN}Processing:${NC} $(basename "$template_file")"
    fi

    # Read template content
    local content
    content=$(<"$template_file")

    # Replace all {{PLACEHOLDER}} with actual values
    for key in "${!VERSIONS[@]}"; do
        local value="${VERSIONS[$key]}"
        content="${content//\{\{$key\}\}/$value}"

        if [ "$VERBOSE" = true ]; then
            # Count occurrences
            local count=$(grep -o "{{$key}}" "$template_file" | wc -l || echo "0")
            if [ "$count" -gt 0 ]; then
                echo -e "  ${GREEN}✓${NC} Replaced {{$key}} ($count occurrences) → $value"
            fi
        fi
    done

    # Check for unreplaced placeholders
    local unreplaced=$(echo "$content" | grep -o "{{[A-Z_]*}}" || true)
    if [ -n "$unreplaced" ]; then
        echo -e "  ${YELLOW}⚠️  Warning: Unreplaced placeholders found:${NC}"
        echo "$unreplaced" | sort -u | while read -r placeholder; do
            echo -e "    ${YELLOW}- $placeholder${NC}"
        done
    fi

    # Write output
    if [ "$DRY_RUN" = true ]; then
        echo -e "  ${YELLOW}[DRY RUN]${NC} Would write to: $output_file"
    else
        # Create output directory if needed
        mkdir -p "$(dirname "$output_file")"
        echo "$content" > "$output_file"
        echo -e "  ${GREEN}✅ Written to:${NC} $output_file"
    fi

    echo ""
}

# Main
echo -e "${CYAN}🚀 SpecOps v2 Template Processor${NC}"
echo -e "${CYAN}================================${NC}"
echo ""

# Load versions
load_versions

# Find all .template files
echo -e "${CYAN}🔍 Searching for .template files in $TEMPLATE_DIR${NC}"
echo ""

template_files=$(find "$TEMPLATE_DIR" -name "*.template" -type f 2>/dev/null || true)
template_count=$(echo "$template_files" | grep -c . || echo "0")

if [ "$template_count" -eq 0 ]; then
    echo -e "${YELLOW}⚠️  No .template files found${NC}"
    exit 0
fi

echo -e "${GREEN}Found $template_count template files${NC}"
echo ""

# Process each template
for template_file in $template_files; do
    process_template "$template_file"
done

# Summary
echo -e "${CYAN}================================${NC}"
if [ "$DRY_RUN" = true ]; then
    echo -e "${GREEN}✨ Dry run complete! No files were modified.${NC}"
else
    echo -e "${GREEN}✨ Template processing complete!${NC}"
fi
echo ""
echo -e "${CYAN}Processed $template_count files${NC}"
