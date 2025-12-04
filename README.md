# LightKid API

A baby tracking and milestone management API built with Go, Fiber, and PostgreSQL.

## Prerequisites

- Docker & Docker Compose
- Go 1.24+ (for local development)

## Quick Start with Docker

### 1. Start all services

```bash
docker compose up -d
```

This will start:

- **PostgreSQL** on port `5432` (with automatic database initialization)
- **API** on port `8080`

### 2. View logs

```bash
docker compose logs -f
```

### 3. Stop services

```bash
docker compose down
```

### 4. Stop and remove data

```bash
docker compose down -v
```

## Environment Variables

Copy `.env.example` to `.env` and adjust values:

```bash
cp .env.example .env
```

| Variable            | Default                  | Description       |
| ------------------- | ------------------------ | ----------------- |
| `POSTGRES_USER`     | lightkid                 | Database user     |
| `POSTGRES_PASSWORD` | lightkid123              | Database password |
| `POSTGRES_DB`       | lightkid                 | Database name     |
| `JWT_SECRET`        | lightkid-secret-key-2024 | JWT signing key   |

## Local Development

### Without Docker

```bash
# Install dependencies
go mod download

# Run the API
go run src/main.go
```

### API Only (using Docker PostgreSQL)

```bash
# Start only PostgreSQL
docker compose up -d postgres

# Run API locally
DB_HOST=localhost go run src/main.go
```

## API Endpoints

Base URL: `http://localhost:8080/api`

- `POST /auth/register` - Register a new user
- `POST /auth/login` - Login
- `GET /children` - List children
- `POST /children` - Create child
- `GET /trackers` - List trackers
- `POST /logs` - Create log entry
- `GET /milestones` - List milestones

## Project Structure

```
├── Dockerfile
├── docker-compose.yml
├── migrations/          # SQL migration files
├── src/
│   ├── main.go
│   ├── config/         # Configuration
│   ├── internal/       # Feature modules
│   ├── models/         # Database models
│   ├── routers/        # Route definitions
│   └── usecase/        # Interfaces
└── scripts/            # Utility scripts
```
