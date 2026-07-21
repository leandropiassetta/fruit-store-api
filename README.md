# Fruit Store API

Fruit Store API is a Go REST API organized with Clean Architecture and hexagonal architecture principles. It uses PostgreSQL for persistence, Redis for list caching, Redis Streams for asynchronous user-audit processing, JWT authentication with role-based access control (RBAC), Docker Compose for local orchestration, and automated tests for the application and adapter layers.

The repository contains three Go entrypoints: the HTTP API, an asynchronous Redis Streams consumer, and an idempotent administrator seed command.

## Highlights

- Clean Architecture boundaries built around domain entities, application services, ports, and infrastructure adapters.
- PostgreSQL repositories for users and fruits, with versioned migrations.
- A separate PostgreSQL database for user-audit records consumed from Redis Streams.
- Redis-backed caching for the fruit list, including invalidation after writes.
- Redis Streams publisher, consumer group processing, acknowledgement, and a dead-letter stream.
- HS256 JWT authentication and `admin`/`user` role enforcement.
- Standard JSON success and error envelopes.
- Structured JSON logging with request IDs.
- Multi-stage Docker builds with non-root distroless runtime images.
- Unit and adapter tests using in-memory fakes and SQL mocks.
- GitHub Actions validation with `go vet` and `go test`.

## Architecture

Dependencies point toward the domain and application layers. HTTP, PostgreSQL, Redis, JWT, and bcrypt are adapters wired at the application entrypoints.

```text
fruit-store-api/
|-- cmd/
|   |-- api/                    # HTTP API composition root
|   |-- consumer/               # Redis Streams audit consumer
|   `-- seed/                   # Idempotent local admin seed
|-- internal/
|   |-- domain/                 # User, role, and fruit entities
|   |-- services/               # Application use cases
|   |-- ports/                  # Repository, cache, auth, and event contracts
|   |-- adapters/
|   |   |-- auth/               # JWT provider
|   |   |-- cache/redis/        # Fruit list cache
|   |   |-- events/             # Redis Streams publisher
|   |   |-- repositories/       # PostgreSQL and in-memory repositories
|   |   `-- security/           # bcrypt password hashing
|   |-- api/http/               # Router, handlers, DTOs, and middleware
|   |-- httpx/                  # Standard HTTP response envelopes
|   `-- logger/                 # Structured logging and request IDs
|-- migrations/                 # API database migrations
|-- consumer_migrations/        # Audit database migrations
|-- build/                      # API, consumer, and seed Dockerfiles
`-- docker-compose.yml          # Local service orchestration
```

### Request path

```text
HTTP request -> router/middleware -> handler -> service -> port -> adapter
```

Domain validation and orchestration remain in the core layers. Handlers translate HTTP input and errors, while adapters implement persistence, caching, password hashing, token generation, and event publishing.

## Data, cache, and asynchronous processing

### PostgreSQL

Docker Compose starts two isolated PostgreSQL services:

- The API database stores `users` and `fruits`.
- The consumer database stores the `user_audit` projection.

The `migrate-api` and `consumer-migrate` services apply the SQL migrations before dependent application services start.

### Redis cache

`GET /fruits` uses a cache-aside flow with a 30-second TTL. Successful create, update, and delete operations invalidate the list cache. Cache read or write failures do not replace the PostgreSQL source of truth.

### Redis Streams

After a user is persisted, the API attempts to publish a `user.created` event. The consumer reads new entries through a Redis consumer group and upserts an audit record into its own database. It acknowledges an event after a successful upsert.

Invalid events and database-processing failures are copied to `stream:user.created:dlq` and then acknowledged. Publishing is not transactional with the API database: if event publication fails, user creation still succeeds and the failure is logged.

## Authentication and authorization

`POST /auth/login` verifies a bcrypt password hash and returns an HS256 JWT. Protected requests use:

```http
Authorization: Bearer <token>
```

The token contains the user ID in `sub`, the role in `role`, and standard issued-at and expiration timestamps.

