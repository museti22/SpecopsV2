#!/bin/bash

# SpecOps v2 - Knowledge Base Validation Script
# Validates knowledge base entries for consistency and correctness
# Usage:
#   ./scripts/validate-knowledge-base.sh           # Validate all
#   ./scripts/validate-knowledge-base.sh --fix     # Attempt auto-fix
#   ./scripts/validate-knowledge-base.sh --ci      # CI mode (exit 1 if issues)

set -euo pipefail

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Configuration
KB_DIR="knowledge-base"
ISSUES_FOUND=0
FILES_CHECKED=0
FILES_VALID=0
FIX_MODE=false
CI_MODE=false

# Parse arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        --fix)
            FIX_MODE=true
            shift
            ;;
        --ci)
            CI_MODE=true
            shift
            ;;
        *)
            echo "Unknown option: $1"
            echo "Usage: $0 [--fix] [--ci]"
            exit 1
            ;;
    esac
done

# Print header
echo -e "${BLUE}╔════════════════════════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║      SpecOps v2 - Knowledge Base Validation Script       ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════════════════════════╝${NC}"
echo ""

# Check if knowledge-base directory exists
if [ ! -d "$KB_DIR" ]; then
    echo -e "${RED}✗ Error: $KB_DIR directory not found${NC}"
    exit 1
fi

echo -e "${GREEN}✓ Knowledge base directory found${NC}"
echo ""

# Validation functions
validate_toon_syntax() {
    local file=$1
    local errors=0

    # Check for @-sections
    if ! grep -q "^@" "$file" 2>/dev/null; then
        echo -e "  ${YELLOW}⚠${NC}  Warning: No @-sections found"
        errors=$((errors + 1))
    fi

    # Check indentation (must be 2 spaces)
    if grep -P "^\t" "$file" > /dev/null 2>&1; then
        echo -e "  ${RED}✗${NC} Error: Tabs found (use 2 spaces)"
        errors=$((errors + 1))
    fi

    # Check for trailing whitespace
    if grep -P "\s+$" "$file" > /dev/null 2>&1; then
        echo -e "  ${YELLOW}⚠${NC}  Warning: Trailing whitespace found"
        if [ "$FIX_MODE" = true ]; then
            sed -i 's/\s\+$//' "$file"
            echo -e "    ${GREEN}✓ Fixed${NC}"
        fi
    fi

    return $errors
}

validate_anti_pattern() {
    local file=$1
    local errors=0

    # Anti-patterns must have these fields
    required_fields=("pattern" "why_wrong" "correct_approach" "severity")

    for field in "${required_fields[@]}"; do
        if ! grep -q "^  $field:" "$file" 2>/dev/null; then
            echo -e "  ${RED}✗${NC} Error: Missing required field: $field"
            errors=$((errors + 1))
        fi
    done

    # Severity must be HIGH, MEDIUM, or LOW
    if grep -q "^  severity:" "$file" 2>/dev/null; then
        severity=$(grep "^  severity:" "$file" | awk '{print $2}')
        if [[ ! "$severity" =~ ^(HIGH|MEDIUM|LOW)$ ]]; then
            echo -e "  ${RED}✗${NC} Error: Invalid severity: $severity (must be HIGH, MEDIUM, or LOW)"
            errors=$((errors + 1))
        fi
    fi

    return $errors
}

validate_pattern() {
    local file=$1
    local errors=0

    # Patterns must have these fields
    required_fields=("pattern" "description" "when_to_use")

    for field in "${required_fields[@]}"; do
        if ! grep -q "^  $field:" "$file" 2>/dev/null; then
            echo -e "  ${RED}✗${NC} Error: Missing required field: $field"
            errors=$((errors + 1))
        fi
    done

    return $errors
}

