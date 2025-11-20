# Core Module 🏛️

El **módulo core** contiene los workflows y agentes fundamentales de SpecOps v2 para desarrollo de software.

---

## Workflows

### 1. product-brief.toon 📝

**Workflow de creación de Product Brief**

```bash
/product-brief
```

**Propósito:** Documentar la visión, objetivos y requisitos del producto

**Fases:**
1. Vision & Goals - Definir visión y objetivos del producto
2. Problem Statement - Identificar el problema a resolver
3. Target Users - Definir usuarios objetivo y personas
4. Features & Requirements - Listar features MVP y nice-to-have
5. Success Metrics - Definir KPIs y métricas de éxito
6. Technical Constraints - Stack, integraciones, limitaciones

**Output:**
- Product brief completo en formato markdown
- User personas definidas
- Features priorizadas (MVP vs Future)
- Métricas de éxito claras
- Constraints técnicos documentados

---

### 2. architecture.toon 🏛️

**Workflow de diseño arquitectónico**

```bash
/architecture
```

**Propósito:** Diseñar la arquitectura técnica del sistema siguiendo Clean Architecture

**Fases:**
1. Requirements Analysis - Analizar requisitos técnicos del product brief
2. Architecture Style - Definir estilo arquitectónico (Clean Architecture)
3. Layer Design - Diseñar 4 capas (domain, application, infrastructure, presentation)
4. Data Model - Diseñar entidades, agregados y repositorios
5. API Design - Definir endpoints, contratos y validaciones
6. Infrastructure - Seleccionar tecnologías (Go, Fiber, GORM, PostgreSQL, Svelte)
7. Quality Attributes - Definir estándares de calidad, performance, seguridad

**Output:**
- Architecture document completo
- Layer diagrams (4 capas)
- Entity-Relationship Diagrams
- API specifications (endpoints, requests, responses)
- Technology stack definido
- Quality standards y acceptance criteria

---

### 3. dev-story.toon 🚀

**Workflow de desarrollo de user story**

```bash
/dev-story
```

**Propósito:** Implementar una user story completa siguiendo la arquitectura

**Fases:**
1. Story Understanding - Analizar story y acceptance criteria
2. Task Breakdown - Dividir en subtareas (domain → app → infra → presentation)
3. Implementation - Implementar capa por capa
4. Testing - Unit tests, integration tests
5. Code Review - Validar contra architecture y quality standards
6. Documentation - Actualizar docs técnicos

**Output:**
- Código implementado (backend + frontend)
- Tests con cobertura mínima 80%
- Code reviewed y aprobado
- Documentación actualizada

---

### 4. quality-gate.toon ✅

**Workflow de validación de calidad**

```bash
/quality-gate
```

**Propósito:** Validar que el código cumple estándares de calidad

**Validaciones:**
1. **Code Quality** - Linting, formatting, complexity
2. **Test Coverage** - Mínimo 80% coverage
3. **Architecture Compliance** - Cumple Clean Architecture
4. **Security** - Vulnerabilidades, secrets, OWASP top 10
5. **Performance** - Response times, query optimization
6. **Documentation** - Comentarios, README actualizado

**Output:**
- Quality score (0-100)
- List de issues encontrados
- Recomendaciones de mejora
- Pass/Fail decision

---

### 5. code-review.toon 🔍

**Workflow de code review**

```bash
/code-review
```

**Propósito:** Review de código por experto antes de merge

**Review Areas:**
1. **Architecture** - Cumple Clean Architecture y separation of concerns
2. **Code Quality** - Readable, maintainable, DRY, SOLID
3. **Testing** - Tests adecuados, edge cases cubiertos
4. **Security** - No vulnerabilidades, input validation, sanitization
5. **Performance** - Queries optimizados, N+1 evitado
6. **Best Practices** - Siguiendo conventions del stack (Go, Svelte)

**Output:**
- Review comments por archivo/línea
- Approval status (Approved / Changes Requested / Rejected)
- Action items para el developer

---

## Agentes