| Role | Permissions |
| --- | --- |
| `admin` | Create and list users; create, read, update, and delete fruits |
| `user` | Read fruits |

## API endpoints

| Method | Endpoint | Access | Behavior |
| --- | --- | --- | --- |
| `GET` | `/health` | Public | Returns plain-text `ok` |
| `POST` | `/auth/login` | Public | Returns a JWT for valid credentials |
| `POST` | `/users` | Admin | Creates a user and attempts to publish an event |
| `GET` | `/users` | Admin | Lists users without password hashes |
| `POST` | `/fruits` | Admin | Creates a fruit and returns `201` with `Location` |
| `GET` | `/fruits` | Admin or user | Lists fruits using the Redis cache |
| `GET` | `/fruits/{id}` | Admin or user | Returns one fruit |
| `PUT` | `/fruits/{id}` | Admin | Replaces editable fields and returns `204` |
| `DELETE` | `/fruits/{id}` | Admin | Deletes a fruit and returns `204` |

### Response envelopes

Successful JSON responses are wrapped in `data`:

```json
{
  "data": {
    "id": "9ac68a72-3e82-46f4-bb5b-e416f14669b7",
    "name": "banana",
    "price": 3.5,
    "quantity": 10
  }
}
```

Errors are wrapped in `error`:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "fruit name is required"
  }
}
```

The handlers use the following error codes where applicable: `VALIDATION_ERROR`, `UNAUTHORIZED`, `FORBIDDEN`, `NOT_FOUND`, `CONFLICT`, `METHOD_NOT_ALLOWED`, and `INTERNAL_SERVER_ERROR`.

## Local Development and Security

Requirements:

- Docker with Docker Compose v2.
- Go 1.24.0 or a compatible newer toolchain for local validation outside Docker.
- `curl` and optionally `jq` for the examples.

Create the local environment file before starting the stack:

```bash
cp .env.example .env
```

Every credential in `.env.example` is fictitious and intended exclusively for local development. Never use these values in production or any shared environment. The file uses conspicuous `CHANGE_ME_LOCAL_ONLY` placeholders so that local operators consciously choose their own values.

`JWT_SECRET` is required by the API and must be replaced with a long, cryptographically random secret in every real environment. The database passwords and seeded administrator password must also be replaced. The provided Compose stack runs Redis without authentication for local convenience and must not be treated as a production deployment template.

Start all databases, migrations, the seed, the API, and the consumer:

```bash
docker compose up --build
```

Run it in the background if preferred:

```bash
docker compose up --build -d
docker compose logs -f api consumer
```

Check the API:

```bash
curl http://localhost:8080/health
```

Stop the stack without deleting database volumes:

```bash
docker compose down
```

Delete local containers and volumes when a clean database is required:

```bash
docker compose down -v
```

Run the automated tests:

```bash
go test ./...
```

Run static analysis:

```bash
go vet ./...
```

The repository also provides equivalent convenience targets:

```bash
make dev
make test
make logs
make down
make clean
```

### Local administrator login

The seed creates the configured administrator only when that username does not already exist. Load the local variables and request a token:

```bash
set -a
. ./.env
set +a

TOKEN=$(curl -s -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"${ADMIN_USERNAME}\",\"password\":\"${ADMIN_PASSWORD}\"}" \
  | jq -r '.data.access_token')
```

Create and list a fruit:

```bash
curl -X POST http://localhost:8080/fruits \
  -H "Authorization: Bearer ${TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"name":"banana","price":3.50,"quantity":10}'

curl http://localhost:8080/fruits \
  -H "Authorization: Bearer ${TOKEN}"
