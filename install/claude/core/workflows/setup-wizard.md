---
description: 'Interactive setup wizard for beginners to create a new project from scratch with zero technical knowledge required'
---

IT IS CRITICAL THAT YOU FOLLOW THESE STEPS:

<steps CRITICAL="TRUE">
1. LOAD the FULL workflow file from @specops-v2/modules/core/workflows/setup-wizard.toon
2. READ its entire contents - this contains the complete workflow definition in TOON format
3. PARSE the TOON format sections (@workflow_steps, @outputs, @guided_mode)
4. EXECUTE the workflow following these rules:
   a. DETECT user experience level (beginner/intermediate/advanced)
   b. ACTIVATE guided-mode agent for beginners
   c. GUIDE through environment detection (WSL/Windows/Mac/Linux)
   d. VERIFY prerequisites (Docker, Git, Node, Go)
   e. SELECT project type (fullstack-web, api-only, landing-page, dashboard, ecommerce, saas)
   f. GENERATE project structure
   g. CONFIGURE Docker Compose
   h. INSTALL dependencies (Go modules, npm packages)
   i. INITIALIZE database with schema
   j. BUILD and RUN first deployment
   k. VERIFY everything works
   l. GENERATE setup report
5. CONSULT devops-expert and guided-mode agents throughout
6. ADAPTIVE: Explanation depth adjusts to user level
7. ESTIMATED TIME: 5-10 minutes
</steps>

## Workflow Execution Context

This is a **SpecOps v2 Core Workflow** for creating new projects from scratch.

**Perfect for:**
- Complete beginners (no programming experience needed!)
- Creating new projects quickly
- Zero configuration - everything automated

**User Levels:**
- 🌱 **Beginner**: Detailed explanations with analogies, guided every step
- 🌿 **Intermediate**: Moderate explanations, technical assistance when needed
- 🌳 **Advanced**: Minimal explanations, fast-track mode

**Project Types:**

| Type | Best For | Example |
|------|----------|---------|
| **Full-Stack Web App** | Complete applications | Social network, project tool |
| **API-Only** | Mobile app backends | REST API for mobile app |
| **Landing Page** | Marketing sites | Portfolio, company website |
| **Dashboard** | Data visualization | Analytics dashboard |
| **E-Commerce** | Online stores | Product marketplace |
| **SaaS** | Subscription services | Your own SaaS product |

**Prerequisites:**
- Empty directory or new project location
- Docker Desktop installed and running
- Git installed
- Node.js 24.11.1 installed
- Go 1.25.4 installed

**What Gets Created:**
```
my-project/
├── backend/              ← Go + Fiber + GORM 1.25.12
├── frontend/             ← Svelte 5 + SvelteKit
├── docker/               ← Docker Compose config
│   ├── docker-compose.yml
│   ├── Dockerfile.backend
│   └── Dockerfile.frontend
├── scripts/              ← Helper scripts
│   ├── dev.sh            ← Start development
│   ├── test.sh           ← Run tests
│   └── deploy.sh         ← Deploy to production
├── .specops/             ← SpecOps configuration
│   ├── config/
│   └── context/
├── README.md             ← Project documentation
└── SETUP-REPORT.md       ← What was created
```

**Outputs:**
- Fully working application
- Database initialized with schema
- Development environment ready
- Tests passing
- README.md with instructions
- SETUP-REPORT.md with next steps

**URLs After Setup:**
- Frontend: http://localhost:3000
- Backend API: http://localhost:8080
- API Docs: http://localhost:8080/swagger
- Database: localhost:5432

**Next Steps After Completion:**
- Open http://localhost:3000 to see your app
- Read README.md for project overview
- Read SETUP-REPORT.md for what was created
- Start adding features with `/dev-story`
- Run `/product-brief` to plan your roadmap
