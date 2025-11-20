# Security Templates

This directory contains templates for security audits, vulnerability reports, and security testing in SpecOps v2.

## 📁 Templates

### 1. `security-audit-checklist.template.md`

**Purpose:** Comprehensive security audit checklist covering OWASP Top 10 (2021) and additional security checks.

**Use When:**
- Performing manual security audits
- Reviewing code for security vulnerabilities
- Conducting security assessments before deployment
- Training developers on security best practices

**Variables:**
- `{{PROJECT_NAME}}` - Name of the project
- `{{AUDIT_DATE}}` - Date of the security audit
- `{{AUDIT_SCOPE}}` - Scope of the audit (full/partial)
- `{{AUDITOR_NAME}}` - Name of the auditor
- `{{COMPLETION_DATE}}` - Date when audit was completed
- `{{NEXT_AUDIT_DATE}}` - Scheduled date for next audit

**Sections:**
1. **OWASP Top 10 Checklist**
   - A01: Broken Access Control
   - A02: Cryptographic Failures
   - A03: Injection
   - A04: Insecure Design
   - A05: Security Misconfiguration
   - A06: Vulnerable and Outdated Components
   - A07: Identification and Authentication Failures
   - A08: Software and Data Integrity Failures
   - A09: Security Logging and Monitoring Failures
   - A10: Server-Side Request Forgery (SSRF)

2. **Additional Security Checks**
   - Input Validation
   - File Upload Security
   - API Security
   - Database Security
   - Infrastructure Security (Docker/Nginx)
   - Frontend Security (Svelte)

3. **Summary**
   - Overall assessment
   - Security score calculation
   - Risk level determination
   - Deployment recommendation

4. **Next Steps**
   - Immediate actions (CRITICAL)
   - Short-term actions (HIGH)
   - Medium-term actions (MEDIUM)
   - Long-term improvements (LOW)

**How to Use:**
```bash
# Copy template
cp modules/core/templates/security/security-audit-checklist.template.md .specops/security/audit-$(date +%Y-%m-%d).md

# Replace variables
sed -i 's/{{PROJECT_NAME}}/My Project/g' .specops/security/audit-*.md
sed -i 's/{{AUDIT_DATE}}/2025-11-18/g' .specops/security/audit-*.md

# Complete the checklist
# Check each box as you verify security controls
```

**Example Output:**
```markdown
# Security Audit Checklist

**Project:** SpecOps v2
**Date:** 2025-11-18
**Auditor:** security-expert agent
**Audit Scope:** Full

## A01 - Broken Access Control
- [x] All protected endpoints have authorization checks
- [x] User ownership verified before data access
...
```

---

### 2. `vulnerability-report.template.md`

**Purpose:** Detailed vulnerability report template for documenting discovered security vulnerabilities.

**Use When:**
- Documenting security vulnerabilities discovered during audits
- Creating formal vulnerability reports
- Tracking vulnerability remediation
- Communication with security teams

**Variables:**
- `{{VULNERABILITY_ID}}` - Unique identifier (e.g., SEC-001)
- `{{SEVERITY}}` - CRITICAL / HIGH / MEDIUM / LOW
- `{{STATUS}}` - Open / In Progress / Fixed / Closed
- `{{REPORT_DATE}}` - When vulnerability was reported
- `{{UPDATE_DATE}}` - Last update date
- `{{CVSS_SCORE}}` - Common Vulnerability Scoring System score (0-10)
- `{{CWE_ID}}` - Common Weakness Enumeration ID
- `{{OWASP_CATEGORY}}` - OWASP Top 10 category
- `{{EXPLOIT_LIKELIHOOD}}` - Low / Medium / High
- `{{AUTO_FIXABLE}}` - Yes / No
- `{{COMPONENT}}` - Affected component
- `{{FILE_PATH}}` - File containing vulnerability
- `{{LINE_NUMBER}}` - Line number
- `{{FUNCTION_NAME}}` - Function or method
- `{{LANGUAGE}}` - Programming language
- `{{VULNERABLE_CODE}}` - Code snippet showing vulnerability
- `{{FIXED_CODE}}` - Code snippet showing fix
- Plus many more for details, impact, remediation, etc.

