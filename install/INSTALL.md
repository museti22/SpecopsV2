# SpecOps v2 - Installation Guide

**Version:** 2.0.0
**Compatible with:** Claude Code, GPTCodex
**Stack:** Go + Fiber + GORM 1.25.12 + Svelte 5 + SvelteKit + PostgreSQL

---

## 📦 What Gets Installed

SpecOps v2 installs **command loaders** that enable Claude Code and GPTCodex to execute workflows and agents defined in `.toon` files.

### Installation Structure

```
your-project/
├── .claude/
│   └── commands/
│       └── specops/              # ✅ Installed by script
│           ├── core/
│           │   ├── workflows/
│           │   └── agents/
│           ├── creative/
│           └── strategy/
│
├── prompts/
│   ├── specops-core-workflows-*.md        # ✅ Installed by script
│   ├── specops-core-agents-*.md
│   ├── specops-creative-workflows-*.md
│   └── specops-strategy-workflows-*.md
│
├── .specops/
│   ├── system.toon              # ✅ Your preferences (interactive)
│   └── config.toon              # ✅ Project config (manual)
│
└── specops-v2/                  # Source (reference, not copied)
    ├── modules/
    │   ├── core/
    │   ├── creative/
    │   └── strategy/
    ├── install/
    │   ├── claude/              # Source for Claude commands
    │   ├── codex/               # Source for Codex prompts
    │   ├── config/              # Configuration templates
    │   ├── install.sh           # Bash installer (universal)
    │   └── install.ps1          # PowerShell installer (Windows)
```

---

## 🚀 Installation

### Prerequisites

- **Linux/macOS:** Bash (included by default)
- **Windows:** PowerShell or Git Bash/WSL
- Claude Code or GPTCodex installed
- Project directory initialized

### Step 1: Clone or Copy SpecOps v2

```powershell
# Option A: Place specops-v2 inside your project
cd your-project
# Copy specops-v2 folder here

# Option B: Place specops-v2 in a shared location
# Then reference it when installing
```

### Step 2: Run Installer

The installer will prompt you for system preferences (name, language, timezone, etc.) to create `.specops/system.toon`.

**Linux/macOS/Git Bash (Bash):**

```bash
# Install everything (Claude Code + GPTCodex) with interactive config
./specops-v2/install/install.sh

# Install only Claude Code commands
./specops-v2/install/install.sh --claude-only

# Install only GPTCodex prompts
./specops-v2/install/install.sh --codex-only

# Force overwrite existing files
./specops-v2/install/install.sh --force

# Skip interactive configuration
./specops-v2/install/install.sh --skip-config

# Specify project root
./specops-v2/install/install.sh --project-root /path/to/project
```

**Windows (PowerShell):**

```powershell
# Install everything (Claude Code + GPTCodex) with interactive config
.\specops-v2\install\install.ps1

# Install only Claude Code commands
.\specops-v2\install\install.ps1 -ClaudeOnly

# Install only GPTCodex prompts
.\specops-v2\install\install.ps1 -CodexOnly

# Force overwrite existing files
.\specops-v2\install\install.ps1 -Force

# Skip interactive configuration
.\specops-v2\install\install.ps1 -SkipConfig

# Specify project root
.\specops-v2\install\install.ps1 -ProjectRoot "C:\your-project"
```

### Step 3: Review Configuration

The installer creates two configuration files:

**1. `.specops/system.toon`** - Your personal preferences (created interactively):

```toon
@user
name: Wili
skill_level: advanced
communication_language: español
document_output_language: español
timezone: Europe/Madrid

@preferences
verbose_output: true
interactive_mode: true
auto_fix: true
emoji_in_output: true

@ai_settings
model: claude-sonnet-4
temperature: 0.7
max_context: 200000
```

**2. `.specops/config.toon`** - Project-specific configuration (edit manually):



