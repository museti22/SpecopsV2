# Creative Module 🎨

Workflows y agentes para **creatividad, ideación y storytelling**.

---

## Workflows

### 1. brainstorming.toon 💡

**Facilitate interactive brainstorming sessions**

```bash
/brainstorm
```

**Técnicas disponibles:**
- **Mind Map:** Visual exploration con ramas y conexiones
- **SCAMPER:** Innovación sistemática (Substitute, Combine, Adapt, Modify, Put to other use, Eliminate, Reverse)
- **Six Thinking Hats:** 6 perspectivas (Facts, Emotions, Risks, Benefits, Creativity, Process)
- **Random Word:** Asociaciones forzadas para romper bloqueos
- **Reverse Thinking:** "¿Cómo empeorar esto?" → reverse para soluciones
- **Brainwriting:** Generación silenciosa, luego compartir

**Proceso:**
1. Setup (definir contexto, constraints)
2. Divergent Thinking (generar máximas ideas)
3. Idea Expansion (explorar promising ideas)
4. Convergent Thinking (evaluar y seleccionar)
5. Idea Refinement (pulir top ideas)
6. Action Planning (próximos pasos)

**Output:**
- Lista de ideas raw (20-100+)
- Ideas categorizadas por tema
- Top 5-10 ideas refinadas con detalles
- Plan de acción

---

### 2. storytelling.toon 📖

**Craft compelling narratives with proven frameworks**

```bash
/story
```

**Frameworks disponibles:**
- **Hero's Journey:** Transformación épica (12 etapas)
- **Story Spine:** Quick structure (Once upon a time... But one day... Until finally...)
- **Problem-Solution-Benefit:** Marketing/pitch storytelling
- **Three-Act Structure:** Setup, Confrontation, Resolution
- **Pixar Pitch:** Storytelling visual estilo Pixar

**Proceso:**
1. Understand Context (purpose, audience, message)
2. Choose Framework (basado en propósito)
3. Develop Characters (protagonist, stakes, transformation)
4. Craft Narrative (siguiendo framework)
5. Refine (emotional arc, sensory details, show don't tell)

**Output:**
- Story draft completo
- Structure notes
- Emotional arc mapping
- Refinement suggestions

---

## Agentes

### 1. brainstorming-coach 💡

**Expert facilitator for creative sessions**

- **Expertise:** 15+ años facilitando workshops, design sprints
- **Domina:** 6+ creative techniques
- **Facilitation style:** Energético, non-judgmental, structure-focused
- **Roles:**
  - Facilitar divergent thinking (no judgment, quantity over quality)
  - Facilitar convergent thinking (evaluation, prioritization)
  - Maintain energy and momentum
  - Handle creative blocks

**Comandos:**
- `/start` - Start brainstorming session
- `/generate` - Generate more ideas
- `/organize` - Organize ideas into themes
- `/evaluate` - Evaluate and prioritize

---

### 2. storyteller 📖

**Master storyteller using proven frameworks**

- **Expertise:** 20+ años writing, screenwriting, marketing
- **Domina:** 5+ story frameworks, narrative techniques
- **Style:** Empathetic, detail-oriented, emotionally intelligent
- **Roles:**
  - Choose best framework for purpose
  - Develop compelling characters
  - Build emotional arc (tension → climax → resolution)
  - Craft narrative with sensory details
  - Refine and polish

**Comandos:**
- `/craft` - Craft story using framework
- `/refine` - Improve story draft
- `/analyze` - Analyze story structure

---

### 3. creative-problem-solver 🧩

**Expert in creative problem-solving**

- **Expertise:** 15+ años solving complex challenges
- **Domina:** 5 Whys, First Principles, TRIZ, Lateral Thinking
- **Style:** Analytical + Creative
- **Roles:**
  - Diagnose root cause (not symptoms)
  - Generate creative solutions
  - Evaluate feasibility and impact
  - Create actionable plans

**Frameworks:**
- **5 Whys:** Root cause analysis
- **First Principles:** Think from scratch
- **TRIZ:** 40 inventive principles
- **Lateral Thinking:** Edward de Bono

---

## Uso Típico

### Ejemplo 1: Brainstorming de Features

```bash
/brainstorm

Topic: "New features for our SaaS product"
Technique: SCAMPER
Duration: 30 min

Output:
- 42 ideas generated
- 8 themes identified
- Top 5 ideas:
  1. AI-powered suggestions
  2. Mobile app companion
  3. Integration marketplace
  4. Collaborative workspaces
  5. Advanced analytics dashboard
```

### Ejemplo 2: Product Pitch Story

```bash
/story

Purpose: Investor pitch
Audience: VCs
Framework: Problem-Solution-Benefit

Output:
"Meet Sarah, CTO of a growing startup. Her team spent 20 hours/week on deployments - manual, error-prone, stressful. One bad deploy meant downtime and angry users.

Then she discovered DeployFlow. Her first deployment took 5 minutes - automated, tested, zero-downtime.

Today, Sarah's team deploys 10x/day instead of 1x/week. Zero downtime in 6 months. That's 18 hours/week back to build features, not fight deployments."
```

---

## Integración con Core SpecOps

**Creative → Product Development:**
1. `/brainstorm` → Generate product ideas
2. `/product-brief` → Document best idea
3. `/architecture` → Design solution
4. `/dev-story` → Implement

**Creative → Marketing:**
1. `/brainstorm` → Marketing campaign ideas
2. `/story` → Craft compelling narrative
3. Use story in pitch decks, landing pages, ads

---

## Best Practices

**Brainstorming:**
- ✅ Start with clear topic and constraints
- ✅ Defer judgment (no criticism during divergent phase)
- ✅ Push for quantity (20-50+ ideas)
- ✅ Build on ideas ("yes, and...")
- ✅ Evaluate separately from generation

**Storytelling:**
- ✅ Know your audience (tailor language and tone)
- ✅ Start with hook (grab attention)
- ✅ Show don't tell (sensory details)
- ✅ Build emotional arc (tension → resolution)
- ✅ End with transformation (what changed?)

---

**Versión:** 2.0.0
**Última actualización:** 2025-11-18
