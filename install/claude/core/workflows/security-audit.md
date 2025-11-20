---
description: 'Comprehensive security audit with parallel scans (80% faster) and resumable checkpoints - v2.2.0 with OPTIMIZATIONS'
---

IT IS CRITICAL THAT YOU FOLLOW THESE STEPS:

<steps CRITICAL="TRUE">
1. LOAD the FULL workflow file from @specops-v2/modules/core/workflows/security-audit.toon
2. READ its entire contents - this contains the complete workflow definition in TOON format
3. PARSE the TOON format sections (@workflow_steps, @outputs, @parallel_execution, @checkpoints)
4. EXECUTE the workflow following these rules:
   a. CHECK for existing checkpoint (resume if interrupted)
   b. LAUNCH 8 security scans in PARALLEL (not sequential):
      - OWASP Top 10 scan
      - Dependency vulnerability scan
      - Secret detection
      - Backend security audit
      - Frontend security audit
      - Database security audit
      - Infrastructure security
      - Compliance check
   c. SAVE checkpoint after major milestones (steps 1, 2, 3, 5)
   d. AGGREGATE findings from all parallel scans
   e. AUTO-FIX known vulnerabilities (if enabled)
   f. GENERATE comprehensive security report
   g. CHECK blocking threshold (CRITICAL issues block deployment)
5. CONSULT security-expert agent throughout execution
6. PERFORMANCE: 80% faster with parallel execution (5min → 1min)
7. RESUMABLE: Can resume from checkpoint on failure (saves 1-5min)
</steps>

## Workflow Execution Context

This is a **SpecOps v2 Core Workflow** for comprehensive security auditing.

**NEW in v2.2.0 (OPTIMIZATIONS):**
- Resumable checkpoints for long-running audits
- Can resume from interrupted audit (saves 1-5 min)
- Checkpoints after steps 1, 2, 3, 5
- 30-minute TTL on checkpoints

**v2.1.0 Features:**
- Parallel security scans (8 scans simultaneously)
- 80% faster execution (5 min → 1 min)
- Each scan has 120s timeout

**Prerequisites:**
- Project codebase (backend, frontend, infrastructure)
- go.mod and package.json for dependency scanning
- .env.example (no secrets in code)

**Outputs:**
- security-report.md with all findings
- Security score (0-100)
- Auto-fixes applied (if enabled)
- Vulnerability categorization (CRITICAL/HIGH/MEDIUM/LOW)
- Compliance status (PCI-DSS, GDPR, HIPAA)

**Parallel Scans:**
```
[Scan 1] OWASP Top 10          → owasp_vulnerabilities
[Scan 2] Dependencies          → dependency_vulnerabilities
[Scan 3] Secrets               → secrets_detected
[Scan 4] Backend Security      → backend_vulnerabilities
[Scan 5] Frontend Security     → frontend_vulnerabilities
[Scan 6] Database Security     → database_vulnerabilities
[Scan 7] Infrastructure        → infrastructure_vulnerabilities
[Scan 8] Compliance            → compliance_status
```

**Checkpoint Resume:**
- Automatically saves progress after major steps
- On failure: "Resume from step X? [y/n]"
- Skips completed scans, continues where it left off

**Blocking Criteria:**
- CRITICAL severity: Always blocks deployment
- HIGH severity: Blocks if threshold set to HIGH
- Deployment must wait for fixes

**Next Steps After Completion:**
- Review security-report.md
- Fix CRITICAL and HIGH issues immediately
- Re-run audit after fixes
- Update security metrics in context
