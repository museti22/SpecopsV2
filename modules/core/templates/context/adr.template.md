# ADR-{{ADR_NUMBER}}: {{DECISION_TITLE}}

**Date:** {{DATE}}
**Status:** {{STATUS}}
**Deciders:** {{DECIDERS}}
**Technical Story:** {{TECHNICAL_STORY}}

## Context

{{CONTEXT_DESCRIPTION}}

### Problem Statement

{{PROBLEM_STATEMENT}}

### Forces at Play

{{#each FORCES}}
- {{this}}
{{/each}}

### Constraints

{{#each CONSTRAINTS}}
- {{this}}
{{/each}}

### Assumptions

{{#each ASSUMPTIONS}}
- {{this}}
{{/each}}

## Decision

{{DECISION_DESCRIPTION}}

### What We Will Do

{{WHAT_WE_WILL_DO}}

### Implementation Details

{{IMPLEMENTATION_DETAILS}}

## Rationale

{{RATIONALE}}

### Key Factors

{{#each KEY_FACTORS}}
- **{{this.factor}}:** {{this.explanation}}
{{/each}}

### Why This Solution

{{WHY_THIS_SOLUTION}}

## Consequences

### Positive Consequences ✅

{{#each POSITIVE_CONSEQUENCES}}
- **{{this.title}}:** {{this.description}}
{{/each}}

### Negative Consequences ❌

{{#each NEGATIVE_CONSEQUENCES}}
- **{{this.title}}:** {{this.description}}
  - Mitigation: {{this.mitigation}}
{{/each}}

### Neutral Consequences ⚪

{{#each NEUTRAL_CONSEQUENCES}}
- **{{this.title}}:** {{this.description}}
{{/each}}

## Alternatives Considered

### Alternative 1: {{ALTERNATIVE_1_NAME}}

**Description:**
{{ALTERNATIVE_1_DESCRIPTION}}

**Pros:**
{{#each ALTERNATIVE_1_PROS}}
- {{this}}
{{/each}}

**Cons:**
{{#each ALTERNATIVE_1_CONS}}
- {{this}}
{{/each}}

**Why Rejected:**
{{ALTERNATIVE_1_REJECTION_REASON}}

---

### Alternative 2: {{ALTERNATIVE_2_NAME}}

**Description:**
{{ALTERNATIVE_2_DESCRIPTION}}

**Pros:**
{{#each ALTERNATIVE_2_PROS}}
- {{this}}
{{/each}}

**Cons:**
{{#each ALTERNATIVE_2_CONS}}
- {{this}}
{{/each}}

**Why Rejected:**
{{ALTERNATIVE_2_REJECTION_REASON}}

---

{{#if ALTERNATIVE_3_NAME}}
### Alternative 3: {{ALTERNATIVE_3_NAME}}

**Description:**
{{ALTERNATIVE_3_DESCRIPTION}}

**Pros:**
{{#each ALTERNATIVE_3_PROS}}
- {{this}}
{{/each}}

**Cons:**
{{#each ALTERNATIVE_3_CONS}}
- {{this}}
{{/each}}

**Why Rejected:**
{{ALTERNATIVE_3_REJECTION_REASON}}
{{/if}}

## Comparison Matrix

| Criteria | {{DECISION_TITLE}} | {{ALTERNATIVE_1_NAME}} | {{ALTERNATIVE_2_NAME}} |
|----------|-------------------|----------------------|----------------------|
| {{CRITERIA_1}} | {{DECISION_CRITERIA_1}} | {{ALT1_CRITERIA_1}} | {{ALT2_CRITERIA_1}} |
| {{CRITERIA_2}} | {{DECISION_CRITERIA_2}} | {{ALT1_CRITERIA_2}} | {{ALT2_CRITERIA_2}} |
| {{CRITERIA_3}} | {{DECISION_CRITERIA_3}} | {{ALT1_CRITERIA_3}} | {{ALT2_CRITERIA_3}} |
| {{CRITERIA_4}} | {{DECISION_CRITERIA_4}} | {{ALT1_CRITERIA_4}} | {{ALT2_CRITERIA_4}} |

## Implementation Plan

### Phase 1: {{PHASE_1_NAME}}
{{#each PHASE_1_TASKS}}
- [ ] {{this}}
{{/each}}

### Phase 2: {{PHASE_2_NAME}}
{{#each PHASE_2_TASKS}}
- [ ] {{this}}
{{/each}}

{{#if PHASE_3_NAME}}
### Phase 3: {{PHASE_3_NAME}}
{{#each PHASE_3_TASKS}}
- [ ] {{this}}
{{/each}}
{{/if}}

**Timeline:** {{IMPLEMENTATION_TIMELINE}}
**Estimated Effort:** {{IMPLEMENTATION_EFFORT}}

## Validation

### Success Criteria

{{#each SUCCESS_CRITERIA}}
- [ ] {{this}}
{{/each}}

### Metrics to Track

{{#each METRICS}}
- **{{this.name}}:** {{this.description}}
  - Target: {{this.target}}
  - How to Measure: {{this.measurement}}
{{/each}}

### Review Schedule

- **First Review:** {{FIRST_REVIEW_DATE}}
- **Frequency:** {{REVIEW_FREQUENCY}}
- **Criteria for Revision:** {{REVISION_CRITERIA}}

## Risks & Mitigations

{{#each RISKS}}
### Risk: {{this.name}}

**Probability:** {{this.probability}}
**Impact:** {{this.impact}}
**Risk Level:** {{this.level}}

**Description:**
{{this.description}}

**Mitigation Strategy:**
{{this.mitigation}}

**Contingency Plan:**
{{this.contingency}}
{{/each}}

## Dependencies

### Technical Dependencies
{{#each TECHNICAL_DEPENDENCIES}}
- **{{this.name}}:** {{this.description}}
  - Version: {{this.version}}
  - Critical: {{this.critical}}
{{/each}}

### Organizational Dependencies
{{#each ORGANIZATIONAL_DEPENDENCIES}}
- {{this}}
{{/each}}

### Blocking Issues
{{#if BLOCKING_ISSUES}}
{{#each BLOCKING_ISSUES}}
- {{this}}
{{/each}}
{{else}}
None at this time.
{{/if}}

## References

### Documentation
{{#each DOCUMENTATION_REFS}}
- [{{this.title}}]({{this.url}})
{{/each}}

### Research
{{#each RESEARCH_REFS}}
- [{{this.title}}]({{this.url}})
{{/each}}

### Related ADRs
{{#each RELATED_ADRS}}
- **ADR-{{this.number}}:** {{this.title}} ({{this.relationship}})
{{/each}}

### Discussions
{{#each DISCUSSIONS}}
- [{{this.title}}]({{this.url}}) - {{this.date}}
{{/each}}

## Notes

{{ADDITIONAL_NOTES}}

### Open Questions

{{#if OPEN_QUESTIONS}}
{{#each OPEN_QUESTIONS}}
- [ ] {{this}}
{{/each}}
{{else}}
None at this time.
{{/if}}

### Follow-up Actions

{{#each FOLLOW_UP_ACTIONS}}
- [ ] {{this.action}} (Owner: {{this.owner}}, Due: {{this.due}})
{{/each}}

### Lessons Learned

{{#if LESSONS_LEARNED}}
{{#each LESSONS_LEARNED}}
- {{this}}
{{/each}}
{{else}}
To be updated after implementation.
{{/if}}

---

## Status Legend

- **Proposed:** Decision is proposed but not yet approved
- **Accepted:** Decision is approved and being implemented
- **Implemented:** Decision is fully implemented
- **Deprecated:** Decision is no longer recommended
- **Superseded:** Decision has been replaced by another ADR (see references)

---

**Created by:** {{CREATED_BY}}
**Last Updated:** {{LAST_UPDATED}}
**Last Updated By:** {{LAST_UPDATED_BY}}

**Next Review:** {{NEXT_REVIEW_DATE}}

---

**Generated by:** SpecOps v2 Context Management System
**Template Version:** 1.0.0
