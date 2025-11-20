# Security Audit Checklist

**Project:** {{PROJECT_NAME}}
**Date:** {{AUDIT_DATE}}
**Auditor:** security-expert agent
**Audit Scope:** {{AUDIT_SCOPE}}

---

## 🛡️ OWASP Top 10 (2021) Checklist

### A01 - Broken Access Control

**Backend (Go/Fiber):**
- [ ] All protected endpoints have authorization checks
- [ ] User ownership verified before data access (prevent IDOR)
- [ ] Role-based access control (RBAC) implemented correctly
- [ ] No horizontal privilege escalation possible
- [ ] No vertical privilege escalation possible
- [ ] Default deny access control model

**Frontend (Svelte):**
- [ ] Client-side authorization is not sole protection
- [ ] Sensitive routes protected with +page.server.ts checks
- [ ] No user IDs or sensitive IDs exposed in URLs without validation

**Findings:**
- [ ] PASS
- [ ] FAIL: _______________________________________________________

---

### A02 - Cryptographic Failures

**Passwords:**
- [ ] Passwords hashed with bcrypt
- [ ] bcrypt cost factor >= 12
- [ ] Passwords never stored in plain text
- [ ] Passwords never logged

**Secrets Management:**
- [ ] No hardcoded API keys, passwords, secrets
- [ ] All sensitive config from environment variables
- [ ] .env file NOT committed to git
- [ ] .env.example exists with placeholder values

**Data in Transit:**
- [ ] TLS/SSL enforced for all connections
- [ ] HTTPS enforced (no HTTP)
- [ ] Database connections encrypted

**Data at Rest:**
- [ ] Sensitive data encrypted in database (if required)
- [ ] Encryption keys managed securely
- [ ] No sensitive data in logs

**Findings:**
- [ ] PASS
- [ ] FAIL: _______________________________________________________

---

### A03 - Injection

**SQL Injection:**
- [ ] All database queries use parameterized statements ($1, $2)
- [ ] No string concatenation in SQL queries
- [ ] GORM used correctly (no db.Raw with string concat)
- [ ] Database migrations use parameterized queries

**Command Injection:**
- [ ] exec.Command not used with user input
- [ ] If exec.Command used, input sanitized/validated
- [ ] Shell commands avoid user input

**XSS (Cross-Site Scripting):**
- [ ] No {@html} in Svelte components
- [ ] If {@html} used, DOMPurify sanitizes input
- [ ] All user input escaped in output
- [ ] Content-Security-Policy header configured

**LDAP/NoSQL Injection:**
- [ ] Not applicable OR inputs sanitized

**Findings:**
- [ ] PASS
- [ ] FAIL: _______________________________________________________

---

### A04 - Insecure Design

**Authentication:**
- [ ] Strong authentication mechanism implemented
- [ ] Multi-factor authentication available (if required)
- [ ] Account lockout after failed login attempts
- [ ] Password requirements enforced (min length, complexity)

**Input Validation:**
- [ ] All user inputs validated on server-side
- [ ] Validation logic exists before processing
- [ ] Type safety enforced
- [ ] Business logic validated

**Rate Limiting:**
- [ ] Rate limiting on authentication endpoints
- [ ] Rate limiting on API endpoints
- [ ] Protection against brute force attacks

**Security by Default:**
- [ ] Secure defaults for all configurations
- [ ] Opt-in for risky features, not opt-out

**Findings:**
- [ ] PASS
- [ ] FAIL: _______________________________________________________

---

### A05 - Security Misconfiguration

**Debug/Development Features:**
- [ ] Debug mode disabled in production
- [ ] No exposed debug endpoints
- [ ] Stack traces not exposed to users
- [ ] Verbose errors not sent to client

**HTTP Security Headers:**
- [ ] Content-Security-Policy header set
- [ ] X-Frame-Options header set (DENY or SAMEORIGIN)
- [ ] X-Content-Type-Options header set (nosniff)
- [ ] Strict-Transport-Security header set (HSTS)
- [ ] Referrer-Policy header set

**CORS Configuration:**
- [ ] CORS configured to allow only trusted origins
- [ ] No Access-Control-Allow-Origin: * in production
- [ ] CORS preflight handled correctly

**Default Credentials:**
- [ ] No default admin credentials
- [ ] Database has non-default credentials
- [ ] All default passwords changed

