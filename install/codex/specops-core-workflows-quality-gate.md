---
description: 'Validate code quality (tests, architecture compliance, security, performance) and generate quality score'
---

IT IS CRITICAL THAT YOU FOLLOW THESE STEPS:

<steps CRITICAL="TRUE">
1. LOAD the FULL workflow file from @specops-v2/modules/core/workflows/quality-gate.toon
2. READ its entire contents - this contains the complete workflow definition in TOON format
3. PARSE the TOON format sections (@workflow_steps, @quality_checks, @scoring)
4. EXECUTE the workflow following these rules:
   a. Process each @workflow_step sequentially
   b. Run all quality checks (code quality, tests, architecture, security, performance)
   c. Generate scores for each category (0-100)
   d. Calculate overall quality score
   e. List issues found with severity (critical, high, medium, low)
   f. Provide recommendations for improvements
   g. Save quality-report.md
5. VALIDATE against quality standards:
   - Minimum 80% test coverage
   - Clean Architecture compliance
   - No critical security vulnerabilities
   - Performance benchmarks met
6. DETERMINE pass/fail status (minimum score: 85/100)
7. SUMMARIZE results and required fixes
</steps>

## Workflow Execution Context

This is a **SpecOps v2 Core Workflow** for validating code quality.

**Prerequisites:**
- Implemented code (from `@specops-core-workflows-dev-story`)
- Tests written and passing
- architecture.md for compliance validation

**Quality Checks:**
1. **Code Quality** - Linting, formatting, complexity
2. **Test Coverage** - Minimum 80% coverage
3. **Architecture Compliance** - Clean Architecture validation
4. **Security** - Vulnerabilities, secrets, OWASP top 10
5. **Performance** - Response times, query optimization
6. **Documentation** - Comments, README updated

**Outputs:**
- quality-report.md - Detailed quality report
- Quality score (0-100) per category
- Overall score and pass/fail decision
- Issues list with severity and recommendations

**Next Steps After Completion:**
- If PASS: Run `@specops-core-workflows-code-review` for final approval
- If FAIL: Fix issues and re-run quality-gate