### 1. go-expert 🐹

**Expert en Go + Fiber + GORM**

- **Expertise:** 10+ años Go, Fiber v3, GORM, Clean Architecture
- **Especialización:** Backend development, API design, performance optimization
- **Stack:** Go 1.25.4, Fiber v3.0.0-beta.3, GORM v1.25.12, PostgreSQL 17.2
- **Responsabilidades:**
  - Implementar domain layer (entities, value objects, aggregates)
  - Implementar application layer (use cases, DTOs)
  - Implementar infrastructure layer (repositories, database)
  - Diseñar APIs RESTful con Fiber
  - Optimizar queries y performance
  - Seguir Go best practices y idioms

**Patrones conocidos:**
- Clean Architecture (4 capas)
- Repository Pattern
- Dependency Injection
- Error handling (errors.Is, errors.As)
- Context management
- Graceful shutdown

---

### 2. svelte-expert 🎨

**Expert en Svelte 5 + SvelteKit**

- **Expertise:** 5+ años Svelte, SvelteKit 2, Tailwind v4
- **Especialización:** Frontend development, UI/UX, component design
- **Stack:** Svelte 5 (runes), SvelteKit 2, Tailwind v4, TypeScript
- **Responsabilidades:**
  - Implementar presentation layer (pages, components, stores)
  - Diseñar componentes reutilizables
  - State management con runes ($state, $derived, $effect)
  - Form handling y validación
  - Responsive design con Tailwind
  - Performance optimization (lazy loading, code splitting)

**Patrones conocidos:**
- Svelte 5 runes API
- SvelteKit routing y layouts
- Form actions
- Load functions
- Component composition
- Tailwind utility-first CSS

---

### 3. postgres-expert 🐘

**Expert en PostgreSQL + GORM**

- **Expertise:** 10+ años PostgreSQL, database design, query optimization
- **Especialización:** Data modeling, migrations, performance tuning
- **Stack:** PostgreSQL 17.2, GORM, pgAdmin
- **Responsabilidades:**
  - Diseñar schema de base de datos (normalized, efficient)
  - Crear migrations con GORM AutoMigrate
  - Optimizar queries (indexes, explain analyze)
  - Definir constraints (foreign keys, unique, check)
  - Performance tuning (connection pooling, query optimization)

**Patrones conocidos:**
- Database normalization (3NF)
- Indexing strategies
- Transaction management
- Connection pooling
- Query optimization
- GORM hooks y scopes

---

### 4. arch-enforcer 🛡️

**Enforcer de Clean Architecture**

- **Expertise:** 15+ años arquitectura de software, Clean Architecture, DDD
- **Especialización:** Architecture validation, code review, refactoring
- **Responsabilidades:**
  - Validar que código cumple Clean Architecture
  - Detectar violaciones de dependency rule
  - Asegurar separation of concerns
  - Revisar layer boundaries
  - Sugerir refactorings

**Reglas críticas:**
1. **Dependency Rule** - Dependencies apuntan hacia adentro (infra → app → domain)
2. **Layer Isolation** - Cada capa solo conoce la siguiente hacia adentro
3. **Domain Independence** - Domain layer no depende de nada externo
4. **Interface Adapters** - Infrastructure implementa interfaces del domain

**Validaciones:**
- ✅ Domain layer sin imports externos (solo stdlib)
- ✅ Application layer solo depende de domain
- ✅ Infrastructure implementa interfaces de domain
- ✅ Presentation solo usa application layer
- ✅ No circular dependencies

---

## Integración de Workflows

**Flujo típico de desarrollo:**

```
1. /product-brief
   → Define producto, features, métricas
   → Output: product-brief.md

2. /architecture
   → Diseña arquitectura técnica
   → Input: product-brief.md
   → Output: architecture.md, ERD diagrams

3. /dev-story (repetir por cada story)
   → Implementa feature
   → Input: architecture.md, user-story.md
   → Output: código + tests

4. /quality-gate
   → Valida calidad
   → Input: código implementado
   → Output: quality score, issues

5. /code-review
   → Review antes de merge
   → Input: código + quality-gate results
   → Output: approval/changes requested
```

