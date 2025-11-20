---
description: 'Refresh project context incrementally using git diff (75% faster) or full scan - v1.1.0 with OPTIMIZATION'
---

IT IS CRITICAL THAT YOU FOLLOW THESE STEPS:

<steps CRITICAL="TRUE">
1. LOAD the FULL workflow file from @specops-v2/modules/core/workflows/context-refresh.toon
2. READ its entire contents - this contains the complete workflow definition in TOON format
3. PARSE the TOON format sections (@workflow_steps, @outputs, @incremental_scanning)
4. EXECUTE the workflow following these rules:
   a. DETECT scan mode (incremental vs full)
   b. IF last refresh < 7 days AND changed files < 10: use INCREMENTAL
   c. IF incremental: use git diff to scan only changed files
   d. IF full: scan entire project
   e. Update context files (project-summary.md, metrics.md)
   f. Generate refresh report
5. PERFORMANCE: 75% faster with incremental scan (2min → 30sec)
</steps>

## Workflow Execution Context

This is a **SpecOps v2 Core Workflow** for refreshing project context incrementally.

**NEW in v1.1.0 (OPTIMIZATION):**
- Incremental context refresh using git diff
- Auto-detects when to use incremental vs full scan
- 75% faster for recent changes (2 min → 30 sec)
- Caches metrics to .specops/.cache/metrics.json

**Scan Mode Detection:**
- **INCREMENTAL**: last_refresh < 7 days AND changed_files < 10
- **FULL**: first run, old refresh, or many changes

**Prerequisites:**
- Git repository initialized
- .specops/context/ directory exists
- Previous refresh-report.md (for incremental mode)

**Outputs:**
- Updated project-summary.md
- Updated architecture-state.md
- Updated metrics.md
- refresh-report.md with statistics

**Git Diff Strategy:**
```bash
git diff --name-only HEAD~10..HEAD
# Filter: .go, .svelte, .ts, .js, .sql, .toon, .md files only
```

**Next Steps After Completion:**
- Context is fresh and ready for development
- Run again when significant changes accumulate
