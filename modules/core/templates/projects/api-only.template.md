# API-Only Template

@template_metadata
id: api-only
name: REST API Backend
description: RESTful API backend with Go, Fiber, and PostgreSQL. Perfect for mobile app backends, microservices, and headless applications.
complexity: beginner
estimated_setup_time: 5-7 minutes
recommended_for: Mobile app backends, microservices, third-party integrations

@stack
backend:
  language: Go {{GO_VERSION}}
  framework: Fiber {{FIBER_VERSION}}
  architecture: Clean Architecture

database:
  engine: PostgreSQL {{POSTGRES_VERSION}}
  orm: GORM {{GORM_VERSION}}
  migrations: golang-migrate

additional:
  containerization: Docker + Docker Compose
  api_docs: Swagger/OpenAPI v3
  testing: Go test + HTTP testing

@features_included
core:
  - RESTful API with CRUD operations
  - JWT authentication
  - PostgreSQL database with migrations
  - Auto-generated API documentation (Swagger)
  - Docker development environment
  - Hot reload with Air
  - Comprehensive error handling
  - Request validation
  - CORS configuration
  - Rate limiting
  - API versioning (/api/v1)
  - Health check endpoint

@directory_structure
```
{{project_name}}/
├── cmd/api/main.go
├── internal/
│   ├── domain/               # Business entities
│   ├── application/          # Use cases
│   ├── infrastructure/       # Database, external services
│   └── presentation/         # HTTP handlers, middleware
├── pkg/                      # Shared utilities
├── migrations/               # Database migrations
├── tests/
├── docs/                     # API documentation
├── docker/
│   └── Dockerfile.backend
├── docker-compose.yml
├── .env.example
├── Makefile
└── README.md
```

@api_endpoints
```yaml
Health:
  GET /health:
    description: Health check endpoint
    authentication: none
    response: { status: "ok", timestamp: "..." }

Authentication:
  POST /api/v1/auth/register:
    description: Register new user
    body: { email, password, first_name, last_name }
    response: { user, token }

  POST /api/v1/auth/login:
    description: Login user
    body: { email, password }
    response: { user, token }

  POST /api/v1/auth/refresh:
    description: Refresh JWT token
    authentication: Bearer token
    response: { token }

Users:
  GET /api/v1/users:
    description: List users (paginated)
    authentication: Bearer token
    query_params: { page, page_size, search }
    response: { users: [], total, page, page_size }

  GET /api/v1/users/:id:
    description: Get user by ID
    authentication: Bearer token
    response: { user }

  PUT /api/v1/users/:id:
    description: Update user
    authentication: Bearer token (own profile or admin)
    body: { first_name, last_name, email }
    response: { user }

  DELETE /api/v1/users/:id:
    description: Delete user
    authentication: Bearer token (admin only)
    response: { message }

Resources (Example):
  GET /api/v1/resources:
    description: List resources
    authentication: optional
    response: { resources: [], total }

  POST /api/v1/resources:
    description: Create resource
    authentication: Bearer token
    body: { name, description }
    response: { resource }

  GET /api/v1/resources/:id:
    description: Get resource
    authentication: optional
    response: { resource }

  PUT /api/v1/resources/:id:
    description: Update resource
    authentication: Bearer token
    response: { resource }

  DELETE /api/v1/resources/:id:
    description: Delete resource
    authentication: Bearer token
    response: { message }
```

@backend_main_go
```go
package main

import (
	"log"
	"{{project_name}}/internal/infrastructure/database"
	"{{project_name}}/internal/presentation/http"
	"{{project_name}}/pkg/config"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Connect to database
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Run migrations
	if err := database.Migrate(db); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Start HTTP server
	server := http.NewServer(cfg, db)
	if err := server.Start(); err != nil {
		log.Fatal("Server failed to start:", err)
	}
}
```

@docker_compose
```yaml
version: '3.9'

services:
  postgres:
    image: postgres:{{POSTGRES_DOCKER_TAG}}
    environment:
      POSTGRES_DB: {{project_name}}_dev
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
    volumes:
      - postgres_data:/var/lib/postgresql/data
    ports:
      - "5432:5432"

  api:
    build:
      context: .
      dockerfile: docker/Dockerfile.backend
    environment:
      PORT: 8080
      DATABASE_URL: postgres://postgres:postgres@postgres:5432/{{project_name}}_dev?sslmode=disable
      JWT_SECRET: ${JWT_SECRET:-dev-secret}
    ports:
      - "8080:8080"
    depends_on:
      - postgres

volumes:
  postgres_data:
```

@readme_template
```markdown
# {{project_name}} API

RESTful API backend built with Go, Fiber, and PostgreSQL.

## Quick Start

```bash
# Start API
./scripts/dev.sh

# API will be available at:
# - API: http://localhost:8080
# - Swagger Docs: http://localhost:8080/swagger
# - Health Check: http://localhost:8080/health
```

## API Documentation

Interactive API documentation available at: http://localhost:8080/swagger

## Example Requests

### Register User
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123","first_name":"John","last_name":"Doe"}'
```

### Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

### List Users (requires authentication)
```bash
curl http://localhost:8080/api/v1/users \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

## Stack

- **Backend:** Go {{GO_VERSION}} + Fiber {{FIBER_VERSION}}
- **Database:** PostgreSQL {{POSTGRES_VERSION}}
- **API Docs:** Swagger/OpenAPI
- **Containerization:** Docker

## Development

```bash
# Run tests
./scripts/test.sh

# Database migrations
./scripts/migrate.sh up

# View logs
docker-compose logs -f api
```
```

@next_steps
1. Customize API endpoints in `internal/presentation/http/routes/`
2. Add new domain entities in `internal/domain/`
3. Create database migrations for new tables
4. Test API with Swagger UI or Postman
5. Deploy with `/deploy-setup`
