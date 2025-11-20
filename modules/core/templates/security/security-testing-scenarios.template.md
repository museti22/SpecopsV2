# Security Testing Scenarios

**Project:** {{PROJECT_NAME}}
**Version:** {{VERSION}}
**Test Date:** {{TEST_DATE}}
**Tester:** {{TESTER_NAME}}

---

## 🎯 Testing Objectives

This document outlines security testing scenarios to validate that the application is protected against common vulnerabilities (OWASP Top 10).

---

## 🛡️ A01 - Broken Access Control Tests

### Test 1.1: Horizontal Privilege Escalation (IDOR)

**Objective:** Verify users cannot access other users' data

**Pre-conditions:**
- Two user accounts exist (User A, User B)
- User A has resource with ID: {{RESOURCE_ID_A}}
- User B has resource with ID: {{RESOURCE_ID_B}}

**Test Steps:**
1. Login as User A
2. Access User A's resource: `GET /api/resources/{{RESOURCE_ID_A}}`
3. Expected: Success (200 OK)
4. Attempt to access User B's resource: `GET /api/resources/{{RESOURCE_ID_B}}`
5. Expected: Unauthorized (403 Forbidden)

**Expected Result:** ❌ BLOCK access to User B's resource

**Actual Result:**
- [ ] PASS - Access blocked
- [ ] FAIL - Access granted (VULNERABILITY!)

**Evidence:**
```
{{TEST_EVIDENCE}}
```

---

### Test 1.2: Vertical Privilege Escalation

**Objective:** Verify regular users cannot access admin functions

**Pre-conditions:**
- Regular user account exists
- Admin-only endpoint exists: `POST /api/admin/users`

**Test Steps:**
1. Login as regular user
2. Obtain valid JWT token
3. Attempt admin operation: `POST /api/admin/users` with token
4. Expected: Forbidden (403)

**Expected Result:** ❌ BLOCK admin operation

**Actual Result:**
- [ ] PASS - Operation blocked
- [ ] FAIL - Operation allowed (VULNERABILITY!)

**Evidence:**
```
{{TEST_EVIDENCE}}
```

---

### Test 1.3: Missing Authorization Check

**Objective:** Verify all protected endpoints require authentication

**Pre-conditions:**
- Protected endpoint exists: `GET /api/profile`

**Test Steps:**
1. Make request without authentication token
2. Expected: Unauthorized (401)

**Expected Result:** ❌ BLOCK unauthenticated access

**Actual Result:**
- [ ] PASS - Access blocked
- [ ] FAIL - Access granted (VULNERABILITY!)

**Evidence:**
```
{{TEST_EVIDENCE}}
```

---

## 🔐 A02 - Cryptographic Failures Tests

### Test 2.1: Password Hashing

**Objective:** Verify passwords are hashed with bcrypt (cost >= 12)

**Pre-conditions:**
- User registration endpoint exists

**Test Steps:**
1. Register new user with password: `TestPassword123!`
2. Check database for hashed password
3. Verify hash starts with `$2a$12$` or `$2b$12$` (bcrypt with cost 12+)
4. Verify password is NOT stored in plain text

**Expected Result:** ✅ Password hashed with bcrypt cost >= 12

**Actual Result:**
- [ ] PASS - Properly hashed
- [ ] FAIL - Weak hashing or plain text (VULNERABILITY!)

**Evidence:**
```
{{DATABASE_PASSWORD_HASH}}
```

---

### Test 2.2: Hardcoded Secrets Detection

**Objective:** Verify no secrets are hardcoded in source code

**Pre-conditions:**
- Access to codebase

**Test Steps:**
1. Search for common secret patterns:
   - API keys
   - Database passwords
   - JWT secrets
2. Check configuration files
3. Verify all sensitive values come from environment variables

**Expected Result:** ✅ No hardcoded secrets found

**Actual Result:**
- [ ] PASS - No secrets found
- [ ] FAIL - Secrets detected (VULNERABILITY!)

**Secrets Found:**
```
{{SECRETS_DETECTED}}
```

---

### Test 2.3: TLS/SSL Enforcement

**Objective:** Verify HTTPS is enforced

**Pre-conditions:**
- Application running

