# Expense Tracker API

A production-oriented REST API built with Go, Fiber, PostgreSQL, and Redis.

> The project is under active development.

## Running locally

```bash
go run ./cmd/api
```

The API uses the following environment variables:

| Variable | Default | Allowed values |
| --- | --- | --- |
| `APP_ENV` | `development` | `development`, `test`, `production` |
| `HTTP_PORT` | `8080` | `1`–`65535` |
| `DB_HOST` | `localhost` | PostgreSQL hostname |
| `DB_PORT` | `5432` | `1`–`65535` |
| `DB_USER` | `expense_tracker` | PostgreSQL user |
| `DB_PASSWORD` | `expense_tracker_dev` | PostgreSQL password |
| `DB_NAME` | `expense_tracker` | PostgreSQL database |
| `DB_SSL_MODE` | `disable` | PostgreSQL SSL mode |

## Running with Docker

Copy `.env.example` to `.env`, then start all services:

```bash
docker compose up --build
```

The Compose stack contains:

- API: `http://localhost:8080`
- PostgreSQL: `localhost:5432`
- Redis: `localhost:6379`

Stop the services without deleting PostgreSQL data:

```bash
docker compose down
```
