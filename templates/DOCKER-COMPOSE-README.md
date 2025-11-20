# Docker Compose - Optimized Configuration

Configuración optimizada de Docker Compose con profiles, health checks, dependency ordering y resource limits.

---

## 🚀 Features

- ✅ **Profiles** - Ejecuta solo los servicios que necesitas
- ✅ **Health Checks** - Dependency ordering basado en salud de servicios
- ✅ **Resource Limits** - Previene uso excesivo de recursos
- ✅ **Logging** - Configuración optimizada de logs
- ✅ **Networks** - Aislamiento de red entre servicios
- ✅ **Volumes** - Persistencia de datos con named volumes
- ✅ **Development Tools** - Adminer y Redis Commander incluidos

---

## 📋 Profiles Disponibles

| Profile | Servicios Incluidos | Uso |
|---------|---------------------|-----|
| `backend` | postgres + redis + backend | Desarrollo backend |
| `frontend` | postgres + redis + backend + frontend | Desarrollo frontend |
| `full` | Todos los servicios principales + nginx | Stack completo |
| `db-only` | postgres | Solo base de datos |
| `cache` | redis | Solo cache |
| `tools` | adminer + redis-commander | Herramientas de desarrollo |
| `production` | Todos + nginx | Modo producción |

---

## 🎯 Quick Start

### 1. Configurar Environment

```bash
# Copiar template de variables
cp .env.example .env

# Editar valores
nano .env
```

### 2. Iniciar Servicios

**Desarrollo Backend:**
```bash
docker compose --profile backend up -d
```

**Desarrollo Frontend:**
```bash
docker compose --profile frontend up -d
```

**Stack Completo:**
```bash
docker compose --profile full up -d
```

**Con Herramientas:**
```bash
docker compose --profile full --profile tools up -d
```

### 3. Verificar Estado

```bash
# Ver estado de servicios
docker compose ps

# Ver logs
docker compose logs -f

# Ver logs de un servicio específico
docker compose logs -f backend
```

---

## 📊 Servicios y Puertos

### Servicios Principales

| Servicio | Puerto | URL | Descripción |
|----------|--------|-----|-------------|
| Backend | 8080 | http://localhost:8080 | API REST |
| Frontend | 5173 | http://localhost:5173 | Aplicación Svelte |
| PostgreSQL | 5432 | localhost:5432 | Base de datos |
| Redis | 6379 | localhost:6379 | Cache |
| Nginx | 80, 443 | http://localhost | Reverse proxy |

### Herramientas de Desarrollo

| Servicio | Puerto | URL | Descripción |
|----------|--------|-----|-------------|
| Adminer | 8081 | http://localhost:8081 | UI para PostgreSQL |
| Redis Commander | 8082 | http://localhost:8082 | UI para Redis |

---

## 🔧 Comandos Útiles

### Iniciar y Detener

```bash
# Iniciar servicios
docker compose --profile full up -d

# Detener servicios
docker compose down

# Detener y eliminar volúmenes
docker compose down -v

# Reiniciar servicio específico
docker compose restart backend
```

### Logs y Debugging

```bash
# Ver logs en tiempo real
docker compose logs -f

# Ver logs de backend solamente
docker compose logs -f backend

# Ver últimas 100 líneas
docker compose logs --tail=100 backend

# Ver logs con timestamps
docker compose logs -f --timestamps
```

### Health Checks

```bash
# Ver estado de health checks
docker compose ps

# Inspeccionar health check
docker inspect --format='{{json .State.Health}}' my-app_backend | jq

# Ejecutar health check manualmente
docker compose exec backend wget --spider http://localhost:8080/health
```

### Gestión de Volúmenes

```bash
# Listar volúmenes
docker volume ls

# Inspeccionar volumen
docker volume inspect my-app_postgres_data

# Backup de base de datos
docker compose exec postgres pg_dump -U postgres my_app_dev > backup.sql

# Restaurar base de datos
docker compose exec -T postgres psql -U postgres my_app_dev < backup.sql
```

### Shell Access

```bash
# Acceder a backend
docker compose exec backend sh

# Acceder a PostgreSQL
docker compose exec postgres psql -U postgres -d my_app_dev

# Acceder a Redis
docker compose exec redis redis-cli
```

---

## 🏗️ Arquitectura

### Network Topology

```
┌─────────────────────────────────────────────┐
│             Docker Network                  │
│              (app-network)                  │
│                                             │
│  ┌──────────┐      ┌──────────┐           │
│  │  Nginx   │─────▶│ Frontend │           │
│  │  :80     │      │  :5173   │           │
│  └────┬─────┘      └────┬─────┘           │
│       │                 │                  │
│       │                 ▼                  │
│       │        ┌──────────────┐            │
│       └───────▶│   Backend    │            │
│                │    :8080     │            │
│                └──────┬───────┘            │
│                       │                    │
│           ┌───────────┴────────┐           │
│           ▼                    ▼           │
│    ┌──────────┐         ┌──────────┐      │
│    │PostgreSQL│         │  Redis   │      │
│    │  :5432   │         │  :6379   │      │
│    └──────────┘         └──────────┘      │
└─────────────────────────────────────────────┘
```

