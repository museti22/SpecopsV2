# Full-Stack Web App Template

@template_metadata
id: fullstack-web
name: Full-Stack Web Application
description: Complete web application with Go backend, Svelte frontend, and PostgreSQL database. Perfect for interactive web apps, social platforms, and project management tools.
complexity: intermediate
estimated_setup_time: 8-10 minutes
recommended_for: Developers who want a complete, production-ready stack

@stack
backend:
  language: Go 1.25.4
  framework: Fiber v3.0.0-beta.3
  architecture: Clean Architecture (Domain-driven design)

frontend:
  language: TypeScript
  framework: Svelte 5.17.3 + SvelteKit 2.17.3
  styling: Tailwind CSS v4.0.0-beta.8
  build_tool: Vite 6.0.7

database:
  engine: PostgreSQL 17.2
  orm: GORM v1.25.12
  migrations: golang-migrate

additional:
  containerization: Docker + Docker Compose
  reverse_proxy: Nginx (production)
  api_docs: Swagger/OpenAPI
  testing: Go test + Playwright

@features_included
core:
  - RESTful API with CRUD operations
  - SPA frontend with client-side routing
  - PostgreSQL database with migrations
  - Docker development environment
  - Hot reload (backend + frontend)
  - API documentation (Swagger)
  - Error handling and logging
  - CORS configuration
  - Environment-based configuration

example_features:
  - User registration and authentication (JWT)
  - User profile management
  - Example CRUD resource (Posts/Articles)
  - File upload capability
  - Pagination and filtering
  - Search functionality

@directory_structure
```
{{project_name}}/
├── backend/
│   ├── cmd/
│   │   └── api/
│   │       └── main.go                 # Application entry point
│   ├── internal/
│   │   ├── domain/                     # Domain entities (business logic)
│   │   │   ├── user.go
│   │   │   ├── post.go
│   │   │   └── errors.go
│   │   ├── application/                # Use cases (application logic)
│   │   │   ├── user_service.go
│   │   │   └── post_service.go
│   │   ├── infrastructure/             # External dependencies
│   │   │   ├── database/
│   │   │   │   ├── postgres.go
│   │   │   │   ├── user_repository.go
│   │   │   │   └── post_repository.go
│   │   │   ├── auth/
│   │   │   │   └── jwt.go
│   │   │   └── storage/
│   │   │       └── local.go
│   │   └── presentation/               # HTTP handlers (presentation layer)
│   │       ├── http/
│   │       │   ├── server.go
│   │       │   ├── middleware/
│   │       │   │   ├── auth.go
│   │       │   │   ├── cors.go
│   │       │   │   └── logger.go
│   │       │   ├── handlers/
│   │       │   │   ├── user_handler.go
│   │       │   │   ├── post_handler.go
│   │       │   │   └── health_handler.go
│   │       │   └── routes/
│   │       │       └── routes.go
│   │       └── dto/
│   │           ├── user_dto.go
│   │           └── post_dto.go
│   ├── pkg/                            # Shared utilities
│   │   ├── config/
│   │   │   └── config.go
│   │   ├── logger/
│   │   │   └── logger.go
│   │   └── validator/
│   │       └── validator.go
│   ├── migrations/                     # Database migrations
│   │   ├── 000001_init.up.sql
│   │   ├── 000001_init.down.sql
│   │   ├── 000002_add_posts.up.sql
│   │   └── 000002_add_posts.down.sql
│   ├── tests/                          # Tests
│   │   ├── integration/
│   │   └── unit/
│   ├── go.mod
│   ├── go.sum
│   ├── .air.toml                       # Hot reload config
│   └── Makefile
├── frontend/
│   ├── src/
│   │   ├── routes/                     # SvelteKit pages
│   │   │   ├── +layout.svelte          # Root layout
│   │   │   ├── +layout.ts              # Root layout logic
│   │   │   ├── +page.svelte            # Homepage
│   │   │   ├── login/
│   │   │   │   └── +page.svelte
│   │   │   ├── register/
│   │   │   │   └── +page.svelte
│   │   │   ├── dashboard/
│   │   │   │   ├── +page.svelte
│   │   │   │   └── +page.ts
│   │   │   └── posts/
│   │   │       ├── +page.svelte
│   │   │       ├── [id]/
│   │   │       │   └── +page.svelte
│   │   │       └── new/
│   │   │           └── +page.svelte
│   │   ├── lib/                        # Reusable code
│   │   │   ├── components/             # UI components
│   │   │   │   ├── Header.svelte
│   │   │   │   ├── Footer.svelte
│   │   │   │   ├── Navigation.svelte
│   │   │   │   ├── Button.svelte
│   │   │   │   ├── Input.svelte
│   │   │   │   ├── Card.svelte
│   │   │   │   └── Modal.svelte
│   │   │   ├── api/                    # API client
│   │   │   │   ├── client.ts
│   │   │   │   ├── users.ts
│   │   │   │   └── posts.ts
│   │   │   ├── stores/                 # Svelte stores (state)
│   │   │   │   ├── auth.ts
│   │   │   │   └── posts.ts
│   │   │   ├── utils/                  # Utility functions
│   │   │   │   ├── validation.ts
│   │   │   │   └── formatting.ts
│   │   │   └── types/                  # TypeScript types
│   │   │       ├── user.ts
│   │   │       └── post.ts
│   │   ├── styles/                     # Global styles
│   │   │   └── app.css
│   │   ├── app.html                    # HTML template
│   │   └── hooks.server.ts             # Server hooks
│   ├── static/                         # Static assets
│   │   ├── favicon.png
│   │   └── images/
│   ├── tests/                          # E2E tests
│   │   └── e2e/
│   │       ├── login.spec.ts
│   │       └── posts.spec.ts
│   ├── package.json
│   ├── package-lock.json
│   ├── tsconfig.json
│   ├── svelte.config.js
│   ├── vite.config.ts
│   ├── tailwind.config.js
│   ├── postcss.config.js
│   └── playwright.config.ts
├── docker/
│   ├── Dockerfile.backend
│   ├── Dockerfile.frontend
│   ├── Dockerfile.nginx
│   └── nginx.conf
├── docker-compose.yml                  # Production compose
├── docker-compose.dev.yml              # Development overrides
├── .specops/
│   ├── context/
│   │   ├── project-summary.md
│   │   └── architecture-state.md
│   ├── reports/
│   └── config.toon
├── scripts/
│   ├── dev.sh                          # Start development mode
│   ├── prod.sh                         # Start production mode
│   ├── test.sh                         # Run all tests
│   ├── migrate.sh                      # Database migrations
│   ├── build.sh                        # Build for production
│   └── health-check.sh                 # Health check script
├── .gitignore
├── .env.example
├── README.md
├── SETUP-REPORT.md                     # Generated by setup-wizard
└── LICENSE
```

