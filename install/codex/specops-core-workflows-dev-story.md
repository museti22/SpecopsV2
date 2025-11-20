---
description: 'Execute a user story by implementing tasks/subtasks, writing tests, validating, and updating the story file per acceptance criteria'
---

IT IS CRITICAL THAT YOU FOLLOW THESE STEPS:

<steps CRITICAL="TRUE">
1. LOAD the FULL workflow file from @specops-v2/modules/core/workflows/dev-story.toon
2. READ its entire contents - this contains the complete workflow definition in TOON format
3. PARSE the TOON format sections (@workflow_steps, @outputs, @quality_standards)
4. EXECUTE the workflow following these rules:
   a. Process each @workflow_step sequentially
   b. Implement following Clean Architecture layers (domain → app → infra → presentation)
   c. Write tests for each layer (minimum 80% coverage)
   d. Follow stack best practices (Go, Svelte, PostgreSQL)
   e. Validate against architecture.md
   f. Save code and tests after each layer
5. CONSULT expert agents during implementation:
   - `@specops-core-agents-go-expert` for backend (domain, application, infrastructure)
   - `@specops-core-agents-svelte-expert` for frontend (presentation)
   - `@specops-core-agents-postgres-expert` for database (schema, queries)
   - `@specops-core-agents-arch-enforcer` for architecture validation
6. VALIDATE outputs meet acceptance criteria and quality standards
7. SUMMARIZE what was implemented and next steps
</steps>

## Workflow Execution Context

This is a **SpecOps v2 Core Workflow** for implementing user stories.

**Prerequisites:**
- architecture.md (from `@specops-core-workflows-architecture`)
- user-story.md or feature specification
- Development environment setup (Go, Node, PostgreSQL)

**Outputs:**
- Backend code (Go + Fiber + GORM)
- Frontend code (Svelte 5 + SvelteKit)
- Unit tests (minimum 80% coverage)
- Integration tests (critical paths)
- Updated documentation

**Next Steps After Completion:**
- Run `@specops-core-workflows-quality-gate` to validate code quality
- Run `@specops-core-workflows-code-review` to get expert review before merge
