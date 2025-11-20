#!/bin/bash

# SpecOps v2 - Version Validation Script
# Validates that all version references match install/config/versions.toon
# Usage:
#   ./scripts/validate-versions.sh           # Validate only
#   ./scripts/validate-versions.sh --fix     # Validate and fix
#   ./scripts/validate-versions.sh --ci      # CI mode (exit 1 if issues found)

set -euo pipefail

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
VERSIONS_FILE="install/config/versions.toon"
SEARCH_PATTERNS=("*.md" "*.toon" "*.yaml" "*.yml")
EXCLUDE_DIRS=(".git" "node_modules" "vendor" "dist" "build")
EXCLUDE_FILES=("CLAUDE.md" "VERSION-CORRECTIONS-REPORT.md" "IMPROVEMENTS-REPORT.md")

# Modes
MODE="validate"
CI_MODE=false
FIX_MODE=false

# Statistics
ISSUES_FOUND=0
FILES_CHECKED=0
FILES_FIXED=0

# Parse arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        --fix)
            FIX_MODE=true
            MODE="fix"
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
echo -e "${BLUE}║         SpecOps v2 - Version Validation Script           ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════════════════════════╝${NC}"
echo ""
echo -e "Mode: ${YELLOW}${MODE}${NC}"
echo ""

# Check if versions.toon exists
if [ ! -f "$VERSIONS_FILE" ]; then
    echo -e "${RED}✗ Error: $VERSIONS_FILE not found${NC}"
    exit 1
fi

echo -e "${GREEN}✓ Loading version definitions from $VERSIONS_FILE${NC}"
echo ""

# Parse versions from TOON file
# Extract Go version
GO_VERSION=$(grep -A 2 "go:" "$VERSIONS_FILE" | grep "version:" | head -1 | awk '{print $2}')
# Extract Node version
NODE_VERSION=$(grep -A 3 "node:" "$VERSIONS_FILE" | grep "version:" | head -1 | awk '{print $2}')
# Extract PostgreSQL version
POSTGRES_VERSION=$(grep -A 3 "postgresql:" "$VERSIONS_FILE" | grep "version:" | head -1 | awk '{print $2}')
# Extract Fiber version
FIBER_VERSION=$(grep -A 2 "fiber:" "$VERSIONS_FILE" | grep "version:" | head -1 | awk '{print $2}')
# Extract GORM version
GORM_VERSION=$(grep -A 2 "gorm:" "$VERSIONS_FILE" | grep "version:" | head -1 | awk '{print $2}')
# Extract Svelte version
SVELTE_VERSION=$(grep -A 2 "svelte:" "$VERSIONS_FILE" | grep "version:" | head -1 | awk '{print $2}')
# Extract SvelteKit version
SVELTEKIT_VERSION=$(grep -A 2 "sveltekit:" "$VERSIONS_FILE" | grep "version:" | head -1 | awk '{print $2}')

# Display official versions
echo -e "${BLUE}Official Versions:${NC}"
echo -e "  ${GREEN}Go:${NC}         $GO_VERSION"
echo -e "  ${GREEN}Node.js:${NC}    $NODE_VERSION"
echo -e "  ${GREEN}PostgreSQL:${NC} $POSTGRES_VERSION"
echo -e "  ${GREEN}Fiber:${NC}      $FIBER_VERSION"
echo -e "  ${GREEN}GORM:${NC}       $GORM_VERSION"
echo -e "  ${GREEN}Svelte:${NC}     $SVELTE_VERSION"
echo -e "  ${GREEN}SvelteKit:${NC}  $SVELTEKIT_VERSION"
echo ""

# Build exclude arguments for find
EXCLUDE_ARGS=""
for dir in "${EXCLUDE_DIRS[@]}"; do
    EXCLUDE_ARGS="$EXCLUDE_ARGS -path '*/$dir' -prune -o"
done

# Function to check if file should be excluded
should_exclude_file() {
    local file=$1
    local basename=$(basename "$file")

    for excluded in "${EXCLUDE_FILES[@]}"; do
        if [[ "$basename" == "$excluded" ]]; then
            return 0
        fi
    done
    return 1
}