@backend_files

# cmd/api/main.go
```go
package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"{{project_name}}/internal/infrastructure/database"
	"{{project_name}}/internal/presentation/http"
	"{{project_name}}/pkg/config"
	"{{project_name}}/pkg/logger"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	log := logger.New(cfg.LogLevel)

	// Connect to database
	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database", err)
	}

	// Run migrations
	if err := database.Migrate(db); err != nil {
		log.Fatal("Failed to run migrations", err)
	}

	// Initialize HTTP server
	server := http.NewServer(cfg, db, log)

	// Start server in goroutine
	go func() {
		if err := server.Start(); err != nil {
			log.Fatal("Server failed to start", err)
		}
	}()

	log.Info("Server started successfully on :" + cfg.Port)

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Info("Shutting down server...")
	if err := server.Shutdown(); err != nil {
		log.Error("Server forced to shutdown", err)
	}

	log.Info("Server exited")
}
```

# internal/domain/user.go
```go
package domain

import (
	"time"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Email     string    `json:"email" gorm:"unique;not null"`
	Password  string    `json:"-" gorm:"not null"`
	FirstName string    `json:"first_name"`
	LastName  string    `json:"last_name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// HashPassword hashes the user's password using bcrypt
func (u *User) HashPassword(password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashedPassword)
	return nil
}

// CheckPassword compares a password with the hashed password
func (u *User) CheckPassword(password string) error {
	return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
}

// UserRepository defines the interface for user data access
type UserRepository interface {
	Create(user *User) error
	GetByID(id uint) (*User, error)
	GetByEmail(email string) (*User, error)
	Update(user *User) error
	Delete(id uint) error
	List(page, pageSize int) ([]*User, int64, error)
}
```

# internal/domain/post.go
```go
package domain

import "time"

type Post struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Title     string    `json:"title" gorm:"not null"`
	Content   string    `json:"content" gorm:"type:text"`
	UserID    uint      `json:"user_id" gorm:"not null"`
	User      User      `json:"user" gorm:"foreignKey:UserID"`
	Published bool      `json:"published" gorm:"default:false"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PostRepository defines the interface for post data access
type PostRepository interface {
	Create(post *Post) error
	GetByID(id uint) (*Post, error)
	Update(post *Post) error
	Delete(id uint) error
	List(page, pageSize int, userID *uint) ([]*Post, int64, error)
	GetPublished(page, pageSize int) ([]*Post, int64, error)
}
```

