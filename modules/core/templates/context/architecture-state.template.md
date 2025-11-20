# Architecture State - {{PROJECT_NAME}}

**Last Updated:** {{LAST_UPDATED}}
**Version:** {{VERSION}}
**Status:** {{STATUS}}

## Overview

This document captures the current state of the project architecture, including any deviations from the original design.

**Original Architecture:** {{ORIGINAL_ARCHITECTURE_FILE}}
**Last Major Change:** {{LAST_MAJOR_CHANGE_DATE}}

## Architecture Layers

### Layer 1: Presentation Layer (Frontend)

**Technology:** {{FRONTEND_STACK}}

**Structure:**
```
{{FRONTEND_DIRECTORY_STRUCTURE}}
```

**Key Components:**
{{#each FRONTEND_COMPONENTS}}
- **{{this.name}}:** {{this.description}}
  - Location: `{{this.path}}`
  - Dependencies: {{this.dependencies}}
{{/each}}

**State Management:** {{STATE_MANAGEMENT_APPROACH}}
**Routing:** {{ROUTING_APPROACH}}
**Styling:** {{STYLING_APPROACH}}

### Layer 2: API Layer (Backend)

**Technology:** {{BACKEND_STACK}}

**Structure:**
```
{{BACKEND_DIRECTORY_STRUCTURE}}
```

**API Endpoints:**
{{#each API_ENDPOINTS}}
- **{{this.method}} {{this.path}}** - {{this.description}}
{{/each}}

**Key Modules:**
{{#each BACKEND_MODULES}}
- **{{this.name}}:** {{this.description}}
  - Location: `{{this.path}}`
  - Dependencies: {{this.dependencies}}
{{/each}}

**Authentication:** {{AUTHENTICATION_METHOD}}
**Authorization:** {{AUTHORIZATION_METHOD}}
**Validation:** {{VALIDATION_APPROACH}}

### Layer 3: Business Logic Layer

**Location:** {{BUSINESS_LOGIC_LOCATION}}

**Domain Models:**
{{#each DOMAIN_MODELS}}
- **{{this.name}}:** {{this.description}}
  - Fields: {{this.fields}}
  - Relationships: {{this.relationships}}
{{/each}}

**Services:**
{{#each SERVICES}}
- **{{this.name}}:** {{this.description}}
  - Responsibilities: {{this.responsibilities}}
{{/each}}

**Business Rules:**
{{#each BUSINESS_RULES}}
- {{this}}
{{/each}}

### Layer 4: Data Layer

**Database:** {{DATABASE_TYPE}} {{DATABASE_VERSION}}

**Schema:**
```
{{DATABASE_SCHEMA_SUMMARY}}
```

**Tables:**
{{#each DATABASE_TABLES}}
- **{{this.name}}** ({{this.row_count}} rows)
  - Primary Key: {{this.primary_key}}
  - Indexes: {{this.indexes}}
  - Relationships: {{this.relationships}}
{{/each}}

**Migrations:**
- Tool: {{MIGRATION_TOOL}}
- Total Migrations: {{TOTAL_MIGRATIONS}}
- Last Migration: {{LAST_MIGRATION}}

**Data Access Patterns:**
{{#each DATA_ACCESS_PATTERNS}}
- {{this}}
{{/each}}

## Cross-Cutting Concerns

### Security
- **Authentication:** {{AUTHENTICATION_DETAILS}}
- **Authorization:** {{AUTHORIZATION_DETAILS}}
- **Data Encryption:** {{ENCRYPTION_DETAILS}}
- **Secret Management:** {{SECRET_MANAGEMENT}}
- **CORS:** {{CORS_POLICY}}
- **Rate Limiting:** {{RATE_LIMITING}}

### Error Handling
- **Backend:** {{BACKEND_ERROR_HANDLING}}
- **Frontend:** {{FRONTEND_ERROR_HANDLING}}
- **Logging:** {{LOGGING_APPROACH}}
- **Monitoring:** {{MONITORING_TOOLS}}

### Performance
- **Caching Strategy:** {{CACHING_STRATEGY}}
- **Database Optimization:** {{DB_OPTIMIZATION}}
- **Frontend Optimization:** {{FRONTEND_OPTIMIZATION}}
- **CDN:** {{CDN_USAGE}}

### Testing
- **Unit Tests:** {{UNIT_TEST_COVERAGE}}%
- **Integration Tests:** {{INTEGRATION_TEST_COUNT}} tests
- **E2E Tests:** {{E2E_TEST_COUNT}} tests
- **Test Strategy:** {{TEST_STRATEGY}}

## Architecture Patterns

### Backend Patterns
{{#each BACKEND_PATTERNS}}
- **{{this.name}}:** {{this.description}}
  - Usage: {{this.usage}}
  - Benefits: {{this.benefits}}
{{/each}}

### Frontend Patterns
{{#each FRONTEND_PATTERNS}}
- **{{this.name}}:** {{this.description}}
  - Usage: {{this.usage}}
  - Benefits: {{this.benefits}}
{{/each}}

### Data Patterns
{{#each DATA_PATTERNS}}
- **{{this.name}}:** {{this.description}}
  - Usage: {{this.usage}}
  - Benefits: {{this.benefits}}
{{/each}}

## Infrastructure

### Development Environment
- **Containerization:** {{CONTAINER_SETUP}}
- **Local Development:** {{LOCAL_DEV_SETUP}}
- **Hot Reload:** {{HOT_RELOAD_SETUP}}
- **Debugging:** {{DEBUGGING_SETUP}}

### Production Environment
- **Hosting:** {{HOSTING_PLATFORM}}
- **Scaling:** {{SCALING_STRATEGY}}
- **Load Balancing:** {{LOAD_BALANCING}}
- **Backup:** {{BACKUP_STRATEGY}}
- **Disaster Recovery:** {{DR_STRATEGY}}

### CI/CD
- **Pipeline:** {{CI_CD_PIPELINE}}
- **Build Process:** {{BUILD_PROCESS}}
- **Deployment Process:** {{DEPLOYMENT_PROCESS}}
- **Environments:** {{ENVIRONMENTS}}

## Component Dependencies

### External Dependencies
{{#each EXTERNAL_DEPENDENCIES}}
- **{{this.name}}** ({{this.version}})
  - Purpose: {{this.purpose}}
  - Critical: {{this.critical}}
  - Alternatives: {{this.alternatives}}
{{/each}}

### Internal Dependencies
```
{{DEPENDENCY_GRAPH}}
```

**Circular Dependencies:** {{CIRCULAR_DEPENDENCIES}}

## Data Flow

### Request Flow
```
{{REQUEST_FLOW_DIAGRAM}}
```

**Description:**
1. {{REQUEST_FLOW_STEP_1}}
2. {{REQUEST_FLOW_STEP_2}}
3. {{REQUEST_FLOW_STEP_3}}

### Data Flow
```
{{DATA_FLOW_DIAGRAM}}
```

**Key Data Flows:**
{{#each KEY_DATA_FLOWS}}
- **{{this.name}}:** {{this.description}}
  - Source: {{this.source}}
  - Destination: {{this.destination}}
  - Transformations: {{this.transformations}}
{{/each}}

## Changes from Original Design

{{#if ARCHITECTURE_CHANGES}}
{{#each ARCHITECTURE_CHANGES}}
### {{this.date}} - {{this.title}}

**Original Design:**
{{this.original}}

**Current Implementation:**
{{this.current}}

**Reason for Change:**
{{this.reason}}

**Impact:**
{{this.impact}}

**Related ADR:** {{this.adr}}
{{/each}}
{{else}}
No significant changes from original design.
{{/if}}

## Technical Debt

### High Priority 🔴
{{#each HIGH_PRIORITY_DEBT}}
- **{{this.title}}**
  - Description: {{this.description}}
  - Impact: {{this.impact}}
  - Estimated Effort: {{this.effort}}
  - Recommendation: {{this.recommendation}}
{{/each}}

### Medium Priority 🟡
{{#each MEDIUM_PRIORITY_DEBT}}
- **{{this.title}}**
  - Description: {{this.description}}
  - Impact: {{this.impact}}
  - Estimated Effort: {{this.effort}}
{{/each}}

### Low Priority 🟢
{{#each LOW_PRIORITY_DEBT}}
- **{{this.title}}**
  - Description: {{this.description}}
{{/each}}

**Overall Technical Debt Level:** {{TECHNICAL_DEBT_LEVEL}}

## Performance Characteristics

### Current Metrics
- **API Response Time:** {{API_RESPONSE_TIME}}ms (avg)
- **Database Query Time:** {{DB_QUERY_TIME}}ms (avg)
- **Frontend Load Time:** {{FRONTEND_LOAD_TIME}}s
- **Time to Interactive:** {{TTI}}s
- **Largest Contentful Paint:** {{LCP}}s

### Bottlenecks
{{#if BOTTLENECKS}}
{{#each BOTTLENECKS}}
- **{{this.name}}:** {{this.description}}
  - Impact: {{this.impact}}
  - Solution: {{this.solution}}
{{/each}}
{{else}}
No significant bottlenecks identified.
{{/if}}

## Security Posture

### Implemented Controls
{{#each SECURITY_CONTROLS}}
- {{this}}
{{/each}}

### Vulnerabilities
{{#if KNOWN_VULNERABILITIES}}
{{#each KNOWN_VULNERABILITIES}}
- **{{this.severity}}:** {{this.description}}
  - Mitigation: {{this.mitigation}}
{{/each}}
{{else}}
No known vulnerabilities at this time.
{{/if}}

### Compliance
- **Standards:** {{COMPLIANCE_STANDARDS}}
- **Audits:** {{AUDIT_FREQUENCY}}
- **Last Audit:** {{LAST_AUDIT_DATE}}

## Scalability

**Current Capacity:** {{CURRENT_CAPACITY}}

**Scaling Strategy:**
- **Horizontal:** {{HORIZONTAL_SCALING}}
- **Vertical:** {{VERTICAL_SCALING}}
- **Database:** {{DB_SCALING}}

**Projected Growth:** {{PROJECTED_GROWTH}}

## Monitoring & Observability

### Logging
- **Tool:** {{LOGGING_TOOL}}
- **Retention:** {{LOG_RETENTION}}
- **Log Levels:** {{LOG_LEVELS}}

### Metrics
- **Tool:** {{METRICS_TOOL}}
- **Key Metrics:** {{KEY_METRICS}}
- **Alerts:** {{ALERT_COUNT}} configured

### Tracing
- **Tool:** {{TRACING_TOOL}}
- **Coverage:** {{TRACING_COVERAGE}}

## Future Considerations

{{#each FUTURE_CONSIDERATIONS}}
### {{this.title}}

**Description:** {{this.description}}

**Benefits:**
{{#each this.benefits}}
- {{this}}
{{/each}}

**Challenges:**
{{#each this.challenges}}
- {{this}}
{{/each}}

**Timeline:** {{this.timeline}}
{{/each}}

## References

- **Original Architecture:** {{ARCHITECTURE_DOC}}
- **ADRs:** `.specops/context/decisions/`
- **API Documentation:** {{API_DOCS_URL}}
- **Database Schema:** {{DB_SCHEMA_URL}}
- **Infrastructure Diagrams:** {{INFRA_DIAGRAMS_URL}}

---

**Generated by:** SpecOps v2 Context Management System
**Refresh Frequency:** Monthly or after major changes
**Last Refreshed By:** {{LAST_REFRESHED_BY}}