### Startup Order

```
1. postgres (espera health check)
2. redis (espera health check)
3. backend (espera postgres + redis healthy)
4. frontend (espera backend healthy)
5. nginx (espera backend + frontend healthy)
```

---

## 💡 Health Checks

Cada servicio tiene health checks configurados:

### PostgreSQL
```yaml
healthcheck:
  test: pg_isready -U postgres -d my_app_dev
  interval: 5s
  timeout: 3s
  retries: 5
  start_period: 10s
```

### Backend
```yaml
healthcheck:
  test: wget --spider http://localhost:8080/health
  interval: 10s
  timeout: 5s
  retries: 3
  start_period: 30s
```

### Frontend
```yaml
healthcheck:
  test: wget --spider http://localhost:5173
  interval: 10s
  timeout: 5s
  retries: 3
  start_period: 30s
```

---

## 🎛️ Resource Limits

### Backend
- CPU Limit: 2 cores
- Memory Limit: 1GB
- CPU Reservation: 0.5 cores
- Memory Reservation: 256MB

### PostgreSQL
- CPU Limit: 2 cores
- Memory Limit: 1GB
- CPU Reservation: 0.5 cores
- Memory Reservation: 512MB

### Redis
- CPU Limit: 1 core
- Memory Limit: 512MB
- CPU Reservation: 0.25 cores
- Memory Reservation: 128MB

---

## 📝 Logging Configuration

Todos los servicios tienen logging limitado:

```yaml
logging:
  driver: "json-file"
  options:
    max-size: "10m"
    max-file: "3"
```

**Límites:**
- Tamaño máximo por archivo: 10MB
- Archivos máximos: 3
- Total máximo: 30MB por servicio

**Ver logs:**
```bash
# Logs de todos los servicios
docker compose logs

# Logs en tiempo real
docker compose logs -f

# Logs de servicio específico
docker compose logs backend
```

---

## 🔒 Security Best Practices

### Development

```bash
# .env
JWT_SECRET=dev-secret-only-for-development
DB_PASSWORD=postgres
REDIS_PASSWORD=
```

### Production

```bash
# .env.production
APP_ENV=production
JWT_SECRET=<generate-with-openssl-rand-base64-32>
DB_PASSWORD=<strong-password-here>
REDIS_PASSWORD=<strong-password-here>
DB_SSLMODE=require
```

**Generar secrets seguros:**
```bash
# JWT Secret
openssl rand -base64 32

# Database Password
openssl rand -base64 24
```

---

## 🚀 Production Deployment

### 1. Preparar Environment

```bash
# Copiar template
cp .env.example .env.production

# Configurar para producción
nano .env.production
```

```bash
# .env.production
APP_ENV=production
NODE_ENV=production
BUILD_TARGET=production
LOG_LEVEL=info
JWT_SECRET=<strong-secret>
DB_PASSWORD=<strong-password>
REDIS_PASSWORD=<strong-password>
```

### 2. Build Images

```bash
# Build para producción
docker compose --env-file .env.production build
```

### 3. Deploy

```bash
# Deploy con profile production
docker compose --env-file .env.production --profile production up -d
```

### 4. Verify

```bash
# Check health
docker compose ps

# Check logs
docker compose logs -f
```

---

## 🐛 Troubleshooting

### Servicio no arranca

```bash
# Ver logs del servicio
docker compose logs backend

# Verificar health check
docker compose ps

# Reiniciar servicio
docker compose restart backend
```

### Puerto ya en uso

```bash
# Encontrar proceso usando puerto
lsof -i :8080

# Cambiar puerto en .env
BACKEND_PORT=8081
```

### Database connection error

```bash
# Verificar que PostgreSQL está healthy
docker compose ps postgres

# Ver logs de PostgreSQL
docker compose logs postgres

# Entrar a PostgreSQL para debug
docker compose exec postgres psql -U postgres
```

### Volúmenes corruptos

```bash
# Detener servicios
docker compose down

# Eliminar volúmenes
docker compose down -v

# Reiniciar limpio
docker compose --profile full up -d
```

### Performance lento

```bash
# Ver uso de recursos
docker stats

# Ajustar resource limits en docker-compose.yml

# Aumentar memoria para servicio
deploy:
  resources:
    limits:
      memory: 2G  # Era 1G
```

---

## 📚 Referencias

- [Docker Compose Docs](https://docs.docker.com/compose/)
- [Health Checks](https://docs.docker.com/engine/reference/builder/#healthcheck)
- [Resource Constraints](https://docs.docker.com/compose/compose-file/#resources)
- [Networking](https://docs.docker.com/compose/networking/)

---

**Última Actualización:** 2025-11-19
**Compatible con:** Docker Compose v3.9+
**Mantenedor:** SpecOps v2 Team