# pkg/config/config.go
```go
package config

import (
	"os"
)

type Config struct {
	Port         string
	DatabaseURL  string
	JWTSecret    string
	LogLevel     string
	Environment  string
}

func Load() *Config {
	return &Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://postgres:postgres@postgres:5432/{{project_name}}_dev?sslmode=disable"),
		JWTSecret:   getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
		Environment: getEnv("ENVIRONMENT", "development"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
```

@frontend_files

# src/routes/+layout.svelte
```svelte
<script lang="ts">
	import '../styles/app.css';
	import Header from '$lib/components/Header.svelte';
	import Footer from '$lib/components/Footer.svelte';
</script>

<div class="app">
	<Header />
	<main>
		<slot />
	</main>
	<Footer />
</div>

<style>
	.app {
		display: flex;
		flex-direction: column;
		min-height: 100vh;
	}

	main {
		flex: 1;
		display: flex;
		flex-direction: column;
		width: 100%;
		max-width: 1200px;
		margin: 0 auto;
		padding: 2rem;
	}
</style>
```

# src/routes/+page.svelte
```svelte
<script lang="ts">
	import Button from '$lib/components/Button.svelte';

	let name = '{{project_name}}';
</script>

<svelte:head>
	<title>{name} - Home</title>
</svelte:head>

<section class="hero">
	<h1>Welcome to {name}</h1>
	<p class="tagline">A modern full-stack web application built with Go, Svelte, and PostgreSQL.</p>

	<div class="cta-buttons">
		<Button href="/register" variant="primary">Get Started</Button>
		<Button href="/login" variant="secondary">Sign In</Button>
	</div>
</section>

<section class="features">
	<h2>Features</h2>
	<div class="feature-grid">
		<div class="feature">
			<h3>🚀 Fast & Modern</h3>
			<p>Built with cutting-edge technologies for optimal performance.</p>
		</div>
		<div class="feature">
			<h3>🔒 Secure</h3>
			<p>Industry-standard security practices and authentication.</p>
		</div>
		<div class="feature">
			<h3>📱 Responsive</h3>
			<p>Works beautifully on desktop, tablet, and mobile devices.</p>
		</div>
		<div class="feature">
			<h3>🎨 Customizable</h3>
			<p>Easy to customize and extend with your own features.</p>
		</div>
	</div>
</section>

<style>
	.hero {
		text-align: center;
		padding: 4rem 0;
	}

	h1 {
		font-size: 3rem;
		font-weight: bold;
		margin-bottom: 1rem;
	}

	.tagline {
		font-size: 1.25rem;
		color: #666;
		margin-bottom: 2rem;
	}

	.cta-buttons {
		display: flex;
		gap: 1rem;
		justify-content: center;
	}

	.features {
		margin-top: 4rem;
	}

	.features h2 {
		text-align: center;
		font-size: 2rem;
		margin-bottom: 2rem;
	}

	.feature-grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
		gap: 2rem;
	}

	.feature {
		padding: 1.5rem;
		border: 1px solid #e0e0e0;
		border-radius: 8px;
	}

	.feature h3 {
		font-size: 1.5rem;
		margin-bottom: 0.5rem;
	}

	.feature p {
		color: #666;
	}
</style>
```

# src/lib/api/client.ts
```typescript
const API_BASE_URL = import.meta.env.VITE_API_URL || 'http://localhost:8080/api/v1';

export class APIError extends Error {
	constructor(public status: number, message: string) {
		super(message);
		this.name = 'APIError';
	}
}

export async function apiRequest<T>(
	endpoint: string,
	options: RequestInit = {}
): Promise<T> {
	const token = localStorage.getItem('auth_token');

	const headers: HeadersInit = {
		'Content-Type': 'application/json',
		...(token && { Authorization: `Bearer ${token}` }),
		...options.headers,
	};

	const response = await fetch(`${API_BASE_URL}${endpoint}`, {
		...options,
		headers,
	});

	if (!response.ok) {
		const error = await response.json().catch(() => ({ message: 'Unknown error' }));
		throw new APIError(response.status, error.message || 'Request failed');
	}

	return response.json();
}
```

@database_schema

