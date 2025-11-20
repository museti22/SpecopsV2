---
description: 'Facilitate interactive brainstorming sessions using proven creative techniques'
---

IT IS CRITICAL THAT YOU FOLLOW THESE STEPS:

<steps CRITICAL="TRUE">
1. LOAD the FULL workflow file from @specops-v2/modules/creative/workflows/brainstorming.toon
2. READ its entire contents - this contains the complete workflow definition in TOON format
3. PARSE the TOON format sections (@workflow_steps, @techniques, @outputs)
4. EXECUTE the workflow following these rules:
   a. Process each @workflow_step sequentially
   b. Apply selected creative technique (Mind Map, SCAMPER, Six Thinking Hats, etc.)
   c. Facilitate divergent thinking (generate maximum ideas, no judgment)
   d. Facilitate convergent thinking (evaluate and prioritize)
   e. Refine top ideas and create action plan
   f. Save brainstorming-output.md with all ideas and action plan
5. CONSULT `@specops-creative-agents-brainstorming-coach` for facilitation guidance
6. SUMMARIZE ideas generated, top picks, and next steps
</steps>

## Workflow Execution Context

This is a **SpecOps v2 Creative Workflow** for brainstorming sessions.

**Creative Techniques Available:**
- Mind Map - Visual exploration
- SCAMPER - Systematic innovation
- Six Thinking Hats - 6 perspectives
- Random Word - Forced associations
- Reverse Thinking - Inverse problem solving
- Brainwriting - Silent generation

**Prerequisites:**
- Topic or challenge to brainstorm
- Context and constraints
- Target outcome

**Outputs:**
- brainstorming-output.md - Raw ideas (20-100+)
- Ideas categorized by theme
- Top 5-10 refined ideas
- Action plan with next steps

**Next Steps After Completion:**
- Run `@specops-core-workflows-product-brief` to document best idea
- Or run `@specops-creative-workflows-storytelling` to craft pitch
