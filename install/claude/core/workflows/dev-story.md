---
description: 'Execute a user story with enforced agent consultation and visual verification - v2.5.0 CRITICAL FIXES'
---

IT IS CRITICAL THAT YOU FOLLOW THESE STEPS:

<steps CRITICAL="TRUE">
1. LOAD the FULL workflow file from @specops-v2/modules/core/workflows/dev-story.toon
2. READ its entire contents - this contains the complete workflow definition in TOON format
3. PARSE the TOON format sections (@workflow_steps, @outputs, @quality_standards, @conditional_audit)
4. EXECUTE the workflow following these rules:
   a. DETECT user level and activate guided-mode if beginner
   b. LOAD context and consult 5 expert agents in PARALLEL
   c. GENERATE implementation plan
   d. IMPLEMENT following Clean Architecture layers (domain → app → infra → presentation)
   e. Write tests for each layer (minimum 80% coverage)
   f. RUN quality gate with smart auto-fix
   g. RUN E2E verification (BLOCKING - must pass)
   h. CONDITIONAL security audit (only if sensitive files changed)
   i. UPDATE context after completion
5. CONSULT expert agents during implementation:
   - `go-expert` for backend (domain, application, infrastructure)
   - `svelte-expert` for frontend (presentation)
   - `postgres-expert` for database (schema, queries)
   - `arch-enforcer` for architecture validation
   - `guided-mode` for beginners (adaptive explanations)
6. VALIDATE outputs meet acceptance criteria and quality standards
7. SUMMARIZE what was implemented and next steps
</steps>

## Workflow Execution Context

This is a **SpecOps v2 Core Workflow** for implementing user stories with expert guidance.

**CRITICAL FIXES in v2.5.0:**
- **ENFORCED agent consultation**: Agents now use explicit SlashCommand calls (no longer ambiguous)
- **MANDATORY visual verification**: New step_6a with Chrome DevTools MCP
- **BLOCKING checks**: Console errors and network failures block workflow
- **Agent validation**: Critical agents (go-expert, svelte-expert, arch-enforcer) must respond
- **Early error detection**: Catches Svelte prop errors, onMount anti-patterns, API failures BEFORE E2E
- **Performance impact**: +2-3 minutes but saves 10-20 minutes of debugging

**NEW in v2.3.0 (OPTIMIZATION):**
- Conditional security audit triggers (saves 1-2 min per story)
- Auto-detects sensitive file patterns (auth, payment, database, security, API)
- Only runs security-audit when actually needed (~30% of stories)
- Blocks completion if CRITICAL security issues found

**v2.2.0 Features:**
- Guided-mode integration with adaptive explanations
- Educational learning summaries for beginners

**v2.1.0 Features:**
- Context Management integration (context-load, context-refresh)
- Mandatory E2E verification (BLOCKING)

**Conditional Security Audit Triggers:**
```
Auto-trigger security-audit if ANY file matches:

Authentication:
  - **/*auth*.go, **/*login*.go, **/*register*.go
  - **/*jwt*.go, **/*session*.go

Payment:
  - **/*payment*.go, **/*billing*.go
  - **/*transaction*.go, **/*checkout*.go

Database:
  - migrations/*.sql
  - **/*repository*.go, **/persistence/*.go

Security:
  - **/*crypto*.go, **/*hash*.go
  - **/*encrypt*.go, **/*security*.go

API Endpoints:
  - presentation/handlers/*.go
  - routes/**/+server.ts

Frontend-only changes? Security audit SKIPPED (saves 1-2 min)
```

**User Levels:**
- 🌱 **Beginner**: Detailed explanations with analogies, code walkthroughs
- 🌿 **Intermediate**: Balanced explanations for key decisions
- 🌳 **Advanced**: Concise, efficient execution

**Prerequisites:**
- architecture.md (from `/architecture` workflow)
- user-story.md or feature specification
- Development environment setup (Go, Node, PostgreSQL)

**Workflow Steps:**
1. Detect user level & activate guided-mode
2. Load context progressively (with caching)
3. **ENFORCED: Consult expert agents** (explicit SlashCommand calls, validated)
4. Generate implementation plan
5. Implement backend (Go + Fiber + GORM)
6. Implement frontend (Svelte 5 + SvelteKit)
7. **NEW: Visual verification** (Chrome DevTools MCP - BLOCKING if errors)
8. Implement database (migrations + GORM 1.25.12 models)
9. Implement tests (unit + integration)
10. **Run quality gate** (smart auto-fix)
11. **Run E2E verification** (BLOCKING)
12. **Conditional security audit** (if sensitive files)
13. Generate implementation summary
14. Refresh context after completion

**Outputs:**
- Backend code (Go + Fiber + GORM)
- Frontend code (Svelte 5 + SvelteKit)
- Database migrations
- Visual verification report (console logs, network activity, screenshot)
- Unit tests (minimum 80% coverage)
- Integration tests (critical paths)
- E2E test results
- Security audit results (if triggered)
- Updated context files
- Implementation summary

**Quality Standards:**
- Minimum quality score: 85/100
- No CRITICAL anti-patterns
- All tests passing
- E2E verification passed (BLOCKING)
- Security audit passed (if triggered)

**Blocking Criteria:**
- Critical agents (go-expert, svelte-expert, arch-enforcer) failed to respond
- Console errors detected (visual verification)
- Network request failures detected (visual verification)
- Quality score < 85/100
- CRITICAL anti-patterns found
- E2E tests failed
- CRITICAL security issues (if audit triggered)

**Next Steps After Completion:**
- Review implementation summary
- Test the feature manually
- Run `/code-review` for expert review (optional)
- Context automatically refreshed
- Story marked complete
