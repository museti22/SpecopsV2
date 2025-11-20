---
description: 'Code review by expert agents (architecture, Go, Svelte, PostgreSQL) before merge'
---

IT IS CRITICAL THAT YOU FOLLOW THESE STEPS:

<steps CRITICAL="TRUE">
1. LOAD the FULL workflow file from @specops-v2/modules/core/workflows/code-review.toon
2. READ its entire contents - this contains the complete workflow definition in TOON format
3. PARSE the TOON format sections (@workflow_steps, @review_areas, @agents)
4. EXECUTE the workflow following these rules:
   a. Process each @workflow_step sequentially
   b. CONSULT each expert agent for their specialized review:
      - `@specops-core-agents-arch-enforcer` for architecture compliance
      - `@specops-core-agents-go-expert` for backend code quality
      - `@specops-core-agents-svelte-expert` for frontend code quality
      - `@specops-core-agents-postgres-expert` for database queries and schema
   c. Collect review comments from each agent
   d. Aggregate feedback by file/line
   e. Determine approval status (Approved / Changes Requested / Rejected)
   f. Save code-review-report.md
5. REVIEW AREAS:
   - Architecture compliance (Clean Architecture, SOLID)
   - Code quality (readable, maintainable, DRY)
   - Testing (adequate coverage, edge cases)
   - Security (no vulnerabilities, input validation)
   - Performance (optimized queries, no N+1)
   - Best practices (Go idioms, Svelte patterns)
6. SUMMARIZE review results and action items
</steps>

## Workflow Execution Context

This is a **SpecOps v2 Core Workflow** for code review before merge.

**Prerequisites:**
- quality-gate PASSED (from `@specops-core-workflows-quality-gate`)
- Code ready for review
- All tests passing

**Expert Agents Consulted:**
- **arch-enforcer** - Validates Clean Architecture compliance
- **go-expert** - Reviews Go code (Fiber, GORM)
- **svelte-expert** - Reviews Svelte code (SvelteKit, runes)
- **postgres-expert** - Reviews queries, schema, indexes

**Outputs:**
- code-review-report.md - Detailed review with comments
- Review comments by file/line
- Approval status (Approved / Changes Requested / Rejected)
- Action items for developer

**Next Steps After Completion:**
- If APPROVED: Merge to main branch
- If CHANGES REQUESTED: Fix issues and re-run code-review
- If REJECTED: Significant refactoring needed, consult agents