validate_library() {
    local file=$1
    local errors=0

    # Libraries must have these fields
    required_fields=("name" "version" "purpose" "installation")

    for field in "${required_fields[@]}"; do
        if ! grep -q "^  $field:" "$file" 2>/dev/null; then
            echo -e "  ${RED}✗${NC} Error: Missing required field: $field"
            errors=$((errors + 1))
        fi
    done

    # Check version format
    if grep -q "^  version:" "$file" 2>/dev/null; then
        version=$(grep "^  version:" "$file" | awk '{print $2}')
        if [[ "$version" == "latest" ]] || [[ "$version" =~ \+ ]]; then
            echo -e "  ${RED}✗${NC} Error: Version cannot be 'latest' or use '+' suffix"
            errors=$((errors + 1))
        fi
    fi

    return $errors
}

# Main validation loop
echo -e "${BLUE}Scanning knowledge base files...${NC}"
echo ""

# Find all .toon files in knowledge-base
while IFS= read -r file; do
    FILES_CHECKED=$((FILES_CHECKED + 1))
    file_errors=0

    echo -e "${BLUE}Checking:${NC} $file"

    # Basic TOON syntax validation
    validate_toon_syntax "$file"
    syntax_errors=$?
    file_errors=$((file_errors + syntax_errors))

    # Type-specific validation
    if [[ "$file" == *"anti-patterns"* ]]; then
        validate_anti_pattern "$file"
        type_errors=$?
        file_errors=$((file_errors + type_errors))
    elif [[ "$file" == *"patterns"* ]]; then
        validate_pattern "$file"
        type_errors=$?
        file_errors=$((file_errors + type_errors))
    elif [[ "$file" == *"libraries"* ]]; then
        validate_library "$file"
        type_errors=$?
        file_errors=$((file_errors + type_errors))
    fi

    # Check for broken references
    if grep -q "see:" "$file" 2>/dev/null; then
        refs=$(grep "see:" "$file" | sed 's/.*see: //' | tr ',' '\n')
        while read -r ref; do
            ref=$(echo "$ref" | xargs) # trim whitespace
            if [ -n "$ref" ] && ! find "$KB_DIR" -name "$ref.toon" | grep -q .; then
                echo -e "  ${YELLOW}⚠${NC}  Warning: Referenced file not found: $ref.toon"
                file_errors=$((file_errors + 1))
            fi
        done <<< "$refs"
    fi

    if [ $file_errors -eq 0 ]; then
        echo -e "  ${GREEN}✓ Valid${NC}"
        FILES_VALID=$((FILES_VALID + 1))
    else
        ISSUES_FOUND=$((ISSUES_FOUND + file_errors))
    fi

    echo ""
done < <(find "$KB_DIR" -name "*.toon" -type f)

# Summary
echo -e "${BLUE}╔════════════════════════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║                         Summary                            ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════════════════════════╝${NC}"
echo ""
echo -e "Files checked:    ${BLUE}$FILES_CHECKED${NC}"
echo -e "Files valid:      ${GREEN}$FILES_VALID${NC}"
echo -e "Issues found:     ${YELLOW}$ISSUES_FOUND${NC}"
echo ""

# Statistics
if [ $FILES_CHECKED -gt 0 ]; then
    valid_percentage=$(( (FILES_VALID * 100) / FILES_CHECKED ))
    echo -e "Validation rate:  ${GREEN}${valid_percentage}%${NC}"
    echo ""
fi

# Exit
if [ $ISSUES_FOUND -eq 0 ]; then
    echo -e "${GREEN}✓ Knowledge base is valid!${NC}"
    exit 0
else
    if [ "$FIX_MODE" = true ]; then
        echo -e "${YELLOW}⚠ Some issues fixed, but $ISSUES_FOUND issues remain.${NC}"
        echo -e "${YELLOW}Please review and fix manually.${NC}"
    else
        echo -e "${RED}✗ Found $ISSUES_FOUND validation issues.${NC}"
        echo -e "${YELLOW}Run with --fix to attempt automatic fixes.${NC}"
    fi

    if [ "$CI_MODE" = true ]; then
        exit 1
    fi
    exit 0
fi
