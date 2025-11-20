# Strategy Module 📊

Workflows y agentes para **estrategia, innovación y design thinking**.

---

## Workflows

### 1. design-thinking.toon 🎨

**Human-centered design process**

```bash
/design-thinking
```

**Las 5 Fases del Design Thinking:**

#### 1. Empathize 💙
**Entender profundamente a los usuarios**
- User interviews
- Observation (shadowing)
- Journey mapping
- Empathy mapping

**Output:** User insights, pain points, needs, desires

---

#### 2. Define 📝
**Sintetizar insights en problem statement**
- "How Might We...?" format
- User-centered (not technology-centered)
- Specific yet flexible

**Template:**
```
[User] needs a way to [need]
because [insight].
```

**Output:** Clear, actionable problem statement

---

#### 3. Ideate 💡
**Generar muchas posibles soluciones**
- Quantity over quality
- Wild ideas welcome
- Build on others' ideas
- Use brainstorming techniques

**Output:** 20-50+ solution ideas

---

#### 4. Prototype 🛠️
**Crear prototipos low-fidelity**
- Paper sketches
- Wireframes
- Mockups
- Role-play scenarios
- Storyboards

**Principio:** Fail fast, learn faster

**Output:** Testable prototype

---

#### 5. Test 🔬
**Validar con usuarios reales**
- Show prototype to users
- Observe reactions
- Ask questions
- Gather feedback
- Iterate based on learnings

**Output:** User feedback, insights, next iteration

---

## Agentes

### 1. design-thinking-coach 🎨

**Expert facilitator of Design Thinking**

- **Expertise:** 10+ años con IDEO methodology
- **Especialización:** Human-centered design, design sprints
- **Style:** User-focused, empathetic, iterative
- **Metodología:** IDEO Design Thinking

**Responsabilidades:**
- Facilitate empathy research
- Synthesize insights into problem statements
- Guide ideation sessions
- Coach rapid prototyping
- Facilitate user testing

**Principios clave:**
1. **User-centered:** Siempre empieza con el usuario
2. **Prototype before building:** Fail fast, learn faster
3. **Embrace failure:** Cada fallo es aprendizaje
4. **Iterate rapidly:** Build → Test → Learn → Repeat
5. **Bias toward action:** Prototype, don't just discuss

---

## Uso Típico

### Ejemplo: Diseñar Feature para App

```bash
/design-thinking

Challenge: "Users struggle to find relevant content in our app"

Phase 1 - Empathize:
- Interviewed 12 users
- Observed usage sessions
- Created journey map
- Key insight: Users don't know where to start, feel overwhelmed

Phase 2 - Define:
Problem statement: "New users need a way to discover personalized content quickly because they feel overwhelmed by too many options and don't know where to start."

Phase 3 - Ideate:
Generated 35 ideas:
- AI-powered onboarding quiz
- Smart content recommendations
- Curated collections by topic
- Quick-start guided tour
- Social recommendations

Phase 4 - Prototype:
Created paper wireframes for:
1. Onboarding quiz (5 questions → personalized feed)
2. Smart home page with recommended content

Phase 5 - Test:
Showed wireframes to 8 users:
✅ Loved onboarding quiz concept
✅ Wanted quiz to be quick (< 2 min)
❌ Recommended content felt generic
→ Iterate: Combine quiz with social signals

Next iteration: Prototype v2 with refined recommendations
```

---

## Design Thinking vs Other Approaches

| Approach | Best For | Key Difference |
|----------|----------|----------------|
| **Design Thinking** | Unknown problems, innovation | User research first, iterate fast |
| **Waterfall** | Well-defined requirements | Plan everything upfront |
| **Agile** | Known problem, iterative development | Ship features incrementally |
| **Lean Startup** | Business model validation | Build-Measure-Learn |

**Use Design Thinking cuando:**
- No estás seguro del problema real
- Necesitas innovar (no solo optimizar)
- Quieres diseño centrado en el usuario
- Necesitas validar assumptions rápidamente

---

## Integración con Core SpecOps

**Design Thinking → Product Development:**
1. `/design-thinking` → Discover user needs, prototype solution
2. `/product-brief` → Document validated solution
3. `/architecture` → Design technical implementation
4. `/dev-story` → Build validated features

**Workflow ideal:**
```
User Research (Design Thinking)
         ↓
    Validated Problem
         ↓
    Product Brief
         ↓
   Architecture Design
         ↓
   Implementation (Dev Story)
         ↓
    User Testing (Design Thinking Test phase)
```

---

## Tools & Templates

### Empathy Map Template
```
┌─────────────────┐
│   SAYS          │  What do they say?
├─────────────────┤
│   THINKS        │  What do they think?
├─────────────────┤
│   DOES          │  What do they do?
├─────────────────┤
│   FEELS         │  What do they feel?
└─────────────────┘
    PAIN POINTS / GAINS
```

### How Might We Template
```
How might we [action] for [user] so that [benefit]?

Example:
How might we simplify onboarding for new users so that they discover relevant content in under 2 minutes?
```

### User Journey Map
```
Stage:  [Discovery] → [Consideration] → [Purchase] → [Use] → [Loyalty]

Doing:  [Actions at each stage]
Thinking: [Thoughts at each stage]
Feeling: [Emotions - use emoji scale 😊😐😔]
Pain Points: [Where they struggle]
Opportunities: [Where we can improve]
```

---

## Best Practices

**Empathize:**
- ✅ Interview diverse users (not just power users)
- ✅ Observe actual behavior (not just ask)
- ✅ Ask "why?" 5 times to get deeper
- ✅ Look for workarounds (signs of unmet needs)

**Define:**
- ✅ Use "How Might We..." format
- ✅ Make it specific but not prescriptive
- ✅ Focus on user need, not solution
- ✅ Validate problem statement with users

**Ideate:**
- ✅ Generate many ideas (quantity)
- ✅ Defer judgment
- ✅ Build on others' ideas
- ✅ Encourage wild ideas

**Prototype:**
- ✅ Start with paper/sketches
- ✅ Low-fidelity is OK (and faster)
- ✅ Make it testable
- ✅ Don't spend days perfecting

**Test:**
- ✅ Test with real users
- ✅ Observe, don't just ask
- ✅ Look for confusion, friction
- ✅ Iterate based on feedback

---

## Resources

- **IDEO Design Thinking:** https://www.ideou.com/
- **Stanford d.school:** https://dschool.stanford.edu/
- **Book:** "The Design of Everyday Things" - Don Norman
- **Book:** "Sprint" - Jake Knapp (Google Ventures)

---

**Versión:** 2.0.0
**Última actualización:** 2025-11-18