**Sections:**
1. **Vulnerability Summary** - Quick overview
2. **Description** - Detailed explanation
3. **Location** - Where the vulnerability exists
4. **Impact Analysis** - Security, business, and user impact
5. **Exploit Scenario** - How it could be exploited
6. **Vulnerable Code** - Current vulnerable code
7. **Remediation** - Recommended fix with implementation steps
8. **Additional Recommendations** - Short-term and long-term actions
9. **References** - OWASP, CWE, and other resources
10. **Severity Justification** - CVSS breakdown
11. **Timeline** - Vulnerability lifecycle
12. **Stakeholders** - People involved
13. **Testing Evidence** - Reproduction and validation
14. **Related Vulnerabilities** - Similar issues
15. **Sign-Off** - Security expert approval

**How to Use:**
```bash
# Create new vulnerability report
cp modules/core/templates/security/vulnerability-report.template.md \
   .specops/security/vulnerabilities/SEC-001.md

# Use security-audit workflow to auto-generate
# The workflow will populate variables automatically
```

**Example Output:**
```markdown
# Vulnerability Report

**ID:** SEC-001
**Severity:** CRITICAL
**CVSS Score:** 9.8 / 10.0

## Description
SQL injection vulnerability in GetUserByEmail function allows attackers
to bypass authentication and access all database data.

## Vulnerable Code
```go
query := "SELECT * FROM users WHERE email = '" + email + "'"
db.Query(query)
```

## Remediation
Use parameterized queries:
```go
query := "SELECT * FROM users WHERE email = $1"
db.Query(query, email)
```
...
```

---

### 3. `security-testing-scenarios.template.md`

**Purpose:** Security testing scenarios based on OWASP Top 10 to validate security controls.

**Use When:**
- Performing penetration testing
- Validating security controls
- Testing fixes for vulnerabilities
- Training on security testing

**Variables:**
- `{{PROJECT_NAME}}` - Project name
- `{{VERSION}}` - Application version
- `{{TEST_DATE}}` - Testing date
- `{{TESTER_NAME}}` - Name of tester
- `{{DOMAIN}}` - Application domain
- `{{RESOURCE_ID_A}}`, `{{RESOURCE_ID_B}}` - Test resource IDs
- `{{TEST_EVIDENCE}}` - Evidence from test execution
- Plus scenario-specific variables

**Test Categories:**
1. **A01 - Broken Access Control**
   - Horizontal privilege escalation (IDOR)
   - Vertical privilege escalation
   - Missing authorization checks

2. **A02 - Cryptographic Failures**
   - Password hashing verification
   - Hardcoded secrets detection
   - TLS/SSL enforcement

3. **A03 - Injection**
   - SQL injection
   - Command injection
   - XSS (Cross-Site Scripting)

4. **A04 - Insecure Design**
   - Brute force protection
   - Password strength validation
   - Input validation

5. **A05 - Security Misconfiguration**
   - Debug mode disabled
   - HTTP security headers
   - CORS configuration

6. **A06 - Vulnerable Components**
   - Backend dependency scan
   - Frontend dependency scan

7. **A07 - Authentication Failures**
   - Session expiration
   - JWT token security
   - Logout session invalidation

8. **A10 - SSRF**
   - URL validation

**How to Use:**
```bash
# Copy template for testing session
cp modules/core/templates/security/security-testing-scenarios.template.md \
   .specops/security/testing-$(date +%Y-%m-%d).md

# Execute tests manually or with automation
# Document results in template

# For automated testing:
# 1. Use Playwright for browser-based tests (XSS, CSRF)
# 2. Use curl/httpie for API tests
# 3. Use SQL injection tools (with authorization!)
# 4. Use dependency scanners (npm audit, govulncheck)
```

**Example Test:**
```markdown
### Test 3.1: SQL Injection

**Test Steps:**
1. Send SQL injection payload:
   GET /api/users?email=' OR '1'='1
2. Expected: No data returned

**Actual Result:**
- [x] PASS - Injection blocked

**Evidence:**
Response: 400 Bad Request
Error: "Invalid email format"
```

---

## 🔧 Usage in SpecOps v2 Workflows

### security-audit Workflow

The `security-audit.toon` workflow automatically uses these templates:

