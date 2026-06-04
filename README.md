# Soccer Booking Backend Monolith

Monolith version of the soccer booking backend, refactored from the original multi-service layout into a single Go binary with shared infrastructure.

## Architecture overview

The app is organized as a dependency-injected monolith:

- `config/` loads environment variables and validates required keys
- `pkg/database/` connects to Postgres and Redis
- `internal/shared/` contains reusable common helpers, constants, middleware, and Kafka plumbing
- `internal/user/` provides authentication and profile management
- `internal/field/` manages fields, schedules, and time slots
- `internal/payment/` handles payment creation, webhooks, and invoice generation
- `internal/order/` orchestrates orders and listens to payment updates from Kafka
- `main.go` is the single composition root that wires everything together

### Request flow

- HTTP requests enter the Gin engine in `main.go`
- Global middleware handles request logging, panic recovery, CORS, and rate limiting
- Route registries mount the feature modules under `/api`
- Payments publish Kafka events through the shared producer
- Orders consume Kafka payment callback events through the shared consumer runner

## Quick start

### Local run

1. Copy the example env file:

```bash
cp .env.example .env
```

2. Start supporting services:

```bash
docker compose up -d postgres redis zookeeper kafka
```

3. Run the app:

```bash
go run .
```

### Docker run

```bash
docker compose up --build
```

The app will listen on `:8080`.

## Swagger docs

Swagger UI is available at:

- `http://localhost:8080/swagger/index.html`

## Health endpoints

- `GET /health` — liveness
- `GET /ready` — readiness check for Postgres and Redis

## Main API groups

- `GET/POST/PUT ... /api/users/auth/...`
- `GET/POST/PUT/DELETE ... /api/fields/field/...`
- `GET/POST/PUT/DELETE ... /api/fields/field/schedule/...`
- `GET/POST ... /api/fields/time/...`
- `GET/POST ... /api/orders/order/...`
- `GET/POST ... /api/payments/payment/...`
- `POST /api/payments/payment/webhook`

## Environment variables

The repo ships with `.env.example` for local development and Docker Compose.

Required values:

- `SIGNATURE_KEY`
- `DB_NAME`
- `DB_USERNAME`
- `JWT_SECRET_KEY`

Useful defaults for local/dev:

- `DB_HOST=postgres` when running in Docker
- `DB_HOST=localhost` when running directly on your machine
- `REDIS_HOST=redis` when running in Docker
- `KAFKA_BROKERS=kafka:9092` when running in Docker

## Docker services

`docker-compose.yml` starts:

- `app`
- `postgres`
- `redis`
- `zookeeper`
- `kafka`

## Verification

Recommended checks:

```bash
go build ./...
go test ./...
```

For the Docker stack:

```bash
docker compose up -d
curl -s http://localhost:8080/health
curl -s http://localhost:8080/ready
docker compose down
```

## Notes for contributors

- The codebase uses in-memory interfaces between modules rather than HTTP calls.
- After changing Swagger annotations, regenerate docs with:

```bash
swag init --parseInternal --parseDependency --generalInfo main.go --output docs
```

- Keep `gofmt` applied to every Go file you touch.
