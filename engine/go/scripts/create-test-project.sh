#!/bin/bash
#
# create-test-project.sh
# Crea un proyecto de prueba para probar el CLI de SpecOps v2
#
# Uso: ./scripts/create-test-project.sh [nombre-del-proyecto]
#

set -e

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# Default project name
PROJECT_NAME="${1:-test-project}"
PROJECT_DIR="B:/EONEXUS/EOWORK/${PROJECT_NAME}"
SPECOPS_ROOT="B:/EONEXUS/EOWORK/specops-v2"

echo -e "${CYAN}┌─────────────────────────────────────────────────────┐${NC}"
echo -e "${CYAN}│ SpecOps v2 - Create Test Project                   │${NC}"
echo -e "${CYAN}└─────────────────────────────────────────────────────┘${NC}"
echo ""

# Check if project already exists
if [ -d "$PROJECT_DIR" ]; then
    echo -e "${RED}❌ Error: Project directory already exists: ${PROJECT_DIR}${NC}"
    echo -e "${YELLOW}💡 Use a different name or delete the existing directory${NC}"
    exit 1
fi

# Step 1: Create project directory
echo -e "${BLUE}📁 Creating project directory...${NC}"
mkdir -p "$PROJECT_DIR"
cd "$PROJECT_DIR"
echo -e "${GREEN}✓ Created: ${PROJECT_DIR}${NC}"
echo ""

# Step 2: Initialize git
echo -e "${BLUE}🔧 Initializing git repository...${NC}"
git init > /dev/null 2>&1
echo -e "${GREEN}✓ Git initialized${NC}"
echo ""

# Step 3: Create project structure
echo -e "${BLUE}📂 Creating project structure...${NC}"
mkdir -p backend frontend stories/epic-001 docs
echo "# ${PROJECT_NAME}" > README.md
echo "Test project for SpecOps v2 CLI" >> README.md
echo -e "${GREEN}✓ Structure created${NC}"
echo ""

# Step 4: Create .specops directory and config
echo -e "${BLUE}⚙️  Creating SpecOps configuration...${NC}"
mkdir -p .specops

cat > .specops/config.json <<EOF
{
  "specops_root": "${SPECOPS_ROOT}",
  "default_workflow": "dev-story",
  "project": {
    "name": "${PROJECT_NAME}",
    "type": "fullstack",
    "stack": {
      "backend": "go",
      "frontend": "svelte",
      "database": "postgresql"
    }
  },
  "preferences": {
    "auto_validate": true,
    "checkpoint_interval": "5m"
  }
}
EOF

echo -e "${GREEN}✓ Configuration created: .specops/config.json${NC}"
echo ""

# Step 5: Create a sample user story
echo -e "${BLUE}📝 Creating sample user story...${NC}"

cat > stories/epic-001/story-001.md <<'EOF'
# Story 001: Setup Backend Structure

## Description
Create basic backend structure with Go + Fiber + Clean Architecture

## Acceptance Criteria
- [ ] Domain layer created (entities, interfaces)
- [ ] Application layer created (use cases, services)
- [ ] Infrastructure layer created (repositories, external services)
- [ ] Presentation layer created (HTTP handlers, middleware)
- [ ] main.go entry point with dependency injection
- [ ] Project compiles successfully

## Technical Details
**Stack:**
- Go 1.25.4
- Fiber 3.0.0-beta.3
- GORM 1.25.12
- PostgreSQL 17.2

**Architecture:**
Clean Architecture with 4 layers:
1. Domain - Business logic, entities, interfaces
2. Application - Use cases, orchestration
3. Infrastructure - Database, external APIs, file I/O
4. Presentation - HTTP handlers, CLI, gRPC

## Story Points
3

## Priority
HIGH

## Dependencies
None (first story)

## Notes
This is a foundational story. All future stories will build on this structure.
EOF

echo -e "${GREEN}✓ Sample story created: stories/epic-001/story-001.md${NC}"
echo ""

# Step 6: Create initial workflow state (optional)
echo -e "${BLUE}🔄 Creating workflow state...${NC}"

