# Go + Gin Registration System

## Folder Structure

```
go-project/
│
├── cmd/
│   └── server/
│       └── main.go          # Entry point — wires routes, middleware, DB
│
├── handlers/
│   └── user_handler.go      # HTTP layer: bind JSON → call service → respond
│
├── services/
│   └── user_service.go      # Business logic: validation, hashing, persistence
│
├── models/
│   ├── user.go              # GORM model + DTOs (CreateUserInput, UserResponse)
│   └── migrations/
│       └── 001_create_users.sql  # PostgreSQL migration
│
├── middleware/
│   └── middleware.go        # Logger, CORS, AuthRequired (JWT stub)
│
├── repository/              # (extend: raw DB queries if services grow complex)
│
├── config/                  # (extend: env/config loading)
│
└── static/
    └── index.html           # Dark-themed registration page (Tailwind + Fetch)
```

## Package Responsibilities

| Package      | Responsibility                                                    |
|--------------|-------------------------------------------------------------------|
| `cmd/server` | Bootstrap: DB connection, DI wiring, HTTP server start            |
| `handlers`   | HTTP boundary — parse request, call service, format JSON response |
| `services`   | Business rules — duplicate check, bcrypt hashing, user creation   |
| `models`     | Data shapes — GORM structs, DTOs, DB migration SQL                |
| `middleware` | Cross-cutting — logging, CORS headers, JWT auth guard             |
| `repository` | (Future) Raw DB queries extracted from services                   |
| `config`     | (Future) ENV loading, DB DSN, secrets management                  |

## Quick Start

```bash
# 1. Run the migration
psql -U postgres -d yourdb -f models/migrations/001_create_users.sql

# 2. Set env vars
export DATABASE_URL="host=localhost user=postgres dbname=yourdb sslmode=disable"

# 3. Run the server
go run cmd/server/main.go

# 4. Open http://localhost:8080
```
