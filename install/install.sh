#!/usr/bin/env bash
# SpecOps v2 Universal Installer
# Works on Linux, macOS, Windows (Git Bash/WSL)

set -e  # Exit on error

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# Default values
PROJECT_ROOT="${PWD}"
CLAUDE_ONLY=false
CODEX_ONLY=false
FORCE=false
SKIP_CONFIG=false

# Parse arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        --project-root)
            PROJECT_ROOT="$2"
            shift 2
            ;;
        --claude-only)
            CLAUDE_ONLY=true
            shift
            ;;
        --codex-only)
            CODEX_ONLY=true
            shift
            ;;
        --force)
            FORCE=true
            shift
            ;;
        --skip-config)
            SKIP_CONFIG=true
            shift
            ;;
        --help)
            echo "SpecOps v2 Installer"
            echo ""
            echo "Usage: ./install.sh [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  --project-root PATH    Install to specific project (default: current directory)"
            echo "  --claude-only          Install only Claude Code commands"
            echo "  --codex-only           Install only GPTCodex prompts"
            echo "  --force                Overwrite existing files"
            echo "  --skip-config          Skip interactive system configuration"
            echo "  --help                 Show this help message"
            exit 0
            ;;
        *)
            echo -e "${RED}Unknown option: $1${NC}"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

# Detect SpecOps v2 location
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
SPECOPS_ROOT="$(dirname "$SCRIPT_DIR")"

echo -e "${CYAN}🚀 SpecOps v2 Installer${NC}"
echo -e "${CYAN}========================${NC}"
echo ""

# Verify SpecOps v2 installation
if [ ! -d "$SPECOPS_ROOT/modules" ]; then
    echo -e "${RED}❌ Error: SpecOps v2 not found at $SPECOPS_ROOT${NC}"
    exit 1
fi

echo -e "${GREEN}📦 SpecOps v2 found at: $SPECOPS_ROOT${NC}"
echo -e "${GREEN}🎯 Installing to project: $PROJECT_ROOT${NC}"
echo ""

# Interactive System Configuration
configure_system() {
    echo -e "${CYAN}⚙️  System Configuration${NC}"
    echo -e "${CYAN}========================${NC}"
    echo ""
    echo -e "${YELLOW}Let's configure SpecOps v2 for your preferences.${NC}"
    echo ""

    # User Name
    read -p "Your name (e.g., Wili, Juan): " USER_NAME
    USER_NAME=${USER_NAME:-"User"}

    # Skill Level
    echo ""
    echo "Select your skill level:"
    echo "  1) beginner"
    echo "  2) intermediate"
    echo "  3) advanced"
    echo "  4) expert"
    read -p "Choice [1-4] (default: 2): " skill_choice
    case ${skill_choice:-2} in
        1) SKILL_LEVEL="beginner" ;;
        2) SKILL_LEVEL="intermediate" ;;
        3) SKILL_LEVEL="advanced" ;;
        4) SKILL_LEVEL="expert" ;;
        *) SKILL_LEVEL="intermediate" ;;
    esac

    # Communication Language
    echo ""
    echo "Select your preferred AI communication language:"
    echo "  1) español"
    echo "  2) english"
    echo "  3) português"
    echo "  4) français"
    read -p "Choice [1-4] (default: 1): " comm_lang_choice
    case ${comm_lang_choice:-1} in
        1) COMM_LANG="español" ;;
        2) COMM_LANG="english" ;;
        3) COMM_LANG="português" ;;
        4) COMM_LANG="français" ;;
        *) COMM_LANG="español" ;;
    esac

    # Document Output Language
    echo ""
    echo "Select your preferred document output language:"
    echo "  1) español"
    echo "  2) english"
    echo "  3) português"
    echo "  4) français"
    read -p "Choice [1-4] (default: 1): " doc_lang_choice
    case ${doc_lang_choice:-1} in
        1) DOC_LANG="español" ;;
        2) DOC_LANG="english" ;;
        3) DOC_LANG="português" ;;
        4) DOC_LANG="français" ;;
        *) DOC_LANG="español" ;;
    esac

    # Timezone
    echo ""
    read -p "Your timezone (e.g., Europe/Madrid, America/New_York, UTC) [default: UTC]: " TIMEZONE
    TIMEZONE=${TIMEZONE:-"UTC"}

    echo ""
    echo -e "${GREEN}✅ Configuration captured!${NC}"
    echo ""

    # Create system.toon from template
    SYSTEM_SOURCE="$SCRIPT_DIR/config/system.toon"
    SYSTEM_DEST="$PROJECT_ROOT/.specops/system.toon"

    # Create .specops directory
    mkdir -p "$PROJECT_ROOT/.specops"

    # Copy template and replace placeholders
    sed -e "s/{USER_NAME}/$USER_NAME/g" \
        -e "s/{SKILL_LEVEL}/$SKILL_LEVEL/g" \
        -e "s/{COMMUNICATION_LANGUAGE}/$COMM_LANG/g" \
        -e "s/{DOCUMENT_OUTPUT_LANGUAGE}/$DOC_LANG/g" \
        -e "s/{TIMEZONE}/$TIMEZONE/g" \
        "$SYSTEM_SOURCE" > "$SYSTEM_DEST"

    echo -e "${GREEN}✅ Created .specops/system.toon with your preferences${NC}"
    echo ""
}