# migrations/000001_init.up.sql
```sql
-- Create users table
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    first_name VARCHAR(100),
    last_name VARCHAR(100),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create index on email for faster lookups
CREATE INDEX idx_users_email ON users(email);

-- Create trigger to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

# migrations/000002_add_posts.up.sql
```sql
-- Create posts table
CREATE TABLE posts (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    content TEXT,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    published BOOLEAN DEFAULT FALSE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes
CREATE INDEX idx_posts_user_id ON posts(user_id);
CREATE INDEX idx_posts_published ON posts(published);
CREATE INDEX idx_posts_created_at ON posts(created_at DESC);

-- Create trigger to update updated_at timestamp
CREATE TRIGGER update_posts_updated_at
    BEFORE UPDATE ON posts
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

@docker_files

# docker/Dockerfile.backend
```dockerfile
# Build stage
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git

# Copy go mod files
COPY backend/go.mod backend/go.sum ./
RUN go mod download

# Copy source code
COPY backend/ ./

# Build
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/api cmd/api/main.go

# Production stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy binary from builder
COPY --from=builder /app/bin/api .
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

CMD ["./api"]
```

# docker/Dockerfile.frontend
```dockerfile
# Build stage
FROM node:20-alpine AS builder

WORKDIR /app

# Copy package files
COPY frontend/package*.json ./
RUN npm ci

# Copy source code
COPY frontend/ ./

# Build
RUN npm run build

# Production stage
FROM node:20-alpine

WORKDIR /app

COPY --from=builder /app/build ./build
COPY --from=builder /app/package*.json ./
RUN npm ci --only=production

EXPOSE 3000

ENV NODE_ENV=production
CMD ["node", "build"]
```

# docker-compose.yml
```yaml
version: '3.9'

services:
  postgres:
    image: postgres:16-alpine
    container_name: {{project_name}}_postgres
    environment:
      POSTGRES_DB: {{project_name}}_dev
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
    volumes:
      - postgres_data:/var/lib/postgresql/data
    ports:
      - "5432:5432"
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 10s
      timeout: 5s
      retries: 5

  backend:
    build:
      context: .
      dockerfile: docker/Dockerfile.backend
    container_name: {{project_name}}_backend
    environment:
      PORT: 8080
      DATABASE_URL: postgres://postgres:postgres@postgres:5432/{{project_name}}_dev?sslmode=disable
      JWT_SECRET: ${JWT_SECRET:-dev-secret-change-in-production}
      LOG_LEVEL: info
      ENVIRONMENT: production
    ports:
      - "8080:8080"
    depends_on:
      postgres:
        condition: service_healthy

  frontend:
    build:
      context: .
      dockerfile: docker/Dockerfile.frontend
    container_name: {{project_name}}_frontend
    environment:
      VITE_API_URL: http://localhost:8080/api/v1
    ports:
      - "3000:3000"
    depends_on:
      - backend

volumes:
  postgres_data:
```

@environment_variables

```.env
# .env.example

# Server Configuration
PORT=8080
ENVIRONMENT=development

# Database Configuration
DATABASE_URL=postgres://postgres:postgres@localhost:5432/{{project_name}}_dev?sslmode=disable

# JWT Configuration
JWT_SECRET=your-secret-key-change-in-production

# Logging
LOG_LEVEL=debug

# Frontend API URL (for local development)
VITE_API_URL=http://localhost:8080/api/v1
```

@scripts

# scripts/dev.sh
```bash
#!/bin/bash

echo "🚀 Starting {{project_name}} in development mode..."

docker-compose -f docker-compose.yml -f docker-compose.dev.yml up
```

# scripts/prod.sh
```bash
#!/bin/bash

echo "🚀 Starting {{project_name}} in production mode..."

docker-compose up -d

echo "✅ Services started!"
echo "Frontend: http://localhost:3000"
echo "Backend:  http://localhost:8080"
```

@readme_template

```markdown
# {{project_name}}

A modern full-stack web application built with Go, Svelte, and PostgreSQL.

## Stack

- **Backend:** Go 1.25.4 + Fiber v3.0.0-beta.3 + GORM 1.25.12 v1.25.12
- **Frontend:** Svelte 5.17.3 + SvelteKit 2.17.3 + Tailwind CSS v4.0.0-beta.8
- **Database:** PostgreSQL 17.2
- **Containerization:** Docker + Docker Compose

## Quick Start

### Prerequisites

- Docker Desktop
- Git
- Node.js 24.11.1 LTS (for local frontend development)
- Go 1.25.4 (for local backend development)

### Installation

1. Clone the repository:
   ```bash
   git clone <repository-url>
   cd {{project_name}}
   ```

2. Start development environment:
   ```bash
   ./scripts/dev.sh
   ```

3. Open your browser:
   - Frontend: http://localhost:3000
   - Backend API: http://localhost:8080
   - API Docs: http://localhost:8080/swagger

## Development

### Start Development Mode

```bash
./scripts/dev.sh
```

This starts all services with hot reload enabled:
- Backend: Air (Go hot reload)
- Frontend: Vite dev server
- Database: PostgreSQL

### Run Tests

```bash
./scripts/test.sh
```

### Database Migrations

```bash
# Run migrations
./scripts/migrate.sh up

# Rollback last migration
./scripts/migrate.sh down
```

## Project Structure

```
{{project_name}}/
├── backend/          # Go backend (Clean Architecture)
├── frontend/         # Svelte frontend
├── docker/           # Docker configuration
├── scripts/          # Helper scripts
└── .specops/         # SpecOps configuration
```

## Features

- ✅ User authentication (JWT)
- ✅ CRUD operations for posts
- ✅ File uploads
- ✅ Pagination and search
- ✅ API documentation (Swagger)
- ✅ Docker development environment
- ✅ Hot reload (backend + frontend)
- ✅ Clean Architecture
- ✅ E2E testing (Playwright)

## API Endpoints

### Authentication
- `POST /api/v1/auth/register` - Register new user
- `POST /api/v1/auth/login` - Login user

### Users
- `GET /api/v1/users` - List users (authenticated)
- `GET /api/v1/users/:id` - Get user by ID
- `PUT /api/v1/users/:id` - Update user
- `DELETE /api/v1/users/:id` - Delete user

### Posts
- `GET /api/v1/posts` - List posts
- `GET /api/v1/posts/:id` - Get post by ID
- `POST /api/v1/posts` - Create post (authenticated)
- `PUT /api/v1/posts/:id` - Update post (authenticated)
- `DELETE /api/v1/posts/:id` - Delete post (authenticated)

## Production Deployment

1. Build production images:
   ```bash
   docker-compose build
   ```

2. Start production services:
   ```bash
   ./scripts/prod.sh
   ```

3. For cloud deployment, see [DEPLOYMENT.md](DEPLOYMENT.md)

## Documentation

- [Setup Report](SETUP-REPORT.md) - Generated setup summary
- [Beginner's Guide](docs/BEGINNER-GUIDE.md) - Step-by-step tutorials
- [Architecture](docs/ARCHITECTURE.md) - Architecture decisions
- [API Documentation](http://localhost:8080/swagger) - Interactive API docs

## Contributing

1. Create a feature branch
2. Make your changes
3. Run tests
4. Submit a pull request

## License

MIT License - see [LICENSE](LICENSE) for details

---

Generated by SpecOps v2 Setup Wizard
```

@next_steps

After project is generated:

1. **Explore the code:**
   - Read `SETUP-REPORT.md` for initial setup summary
   - Browse `backend/` and `frontend/` directories
   - Check out example features (users, posts)

2. **Start customizing:**
   - Modify homepage (`frontend/src/routes/+page.svelte`)
   - Add new routes and pages
   - Customize styling with Tailwind

3. **Add your first feature:**
   ```bash
   /dev-story "Add [your feature here]"
   ```

4. **Learn more:**
   - Read `docs/BEGINNER-GUIDE.md`
   - Explore API docs at http://localhost:8080/swagger
   - Check out the example code

5. **Deploy to production:**
   ```bash
   /deploy-setup
   ```

@common_modifications

**Add a new database table:**
1. Create migration in `backend/migrations/`
2. Create domain entity in `backend/internal/domain/`
3. Create repository in `backend/internal/infrastructure/database/`
4. Create service in `backend/internal/application/`
5. Create handler in `backend/internal/presentation/http/handlers/`
6. Add routes in `backend/internal/presentation/http/routes/`

**Add a new frontend page:**
1. Create `frontend/src/routes/your-page/+page.svelte`
2. Optionally add `+page.ts` for data loading
3. Add navigation link in `Header.svelte`

**Add authentication to a route:**
1. Backend: Use `auth` middleware in routes
2. Frontend: Check auth store before rendering

@troubleshooting

**Backend won't start:**
- Check Docker is running
- Check port 8080 is not in use: `lsof -i :8080`
- Check logs: `docker-compose logs backend`

**Frontend won't start:**
- Check Node.js version: `node --version` (should be 20+)
- Delete `node_modules` and reinstall: `rm -rf frontend/node_modules && npm install`
- Check logs: `docker-compose logs frontend`

**Database connection error:**
- Check PostgreSQL is running: `docker ps`
- Check DATABASE_URL in `.env`
- Wait for database to be ready (can take 10-20 seconds on first start)

**Can't access the app:**
- Check all services are running: `docker ps`
- Try restarting: `docker-compose down && docker-compose up`
- Check firewall/antivirus isn't blocking ports

---

Template version: 1.0.0
Last updated: {{timestamp}}
