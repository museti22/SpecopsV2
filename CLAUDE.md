# Guidelines for Claude AI Assistant

Este archivo contiene directrices críticas para Claude cuando trabaja en SpecOps v2.

## 🚨 CRITICAL: Uso de Versiones

**SIEMPRE usa las versiones exactas especificadas en `install/config/versions.toon`**

### Versiones Actuales (Actualizado: 2025-11-18)

**Backend:**
- **Go:** `1.25.4` (NOT "1.22+" or "latest")
- **Fiber:** `v3.0.0-beta.3`
- **GORM:** `v1.25.12`

**Frontend:**
- **Node.js:** `24.11.1` LTS (NOT "20+" or "latest")
- **Svelte:** `5.17.3` (NOT "5+" or "Svelte 5")
- **SvelteKit:** `2.17.3` (NOT "2.x")
- **Vite:** `6.0.7` (NOT "latest")
- **Tailwind CSS:** `v4.0.0-beta.8` (NOT "v4" or "4.x")

**Database:**
- **PostgreSQL:** `17.2` (NOT "16+" or "latest" - v18 is preview/beta)
- **Redis:** `8.2` (NOT "latest")

**Infrastructure:**
- **Nginx:** `1.27.3`
- **Alpine:** `3.20`

### ❌ NUNCA Hagas Esto

```markdown
❌ Go 1.22+
❌ Node.js 20+
❌ Svelte 5
❌ PostgreSQL 16+
❌ latest
❌ x.x+
```

### ✅ SIEMPRE Haz Esto

```markdown
✅ Go 1.25.4
✅ Node.js 24.11.1
✅ Svelte 5.17.3
✅ PostgreSQL 17.2
✅ Versiones exactas del archivo versions.toon
```

### Dónde Usar Versiones Exactas

1. **Templates de proyectos** (`modules/core/templates/projects/*.template.md`)
   - Sección @stack
   - Todos los README generados
   - Dockerfiles
   - package.json y go.mod examples

2. **Workflows** (`modules/core/workflows/*.toon`)
   - prerequisites-validator
   - setup-wizard
   - Cualquier workflow que mencione versiones

3. **Agentes** (`modules/core/agents/*.toon`)
   - context-manager
   - devops-expert
   - Cualquier agente que mencione stack técnico

4. **Documentación** (`docs/*.md`)
   - Guías de instalación
   - Tutoriales
   - Troubleshooting guides

### Cómo Verificar Versiones

Antes de escribir cualquier código o documentación:

1. **Lee `install/config/versions.toon`**
2. **Usa las versiones exactas del archivo**
3. **NO inventes versiones**
4. **NO uses rangos (x.x+, latest, etc.)**

```bash
# Siempre consulta este archivo primero:
cat install/config/versions.toon
```

### Actualización de Versiones

Si necesitas actualizar versiones:

1. **Actualiza PRIMERO `install/config/versions.toon`**
2. **Verifica la fuente oficial** (links en versions.toon)
3. **Actualiza TODOS los archivos que usen esa versión**
4. **Ejecuta búsqueda global** para no dejar ninguna referencia vieja

```bash
# Buscar todas las referencias a una versión:
grep -r "Go 1.22" modules/ docs/
grep -r "Node.js 20" modules/ docs/
grep -r "PostgreSQL 16" modules/ docs/
```

---

## 📋 Best Practices Generales

### 1. Arquitectura del Proyecto

**SpecOps v2 usa:**
- Clean Architecture (Hexagonal)
- Domain-Driven Design (DDD)
- Repository Pattern
- Dependency Injection

**Estructura de carpetas:**
```
backend/
├── cmd/api/           # Entry point
├── internal/
│   ├── domain/        # Entities, business logic
│   ├── application/   # Use cases, services
│   ├── infrastructure/# DB, external services
│   └── presentation/  # HTTP handlers, middleware
└── pkg/               # Shared utilities
```

### 2. Nomenclatura de Archivos

**Workflows:** `kebab-case.toon`
- ✅ `dev-story.toon`
- ✅ `setup-wizard.toon`
- ❌ `devStory.toon`
- ❌ `dev_story.toon`

**Agentes:** `kebab-case.toon`
- ✅ `security-expert.toon`
- ✅ `qa-automation.toon`
- ❌ `securityExpert.toon`

**Templates:** `kebab-case.template.md`
- ✅ `fullstack-web.template.md`
- ✅ `security-audit-checklist.template.md`

### 3. Formato TOON

Todos los workflows y agentes DEBEN seguir el formato TOON estándar:

```toon
@specops/workflow  # o @specops/agent
version: 2.0.0
id: workflow-id
name: Workflow Name
category: category-name
priority: HIGH | MEDIUM | LOW

@description
Clear description of what this workflow does.

@workflow_steps  # Para workflows

step_1_name:
  name: Human Readable Name
  action: |
    What this step does...
  output: step_output
  tool_usage:
    - Tool: Description

@success_criteria
criteria_name: Description

@error_handling
error_type:
  action: What to do
  retry: true/false

@integration_with_workflows
Called by: workflow-a, workflow-b
Calls: workflow-c, workflow-d
```

### 4. Code Examples en Templates

**SIEMPRE incluye código funcional, NO pseudocódigo:**

✅ **GOOD:**
```go
func (u *User) HashPassword(password string) error {
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), 12)
    if err != nil {
        return err
    }
    u.Password = string(hashedPassword)
    return nil
}
```

❌ **BAD:**
```go
func HashPassword() {
    // TODO: Hash password
    // Use bcrypt or similar
}
```

### 5. Docker Configuration

**SIEMPRE usa multi-stage builds:**

