# e-commerce-go

An e-commerce REST API backend built with Go, Chi, PostgreSQL, and `sqlc`.

## Technologies Used

- **Go** (`go 1.26.0`)
- **Chi** (`github.com/go-chi/chi/v5`) — HTTP router
- **PostgreSQL** (`postgres:16-alpine`) — relational database
- **pgx/v5** (`github.com/jackc/pgx/v5`) — PostgreSQL driver
- **sqlc** — type-safe SQL-to-Go code generation
- **Docker Compose** — local PostgreSQL setup

## Project Structure

```text
├── cmd/
│   ├── api.go              # HTTP server & route setup
│   └── main.go             # Application entrypoint
├── internal/
│   ├── adapters/
│   │   └── postgresql/     # Migrations and sqlc-generated repository
│   ├── env/                # Environment configuration helpers
│   ├── json/               # JSON response/request helpers
│   └── products/           # Product handlers and service logic
├── docker-compose.yaml     # Local PostgreSQL service
└── sqlc.yaml               # sqlc configuration
```

## Getting Started

1. **Start PostgreSQL** using Docker Compose:
   ```bash
   docker compose up -d
   ```

2. **Run the application**:
   ```bash
   go run ./cmd
   ```
