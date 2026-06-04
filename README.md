# Internal Transfers Application

A Go application for processing financial transfers between accounts, backed by PostgreSQL.

## Prerequisites

- [Docker](https://docs.docker.com/get-docker/) (v20.10+)
- [Docker Compose](https://docs.docker.com/compose/install/) (v2.0+)

## Quick Start

```bash
cd internal-transfers

# Start PostgreSQL and the app (with hot-reload)
docker compose up

# In a separate terminal, run database migrations
docker compose run --rm migrate
```

The API is now available at `http://localhost:8080`.

## Development Workflow

### Start the environment

```bash
docker compose up
```

This starts:
**PostgreSQL** on port `5432`
**Go app** on port `8080` with Air hot-reload
### Run migrations

```bash
docker compose run --rm migrate
```

Applies all pending SQL migrations from the `migrations/` directory.

### Roll back migrations

```bash
docker compose run --rm migrate -path /migrations -database "postgres://transfers:transfers@db:5432/transfers?sslmode=disable" down 1
```

### Edit code

Edit any `.go` file - Air watches for changes and automatically rebuilds and restarts the app. No manual restart needed.

### Run tests

***All unit tests*** (no database required):

```bash
docker compose exec app go test ./internal/...
```

**With verbose output:**
```bash
docker compose exec app go test -v ./internal/...
```

**With coverage report:**
```bash
docker compose exec app go test -cover ./internal/...
```

**Generate HTML coverage report:**
```bash
docker compose exec app go test -coverprofile=tmp/coverage.out ./internal/...
docker compose exec app go tool cover -html=tmp/coverage.out -o tmp/coverage.html
```

Then open `transfers/tmp/coverage.html` in your browser.

**Run a specific test:**
```bash
docker compose exec app go test -v-run TestTransactionService_Submit /internal/service/...
```

**Integration tests** (requires database - migrations must be applied first):
```bash
docker compose exec app go test ./tests/...
```

**Run all tests (unit + integration):**
```bash
docker compose exec app go test ./...
```

### View logs

```bash
# All services
docker compose logs -f

# App only
docker compose logs -f app

# Database only
docker compose logs -f db
```

### Stop the environment

```bash
# Stop containers (data persists)
docker compose down

# Stop and delete all data (full reset)
docker compose down -v
```

### Rebuild after dependency changes

If you modify go.mod:
```bash
docker compose up --build
```

## API Endpoints

### Create Account

```bash
curl -X POST http://localhost:8080/accounts \
    -H "Content-Type: application/json" \
    -d '{"account_id": 123, "initial_balance": "1000.50"}'
```

**Response:** `201 Created`

### Query Account
```bash
curl http://localhost:8080/accounts/123
```

**Response: **
```json
{
    "account_id": 123,
    "balance": "1000.50"
}
```

### Submit Transaction
```bash
# Create account 456
curl -X POST http://localhost:8080/accounts \
    -H "Content-Type: application/json" \
    -d '{"account_id": 456, "initial_balance": "0"}'

# Transfer 1000.25 from 123 to 456
curl -X POST http://localhost:8080/transactions \
    -H "Content-Type: application/json" \
    -H "Idempotency-Key: idem-key-1" \
    -d '{"source_account_id": 123, "destination_account_id": 456, "amount": "1000.25"}'
```

**Response:** `201 Created`

## Environment Variables

| Variable     | Default          | Description                  |
| ------------ | ---------------- | ---------------------------- |
| `PORT`       | `8080`           | HTTP server listen port      |
| DATABASE_URL | (set by compose) | PostgreSQL connection string |

These are pre-configured in `docker-compose.yml` for local development.

## Project Structure
```
transfers
|---main.go # Entry point
|---Dockerfile # Multi-stage build (dev + prod)
|---docker-compose.yml # Local dev orchestration
|---.air.toml # Hot-reload configuration
|---internal/
|   |---handler/ # HTTP handlers
|   |---service/ # Business logic
|   |---repository/ # Database access
|   |---model/ # Domain types and validation
|---migrations/ # SQL migration files
|---tests/ # Integration tests
```

## Production Build

To build a minimal production image:
```bash
docker build --target prod -t transfers:latest .
```

Run it:
```bash
docker run -p 8080:8080 \
    -e DATABASE_URL="postgres://user:pass@host:5432/transfers?sslmode=require" \
    transfers:latest
```

## Troubleshooting

### Port 5432 already in use

A local PostgreSQL instance may be running. Stop it or change the port mapping in docker-compose-yml:
```yaml
ports:
    - "5433:5432" # Use 5433 on host
```

### Port 8080 already in use
Change the host port in `docker-compose.yml`:
```yaml
ports:
    - "9090:8080" # Use 9090 on host
```

### Database connection refused

Ensure the `db` service is healthy before running migrations:
```bash
docker compose ps
```

The `db` service should show `healthy` status. If not, wait a few seconds and retry.

### Migrations fail with "dirty database"

Force the migration version:
```bash
docker compose run --rm migrate -path /migrations -database "postgres://transfers:transfers@db:5432/transfers?sslmode=disable" force 1
```

then re-run migrations.

### Air not detecting file changes

On some systems (especially macOS with Docker Desktop), file change events may not be delayed. Air uses polling as a fallback. If changes aren't detected, restart the app container:

```bash
docker compose restart app
```