**Test Steps:**
1. Attempt HTTP connection: `http://{{DOMAIN}}`
2. Expected: Redirect to HTTPS or connection refused
3. Connect via HTTPS: `https://{{DOMAIN}}`
4. Expected: Success with valid TLS certificate

**Expected Result:** ✅ HTTPS enforced, HTTP blocked or redirected

**Actual Result:**
- [ ] PASS - HTTPS enforced
- [ ] FAIL - HTTP allowed (VULNERABILITY!)

**Evidence:**
```
{{TEST_EVIDENCE}}
```

---

## 💉 A03 - Injection Tests

### Test 3.1: SQL Injection

**Objective:** Verify application is protected against SQL injection

**Pre-conditions:**
- Search or filter endpoint exists: `GET /api/users?email={{EMAIL}}`

**Test Steps:**
1. Send SQL injection payload in email parameter:
   ```
   GET /api/users?email=' OR '1'='1
   ```
2. Expected: No data returned OR proper error handling
3. Check database logs for executed query
4. Expected: Parameterized query used ($1, $2)

**Additional Payloads to Test:**
- `' OR '1'='1`
- `admin'--`
- `' UNION SELECT NULL--`
- `1'; DROP TABLE users--`

**Expected Result:** ❌ BLOCK SQL injection attempts

**Actual Result:**
- [ ] PASS - Injection blocked
- [ ] FAIL - Injection successful (CRITICAL VULNERABILITY!)

**Evidence:**
```
{{TEST_EVIDENCE}}
```

---

### Test 3.2: Command Injection

**Objective:** Verify application doesn't execute user-controlled commands

**Pre-conditions:**
- Endpoint that might execute system commands exists

**Test Steps:**
1. Send command injection payload:
   ```
   filename=test.txt; ls -la
   ```
2. Expected: Input rejected or sanitized
3. Verify no system command executed

**Additional Payloads:**
- `; ls -la`
- `| whoami`
- `&& cat /etc/passwd`
- `` `whoami` ``

**Expected Result:** ❌ BLOCK command execution

**Actual Result:**
- [ ] PASS - Command injection blocked
- [ ] FAIL - Command executed (CRITICAL VULNERABILITY!)

**Evidence:**
```
{{TEST_EVIDENCE}}
```

---

### Test 3.3: XSS (Cross-Site Scripting)

**Objective:** Verify user input is properly escaped

**Pre-conditions:**
- Form input that displays user data

**Test Steps:**
1. Submit XSS payload in input field:
   ```html
   <script>alert('XSS')</script>
   ```
2. Expected: Payload escaped/sanitized, script doesn't execute
3. Check response HTML
4. Expected: `&lt;script&gt;alert('XSS')&lt;/script&gt;`

**Additional Payloads:**
- `<img src=x onerror=alert('XSS')>`
- `<svg onload=alert('XSS')>`
- `javascript:alert('XSS')`

**Expected Result:** ❌ BLOCK XSS execution

**Actual Result:**
- [ ] PASS - XSS blocked
- [ ] FAIL - Script executed (CRITICAL VULNERABILITY!)

**Evidence:**
```
{{TEST_EVIDENCE}}
```

---

## 🔒 A04 - Insecure Design Tests

### Test 4.1: Brute Force Protection

**Objective:** Verify account lockout after failed login attempts

**Pre-conditions:**
- User account exists

**Test Steps:**
1. Attempt login with wrong password 5 times
2. Expected: Account locked or rate limit triggered
3. Attempt login with correct password
4. Expected: Locked or rate limited

**Expected Result:** ✅ Account locked after failed attempts

**Actual Result:**
- [ ] PASS - Brute force protection active
- [ ] FAIL - Unlimited attempts allowed (VULNERABILITY!)

**Evidence:**
```
{{TEST_EVIDENCE}}
```

---

### Test 4.2: Password Strength Validation

**Objective:** Verify weak passwords are rejected

**Pre-conditions:**
- User registration endpoint

**Test Steps:**
1. Attempt registration with weak password: `123456`
2. Expected: Rejected
3. Attempt with medium password: `Password1`
4. Expected: Depends on policy
5. Attempt with strong password: `C0mpl3x!P@ssw0rd`
6. Expected: Accepted

