---
description: 'Design technical architecture following Clean Architecture (4 layers: domain, application, infrastructure, presentation)'
---

IT IS CRITICAL THAT YOU FOLLOW THESE STEPS:

<steps CRITICAL="TRUE">
1. LOAD the FULL workflow file from @specops-v2/modules/core/workflows/architecture.toon
2. READ its entire contents - this contains the complete workflow definition in TOON format
3. PARSE the TOON format sections (@specops/workflow, @workflow_steps, @outputs, @integration)
4. EXECUTE the workflow following these rules:
   a. Process each @workflow_step sequentially
   b. Design 4-layer Clean Architecture (domain → application → infrastructure → presentation)
   c. Create ERD diagrams using provided templates
   d. Define API specifications (endpoints, requests, responses)
   e. Document technology stack (Go, Fiber, GORM, Svelte, PostgreSQL)
   f. Save architecture.md and diagrams
5. VALIDATE architecture meets Clean Architecture principles
6. SUMMARIZE architecture decisions and next steps
</steps>

## Workflow Execution Context

This is a **SpecOps v2 Core Workflow** for designing technical architecture.

**Prerequisites:**
- product-brief.md (from `@specops-core-workflows-product-brief`)
- Understanding of Clean Architecture principles
- Stack technology knowledge (Go, Fiber, GORM, Svelte, PostgreSQL)

**Outputs:**
- architecture.md - Complete architecture document
- ERD diagrams (entities, relationships)
- API specifications (endpoints, contracts)
- Layer design (4 layers with clear boundaries)
- Technology stack decisions documented

**Next Steps After Completion:**
- Run `@specops-core-workflows-dev-story` to implement features
- Consult `@specops-core-agents-arch-enforcer` to validate architecture compliance
