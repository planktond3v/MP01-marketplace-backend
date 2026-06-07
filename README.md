# Marketplace Backend

A simplified marketplace (Shopee/Tokopedia-style) REST API built with **Go + Gin + GORM + MySQL**, following **Clean Architecture**.

## Features

- JWT authentication (admin & customer roles)
- Product catalog with search, category filter & pagination
- Cart-driven checkout with stock validation (transactional)
- Order management & status updates (admin)
- bcrypt password hashing, input validation, CORS, SQL-injection-safe queries

## Tech Stack

| Concern        | Choice                         |
|----------------|--------------------------------|
| Language       | Go 1.22                        |
| HTTP Framework | Gin                            |
| ORM            | GORM                           |
| Database       | MySQL 8                        |
| Auth           | JWT (golang-jwt v5)            |
| Validation     | go-playground/validator/v10    |
| Config         | godotenv                       |
| Testing        | testing + testify + httptest   |

## Architecture (Clean Architecture)

```
cmd/
├── main.go               # API server entrypoint
└── seeder/main.go        # standalone DB seeder command
internal/
├── domain/               # entities + interfaces (no external deps)
├── usecase/              # business logic (depends on domain)
├── repository/           # GORM implementations of domain repos
├── delivery/http/        # Gin handlers + router
├── middleware/           # auth, CORS
├── config/               # env config + DB bootstrap
└── utils/                # jwt, bcrypt, validator, response helpers
seeders/                  # user/product/order seeders + auto-seed
migrations/               # raw SQL migrations + seed
tests/                    # integration tests (httptest)
```

Dependency rule: `delivery → usecase → domain ← repository`. The domain layer
defines interfaces; outer layers implement and depend inward only.

## Getting Started

### Prerequisites
- Go 1.22+
- MySQL 8 (or use Docker Compose from the repo root)

### Setup

```bash
cp .env.example .env       # adjust credentials
go mod tidy
make run                   # starts on :8080
```

Health check: `GET http://localhost:8080/health`

### Migrations

Schema is auto-migrated on boot via GORM. Raw SQL is also provided:

```bash
mysql -u root -p marketplace < migrations/001_init.up.sql
mysql -u root -p marketplace < migrations/002_seed.sql   # manual demo data
```

### Seeding

Demo data is created by Go seeders in [`seeders/`](./seeders):

- `user_seeder.go` — 3 default accounts (below)
- `product_seeder.go` — 20 products
- `order_seeder.go` — 20 dummy orders (10 paid, 5 pending, 5 completed) with auto-generated items

**Auto-seed:** on startup the app seeds the `users` table if empty and the
`products` table if empty (no duplicates). The default admin login is printed to
the console on every boot.

**Full seed (incl. orders):** run the standalone command:

```bash
go run cmd/seeder/main.go      # or: make seed
```

All seeders are idempotent — safe to re-run.

### Seed accounts

| Role     | Email                        | Password     |
|----------|------------------------------|--------------|
| Admin    | admin@marketplace.local      | Admin123!    |
| Customer | customer1@marketplace.local  | Customer123! |
| Customer | customer2@marketplace.local  | Customer123! |

## Environment Variables

| Key                | Default              | Description                |
|--------------------|----------------------|----------------------------|
| `APP_PORT`         | 8080                 | HTTP port                  |
| `DB_HOST`          | localhost            | MySQL host                 |
| `DB_PORT`          | 3306                 | MySQL port                 |
| `DB_USER`          | root                 | MySQL user                 |
| `DB_PASSWORD`      | root                 | MySQL password             |
| `DB_NAME`          | marketplace          | Database name              |
| `JWT_SECRET`       | super-secret-change-me | JWT signing secret       |
| `JWT_EXPIRY_HOURS` | 24                   | Token lifetime in hours    |
| `CORS_ORIGIN`      | *                    | Allowed CORS origin        |

## API Endpoints

See [`API.md`](./API.md) for full request/response docs. Summary:

| Method | Path                        | Auth        |
|--------|-----------------------------|-------------|
| POST   | /api/auth/register          | public      |
| POST   | /api/auth/login             | public      |
| GET    | /api/products               | public      |
| GET    | /api/products/:id           | public      |
| POST   | /api/products               | admin       |
| PUT    | /api/products/:id           | admin       |
| DELETE | /api/products/:id           | admin       |
| POST   | /api/orders                 | customer    |
| GET    | /api/orders                 | auth        |
| GET    | /api/orders/:id             | auth        |
| PUT    | /api/orders/:id/status      | admin       |

## Testing

```bash
make test       # run all unit + integration tests
make coverage   # generates coverage.out + coverage.html (>80%)
```

Coverage is collected with `-coverpkg=./internal/...` so integration tests
(in `tests/`) attribute coverage to the packages they exercise. Current total: **~82%**.

| Layer       | Tests                                            |
|-------------|--------------------------------------------------|
| Repository  | SQLite in-memory CRUD + stock/transaction checks |
| Usecase     | testify mocks for all business rules             |
| Handler     | httptest + mock usecases for every endpoint      |
| Integration | full router via httptest (auth/product/order)    |

## Linting

```bash
make lint   # golangci-lint
```

## Docker

```bash
make docker-build
make docker-run
```

Or use the root `docker-compose.yml` to run backend + MySQL + frontend together.

## Security

- Passwords hashed with bcrypt (`utils/password.go`)
- JWT bearer auth + role middleware (`middleware/auth.go`)
- All DB access uses GORM parameterized queries (no string concatenation)
- Request validation via struct tags + go-playground/validator
- CORS configured per environment
- Secrets via environment variables only
# MP01-marketplace-backend