# Run system configuration if not skipped
if [ "$SKIP_CONFIG" = false ]; then
    SYSTEM_DEST="$PROJECT_ROOT/.specops/system.toon"
    if [ -f "$SYSTEM_DEST" ]; then
        echo -e "${YELLOW}⚠️  .specops/system.toon already exists.${NC}"
        read -p "Reconfigure? [y/N]: " reconfigure
        if [[ "$reconfigure" =~ ^[Yy]$ ]]; then
            configure_system
        else
            echo -e "${YELLOW}Skipping configuration. Edit .specops/system.toon manually if needed.${NC}"
            echo ""
        fi
    else
        configure_system
    fi
fi

# Install Claude Code commands
if [ "$CODEX_ONLY" = false ]; then
    echo -e "${YELLOW}📝 Installing Claude Code commands...${NC}"

    CLAUDE_SOURCE="$SCRIPT_DIR/claude"
    CLAUDE_DEST="$PROJECT_ROOT/.claude/commands/specops"

    if [ -d "$CLAUDE_DEST" ]; then
        if [ "$FORCE" = true ]; then
            echo -e "${YELLOW}⚠️  Removing existing Claude commands...${NC}"
            rm -rf "$CLAUDE_DEST"
        else
            echo -e "${YELLOW}⚠️  Claude commands already exist. Use --force to overwrite.${NC}"
        fi
    fi

    if [ ! -d "$CLAUDE_DEST" ] || [ "$FORCE" = true ]; then
        # Create destination directory
        mkdir -p "$CLAUDE_DEST"

        # Copy all command files
        cp -r "$CLAUDE_SOURCE/"* "$CLAUDE_DEST/"

        # Count installed files
        COMMAND_COUNT=$(find "$CLAUDE_DEST" -type f -name "*.md" | wc -l)
        echo -e "${GREEN}✅ Installed $COMMAND_COUNT Claude commands to .claude/commands/specops/${NC}"
    fi
fi

# Install GPTCodex prompts
if [ "$CLAUDE_ONLY" = false ]; then
    echo ""
    echo -e "${YELLOW}📝 Installing GPTCodex prompts...${NC}"

    CODEX_SOURCE="$SCRIPT_DIR/codex"
    CODEX_DEST="$PROJECT_ROOT/prompts"

    # Create destination directory if it doesn't exist
    mkdir -p "$CODEX_DEST"

    # Copy all prompt files
    INSTALLED_COUNT=0
    for prompt_file in "$CODEX_SOURCE"/*.md; do
        if [ -f "$prompt_file" ]; then
            filename=$(basename "$prompt_file")
            dest_file="$CODEX_DEST/$filename"

            if [ -f "$dest_file" ] && [ "$FORCE" = false ]; then
                echo -e "${YELLOW}⚠️  Skipping $filename (already exists, use --force to overwrite)${NC}"
            else
                cp "$prompt_file" "$dest_file"
                ((INSTALLED_COUNT++))
            fi
        fi
    done

    echo -e "${GREEN}✅ Installed $INSTALLED_COUNT GPTCodex prompts to prompts/${NC}"
fi

# Install .specops/config.toon
echo ""
echo -e "${YELLOW}📝 Installing SpecOps configuration...${NC}"

CONFIG_SOURCE="$SCRIPT_DIR/config/config.toon"
CONFIG_DEST="$PROJECT_ROOT/.specops/config.toon"

if [ -f "$CONFIG_DEST" ]; then
    echo -e "${YELLOW}⚠️  .specops/config.toon already exists. Skipping (edit manually if needed).${NC}"
else
    # Create .specops directory
    mkdir -p "$PROJECT_ROOT/.specops"

    # Copy config
    cp "$CONFIG_SOURCE" "$CONFIG_DEST"
    echo -e "${GREEN}✅ Installed .specops/config.toon${NC}"
fi

# Summary
echo ""
echo -e "${CYAN}========================${NC}"
echo -e "${GREEN}✨ Installation Complete!${NC}"
echo ""
echo -e "${CYAN}📚 Available Commands:${NC}"
echo ""
echo -e "${YELLOW}  Claude Code:${NC}"
echo "  - /product-brief        Create product brief"
echo "  - /architecture         Design architecture"
echo "  - /dev-story            Implement user story"
echo "  - /quality-gate         Validate quality"
echo "  - /code-review          Review code"
echo "  - /brainstorming        Creative brainstorming"
echo "  - /design-thinking      Human-centered design"
echo ""
echo -e "${YELLOW}  GPTCodex:${NC}"
echo "  - @specops-core-workflows-product-brief"
echo "  - @specops-core-workflows-architecture"
echo "  - @specops-core-workflows-dev-story"
echo "  - @specops-core-agents-go-expert"
echo "  - @specops-core-agents-svelte-expert"
echo "  - @specops-creative-workflows-brainstorming"
echo ""
echo -e "${CYAN}📖 Next Steps:${NC}"
if [ "$SKIP_CONFIG" = false ]; then
    echo "  1. Review .specops/system.toon (your preferences)"
    echo "  2. Edit .specops/config.toon with your project details"
    echo "  3. Run /product-brief (Claude) or @specops-core-workflows-product-brief (Codex)"
    echo "  4. Follow the workflow: brief → architecture → dev-story → quality-gate → review"
else
    echo "  1. Edit .specops/system.toon with your preferences (name, language, etc.)"
    echo "  2. Edit .specops/config.toon with your project details"
    echo "  3. Run /product-brief (Claude) or @specops-core-workflows-product-brief (Codex)"
    echo "  4. Follow the workflow: brief → architecture → dev-story → quality-gate → review"
fi
echo ""
echo -e "${GREEN}🎯 Happy coding with SpecOps v2!${NC}"