```toon
@project_info
project_name: MyAwesomeApp
project_type: web_app
repository: https://github.com/yourname/myapp

@enabled_modules
- core          # Required: Core workflows and agents
- creative      # Optional: Brainstorming, storytelling
- strategy      # Optional: Design thinking

@stack
backend:
  language: go
  version: 1.21+
  framework: fiber
  orm: gorm
  database: postgresql

frontend:
  framework: svelte
  version: 5
  meta_framework: sveltekit
  css: tailwind
```

---

## 🎯 Usage

### Claude Code

In Claude Code, use **slash commands**:

```bash
# Core workflows
/product-brief        # Create product brief
/architecture         # Design architecture
/dev-story            # Implement user story
/quality-gate         # Validate code quality
/code-review          # Review code before merge

# Creative workflows
/brainstorming        # Facilitate brainstorming session
/storytelling         # Craft compelling narrative

# Strategy workflows
/design-thinking      # Human-centered design process

# Agents
/go-expert            # Activate Go backend expert
/svelte-expert        # Activate Svelte frontend expert
/postgres-expert      # Activate PostgreSQL database expert
/arch-enforcer        # Activate architecture enforcer
```

### GPTCodex

In GPTCodex, use **@ mentions**:

```bash
# Core workflows
@specops-core-workflows-product-brief
@specops-core-workflows-architecture
@specops-core-workflows-dev-story
@specops-core-workflows-quality-gate
@specops-core-workflows-code-review

# Creative workflows
@specops-creative-workflows-brainstorming
@specops-creative-workflows-storytelling

# Strategy workflows
@specops-strategy-workflows-design-thinking

# Agents
@specops-core-agents-go-expert
@specops-core-agents-svelte-expert
@specops-core-agents-postgres-expert
@specops-core-agents-arch-enforcer
```

---

## 📚 Typical Workflows

### Workflow 1: New Project from Scratch

```
1. /product-brief (or @specops-core-workflows-product-brief)
   → Define vision, features, users, metrics
   → Output: product-brief.md

2. /architecture
   → Design Clean Architecture (4 layers)
   → Output: architecture.md, ERD diagrams, API specs

3. /dev-story (repeat for each feature)
   → Implement feature (backend + frontend + tests)
   → Output: Working code with tests

4. /quality-gate
   → Validate quality (tests, architecture, security)
   → Output: quality-report.md with score

5. /code-review
   → Expert review before merge
   → Output: code-review-report.md with approval
```

### Workflow 2: Innovation Project (UX-First)

```
1. /design-thinking
   → User research → Problem statement → Prototype → Test
   → Output: Validated problem and solution

2. /product-brief
   → Document validated solution
   → Output: product-brief.md

3. /architecture → /dev-story → /quality-gate → /code-review
   → Standard development workflow
```

### Workflow 3: Creative Exploration

```
1. /brainstorming
   → Generate 50+ ideas using SCAMPER, Mind Map, etc.
   → Output: Top 5 refined ideas

2. /storytelling
   → Craft compelling pitch for best idea
   → Output: Story for investors/users

3. /product-brief → /architecture → ...
   → Standard development workflow
```

---

## 🏛️ Modules Overview

### Core Module (Required)

**Workflows:**
- `product-brief` - Create product brief
- `architecture` - Design Clean Architecture
- `dev-story` - Implement features
- `quality-gate` - Validate quality
- `code-review` - Review before merge

**Agents:**
- `go-expert` 🐹 - Go + Fiber + GORM 1.25.12 expert
- `svelte-expert` 🎨 - Svelte 5 + SvelteKit expert
- `postgres-expert` 🐘 - PostgreSQL + GORM 1.25.12 expert
- `arch-enforcer` 🛡️ - Clean Architecture enforcer

---

### Creative Module (Optional)