# Function to check versions in a file
check_file() {
    local file=$1
    local issues=0
    local file_issues=""

    # Skip excluded files
    if should_exclude_file "$file"; then
        return 0
    fi

    FILES_CHECKED=$((FILES_CHECKED + 1))

    # Check for outdated Go versions
    if grep -qE "Go (1\.(21|22|23|24)(\+)?)" "$file" 2>/dev/null; then
        issues=$((issues + 1))
        file_issues="${file_issues}\n  ${RED}✗${NC} Found outdated Go version (should be $GO_VERSION)"
    fi

    # Check for outdated Node.js versions
    if grep -qE "Node\.js (20|22)(\+|\.10)?" "$file" 2>/dev/null; then
        issues=$((issues + 1))
        file_issues="${file_issues}\n  ${RED}✗${NC} Found outdated Node.js version (should be $NODE_VERSION)"
    fi

    # Check for outdated PostgreSQL versions
    if grep -qE "PostgreSQL (14|15|16)(\+)?" "$file" 2>/dev/null; then
        issues=$((issues + 1))
        file_issues="${file_issues}\n  ${RED}✗${NC} Found outdated PostgreSQL version (should be $POSTGRES_VERSION)"
    fi

    # Check for outdated Fiber versions
    if grep -qE "Fiber v2[^.]" "$file" 2>/dev/null; then
        issues=$((issues + 1))
        file_issues="${file_issues}\n  ${RED}✗${NC} Found outdated Fiber version (should be $FIBER_VERSION)"
    fi

    # Check for GORM without version
    if grep -qE "GORM[^v]" "$file" 2>/dev/null && ! grep -qE "GORM $GORM_VERSION" "$file" 2>/dev/null; then
        # Only flag if GORM is mentioned but version is missing or wrong
        if grep -qE "\+ GORM([^v]|$)" "$file" 2>/dev/null; then
            issues=$((issues + 1))
            file_issues="${file_issues}\n  ${YELLOW}⚠${NC}  Found GORM without version (should be $GORM_VERSION)"
        fi
    fi

    # Check for generic Svelte versions
    if grep -qE "Svelte 5[^.]" "$file" 2>/dev/null && ! grep -qE "Svelte $SVELTE_VERSION" "$file" 2>/dev/null; then
        issues=$((issues + 1))
        file_issues="${file_issues}\n  ${YELLOW}⚠${NC}  Found generic Svelte version (should be $SVELTE_VERSION)"
    fi

    # Check for generic SvelteKit versions
    if grep -qE "SvelteKit 2(\\.x)?" "$file" 2>/dev/null && ! grep -qE "SvelteKit $SVELTEKIT_VERSION" "$file" 2>/dev/null; then
        issues=$((issues + 1))
        file_issues="${file_issues}\n  ${YELLOW}⚠${NC}  Found generic SvelteKit version (should be $SVELTEKIT_VERSION)"
    fi

    if [ $issues -gt 0 ]; then
        ISSUES_FOUND=$((ISSUES_FOUND + issues))
        echo -e "${YELLOW}$file${NC}$file_issues"

        if [ "$FIX_MODE" = true ]; then
            fix_file "$file"
        fi
    fi
}

# Function to fix versions in a file
fix_file() {
    local file=$1
    local backup="${file}.bak"

    # Create backup
    cp "$file" "$backup"

    # Fix Go versions
    sed -i "s/Go 1\.21+/Go $GO_VERSION/g" "$file"
    sed -i "s/Go 1\.22+/Go $GO_VERSION/g" "$file"
    sed -i "s/Go 1\.23+/Go $GO_VERSION/g" "$file"
    sed -i "s/Go 1\.24+/Go $GO_VERSION/g" "$file"
    sed -i "s/Go 1\.21[^.]/Go $GO_VERSION/g" "$file"
    sed -i "s/Go 1\.22[^.]/Go $GO_VERSION/g" "$file"

    # Fix Node.js versions
    sed -i "s/Node\.js 20+/Node.js $NODE_VERSION/g" "$file"
    sed -i "s/Node\.js 22+/Node.js $NODE_VERSION/g" "$file"
    sed -i "s/Node\.js v20\.10/Node.js v$NODE_VERSION/g" "$file"

    # Fix PostgreSQL versions
    sed -i "s/PostgreSQL 14+/PostgreSQL $POSTGRES_VERSION/g" "$file"
    sed -i "s/PostgreSQL 15+/PostgreSQL $POSTGRES_VERSION/g" "$file"
    sed -i "s/PostgreSQL 16+/PostgreSQL $POSTGRES_VERSION/g" "$file"
    sed -i "s/PostgreSQL 14[^.]/PostgreSQL $POSTGRES_VERSION/g" "$file"
    sed -i "s/PostgreSQL 15[^.]/PostgreSQL $POSTGRES_VERSION/g" "$file"
    sed -i "s/PostgreSQL 16[^.]/PostgreSQL $POSTGRES_VERSION/g" "$file"

    # Fix Fiber versions
    sed -i "s/Fiber v2 /Fiber $FIBER_VERSION /g" "$file"
    sed -i "s/Fiber v2\$/Fiber $FIBER_VERSION/g" "$file"

    # Fix GORM (add version where missing)
    sed -i "s/+ GORM /+ GORM $GORM_VERSION /g" "$file"
    sed -i "s/+ GORM\$/+ GORM $GORM_VERSION/g" "$file"

    # Check if file was actually modified
    if ! diff -q "$file" "$backup" > /dev/null 2>&1; then
        FILES_FIXED=$((FILES_FIXED + 1))
        echo -e "  ${GREEN}✓ Fixed${NC}"
        rm "$backup"
    else
        # No changes, restore backup
        mv "$backup" "$file"
    fi
}

# Scan all files
echo -e "${BLUE}Scanning files...${NC}"
echo ""

# Find all matching files
while IFS= read -r file; do
    check_file "$file"
done < <(find . $EXCLUDE_ARGS -type f \( -name "*.md" -o -name "*.toon" -o -name "*.yaml" -o -name "*.yml" \) -print)

# Print summary
echo ""
echo -e "${BLUE}╔════════════════════════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║                         Summary                            ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════════════════════════╝${NC}"
echo ""
echo -e "Files checked:    ${BLUE}$FILES_CHECKED${NC}"
echo -e "Issues found:     ${YELLOW}$ISSUES_FOUND${NC}"

if [ "$FIX_MODE" = true ]; then
    echo -e "Files fixed:      ${GREEN}$FILES_FIXED${NC}"
fi

echo ""

# Exit with appropriate code
if [ $ISSUES_FOUND -eq 0 ]; then
    echo -e "${GREEN}✓ All versions are consistent!${NC}"
    exit 0
else
    if [ "$FIX_MODE" = true ]; then
        echo -e "${YELLOW}⚠ Fixed $FILES_FIXED files. Please review changes.${NC}"
        exit 0
    else
        echo -e "${RED}✗ Found $ISSUES_FOUND version inconsistencies.${NC}"
        echo -e "${YELLOW}Run with --fix to automatically correct them.${NC}"

        if [ "$CI_MODE" = true ]; then
            exit 1
        fi
        exit 0
    fi
fi