**Findings:**
- [ ] PASS
- [ ] FAIL: _______________________________________________________

---

### A06 - Vulnerable and Outdated Components

**Backend Dependencies (Go):**
- [ ] go.mod dependencies up to date
- [ ] No known CVEs in dependencies
- [ ] Indirect dependencies checked
- [ ] Regular dependency updates scheduled

**Frontend Dependencies (Node.js):**
- [ ] package.json dependencies up to date
- [ ] npm audit shows no vulnerabilities
- [ ] Transitive dependencies checked
- [ ] Regular dependency updates scheduled

**Infrastructure:**
- [ ] Docker base images use latest stable versions
- [ ] PostgreSQL, Redis, Nginx versions current
- [ ] No deprecated packages used

**Findings:**
- [ ] PASS
- [ ] FAIL: _______________________________________________________

---

### A07 - Identification and Authentication Failures

**Password Management:**
- [ ] Passwords meet complexity requirements
- [ ] Password strength enforced on registration
- [ ] Weak passwords rejected

**Session Management:**
- [ ] Sessions expire after inactivity
- [ ] Session IDs regenerated after login
- [ ] Secure session cookies (HttpOnly, Secure, SameSite)
- [ ] Logout invalidates session

**JWT Configuration:**
- [ ] JWT secrets strong and from environment
- [ ] JWT tokens have expiration (exp claim)
- [ ] JWT algorithm is secure (HS256, RS256)
- [ ] No sensitive data in JWT payload

**Multi-Factor Authentication:**
- [ ] MFA available (if required)
- [ ] MFA cannot be bypassed

**Findings:**
- [ ] PASS
- [ ] FAIL: _______________________________________________________

---

### A08 - Software and Data Integrity Failures

**Dependencies:**
- [ ] Dependencies from trusted sources
- [ ] Package integrity verified (checksums)
- [ ] No unsigned packages

**Build Process:**
- [ ] Build process reproducible
- [ ] Build artifacts verified
- [ ] CI/CD pipeline secured

**Deserialization:**
- [ ] No deserialization of untrusted data
- [ ] If deserialization used, input validated

**Findings:**
- [ ] PASS
- [ ] FAIL: _______________________________________________________

---

### A09 - Security Logging and Monitoring Failures

**Logging:**
- [ ] Authentication events logged (login, logout, failed attempts)
- [ ] Authorization failures logged
- [ ] Input validation failures logged
- [ ] Sensitive data NOT logged (passwords, tokens, PII)

**Monitoring:**
- [ ] Security events monitored
- [ ] Anomaly detection in place (if applicable)
- [ ] Alerts configured for security events

**Audit Trails:**
- [ ] Audit trails for sensitive operations
- [ ] Logs tamper-proof
- [ ] Logs retained for appropriate duration

**Findings:**
- [ ] PASS
- [ ] FAIL: _______________________________________________________

---

### A10 - Server-Side Request Forgery (SSRF)

**External Requests:**
- [ ] URLs validated before making HTTP requests
- [ ] No user-controlled URLs in HTTP clients
- [ ] Whitelist of allowed domains/IPs
- [ ] Internal network access restricted

**Findings:**
- [ ] PASS
- [ ] FAIL: _______________________________________________________

---

## 🔐 Additional Security Checks

### Input Validation

- [ ] All user inputs validated on server-side
- [ ] Client-side validation is supplementary only
- [ ] Type validation enforced
- [ ] Range/length validation enforced
- [ ] Business logic validation enforced
- [ ] Validation errors handled gracefully

**Findings:**
- [ ] PASS
- [ ] FAIL: _______________________________________________________

---

### File Upload Security

- [ ] File type validation (not just extension)
- [ ] File size limits enforced
- [ ] Files scanned for malware (if applicable)
- [ ] Uploaded files not executed
- [ ] Uploaded files stored outside web root

**Findings:**
- [ ] PASS
- [ ] FAIL: _______________________________________________________
- [ ] N/A (No file upload functionality)

---

### API Security

- [ ] API authentication required
- [ ] API rate limiting implemented
- [ ] API versioning in place
- [ ] Input validation on all API endpoints
- [ ] Output encoding on all responses
- [ ] CORS configured correctly

**Findings:**
- [ ] PASS
- [ ] FAIL: _______________________________________________________

---

### Database Security

