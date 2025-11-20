# Feature Context: {{FEATURE_NAME}}

**Feature ID:** {{FEATURE_ID}}
**Status:** {{STATUS}}
**Sprint:** {{SPRINT}}
**Owner:** {{OWNER}}
**Last Updated:** {{LAST_UPDATED}}

## Overview

{{FEATURE_DESCRIPTION}}

**Business Value:**
{{BUSINESS_VALUE}}

**Target Users:**
{{TARGET_USERS}}

**Priority:** {{PRIORITY}}

## User Stories

{{#each USER_STORIES}}
### Story #{{this.id}}: {{this.title}}

**As a** {{this.role}}
**I want to** {{this.want}}
**So that** {{this.benefit}}

**Status:** {{this.status}}
**Story Points:** {{this.points}}
**Acceptance Criteria:**
{{#each this.acceptance_criteria}}
- [ ] {{this}}
{{/each}}

---
{{/each}}

## Architecture

### High-Level Design

{{ARCHITECTURE_DESCRIPTION}}

```
{{ARCHITECTURE_DIAGRAM}}
```

### Backend Components

{{#each BACKEND_COMPONENTS}}
#### {{this.name}}

**Purpose:** {{this.purpose}}
**Location:** `{{this.path}}`
**Type:** {{this.type}}

**Responsibilities:**
{{#each this.responsibilities}}
- {{this}}
{{/each}}

**Dependencies:**
{{#each this.dependencies}}
- {{this}}
{{/each}}

**Key Functions:**
{{#each this.key_functions}}
- `{{this.signature}}` - {{this.description}}
{{/each}}

---
{{/each}}

### Frontend Components

{{#each FRONTEND_COMPONENTS}}
#### {{this.name}}

**Purpose:** {{this.purpose}}
**Location:** `{{this.path}}`
**Type:** {{this.type}}

**Props:**
{{#each this.props}}
- `{{this.name}}` ({{this.type}}): {{this.description}}
{{/each}}

**State:**
{{#each this.state}}
- `{{this.name}}` ({{this.type}}): {{this.description}}
{{/each}}

**Events:**
{{#each this.events}}
- `{{this.name}}`: {{this.description}}
{{/each}}

---
{{/each}}

### Database Changes

{{#if DATABASE_CHANGES}}
#### New Tables
{{#each NEW_TABLES}}
**{{this.name}}**
```sql
{{this.schema}}
```

**Indexes:**
{{#each this.indexes}}
- {{this}}
{{/each}}

**Relationships:**
{{#each this.relationships}}
- {{this}}
{{/each}}
{{/each}}

#### Modified Tables
{{#each MODIFIED_TABLES}}
**{{this.name}}**
- Changes: {{this.changes}}
- Migration: {{this.migration_file}}
{{/each}}
{{else}}
No database changes required.
{{/if}}

### API Endpoints

{{#each API_ENDPOINTS}}
#### {{this.method}} {{this.path}}

**Description:** {{this.description}}

**Request:**
```json
{{this.request_example}}
```

**Response ({{this.success_code}}):**
```json
{{this.response_example}}
```

**Error Responses:**
{{#each this.error_responses}}
- **{{this.code}}:** {{this.description}}
{{/each}}

**Authentication:** {{this.auth_required}}
**Authorization:** {{this.authorization}}

---
{{/each}}

## Dependencies

### External Dependencies

{{#if EXTERNAL_DEPENDENCIES}}
{{#each EXTERNAL_DEPENDENCIES}}
- **{{this.name}}** ({{this.version}})
  - Purpose: {{this.purpose}}
  - Installation: `{{this.install_command}}`
  - Documentation: {{this.docs_url}}
{{/each}}
{{else}}
No new external dependencies.
{{/if}}

### Internal Dependencies

{{#if INTERNAL_DEPENDENCIES}}
{{#each INTERNAL_DEPENDENCIES}}
- **{{this.feature}}:** {{this.description}}
  - Depends On: {{this.depends_on}}
  - Impact if Changed: {{this.impact}}
{{/each}}
{{else}}
No internal feature dependencies.
{{/if}}

### Blocking Dependencies

{{#if BLOCKING_DEPENDENCIES}}
{{#each BLOCKING_DEPENDENCIES}}
- **{{this.name}}:** {{this.description}}
  - Status: {{this.status}}
  - ETA: {{this.eta}}
  - Blocker For: {{this.blocker_for}}
{{/each}}
{{else}}
No blocking dependencies.
{{/if}}

## Implementation Notes

### Technical Considerations

{{#each TECHNICAL_CONSIDERATIONS}}
- **{{this.title}}:** {{this.description}}
  - Approach: {{this.approach}}
  - Rationale: {{this.rationale}}
{{/each}}

### Edge Cases

{{#each EDGE_CASES}}
- **{{this.case}}:** {{this.description}}
  - Handling: {{this.handling}}
  - Tests: {{this.test_coverage}}
{{/each}}

### Performance Considerations

{{#each PERFORMANCE_CONSIDERATIONS}}
- **{{this.concern}}:** {{this.description}}
  - Solution: {{this.solution}}
  - Expected Impact: {{this.impact}}
{{/each}}

### Security Considerations

{{#each SECURITY_CONSIDERATIONS}}
- **{{this.concern}}:** {{this.description}}
  - Mitigation: {{this.mitigation}}
  - Validation: {{this.validation}}
{{/each}}

### Known Limitations

{{#if KNOWN_LIMITATIONS}}
{{#each KNOWN_LIMITATIONS}}
- **{{this.limitation}}:** {{this.description}}
  - Impact: {{this.impact}}
  - Future Resolution: {{this.resolution}}
{{/each}}
{{else}}
None identified at this time.
{{/if}}

## File Structure

### Backend Files

**Existing Files (to modify):**
{{#each EXISTING_BACKEND_FILES}}
- `{{this.path}}` - {{this.change_description}}
{{/each}}

**New Files (to create):**
{{#each NEW_BACKEND_FILES}}
- `{{this.path}}` - {{this.description}}
{{/each}}

**Test Files:**
{{#each BACKEND_TEST_FILES}}
- `{{this.path}}` - {{this.description}}
{{/each}}

### Frontend Files

**Existing Files (to modify):**
{{#each EXISTING_FRONTEND_FILES}}
- `{{this.path}}` - {{this.change_description}}
{{/each}}

**New Files (to create):**
{{#each NEW_FRONTEND_FILES}}
- `{{this.path}}` - {{this.description}}
{{/each}}

**Test Files:**
{{#each FRONTEND_TEST_FILES}}
- `{{this.path}}` - {{this.description}}
{{/each}}

### Configuration Files

{{#if CONFIG_FILES}}
{{#each CONFIG_FILES}}
- `{{this.path}}` - {{this.description}}
{{/each}}
{{else}}
No configuration changes required.
{{/if}}

## Implementation State

### Backend Progress

- [{{BACKEND_PROGRESS_CHECK_1}}] {{BACKEND_TASK_1}}
- [{{BACKEND_PROGRESS_CHECK_2}}] {{BACKEND_TASK_2}}
- [{{BACKEND_PROGRESS_CHECK_3}}] {{BACKEND_TASK_3}}
- [{{BACKEND_PROGRESS_CHECK_4}}] {{BACKEND_TASK_4}}

**Backend Progress:** {{BACKEND_PROGRESS}}%

### Frontend Progress

- [{{FRONTEND_PROGRESS_CHECK_1}}] {{FRONTEND_TASK_1}}
- [{{FRONTEND_PROGRESS_CHECK_2}}] {{FRONTEND_TASK_2}}
- [{{FRONTEND_PROGRESS_CHECK_3}}] {{FRONTEND_TASK_3}}
- [{{FRONTEND_PROGRESS_CHECK_4}}] {{FRONTEND_TASK_4}}

**Frontend Progress:** {{FRONTEND_PROGRESS}}%

### Testing Progress

- [{{TEST_PROGRESS_CHECK_1}}] Unit tests written
- [{{TEST_PROGRESS_CHECK_2}}] Integration tests written
- [{{TEST_PROGRESS_CHECK_3}}] E2E tests written
- [{{TEST_PROGRESS_CHECK_4}}] All tests passing

**Testing Progress:** {{TESTING_PROGRESS}}%

### Overall Progress

**Feature Completion:** {{OVERALL_PROGRESS}}%

```
[{{PROGRESS_BAR}}] {{OVERALL_PROGRESS}}%
```

## Quality Checklist

### Code Quality
- [{{QA_CHECK_1}}] Code follows style guide
- [{{QA_CHECK_2}}] No code smells or anti-patterns
- [{{QA_CHECK_3}}] Proper error handling
- [{{QA_CHECK_4}}] Logging implemented
- [{{QA_CHECK_5}}] Comments and documentation

### Testing Quality
- [{{QA_CHECK_6}}] Unit test coverage ≥ 80%
- [{{QA_CHECK_7}}] Integration tests cover happy path
- [{{QA_CHECK_8}}] Integration tests cover error cases
- [{{QA_CHECK_9}}] E2E tests cover user journeys
- [{{QA_CHECK_10}}] All tests passing

### Security Quality
- [{{QA_CHECK_11}}] Input validation implemented
- [{{QA_CHECK_12}}] Authentication/Authorization checked
- [{{QA_CHECK_13}}] No sensitive data in logs
- [{{QA_CHECK_14}}] SQL injection prevention
- [{{QA_CHECK_15}}] XSS prevention

### Performance Quality
- [{{QA_CHECK_16}}] API response time < 200ms
- [{{QA_CHECK_17}}] Database queries optimized
- [{{QA_CHECK_18}}] Frontend load time < 2s
- [{{QA_CHECK_19}}] No N+1 query problems
- [{{QA_CHECK_20}}] Proper caching implemented

### Documentation Quality
- [{{QA_CHECK_21}}] API documented
- [{{QA_CHECK_22}}] README updated
- [{{QA_CHECK_23}}] Feature context updated
- [{{QA_CHECK_24}}] ADRs created (if major decisions)
- [{{QA_CHECK_25}}] User documentation updated

## Open Questions

{{#if OPEN_QUESTIONS}}
{{#each OPEN_QUESTIONS}}
### Question {{@index}}: {{this.question}}

**Context:** {{this.context}}

**Options:**
{{#each this.options}}
- **Option {{@index}}:** {{this.option}}
  - Pros: {{this.pros}}
  - Cons: {{this.cons}}
{{/each}}

**Decision Needed By:** {{this.deadline}}
**Owner:** {{this.owner}}
**Status:** {{this.status}}

---
{{/each}}
{{else}}
No open questions at this time.
{{/if}}

## Decisions Made

{{#each DECISIONS}}
### {{this.date}}: {{this.title}}

**Decision:** {{this.decision}}

**Rationale:** {{this.rationale}}

**Made By:** {{this.decider}}

**ADR:** {{this.adr_reference}}

---
{{/each}}

## Testing Strategy

### Unit Tests

**Framework:** {{UNIT_TEST_FRAMEWORK}}

**Coverage Target:** {{UNIT_TEST_COVERAGE_TARGET}}%

**Key Test Cases:**
{{#each UNIT_TEST_CASES}}
- {{this}}
{{/each}}

### Integration Tests

**Framework:** {{INTEGRATION_TEST_FRAMEWORK}}

**Key Test Scenarios:**
{{#each INTEGRATION_TEST_SCENARIOS}}
- {{this}}
{{/each}}

### E2E Tests

**Framework:** {{E2E_TEST_FRAMEWORK}}

**User Journeys to Test:**
{{#each E2E_TEST_JOURNEYS}}
- {{this}}
{{/each}}

### Test Data

**Fixtures:**
{{#each TEST_FIXTURES}}
- `{{this.path}}` - {{this.description}}
{{/each}}

**Mocks:**
{{#each TEST_MOCKS}}
- {{this}}
{{/each}}

## Deployment Notes

### Database Migrations

{{#if DB_MIGRATIONS}}
**Migration Files:**
{{#each DB_MIGRATIONS}}
- `{{this.file}}` - {{this.description}}
  - Up: {{this.up}}
  - Down: {{this.down}}
{{/each}}

**Migration Order:**
{{#each MIGRATION_ORDER}}
{{@index}}. {{this}}
{{/each}}
{{else}}
No database migrations required.
{{/if}}

### Environment Variables

{{#if ENV_VARIABLES}}
**New Variables:**
{{#each ENV_VARIABLES}}
- `{{this.name}}`: {{this.description}}
  - Required: {{this.required}}
  - Default: {{this.default}}
  - Example: {{this.example}}
{{/each}}
{{else}}
No new environment variables.
{{/if}}

### Deployment Steps

1. {{DEPLOYMENT_STEP_1}}
2. {{DEPLOYMENT_STEP_2}}
3. {{DEPLOYMENT_STEP_3}}
4. {{DEPLOYMENT_STEP_4}}

### Rollback Plan

{{ROLLBACK_PLAN}}

## Monitoring & Observability

### Metrics to Track

{{#each METRICS}}
- **{{this.name}}:** {{this.description}}
  - Type: {{this.type}}
  - Threshold: {{this.threshold}}
  - Alert: {{this.alert}}
{{/each}}

### Logs to Monitor

{{#each LOGS}}
- **{{this.name}}:** {{this.description}}
  - Level: {{this.level}}
  - Pattern: {{this.pattern}}
{{/each}}

### Alerts to Configure

{{#each ALERTS}}
- **{{this.name}}:** {{this.description}}
  - Condition: {{this.condition}}
  - Severity: {{this.severity}}
  - Notification: {{this.notification}}
{{/each}}

## Related Resources

### Documentation
{{#each DOCUMENTATION_LINKS}}
- [{{this.title}}]({{this.url}})
{{/each}}

### Related Features
{{#each RELATED_FEATURES}}
- **{{this.name}}:** {{this.relationship}}
{{/each}}

### ADRs
{{#each RELATED_ADRS}}
- **ADR-{{this.number}}:** {{this.title}}
{{/each}}

### Stories
{{#each RELATED_STORIES}}
- **Story #{{this.id}}:** {{this.title}} ({{this.status}})
{{/each}}

## Timeline

**Feature Started:** {{FEATURE_START_DATE}}
**Target Completion:** {{TARGET_COMPLETION_DATE}}
**Actual Completion:** {{ACTUAL_COMPLETION_DATE}}

**Milestones:**
{{#each MILESTONES}}
- **{{this.date}}:** {{this.milestone}} ({{this.status}})
{{/each}}

## Team Notes

{{TEAM_NOTES}}

### Learnings

{{#if LEARNINGS}}
{{#each LEARNINGS}}
- {{this}}
{{/each}}
{{else}}
To be updated during/after implementation.
{{/if}}

### Challenges Encountered

{{#if CHALLENGES}}
{{#each CHALLENGES}}
- **{{this.challenge}}:** {{this.description}}
  - Solution: {{this.solution}}
  - Impact: {{this.impact}}
{{/each}}
{{else}}
To be updated during/after implementation.
{{/if}}

---

**Created by:** {{CREATED_BY}}
**Created on:** {{CREATED_DATE}}
**Last Updated by:** {{LAST_UPDATED_BY}}

**Next Review:** {{NEXT_REVIEW_DATE}}

---

**Generated by:** SpecOps v2 Context Management System
**Template Version:** 1.0.0