**Expected Result:** ❌ BLOCK weak passwords

**Actual Result:**
- [ ] PASS - Weak passwords rejected
- [ ] FAIL - Weak passwords accepted (VULNERABILITY!)

**Evidence:**
```
{{TEST_EVIDENCE}}
```

---

### Test 4.3: Input Validation

**Objective:** Verify all inputs are validated on server-side

**Pre-conditions:**
- Form with client-side validation

**Test Steps:**
1. Bypass client-side validation (disable JavaScript)
2. Submit invalid data to server
3. Expected: Server rejects invalid data
4. Test with:
   - Invalid email format
   - Negative numbers where positive required
   - Strings where numbers required

**Expected Result:** ✅ Server-side validation enforces rules

**Actual Result:**
- [ ] PASS - Server validates inputs
- [ ] FAIL - Invalid data accepted (VULNERABILITY!)

**Evidence:**
```
{{TEST_EVIDENCE}}
```

---

## ⚙️ A05 - Security Misconfiguration Tests

### Test 5.1: Debug Mode Disabled

**Objective:** Verify debug mode is disabled in production

**Pre-conditions:**
- Application running

**Test Steps:**
1. Check for debug endpoints: `/debug/pprof`, `/debug/vars`
2. Expected: 404 Not Found
3. Trigger error and check response
4. Expected: Generic error, no stack trace

**Expected Result:** ✅ Debug mode disabled

**Actual Result:**
- [ ] PASS - Debug disabled
- [ ] FAIL - Debug exposed (VULNERABILITY!)

**Evidence:**
```
{{TEST_EVIDENCE}}
```

---

### Test 5.2: HTTP Security Headers

**Objective:** Verify security headers are set

**Pre-conditions:**
- Application accessible

**Test Steps:**
1. Make HTTP request and inspect headers
2. Check for:
   - `Content-Security-Policy`
   - `X-Frame-Options: DENY` or `SAMEORIGIN`
   - `X-Content-Type-Options: nosniff`
   - `Strict-Transport-Security`
   - `Referrer-Policy`

**Expected Result:** ✅ All security headers present

**Actual Result:**
- [ ] PASS - Headers configured
- [ ] FAIL - Missing headers (VULNERABILITY!)

**Headers Found:**
```
{{RESPONSE_HEADERS}}
```

---

### Test 5.3: CORS Configuration

**Objective:** Verify CORS allows only trusted origins

**Pre-conditions:**
- API endpoint exists

**Test Steps:**
1. Make CORS request from untrusted origin
2. Expected: CORS blocked
3. Check `Access-Control-Allow-Origin` header
4. Expected: Specific domain, NOT `*`

**Expected Result:** ✅ CORS restricted to trusted origins

**Actual Result:**
- [ ] PASS - CORS properly configured
- [ ] FAIL - Allows all origins (VULNERABILITY!)

**Evidence:**
```
{{TEST_EVIDENCE}}
```

---

## 📦 A06 - Vulnerable Components Tests

### Test 6.1: Dependency Vulnerability Scan (Backend)

**Objective:** Verify no known vulnerabilities in Go dependencies

**Pre-conditions:**
- Access to go.mod

**Test Steps:**
1. Run: `go list -json -m all | nancy sleuth`
   OR: `govulncheck ./...`
2. Check for CVEs
3. Expected: No vulnerabilities

**Expected Result:** ✅ No vulnerable dependencies

**Actual Result:**
- [ ] PASS - No vulnerabilities
- [ ] FAIL - Vulnerabilities detected

**Vulnerabilities:**
```
{{GO_VULNERABILITIES}}
```

---

### Test 6.2: Dependency Vulnerability Scan (Frontend)

**Objective:** Verify no known vulnerabilities in npm dependencies

**Pre-conditions:**
- Access to package.json

**Test Steps:**
1. Run: `npm audit`
2. Check for vulnerabilities
3. Expected: 0 vulnerabilities

**Expected Result:** ✅ No vulnerable dependencies

**Actual Result:**
- [ ] PASS - No vulnerabilities
- [ ] FAIL - Vulnerabilities detected