**SQL Injection Prevention:**
- [ ] Parameterized queries used exclusively
- [ ] No dynamic SQL with string concatenation

**Access Control:**
- [ ] Database user has minimum required privileges
- [ ] Application doesn't use database admin account
- [ ] Sensitive tables have restricted access

**Data Protection:**
- [ ] Sensitive data encrypted (if required)
- [ ] Connection strings not hardcoded
- [ ] Database credentials from environment variables

**Findings:**
- [ ] PASS
- [ ] FAIL: _______________________________________________________

---

### Infrastructure Security (Docker/Nginx)

**Docker:**
- [ ] Multi-stage builds used
- [ ] Running as non-root user
- [ ] No secrets in Dockerfile or images
- [ ] Base images from trusted sources
- [ ] Base images regularly updated
- [ ] Docker Compose secrets used (not environment variables)

**Nginx:**
- [ ] Security headers configured
- [ ] SSL/TLS configured correctly
- [ ] Weak ciphers disabled
- [ ] Rate limiting configured
- [ ] Access logs enabled

**Findings:**
- [ ] PASS
- [ ] FAIL: _______________________________________________________

---

### Frontend Security (Svelte)

**XSS Prevention:**
- [ ] No {@html} with user input
- [ ] DOMPurify used if {@html} required
- [ ] All outputs escaped by default

**CSRF Prevention:**
- [ ] SvelteKit CSRF protection enabled
- [ ] Form actions use CSRF tokens
- [ ] External submissions protected

**Sensitive Data:**
- [ ] No API keys in client-side code
- [ ] No secrets in .svelte files
- [ ] No sensitive data in console.log

**Third-Party Scripts:**
- [ ] External scripts loaded with SRI hashes
- [ ] Minimal third-party dependencies
- [ ] Third-party scripts from trusted CDNs

**Findings:**
- [ ] PASS
- [ ] FAIL: _______________________________________________________

---

## 📊 Summary

### OWASP Top 10 Status

| Category | Status | Critical Findings |
|---|---|---|
| A01 - Broken Access Control | PASS / FAIL | |
| A02 - Cryptographic Failures | PASS / FAIL | |
| A03 - Injection | PASS / FAIL | |
| A04 - Insecure Design | PASS / FAIL | |
| A05 - Security Misconfiguration | PASS / FAIL | |
| A06 - Vulnerable Components | PASS / FAIL | |
| A07 - Authentication Failures | PASS / FAIL | |
| A08 - Integrity Failures | PASS / FAIL | |
| A09 - Logging Failures | PASS / FAIL | |
| A10 - SSRF | PASS / FAIL | |

### Overall Assessment

- **Total Checks:** _______
- **Passed:** _______
- **Failed:** _______
- **N/A:** _______
- **Pass Rate:** _______%

### Security Score

**Score:** _____ / 100

Calculation:
- Base score: 100
- CRITICAL vulnerability: -20 points each
- HIGH vulnerability: -10 points each
- MEDIUM vulnerability: -5 points each
- LOW vulnerability: -1 point each

### Risk Level

- [ ] 🟢 LOW RISK (Score: 90-100)
- [ ] 🟡 MEDIUM RISK (Score: 70-89)
- [ ] 🟠 HIGH RISK (Score: 50-69)
- [ ] 🔴 CRITICAL RISK (Score: < 50)

### Deployment Recommendation

- [ ] ✅ **APPROVED FOR DEPLOYMENT** - All critical security requirements met
- [ ] ⚠️ **CONDITIONAL APPROVAL** - Minor issues present, fix recommended
- [ ] ❌ **BLOCKED** - Critical security vulnerabilities must be fixed

---

## 🔧 Next Steps

### Immediate Actions Required (CRITICAL)

1. _______________________________________________________
2. _______________________________________________________
3. _______________________________________________________

### Short-Term Actions (HIGH)

1. _______________________________________________________
2. _______________________________________________________
3. _______________________________________________________

### Medium-Term Actions (MEDIUM)

1. _______________________________________________________
2. _______________________________________________________
3. _______________________________________________________

### Long-Term Improvements (LOW)

1. _______________________________________________________
2. _______________________________________________________
3. _______________________________________________________

---

**Audit Completed By:** {{AUDITOR_NAME}}
**Date:** {{COMPLETION_DATE}}
**Next Audit Due:** {{NEXT_AUDIT_DATE}}
