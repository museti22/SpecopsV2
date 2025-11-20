---
description: 'Multi-expert code review with smart auto-fix approval logic (30% faster) - v2.1.0 with OPTIMIZATION'
---

IT IS CRITICAL THAT YOU FOLLOW THESE STEPS:

<steps CRITICAL="TRUE">
1. LOAD the FULL workflow file from @specops-v2/modules/core/workflows/quality-gate.toon
2. READ its entire contents - this contains the complete workflow definition in TOON format
3. PARSE the TOON format sections (@workflow_steps, @quality_checks, @scoring, @smart_approval)
4. EXECUTE the workflow following these rules:
   a. PREPARE code for review (group by file type)
   b. LAUNCH 4 expert reviews in PARALLEL:
      - go-expert: Go code review (22 anti-patterns)
      - svelte-expert: Svelte code review (17 anti-patterns)
      - postgres-expert: Database review (20 anti-patterns)
      - arch-enforcer: Architecture compliance
   c. AGGREGATE results and calculate weighted score
   d. ANALYZE auto-fix opportunities
   e. APPLY auto-fixes with SMART APPROVAL MATRIX:
      - AUTO_APPROVE: MINOR + formatting/lint + <10 lines
      - ASK_USER: MAJOR + logic + <5 lines
      - REQUIRE_REVIEW: CRITICAL/security/database (always)
   f. RE-VALIDATE after auto-fixes
   g. DETERMINE pass/fail status (min score: 85/100)
   h. GENERATE comprehensive quality report
5. VALIDATE against quality standards
6. PERFORMANCE: 30% faster with smart auto-fix (fewer user prompts)
</steps>

## Workflow Execution Context

This is a **SpecOps v2 Core Workflow** for multi-expert code review with auto-fix.

**NEW in v2.1.0 (OPTIMIZATION):**
- Smart auto-fix approval logic (30% faster quality gate)
- AUTO_APPROVE safe fixes without user prompts:
  - MINOR severity + formatting/lint/imports + < 10 lines changed
- ASK_USER for moderate changes:
  - MAJOR severity + logic changes + < 5 lines changed
- REQUIRE_REVIEW for sensitive changes (always):
  - CRITICAL severity (any type)
  - Security or database changes (any severity)
- Fewer interruptions, faster quality gate execution

**v2.0.0 Features:**
- Parallel expert consultation (4 experts simultaneously)
- Auto-fix engine for detected anti-patterns
- Weighted quality scoring

**Smart Approval Matrix:**
```
Severity   | Type                | Lines | Decision
-----------|---------------------|-------|------------------
MINOR      | formatting/lint     | < 10  | AUTO_APPROVE ✅
MINOR      | formatting/lint     | ≥ 10  | ASK_USER ❓
MAJOR      | logic/refactoring   | < 5   | ASK_USER ❓
MAJOR      | logic/refactoring   | ≥ 5   | REQUIRE_REVIEW ⚠️
MAJOR      | security/database   | any   | REQUIRE_REVIEW ⚠️
CRITICAL   | any                 | any   | REQUIRE_REVIEW ⚠️ (blocking)
```

**Example Auto-Fix Scenarios:**
```
✅ AUTO-APPROVED (no prompt):
- Fix: Change `on:click` → `onclick` (3 lines)
- Severity: MINOR, Type: lint
- Applied immediately, validated, logged

❓ ASKED USER:
- Fix: Refactor function to reduce complexity (4 lines)
- Severity: MAJOR, Type: logic
- Show diff, ask "Apply? [y/n]"

⚠️ REQUIRED REVIEW (skipped):
- Fix: Change bcrypt cost factor (1 line)
- Severity: MAJOR, Type: security
- Too sensitive for auto-fix, add to manual_fixes_required
```

**Prerequisites:**
- Implemented code (from `/dev-story` workflow)
- Tests written and passing
- architecture.md for compliance validation

**Expert Reviews (Parallel):**

| Expert | Focus Area | Anti-Patterns | Weight |
|--------|------------|---------------|--------|
| 🔵 go-expert | Go idioms, Clean Architecture, GORM, Fiber | 22 documented | 30% |
| 🟠 svelte-expert | Svelte 5 runes, SvelteKit, components | 17 documented | 30% |
| 🐘 postgres-expert | Schema design, query optimization, indexing | 20 documented | 20% |
| 🏛️ arch-enforcer | Clean Architecture, layer separation | 8 critical rules | 20% |

**Quality Checks:**
1. **Code Quality** - Linting, formatting, complexity
2. **Anti-Patterns** - Domain-specific bad practices
3. **Architecture Compliance** - Clean Architecture validation
4. **Security** - Basic security checks (secrets, SQL injection)
5. **Best Practices** - Error handling, testing, performance

**Scoring Algorithm:**
```
Base score: 100

Deductions:
- CRITICAL: -15 points each
- MAJOR: -5 points each
- MINOR: -2 points each

Bonuses:
- Pattern usage: +5 points (max 3 patterns)
- Best practices: +3 points (max 5)
- Excellent test coverage: +5 points

Overall score = weighted average of 4 expert scores with deductions
Minimum: 0, Maximum: 100
```

**Pass/Fail Criteria:**
- **PASS**: score ≥ 85, no CRITICAL issues, no architecture violations
- **WARNING**: score ≥ 85, MAJOR issues present, no CRITICAL
- **FAIL**: score < 85, OR CRITICAL issues > 0, OR architecture violations

**Outputs:**
- quality-report.md with comprehensive analysis
- Overall score (0-100) and expert scores
- Issues by severity (CRITICAL/MAJOR/MINOR)
- Auto-fixes applied (with approval decisions logged)
- Manual fixes required
- Recommended actions

**Example Report:**
```markdown
## Quality Gate Report

**Overall Score:** 92/100 ✅
**Status:** PASS

### Expert Scores
- 🔵 Go Expert: 95/100
- 🟠 Svelte Expert: 88/100
- 🐘 PostgreSQL Expert: 92/100
- 🏛️ Architecture Enforcer: 95/100

### Issues Summary
- 🔴 CRITICAL: 0
- 🟡 MAJOR: 2
- 🟢 MINOR: 5

### Auto-Fixes Applied (Smart Approval)
- ✅ AUTO-APPROVED: 3 fixes (formatting, lint)
- ❓ USER-APPROVED: 1 fix (minor refactoring)
- ⏭️ SKIPPED (manual review): 2 fixes (security-related)

### Remaining Issues
1. [MAJOR] N+1 query in UserHandler.List (manual fix required)
2. [MAJOR] Missing index on foreign key user_id (manual fix required)

### Recommended Actions
- Add Preload() to avoid N+1 query
- Create migration to add index
- Re-run quality gate after fixes
```

**Performance Improvement:**
- With smart auto-fix: 30% faster
- Fewer user interruptions for safe fixes
- Auto-approves ~40% of MINOR issues
- Maintains safety with manual review for sensitive changes

**Next Steps After Completion:**
- If PASS: Proceed to E2E verification
- If WARNING: Consider fixing MAJOR issues
- If FAIL: Fix CRITICAL issues and re-run
- Auto-fixes logged for audit trail