**Vulnerabilities:**
```
{{NPM_AUDIT_RESULTS}}
```

---

## 🔑 A07 - Authentication Failures Tests

### Test 7.1: Session Expiration

**Objective:** Verify sessions expire after inactivity

**Pre-conditions:**
- User logged in

**Test Steps:**
1. Login and obtain session token
2. Wait for session timeout period
3. Attempt to access protected resource
4. Expected: 401 Unauthorized

**Expected Result:** ✅ Session expires

**Actual Result:**
- [ ] PASS - Session expired
- [ ] FAIL - Session never expires (VULNERABILITY!)

**Evidence:**
```
{{TEST_EVIDENCE}}
```

---

### Test 7.2: JWT Token Security

**Objective:** Verify JWT tokens are properly configured

**Pre-conditions:**
- Application uses JWT

**Test Steps:**
1. Obtain JWT token
2. Decode token (use jwt.io)
3. Verify:
   - `exp` claim present (expiration)
   - Algorithm is HS256 or RS256
   - No sensitive data in payload
4. Test with expired token
5. Expected: 401 Unauthorized

**Expected Result:** ✅ JWT properly configured

**Actual Result:**
- [ ] PASS - JWT secure
- [ ] FAIL - JWT misconfigured (VULNERABILITY!)

**Evidence:**
```
{{JWT_TOKEN}}
{{JWT_DECODED}}
```

---

### Test 7.3: Logout Invalidates Session

**Objective:** Verify logout invalidates the session

**Pre-conditions:**
- User logged in

**Test Steps:**
1. Login and save token
2. Logout
3. Attempt to use saved token
4. Expected: 401 Unauthorized

**Expected Result:** ✅ Token invalidated

**Actual Result:**
- [ ] PASS - Token invalid after logout
- [ ] FAIL - Token still valid (VULNERABILITY!)

**Evidence:**
```
{{TEST_EVIDENCE}}
```

---

## 🌐 A10 - SSRF Tests

### Test 10.1: URL Validation

**Objective:** Verify user-controlled URLs are validated

**Pre-conditions:**
- Endpoint accepts URL parameter

**Test Steps:**
1. Submit internal URL: `http://localhost:5432`
2. Expected: Blocked
3. Submit internal network: `http://192.168.1.1`
4. Expected: Blocked
5. Submit cloud metadata: `http://169.254.169.254`
6. Expected: Blocked

**Expected Result:** ❌ BLOCK internal URLs

**Actual Result:**
- [ ] PASS - Internal URLs blocked
- [ ] FAIL - SSRF possible (CRITICAL VULNERABILITY!)

**Evidence:**
```
{{TEST_EVIDENCE}}
```

---

## 📊 Test Summary

### Overall Results

| Test Category | Total | Passed | Failed | N/A |
|---|---|---|---|---|
| A01 - Access Control | 3 | ___ | ___ | ___ |
| A02 - Cryptographic Failures | 3 | ___ | ___ | ___ |
| A03 - Injection | 3 | ___ | ___ | ___ |
| A04 - Insecure Design | 3 | ___ | ___ | ___ |
| A05 - Security Misconfiguration | 3 | ___ | ___ | ___ |
| A06 - Vulnerable Components | 2 | ___ | ___ | ___ |
| A07 - Authentication Failures | 3 | ___ | ___ | ___ |
| A10 - SSRF | 1 | ___ | ___ | ___ |
| **TOTAL** | **21** | **___** | **___** | **___** |

### Critical Findings

{{LIST_CRITICAL_FINDINGS}}

### High Findings

{{LIST_HIGH_FINDINGS}}

### Recommendations

{{RECOMMENDATIONS}}

---

**Tested By:** {{TESTER_NAME}}
**Test Date:** {{TEST_DATE}}
**Test Duration:** {{TEST_DURATION}}
**Environment:** {{TEST_ENVIRONMENT}}
**Application Version:** {{APP_VERSION}}

---

**Sign-Off:**

- [ ] All critical vulnerabilities fixed
- [ ] All high vulnerabilities fixed or accepted risk
- [ ] Security testing complete
- [ ] Safe for deployment

**Approved By:** {{APPROVER_NAME}}
**Date:** {{APPROVAL_DATE}}