---

## Orquestación de Agentes

**Durante `/dev-story`:**

1. **arch-enforcer** - Valida que diseño cumple Clean Architecture
2. **go-expert** - Implementa backend (domain → app → infra)
3. **postgres-expert** - Diseña schema, migrations, queries
4. **svelte-expert** - Implementa frontend (presentation layer)
5. **arch-enforcer** - Valida implementación final

**Durante `/code-review`:**

1. **arch-enforcer** - Review de arquitectura
2. **go-expert** - Review de código Go
3. **svelte-expert** - Review de código Svelte
4. **postgres-expert** - Review de queries y schema
5. **All** - Consensus para approval

---

## Stack Tecnológico

### Backend
- **Language:** Go 1.25.4
- **Framework:** Fiber v3.0.0-beta.3 (Express-like)
- **ORM:** GORM v1.25.12
- **Database:** PostgreSQL 17.2
- **Validation:** validator/v10
- **Config:** viper

### Frontend
- **Framework:** Svelte 5 (runes API)
- **Meta-framework:** SvelteKit 2
- **Styling:** Tailwind CSS v4
- **Language:** TypeScript
- **Build:** Vite

### Architecture
- **Pattern:** Clean Architecture (4 layers)
- **Layers:** Domain → Application → Infrastructure → Presentation
- **Communication:** RESTful APIs (JSON)

---

## Quality Standards

**Code Quality:**
- Linting: golangci-lint, ESLint
- Formatting: gofmt, prettier
- Complexity: Max cyclomatic complexity 10

**Testing:**
- Unit test coverage: Mínimo 80%
- Integration tests: Critical paths cubiertos
- E2E tests: User flows principales

**Architecture:**
- Clean Architecture compliance
- SOLID principles
- No circular dependencies
- Layer isolation strict

**Security:**
- Input validation en todos los endpoints
- SQL injection prevention (GORM parameterized queries)
- XSS prevention (SvelteKit auto-escaping)
- Authentication & Authorization
- Secrets management (nunca en código)

**Performance:**
- API response time: < 200ms (p95)
- Database queries: Optimizadas con indexes
- Frontend: Lighthouse score > 90

---

## Best Practices

**Go Development:**
- ✅ Use interfaces para dependency inversion
- ✅ Error handling explícito (no panic en business logic)
- ✅ Context para cancellation y timeouts
- ✅ Defer para cleanup (close, rollback)
- ✅ Table-driven tests
- ✅ godoc comments para exported symbols

**Svelte Development:**
- ✅ Use runes ($state, $derived, $effect) - NO stores unless necessary
- ✅ Component composition over duplication
- ✅ Form actions para mutations
- ✅ Load functions para data fetching
- ✅ Tailwind utility classes (no custom CSS unless needed)
- ✅ TypeScript strict mode

**PostgreSQL:**
- ✅ Indexes en foreign keys y query filters
- ✅ Constraints para data integrity
- ✅ Migrations versionadas
- ✅ Connection pooling configurado
- ✅ EXPLAIN ANALYZE para query optimization

**Clean Architecture:**
- ✅ Domain entities sin dependencias externas
- ✅ Use cases en application layer
- ✅ Repositories como interfaces en domain
- ✅ Infrastructure implementa repositories
- ✅ Dependency injection desde main()

---

## Recursos

**Documentación oficial:**
- Go: https://go.dev/doc/
- Fiber: https://docs.gofiber.io/
- GORM: https://gorm.io/docs/
- Svelte: https://svelte.dev/docs/svelte/overview
- SvelteKit: https://kit.svelte.dev/docs
- Tailwind: https://tailwindcss.com/docs

**Referencias:**
- Clean Architecture: Robert C. Martin
- Domain-Driven Design: Eric Evans
- Go best practices: Effective Go, Go Code Review Comments

---

**Versión:** 2.0.0
**Última actualización:** 2025-11-18