**Workflows:**
- `brainstorming` - Facilitated brainstorming (SCAMPER, Mind Map, Six Thinking Hats)
- `storytelling` - Craft narratives (Hero's Journey, Problem-Solution-Benefit)

**Agents:**
- `brainstorming-coach` 💡 - Creative facilitation expert
- `storyteller` 📖 - Narrative expert
- `creative-problem-solver` 🧩 - Problem-solving frameworks (5 Whys, TRIZ)

---

### Strategy Module (Optional)

**Workflows:**
- `design-thinking` - Human-centered design (Empathize → Define → Ideate → Prototype → Test)

**Agents:**
- `design-thinking-coach` 🎨 - IDEO methodology expert

---

## 🔧 Configuration Options

### .specops/config.toon

```toon
@enabled_modules
- core          # Required
- creative      # Optional (enable for brainstorming, storytelling)
- strategy      # Optional (enable for design thinking)

@quality_standards
min_score: 85                    # Minimum quality score to pass
strict_mode: true                # Strict architecture validation
auto_fix_enabled: true           # Auto-fix linting issues
block_on_critical: true          # Block merge on critical issues

coverage_thresholds:
  backend: 80                    # Minimum backend test coverage
  frontend: 70                   # Minimum frontend test coverage
  overall: 75                    # Minimum overall coverage

@paths
specops_core: ./specops-v2
modules: ./specops-v2/modules
core_module: ./specops-v2/modules/core
creative_module: ./specops-v2/modules/creative
strategy_module: ./specops-v2/modules/strategy

@user_preferences
communication_language: español  # español | english
```

---

## 🆘 Troubleshooting

### Commands Not Found

**Claude Code:**
- Check that `.claude/commands/specops/` exists
- Re-run installer with `-Force`
- Restart Claude Code

**GPTCodex:**
- Check that `prompts/specops-*.md` files exist
- Re-run installer with `-Force`

### TOON Files Not Loading

Error: `LOAD the FULL workflow file from @specops-v2/modules/...`

**Solution:**
- Ensure `specops-v2/` is in your project root
- Or update paths in `.specops/config.toon`
- Check that `.toon` files exist in `specops-v2/modules/`

### Workflows Not Executing

**Solution:**
- Read the command/prompt file - it's a LOADER
- The loader will READ the `.toon` file and execute it
- If `.toon` file is missing, workflow cannot execute

---

## 📖 Additional Resources

- **Core Module:** `specops-v2/modules/core/README.md`
- **Creative Module:** `specops-v2/modules/creative/README.md`
- **Strategy Module:** `specops-v2/modules/strategy/README.md`
- **Module Overview:** `specops-v2/modules/README.toon`
- **Architecture Reorganization:** `specops-v2/MODULAR-REORGANIZATION.md`

---

## 🎓 Learning Path

### Beginner

1. Run `/product-brief` to create your first product brief
2. Run `/architecture` to design the system
3. Study the generated `architecture.md`

### Intermediate

1. Run `/dev-story` to implement your first feature
2. Run `/quality-gate` to validate quality
3. Run `/code-review` to get expert feedback

### Advanced

1. Combine modules: `/design-thinking` → `/brainstorming` → `/product-brief`
2. Activate agents directly: `/go-expert`, `/arch-enforcer`
3. Customize `.specops/config.toon` for your project

---

## ✨ What Makes SpecOps v2 Special

### 1. TOON Format (Token-Optimized)
- 30-40% fewer tokens than YAML/XML
- AI-friendly structured format
- Easy to read and write

### 2. Modular Architecture
- Core, Creative, Strategy modules
- Enable/disable per project
- Easy to extend with custom modules

### 3. Clean Architecture Enforcement
- `arch-enforcer` agent validates compliance
- 4-layer architecture (domain → app → infra → presentation)
- SOLID principles built-in

### 4. Expert Agents
- Stack-specific expertise (Go, Svelte, PostgreSQL)
- 10+ years simulated experience
- Best practices enforcement

### 5. Cross-IDE Compatible
- Works with Claude Code (slash commands)
- Works with GPTCodex (@ mentions)
- Same workflows, different interfaces

---

**Version:** 2.0.0
**Created:** 2025-11-18
**Maintained by:** SpecOps Team

Happy coding! 🚀