```

### Configuration reference

| Variable | Used by | Purpose |
| --- | --- | --- |
| `API_POSTGRES_DB` | Compose | API PostgreSQL database name |
| `API_POSTGRES_USER` | Compose | API PostgreSQL user |
| `API_POSTGRES_PASSWORD` | Compose | API PostgreSQL password |
| `DB_DSN` | API, seed, migration | API PostgreSQL connection string |
| `AUDIT_POSTGRES_DB` | Compose | Audit PostgreSQL database name |
| `AUDIT_POSTGRES_USER` | Compose | Audit PostgreSQL user |
| `AUDIT_POSTGRES_PASSWORD` | Compose | Audit PostgreSQL password |
| `AUDIT_DB_DSN` | Consumer, migration | Audit PostgreSQL connection string |
| `REDIS_ADDR` | API, consumer | Redis host and port |
| `USER_CREATED_STREAM` | API, consumer | User-created stream name |
| `USER_CREATED_DLQ` | Consumer | Dead-letter stream name |
| `USER_CREATED_GROUP` | Consumer | Redis consumer group name |
| `USER_CREATED_CONSUMER` | Consumer | Consumer instance name |
| `STREAM_START_ID` | Consumer | Initial group position (`$` for new events, `0` for history) |
| `PORT` | API, Compose | HTTP listen and published port |
| `JWT_SECRET` | API | HS256 signing and verification secret |
| `JWT_TTL` | API | Token duration in Go duration syntax |
| `ADMIN_USERNAME` | Seed | Local administrator username |
| `ADMIN_PASSWORD` | Seed | Local administrator password |

## Testing and CI

The current suite covers:

- Authentication, user, and fruit application services.
- Cache hits, misses, population, and invalidation behavior through fakes.
- HTTP handlers and status-code mapping.
- JWT and RBAC middleware.
- In-memory user repository concurrency behavior.
- PostgreSQL repository SQL and error paths through `go-sqlmock`.

The GitHub Actions workflow runs on every push and pull request. It installs the Go version declared in `go.mod`, restores the Go dependency/build cache, downloads modules, runs `go vet ./...`, and runs `go test ./...`.

The test suite does not currently start PostgreSQL, Redis, Docker Compose, or the consumer process, so end-to-end behavior remains a manual validation responsibility.

## Operational inspection

Inspect stream and consumer-group state:

```bash
docker compose exec redis redis-cli XLEN stream:user.created
docker compose exec redis redis-cli XINFO GROUPS stream:user.created
docker compose exec redis redis-cli XPENDING stream:user.created group:user-audit
docker compose exec redis redis-cli XRANGE stream:user.created:dlq - +
```

Inspect the databases using variables loaded from `.env`:

```bash
docker compose exec api-postgres \
  psql -U "${API_POSTGRES_USER}" -d "${API_POSTGRES_DB}" \
  -c "SELECT id, username, role, created_at FROM users ORDER BY created_at DESC;"

docker compose exec consumer-postgres \
  psql -U "${AUDIT_POSTGRES_USER}" -d "${AUDIT_POSTGRES_DB}" \
  -c "SELECT * FROM user_audit ORDER BY created_at DESC;"
```

Inspect the fruit-list cache:

```bash
docker compose exec redis redis-cli GET cache:fruits:list:v1
```

## Main dependencies

| Dependency | Purpose |
| --- | --- |
| `github.com/golang-jwt/jwt/v5` | JWT creation and validation |
| `github.com/google/uuid` | Entity and request identifiers |
| `github.com/lib/pq` | PostgreSQL driver |
| `github.com/redis/go-redis/v9` | Redis cache and Streams client |
| `golang.org/x/crypto` | bcrypt password hashing |
| `github.com/DATA-DOG/go-sqlmock` | PostgreSQL adapter tests |

## Known limitations

- Event publication and user persistence are not coordinated through an outbox or distributed transaction.
- The consumer does not reclaim abandoned pending messages and sends database failures directly to the DLQ without an automated retry budget.
- The automated suite has no Docker-backed integration or end-to-end tests.
- The health endpoint confirms only that the HTTP process is serving; it does not report dependency readiness.
- Redis authentication and TLS are not configured in the local Compose stack.
- Rate limiting, OpenAPI documentation, distributed tracing, and a formal production deployment are not included.

## License

No license file is currently included in this repository.