```dockerfile
# ✅ GOOD: Multi-stage
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o app

FROM alpine:3.20
COPY --from=builder /app/app .
CMD ["./app"]

# ❌ BAD: Single stage
FROM golang:1.25-alpine
COPY . .
RUN go build -o app
CMD ["./app"]
```

### 6. Security Best Practices

**NUNCA:**
- ❌ Incluyas secrets hardcodeados
- ❌ Uses `SELECT *` sin WHERE
- ❌ Concatenes SQL queries (SQL injection)
- ❌ Expongas stack traces en producción
- ❌ Uses weak password hashing (MD5, SHA1)

**SIEMPRE:**
- ✅ Usa environment variables para secrets
- ✅ Parameterized queries o ORM
- ✅ bcrypt con cost >= 12 para passwords
- ✅ HTTPS en producción
- ✅ CORS configurado correctamente
- ✅ Input validation

### 7. Performance Best Practices

**SIEMPRE:**
- ✅ Indexes en foreign keys
- ✅ Pagination para listas largas
- ✅ Caching para datos frecuentes
- ✅ Code splitting en frontend
- ✅ Lazy loading de imágenes
- ✅ HTTP compression (gzip/brotli)

**NUNCA:**
- ❌ N+1 queries
- ❌ SELECT * sin necesidad
- ❌ Bundles > 200KB sin code splitting
- ❌ Imágenes sin optimizar

### 8. Testing

**SIEMPRE incluye:**
- Unit tests para business logic
- Integration tests para API endpoints
- E2E tests para critical user journeys
- Test coverage > 80%

**Estructura de tests:**
```
tests/
├── unit/
├── integration/
└── e2e/
```

### 9. Documentation

**Cada componente nuevo DEBE tener:**
- README.md explicando qué hace
- Ejemplos de uso
- API documentation (si aplica)
- Troubleshooting section

**Tono de documentación:**
- Claro y conciso
- Ejemplos prácticos
- Beginner-friendly cuando sea posible
- Sin jerga innecesaria

### 10. Git Commits

**Format:**
```bash
tipo: descripción corta

- Detalle 1
- Detalle 2

# Tipos: feat, fix, docs, refactor, test, chore
```

**Ejemplos:**
```bash
✅ feat: Add user authentication with JWT
✅ fix: Resolve SQL injection in user query
✅ docs: Update BEGINNER-GUIDE with setup steps
❌ Changes
❌ Fix stuff
❌ asdf
```

---

## 🎯 Workflow-Specific Guidelines

### dev-story Workflow

1. **Siempre ejecuta en este orden:**
   - Implement feature
   - Write tests
   - Run e2e-verification
   - Security audit (si toca auth/payments/db)
   - Update context

2. **Nunca skippees:**
   - E2E verification
   - Security checks para features sensibles
   - Context updates

### setup-wizard Workflow

1. **Verifica prerequisites primero** (usa prerequisites-validator)
2. **Detección de OS antes de cualquier comando**
3. **Usa rutas absolutas, NO relativas**
4. **Genera README.md personalizado**
5. **Incluye .env.example con todos los vars**

### security-audit Workflow

1. **SIEMPRE ejecuta después de:**
   - Cambios en autenticación
   - Cambios en manejo de payments
   - Cambios en queries de database
   - Nuevos endpoints

2. **Bloquea deployment si:**
   - CRITICAL severity encontrada
   - HIGH severity sin plan de remediación
   - Secrets hardcodeados detectados

### performance-audit Workflow

1. **SIEMPRE ejecuta después de:**
   - Cambios en queries de database
   - Nuevas features que afectan UI
   - Cambios en bundle size
   - Nuevos API endpoints

2. **Bloquea deployment si:**
   - Performance score < 70
   - LCP > 4s
   - Bundle size > 500KB sin code splitting

---

## 🔧 Troubleshooting Common Issues

### "Cannot find module X"
```bash
# Backend
cd backend && go mod tidy && go mod download

# Frontend
cd frontend && rm -rf node_modules && npm install
```

### "Docker daemon not running"
```bash
# Start Docker Desktop application
# Wait for it to be fully started (green icon)
```

### "Port already in use"
```bash
# Find process using port
lsof -i :3000  # or :8080, :5432

# Kill process
kill -9 PID
```

### "Permission denied (Docker)"
```bash
# Linux/WSL
sudo usermod -aG docker $USER
newgrp docker
```

---

## 📚 Resources

### Official Documentation
- Go: https://go.dev/doc/
- Svelte: https://svelte.dev/docs
- SvelteKit: https://kit.svelte.dev/docs
- Fiber: https://docs.gofiber.io/
- PostgreSQL: https://www.postgresql.org/docs/

### Version Sources
- Go releases: https://go.dev/doc/devel/release
- Node.js releases: https://nodejs.org/en/download
- PostgreSQL versions: https://www.postgresql.org/support/versioning/
- Redis downloads: https://redis.io/downloads/

### SpecOps v2 Internal Docs
- `docs/BEGINNER-GUIDE.md` - For beginners
- `docs/E2E-TESTING.md` - E2E testing guide
- `docs/SECURITY-AUDIT.md` - Security best practices
- `docs/PERFORMANCE-AUDIT.md` - Performance optimization
- `docs/CONTEXT-MANAGEMENT.md` - Context system
- `docs/VERSION-MANAGEMENT.md` - Version management

---

## ⚠️ Remember

1. **ALWAYS use exact versions from `install/config/versions.toon`**
2. **NEVER use version ranges like "x.x+" or "latest"**
3. **Consult versions.toon BEFORE writing any code/docs**
4. **Update ALL files when changing a version**
5. **Test thoroughly after version updates**
6. **Document breaking changes**

---

**Last Updated:** 2025-11-18
**SpecOps Version:** v2.3.0
**Maintained by:** Claude + Wili

