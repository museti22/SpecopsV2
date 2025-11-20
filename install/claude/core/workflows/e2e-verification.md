---
description: 'End-to-end testing with Playwright and resumable checkpoints (saves 3-5min on failures) - v2.1.0 with OPTIMIZATION'
---

IT IS CRITICAL THAT YOU FOLLOW THESE STEPS:

<steps CRITICAL="TRUE">
1. LOAD the FULL workflow file from @specops-v2/modules/core/workflows/e2e-verification.toon
2. READ its entire contents - this contains the complete workflow definition in TOON format
3. PARSE the TOON format sections (@workflow_steps, @outputs, @checkpoints)
4. EXECUTE the workflow following these rules:
   a. CHECK for existing checkpoint (resume if interrupted)
   b. VERIFY prerequisites (Docker services, Playwright, test files)
   c. SAVE checkpoint after prerequisite validation (step 3)
   d. PREPARE test environment (seed data, clear browser state)
   e. SAVE checkpoint after environment prep (step 4)
   f. EXECUTE E2E tests with Playwright
   g. SAVE checkpoint after test execution (step 6)
   h. COLLECT results (screenshots, videos, traces, metrics)
   i. SAVE checkpoint after results collection (step 7)
   j. ANALYZE failures with detailed bug reports
   k. GENERATE reports (HTML, JSON, Markdown)
   l. SAVE checkpoint after report generation (step 11)
   m. CLEANUP and delete checkpoint on success
5. CONSULT qa-automation agent throughout execution
6. PERFORMANCE: Saves 3-5 minutes on failures (can resume instead of full re-run)
7. BLOCKING: Tests must pass before story completion
</steps>

## Workflow Execution Context

This is a **SpecOps v2 Core Workflow** for end-to-end testing with resumable checkpoints.

**NEW in v2.1.0 (OPTIMIZATION):**
- Resumable checkpoints for long-running tests
- Can resume from interrupted tests (saves 3-5 min)
- Checkpoints after steps 3, 4, 6, 7, 11
- 30-minute TTL on checkpoints
- Auto-cleanup on successful completion

**Prerequisites:**
- Docker services running (backend, frontend, database)
- Chrome/Chromium installed
- Playwright installed: `npm install -D @playwright/test`
- Test files in tests/e2e/*.spec.ts
- Chrome DevTools MCP (optional but recommended)

**Outputs:**
- test-results/e2e/report.html (interactive)
- test-results/e2e/report.json (machine-readable)
- test-results/e2e/report.md (GitHub-friendly)
- Screenshots (failures + key steps)
- Videos (failed tests)
- Traces (debugging)
- Console errors log
- Performance metrics (TTFB, FCP, LCP, TTI, CLS)
- Accessibility report (WCAG violations)

**Test Scopes:**
- **Smoke**: Quick validation (< 1 min) - critical smoke tests only
- **Critical**: Essential journeys (3-5 min) - user registration, login, core features
- **Full**: Comprehensive (10-15 min) - all tests

**Checkpoint Resume:**
```
E2E test failed at step 8? No problem!

Resume from checkpoint:
✅ Step 3: Prerequisites verified (skip)
✅ Step 4: Environment prepared (skip)
✅ Step 6: Tests executed (skip)
▶️ Step 7: Resume here - collect results

Saves ~4 minutes!
```

**Performance Thresholds:**
- TTFB < 200ms
- FCP < 1.8s
- LCP < 2.5s
- TTI < 3.8s
- CLS < 0.1

**WSL Compatibility:**
- Auto-detects WSL environment
- Uses chrome.exe from Windows host
- Port forwarding automatic in WSL2

**Success Criteria:**
- ✅ All tests passed (0 failures)
- ✅ No critical console errors
- ✅ No network failures
- ✅ No critical accessibility violations

**Blocking:**
- If tests fail, story completion is BLOCKED
- Developer must fix issues and re-run
- Can resume from checkpoint after fixes

**Next Steps After Completion:**
- If PASS: Story can be marked complete
- If FAIL: Fix issues, re-run from checkpoint
- Review test-results/e2e/report.html for details