```bash
# Run security audit
/security-audit

# The workflow will:
# 1. Use security-audit-checklist.template.md as checklist
# 2. Generate vulnerability-report.md for each finding
# 3. Create comprehensive security report
# 4. Save to .specops/reports/security-audit-{timestamp}.md
```

### Manual Security Audit

```bash
# 1. Create audit directory
mkdir -p .specops/security/audits

# 2. Copy checklist template
cp modules/core/templates/security/security-audit-checklist.template.md \
   .specops/security/audits/audit-$(date +%Y-%m-%d).md

# 3. Complete the checklist
# Go through each section and mark items

# 4. For each vulnerability found, create report
cp modules/core/templates/security/vulnerability-report.template.md \
   .specops/security/vulnerabilities/SEC-XXX.md

# 5. Document remediation and track to completion
```

### Security Testing

```bash
# 1. Copy testing scenarios template
cp modules/core/templates/security/security-testing-scenarios.template.md \
   .specops/security/testing/testing-$(date +%Y-%m-%d).md

# 2. Execute each test scenario
# 3. Document results
# 4. Create vulnerability reports for failures
```

---

## 📊 Integration with Context Management

Security audit results integrate with SpecOps context management:

```bash
# After security audit, update context
/context-refresh

# Updates:
# - .specops/context/project-summary.md - Security score
# - .specops/context/architecture-state.md - Security posture
# - .specops/context/decisions/adr-XXX.md - Security decisions
```

---

## 🎯 Best Practices

### Security Audit Frequency

- **Every PR to main/master** - Automated (quick scan)
- **Before production deployment** - Full audit
- **Weekly** - Scheduled full audit
- **After security incidents** - Immediate audit
- **After major changes** - Targeted audit

### Vulnerability Management

1. **Discovery** - Use security-audit workflow
2. **Documentation** - Create vulnerability report
3. **Prioritization** - Based on CVSS score and business impact
4. **Remediation** - Fix according to severity SLA
5. **Verification** - Test fix effectiveness
6. **Closure** - Update report status to "Fixed"

### Security Testing

1. **Manual Testing** - Use testing scenarios template
2. **Automated Testing** - Integrate with CI/CD
3. **Penetration Testing** - Professional penetration tests annually
4. **Bug Bounty** - Consider for production applications

---

## 🔒 Security Severity SLAs

| Severity | CVSS Score | Remediation SLA | Deployment |
|---|---|---|---|
| **CRITICAL** | 9.0-10.0 | Fix within 4 hours | ❌ BLOCKED |
| **HIGH** | 7.0-8.9 | Fix within 24 hours | ❌ BLOCKED (production) |
| **MEDIUM** | 4.0-6.9 | Fix within 1 week | ⚠️ WARN |
| **LOW** | 1.0-3.9 | Fix within 1 month | ✅ ALLOWED |

---

## 📚 Additional Resources

### OWASP Resources

- [OWASP Top 10 (2021)](https://owasp.org/Top10/)
- [OWASP Cheat Sheet Series](https://cheatsheetseries.owasp.org/)
- [OWASP Testing Guide](https://owasp.org/www-project-web-security-testing-guide/)

### CWE Resources

- [CWE Top 25](https://cwe.mitre.org/top25/)
- [CWE Glossary](https://cwe.mitre.org/)

### CVSS Resources

- [CVSS Calculator](https://www.first.org/cvss/calculator/3.1)
- [CVSS Specification](https://www.first.org/cvss/specification-document)

### Tools

- [gosec](https://github.com/securego/gosec) - Go security scanner
- [nancy](https://github.com/sonatype-nexus-community/nancy) - Go dependency scanner
- [npm audit](https://docs.npmjs.com/cli/v8/commands/npm-audit) - npm vulnerability scanner
- [OWASP ZAP](https://www.zaproxy.org/) - Web application security scanner
- [Trivy](https://aquasecurity.github.io/trivy/) - Container vulnerability scanner

---

## 📝 Contributing

To add new security templates or scenarios:

1. Create template in `modules/core/templates/security/`
2. Follow naming convention: `{template-name}.template.md`
3. Use `{{VARIABLE}}` for placeholders
4. Document template in this README
5. Update security-audit workflow if needed

---

## 📄 License

Part of SpecOps v2 - Security Templates

**Version:** 2.0.0
**Last Updated:** 2025-11-18
