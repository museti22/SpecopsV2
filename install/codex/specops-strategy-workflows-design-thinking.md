---
description: 'Guide human-centered design process (Empathize → Define → Ideate → Prototype → Test)'
---

IT IS CRITICAL THAT YOU FOLLOW THESE STEPS:

<steps CRITICAL="TRUE">
1. LOAD the FULL workflow file from @specops-v2/modules/strategy/workflows/design-thinking.toon
2. READ its entire contents - this contains the complete workflow definition in TOON format
3. PARSE the TOON format sections (@workflow_steps, @phases, @outputs)
4. EXECUTE the workflow following the 5 Design Thinking phases:
   a. Empathize - User research (interviews, observation, journey mapping)
   b. Define - Synthesize insights into problem statement ("How Might We...?")
   c. Ideate - Generate many solution ideas (quantity over quality)
   d. Prototype - Create low-fidelity prototypes (paper sketches, wireframes)
   e. Test - Validate with real users, gather feedback, iterate
5. CONSULT `@specops-strategy-agents-design-thinking-coach` for phase guidance
6. SUMMARIZE insights, problem statement, validated solution, and next iteration
</steps>

## Workflow Execution Context

This is a **SpecOps v2 Strategy Workflow** for Design Thinking.

**The 5 Phases:**
1. **Empathize** - Understand users deeply
2. **Define** - Problem statement (user-centered)
3. **Ideate** - Generate solutions (brainstorming)
4. **Prototype** - Low-fi prototypes
5. **Test** - User validation and iteration

**Prerequisites:**
- Design challenge or user problem
- Access to users for research/testing

**Outputs:**
- User insights from research
- Validated problem statement
- Solution ideas (20-50+)
- Testable prototype
- User feedback and next iteration

**Next Steps After Completion:**
- Run `@specops-core-workflows-product-brief` to document validated solution
- Run `@specops-core-workflows-architecture` to design technical implementation
