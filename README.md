# Expense Tracker API

[![CI](https://github.com/muratakdere/expense-tracker/actions/workflows/ci.yml/badge.svg)](https://github.com/muratakdere/expense-tracker/actions/workflows/ci.yml)

A production-oriented Expense Tracker REST API built with Go, Fiber, PostgreSQL, GORM, Redis, JWT, Docker, and Swagger.

The goal of this project is not only to build a working API, but also to practice backend development patterns that are close to real-world Junior Go Backend Developer expectations.

## Project Highlights

- Layered architecture with handler, service, repository, model, DTO, middleware, and utility layers
- JWT access token authentication with refresh token rotation
- Refresh tokens stored as SHA-256 hashes instead of plain text
- Logout support through refresh token revocation
- PostgreSQL schema represented with both GORM models and SQL migration files
- Redis used for dashboard cache, profile cache, and login rate limiting
- Transaction filtering with pagination
- Swagger/OpenAPI documentation for manual API exploration
- Docker Compose setup for API, PostgreSQL, and Redis
- GitHub Actions CI running tests, `go vet`, and Docker image build checks

## Features

- User registration and login
- JWT access token authentication
- Refresh token rotation and logout/revoke support
- Password hashing with bcrypt
- Authenticated user profile endpoint
- Category CRUD operations
- Transaction CRUD operations
- Transaction filtering by:
  - type
  - category
  - date range
  - minimum and maximum amount
- Pagination for transaction listing
- Financial dashboard:
  - total income
  - total expense
  - net balance
  - recent transactions
  - expense by category
  - monthly summary
- Redis cache for:
  - dashboard data
  - profile data
  - login rate limiting
- Global middleware:
  - logger
  - recovery
  - CORS
  - JWT authentication
- Swagger/OpenAPI documentation
- Docker Compose setup for API, PostgreSQL, and Redis

## Tech Stack

| Area | Technology |
| --- | --- |
| Language | Go |
| HTTP Framework | Fiber |
| Database | PostgreSQL |
| ORM | GORM |
| Cache | Redis |
| Authentication | JWT, bcrypt |
| API Documentation | Swagger / OpenAPI |
| Database Migrations | Goose |
| Containerization | Docker, Docker Compose |
| Testing | Go testing, table-driven tests |

## Architecture

The project follows a layered architecture. Each layer has a clear responsibility.

```text
cmd/
  api/
    main.go

config/        application configuration
database/      PostgreSQL connection and migrations
cache/         Redis client and cache adapters
models/        database models
dto/           request and response DTOs
repositories/  database access layer
services/      business logic layer
handlers/      HTTP handlers
middleware/    HTTP middleware
routes/        route registration
utils/         shared utility code
docs/          generated Swagger documentation
migrations/    SQL database migrations
```

Request flow:

```text
HTTP Request
  -> Middleware
  -> Handler
  -> Service
  -> Repository
  -> Database / Redis
```

## Getting Started

### Prerequisites

- Docker
- Docker Compose
- Go 1.26+ if running the API directly without Docker

## Running with Docker

Docker is the recommended way to run the project locally because it starts the API, PostgreSQL, and Redis together.

Copy the example environment file:

```bash
cp .env.example .env
```

On Windows PowerShell:

```powershell
Copy-Item .env.example .env
```

Start the services:

```bash
docker compose up --build
```

The services will be available at:

| Service | URL |
| --- | --- |
| API | `http://localhost:8080` |
| Swagger UI | `http://localhost:8080/swagger/index.html` |
| PostgreSQL | `localhost:5432` |
| Redis | `localhost:6379` |

Stop the services without deleting PostgreSQL data:

```bash
docker compose down
```

Stop the services and remove the PostgreSQL volume:

```bash
docker compose down -v
```

## Running Locally Without Docker

If PostgreSQL and Redis are already running on your machine, you can run the API directly:

```bash
go run ./cmd/api
```

For local development, make sure the environment variables match your PostgreSQL and Redis setup.

## API Documentation

Swagger UI is available at:

```text
http://localhost:8080/swagger/index.html
```

The Swagger documentation includes:

- Auth endpoints
- Category endpoints
- Transaction endpoints
- Dashboard endpoint
- Request body schemas
- Response schemas
- Error responses
- JWT authorization support
- Query parameters for transaction filtering

## Authentication Flow

1. Register a user:

```text
POST /api/v1/auth/register
```

2. Login:

```text
POST /api/v1/auth/login
```

3. Copy the returned access token.

4. Send the token in protected requests:

```http
Authorization: Bearer <access_token>
```

In Swagger UI, use the `Authorize` button and enter:

```text
Bearer <access_token>
```

5. When the access token expires, use the refresh token to receive a new token pair:

```text
POST /api/v1/auth/refresh
```

6. To logout, revoke the refresh token:

```text
POST /api/v1/auth/logout
```

The API stores only a SHA-256 hash of each refresh token in PostgreSQL. Refresh tokens are rotated on every successful refresh request: the old refresh token is revoked and a new refresh token is issued.

## Main Endpoints

### Health

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/health` | API health check |

### Auth

| Method | Endpoint | Description |
| --- | --- | --- |
| POST | `/api/v1/auth/register` | Register a new user |
| POST | `/api/v1/auth/login` | Login and receive access and refresh tokens |
| POST | `/api/v1/auth/refresh` | Rotate refresh token and receive a new token pair |
| POST | `/api/v1/auth/logout` | Revoke refresh token |
| GET | `/api/v1/profile` | Get authenticated user profile |

### Categories

| Method | Endpoint | Description |
| --- | --- | --- |
| POST | `/api/v1/categories` | Create category |
| GET | `/api/v1/categories` | List categories |
| PUT | `/api/v1/categories/{id}` | Update category |
| DELETE | `/api/v1/categories/{id}` | Delete category |

### Transactions

| Method | Endpoint | Description |
| --- | --- | --- |
| POST | `/api/v1/transactions` | Create transaction |
| GET | `/api/v1/transactions` | List transactions with filters and pagination |
| PUT | `/api/v1/transactions/{id}` | Update transaction |
| DELETE | `/api/v1/transactions/{id}` | Delete transaction |

Supported transaction query parameters:

| Parameter | Description |
| --- | --- |
| `type` | Filter by `income` or `expense` |
| `category_id` | Filter by category ID |
| `start_date` | Filter by start date, format `YYYY-MM-DD` |
| `end_date` | Filter by end date, format `YYYY-MM-DD` |
| `min_amount` | Filter by minimum amount |
| `max_amount` | Filter by maximum amount |
| `page` | Page number |
| `page_size` | Number of records per page |

### Dashboard

| Method | Endpoint | Description |
| --- | --- | --- |
| GET | `/api/v1/dashboard` | Get financial dashboard summary |

## Environment Variables

| Variable | Default | Description |
| --- | --- | --- |
| `APP_ENV` | `development` | Application environment |
| `HTTP_PORT` | `8080` | API server port |
| `CORS_ALLOWED_ORIGINS` | `http://localhost:3000,http://localhost:5173` | Allowed CORS origins |
| `POSTGRES_DB` | `expense_tracker` | PostgreSQL database name used by Docker Compose |
| `POSTGRES_USER` | `expense_tracker` | PostgreSQL user used by Docker Compose |
| `POSTGRES_PASSWORD` | `expense_tracker_dev` | PostgreSQL password used by Docker Compose |
| `POSTGRES_PORT` | `5432` | Host PostgreSQL port |
| `DB_HOST` | `localhost` | PostgreSQL host used by the API when running directly |
| `DB_PORT` | `5432` | PostgreSQL port used by the API |
| `DB_USER` | `expense_tracker` | PostgreSQL user used by the API |
| `DB_PASSWORD` | `expense_tracker_dev` | PostgreSQL password used by the API |
| `DB_NAME` | `expense_tracker` | PostgreSQL database name used by the API |
| `DB_SSL_MODE` | `disable` | PostgreSQL SSL mode |
| `DB_MAX_OPEN_CONNS` | `25` | Maximum open database connections |
| `DB_MAX_IDLE_CONNS` | `5` | Maximum idle database connections |
| `DB_CONN_MAX_LIFETIME` | `30m` | Maximum database connection lifetime |
| `DB_CONN_MAX_IDLE_TIME` | `5m` | Maximum database connection idle time |
| `DB_AUTO_MIGRATE` | `true` | Enables GORM AutoMigrate when `APP_ENV=development` |
| `JWT_SECRET` | `development-secret-change-me` | Secret key used to sign JWT tokens |
| `JWT_ACCESS_TOKEN_TTL` | `15m` | JWT access token lifetime |
| `JWT_REFRESH_TOKEN_TTL` | `168h` | Refresh token lifetime |
| `REDIS_HOST` | `localhost` | Redis host when running locally |
| `REDIS_PORT` | `6379` | Redis port |
| `REDIS_PASSWORD` | empty | Redis password |
| `REDIS_DB` | `0` | Redis database number |
| `DASHBOARD_CACHE_TTL` | `5m` | Dashboard cache lifetime |
| `PROFILE_CACHE_TTL` | `10m` | Profile cache lifetime |
| `LOGIN_RATE_LIMIT_MAX_ATTEMPTS` | `5` | Maximum failed login attempts before blocking |
| `LOGIN_RATE_LIMIT_WINDOW` | `5m` | Login rate limit window |

## Database

The application uses PostgreSQL with GORM.

Main tables:

- `users`
- `categories`
- `transactions`
- `refresh_tokens`

In development mode, database tables are created automatically with GORM AutoMigrate.

## Database Migrations

The project includes SQL migration files under the `migrations/` directory.

Migration files are intended to document and manage database schema changes in a production-oriented way. During local development, GORM AutoMigrate can still be enabled for convenience with `APP_ENV=development` and `DB_AUTO_MIGRATE=true`.

In a production-like workflow, the API should not change the schema automatically. Instead, migrations would be applied first and the API would start with `DB_AUTO_MIGRATE=false`.

Install Goose:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
```

Check migration status:

```bash
goose -dir migrations postgres "host=localhost port=5432 user=expense_tracker password=expense_tracker_dev dbname=expense_tracker sslmode=disable" status
```

Apply migrations:

```bash
goose -dir migrations postgres "host=localhost port=5432 user=expense_tracker password=expense_tracker_dev dbname=expense_tracker sslmode=disable" up
```

Rollback the latest migration:

```bash
goose -dir migrations postgres "host=localhost port=5432 user=expense_tracker password=expense_tracker_dev dbname=expense_tracker sslmode=disable" down
```

> Note: Initial migrations are designed for a clean database. If your local Docker volume already contains tables created by AutoMigrate, reset the development database intentionally before applying the initial migrations.

## Redis Usage

Redis is used for:

- Dashboard cache
- Profile cache
- Login rate limiting

Dashboard cache is invalidated when a transaction is created, updated, or deleted.

## Testing

Run all tests:

```bash
go test ./...
```

Run static analysis:

```bash
go vet ./...
```

## Continuous Integration

GitHub Actions runs on every push to `main`.

The CI workflow checks:

- Go tests
- `go vet`
- Docker image build

## Learning Outcomes

This project was built to practice backend development concepts that are commonly expected from a Junior Go Backend Developer:

- Designing a layered backend architecture
- Separating HTTP handlers, business logic, and database access
- Working with PostgreSQL relationships and indexes
- Using GORM models while understanding SQL migrations
- Managing JWT access tokens and refresh token lifecycle
- Hashing passwords with bcrypt
- Storing sensitive refresh tokens safely as hashes
- Using Redis for cache and rate limiting use cases
- Applying context-aware database and cache operations
- Writing unit tests with table-driven test style
- Running the application with Docker Compose
- Documenting APIs with Swagger/OpenAPI
- Validating code through GitHub Actions CI

## Project Status

Implemented:

- Authentication
- Refresh token rotation and logout/revoke support
- Categories
- Transactions
- Dashboard
- Redis cache
- Login rate limiting
- Global middleware
- Swagger documentation
- Docker Compose setup
- SQL database migrations
- Unit tests
- GitHub Actions CI

Possible future improvements:

- More integration tests
- Refresh token cleanup job for expired/revoked records
- Deployment pipeline with CD
- Observability with structured logs, metrics, and tracing
