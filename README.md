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
