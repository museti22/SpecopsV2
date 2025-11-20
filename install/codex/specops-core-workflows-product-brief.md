---
description: 'Create comprehensive Product Brief with vision, goals, features, and success metrics'
---

IT IS CRITICAL THAT YOU FOLLOW THESE STEPS:

<steps CRITICAL="TRUE">
1. LOAD the FULL workflow file from @specops-v2/modules/core/workflows/product-brief.toon
2. READ its entire contents - this contains the complete workflow definition in TOON format
3. PARSE the TOON format sections (lines starting with @):
   - @specops/workflow - metadata
   - @description - workflow purpose
   - @workflow_steps - sequential steps to execute
   - @outputs - expected deliverables
   - @integration - how this connects to other workflows
4. EXECUTE the workflow following these rules:
   a. Process each @workflow_step sequentially
   b. For each step, follow the instructions exactly as written
   c. Use the templates and examples provided in the step
   d. Generate outputs as specified in @outputs section
   e. Save artifacts after completing each major section
5. VALIDATE outputs meet the acceptance criteria
6. SUMMARIZE what was created and next recommended steps
</steps>

## TOON Format Parsing

The .toon file uses a structured format:
- Sections start with `@section_name`
- Multi-line content follows after section declaration
- Sub-sections use indentation
- Lists use `-` prefix
- Code blocks use standard markdown triple backticks

## Workflow Execution Context

This is a **SpecOps v2 Core Workflow** for creating Product Briefs.

**Prerequisites:**
- Project context (what are you building?)
- Target users/audience
- Business goals

**Outputs:**
- product-brief.md - Complete product brief document
- Clear MVP feature list
- Success metrics defined
- Technical constraints documented

**Next Steps After Completion:**
- Run `@specops-core-workflows-architecture` to design technical solution
- Or run `@specops-creative-workflows-brainstorming` to explore more ideas first