cat > .specops/state.json <<EOF
{
  "workflow_id": "dev-story",
  "current_step": 0,
  "story_path": "stories/epic-001/story-001.md",
  "started_at": "$(date -u +"%Y-%m-%dT%H:%M:%SZ")",
  "last_updated": "$(date -u +"%Y-%m-%dT%H:%M:%SZ")",
  "completed_steps": [],
  "pending_steps": [
    "load_story",
    "consult_experts",
    "generate_plan",
    "implement_backend",
    "implement_frontend",
    "implement_database",
    "write_tests",
    "quality_gate",
    "e2e_verification",
    "update_context"
  ],
  "metadata": {
    "epic": "epic-001",
    "story": "story-001",
    "estimated_points": 3
  }
}
EOF

echo -e "${GREEN}✓ Workflow state created: .specops/state.json${NC}"
echo ""

# Step 7: Create .gitignore
echo -e "${BLUE}📄 Creating .gitignore...${NC}"

cat > .gitignore <<'EOF'
# SpecOps
.specops/current-step.txt
.specops/history.json
.specops/validation-report.md

# Dependencies
node_modules/
vendor/

# Build outputs
bin/
dist/
build/

# Environment
.env
.env.local
*.local

# IDE
.vscode/
.idea/
*.swp
*.swo

# OS
.DS_Store
Thumbs.db

# Logs
*.log
logs/
EOF

echo -e "${GREEN}✓ .gitignore created${NC}"
echo ""

# Step 8: Initial git commit
echo -e "${BLUE}💾 Creating initial git commit...${NC}"
git add .
git commit -m "Initial commit - SpecOps v2 test project

- Project structure created
- SpecOps configuration initialized
- Sample user story added (epic-001/story-001)
- Workflow state initialized

Generated with SpecOps v2 CLI" > /dev/null 2>&1
echo -e "${GREEN}✓ Initial commit created${NC}"
echo ""

# Success summary
echo -e "${CYAN}┌─────────────────────────────────────────────────────┐${NC}"
echo -e "${CYAN}│ ✅ Project Created Successfully!                    │${NC}"
echo -e "${CYAN}└─────────────────────────────────────────────────────┘${NC}"
echo ""

echo -e "${GREEN}Project:${NC} ${PROJECT_NAME}"
echo -e "${GREEN}Location:${NC} ${PROJECT_DIR}"
echo ""

echo -e "${YELLOW}📁 Project Structure:${NC}"
echo "   .specops/          → SpecOps configuration and state"
echo "   stories/epic-001/  → Sample user story"
echo "   backend/           → Backend code (Go + Fiber)"
echo "   frontend/          → Frontend code (Svelte + SvelteKit)"
echo "   .git/              → Git repository"
echo ""

echo -e "${YELLOW}🚀 Next Steps:${NC}"
echo ""
echo "1. Navigate to project:"
echo -e "   ${BLUE}cd ${PROJECT_DIR}${NC}"
echo ""
echo "2. Set SPECOPS_ROOT (if not already set):"
echo -e "   ${BLUE}export SPECOPS_ROOT=\"${SPECOPS_ROOT}\"${NC}"
echo ""
echo "3. Create alias for CLI (optional):"
echo -e "   ${BLUE}alias specops=\"${SPECOPS_ROOT}/engine/go/bin/specops.exe\"${NC}"
echo ""
echo "4. Verify configuration:"
echo -e "   ${BLUE}specops context${NC}"
echo ""
echo "5. Validate setup:"
echo -e "   ${BLUE}specops validate${NC}"
echo ""
echo "6. View available workflows:"
echo -e "   ${BLUE}specops workflow list${NC}"
echo ""
echo "7. Get next workflow step:"
echo -e "   ${BLUE}specops next${NC}"
echo ""

echo -e "${CYAN}📚 Documentation:${NC}"
echo "   - TUTORIAL-FIRST-PROJECT.md  → Complete tutorial"
echo "   - CLI-READY.md               → CLI command reference"
echo "   - QUICK-REFERENCE.md         → Quick reference guide"
echo ""

echo -e "${GREEN}✨ Happy coding with SpecOps v2! ✨${NC}"
