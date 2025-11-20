---
description: 'Validate development environment prerequisites (Docker, Git, Node, Go) with installation guidance'
---

IT IS CRITICAL THAT YOU FOLLOW THESE STEPS:

<steps CRITICAL="TRUE">
1. LOAD the FULL workflow file from @specops-v2/modules/core/workflows/prerequisites-validator.toon
2. READ its entire contents - this contains the complete workflow definition in TOON format
3. PARSE the TOON format sections (@workflow_steps, @outputs, @validation_rules)
4. EXECUTE the workflow following these rules:
   a. DETECT operating system (Windows, Mac, Linux, WSL)
   b. CHECK Docker Desktop (version, running status)
   c. CHECK Git (version >= 2.30)
   d. CHECK Node.js (version 24.11.1 LTS)
   e. CHECK Go (version 1.25.4)
   f. CHECK PostgreSQL client (optional)
   g. GENERATE validation report
   h. PROVIDE installation instructions for missing tools
   i. RECOMMEND fixes for version mismatches
5. CONSULT devops-expert agent for installation guidance
6. OUTPUT: Pass/Fail status with detailed recommendations
</steps>

## Workflow Execution Context

This is a **SpecOps v2 Core Workflow** for validating development prerequisites.

**Checks Performed:**

| Tool | Required Version | Check Method |
|------|------------------|--------------|
| **Docker** | Latest | `docker --version` + daemon status |
| **Git** | >= 2.30 | `git --version` |
| **Node.js** | 24.11.1 LTS | `node --version` |
| **npm** | 10.9.2 | `npm --version` |
| **Go** | 1.25.4 | `go version` |
| **PostgreSQL** | (optional) | `psql --version` |

**OS Detection:**
- Windows (native)
- Windows Subsystem for Linux (WSL)
- macOS (Intel/Apple Silicon)
- Linux (Debian/Ubuntu, RHEL/CentOS, Arch)

**Docker Checks:**
- Docker daemon running
- Docker Compose available
- Sufficient disk space (>10GB free)
- Memory allocation (>4GB recommended)

**Validation Report:**
```
✅ Docker Desktop 4.26.1 - Running
✅ Git 2.43.0 - OK
⚠️  Node.js 24.11.1.10.0 - Update to 24.11.1 recommended
❌ Go not found - Installation required
```

**Installation Guidance:**

For each missing/outdated tool, provides:
- Download URL
- Installation command (if package manager available)
- Post-install verification steps
- Platform-specific instructions

**Example Output:**
```markdown
## Prerequisites Validation Report

**Status:** ⚠️ INCOMPLETE (2 issues)

### ✅ Installed & Current
- Docker Desktop 4.26.1
- Git 2.43.0
- npm 10.9.2

### ⚠️ Needs Update
- **Node.js 24.11.1.10.0** → 24.11.1 LTS
  Download: https://nodejs.org/dist/v24.11.1/node-v24.11.1-x64.msi
  Or: nvm install 24.11.1 && nvm use 24.11.1

### ❌ Missing
- **Go 1.25.4**
  Download: https://go.dev/dl/go1.25.4.windows-amd64.msi
  Or: choco install golang --version=1.25.4

### Next Steps
1. Install missing tools
2. Update outdated versions
3. Re-run `/prerequisites-validator` to verify
```

**Common Issues & Fixes:**

| Issue | Cause | Fix |
|-------|-------|-----|
| Docker not running | Daemon not started | Start Docker Desktop |
| Port conflicts | 3000/8080/5432 in use | Stop conflicting services |
| WSL2 required | Docker on Windows needs WSL2 | Enable WSL2 in Windows Features |
| Go not in PATH | Installation incomplete | Add Go bin to PATH |
| Node version wrong | Multiple Node installs | Use nvm to manage versions |

**Next Steps After Completion:**
- If PASS: Ready to run `/setup-wizard`
- If FAIL: Follow installation instructions
- Re-run after installing missing tools
- Save report for troubleshooting
