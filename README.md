# 📦 Stock Management System - Backend (Developer README)

Backend service for Stock Management System with **multi-company** support, **role-based access control**, and end-to-end **stock management**.

---

## ✨ High-Level Overview

- **Main domains**:
  - Multi-company & user management (multi-tenant)
  - Company invitations & membership
  - SKU, Facility, and Facility-SKU assignment
  - Stock transactions (IN / OUT / ADJUST_IN / ADJUST_OUT)
  - Real-time stock balance & dashboard analytics
- **Target audience for this document**: backend engineers, DevOps, QA
- For API usage flows by frontend / integrators, see `USER_README.md`.

---

## 🧠 Tech Stack

| Layer | Technology |
|-------|------------|
| **Language** | Go 1.24+ |
| **Framework** | Fiber v2 |
| **ORM** | GORM |
| **Database** | PostgreSQL |
| **Auth** | JWT (access & refresh token), session table |
| **Docs** | Swagger (swag) |
| **Testing** | Go testing, Testify (assert & mock) |
| **CI/CD** | Jenkins + Docker |
| **Config** | `.env` + internal config loader |

---

## 🧩 Project Structure (Developer View)

```text
├── cmd/                        # CLI commands (start, db, generate)
├── docs/                       # Swagger docs (generated)
├── internal/
│   ├── config/                 # Env, DB, cache, AWS config
│   ├── database/
│   │   ├── migrations/         # Gormigrate migrations
│   │   └── seeds/              # Seeders (initialSeed, permissions, roles)
│   ├── features/
│   │   ├── auth/               # Register, login, refresh, password
│   │   ├── user_company/       # Multi-company membership & switch
│   │   ├── company_invitation/ # Invite, list, accept, cancel invitations
│   │   ├── company/            # Company CRUD
│   │   ├── role/               # Roles & seeding per company
│   │   ├── permission/         # Permissions & seeding
│   │   ├── sku/                # SKU CRUD
│   │   ├── facility/           # Facility CRUD
│   │   ├── facility_sku/       # Facility-SKU assignment + threshold
│   │   ├── stock/              # Stock transactions & on-hand balance
│   │   └── dashboard/          # Aggregated metrics & charts
│   ├── middleware/             # Auth, logging, rate limiter
│   ├── model/                  # GORM models (User, Company, SKU, Stock...)
│   └── routes/                 # v1 routes registration
├── pkg/
│   ├── helper/                 # Response helpers, context helpers
│   ├── logger/                 # Structured logging
│   └── server/                 # Server bootstrap (Fiber + Swagger)
├── ops/                        # Docker, Jenkins, scripts
└── main.go                     # Entry point (cobra root cmd)
```

---

## 🚀 Setup & Run (Developer)

### Prerequisites

- Go 1.24+
- PostgreSQL 12+
- Swag CLI (for Swagger documentation)
- Git, Docker (optional), Jenkins (optional)

**Install Swag CLI:**
```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

### 1. Clone & Install

```bash
git clone <repository-url>
cd tt-stock-management
go mod download
```

### 2. Configure Environment

```bash
cp .env.example .env
# Edit .env according to your environment
```

Key `.env` variables (summary):

```env
APP_PORT=4000
APP_ENV=development

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=stock_management_db

JWT_SECRET_KEY=your-secret-key
JWT_SECRET_REFRESH_KEY=your-refresh-secret-key

# Swagger
SWAGGER_HOST=https://api.example.com   # or your host
SWAGGER_BASE_PATH=/
SWAGGER_SCHEMES=https                  # http / https / http,https
```

### 3. Run Database Migrations

```bash
go run main.go db migrate
```

### 4. Seed Initial Data

```bash
go run main.go db seed
```

Seeders will create:
- Permissions (based on route list)
- Default company "TransTRACK" (initialSeed)
- Role "Super Admin" for TransTRACK
- Admin user: `admin@transtrack.co` with default password (see seeder)

### 5. Generate Swagger Documentation

Generate API documentation using Swagger:

```bash
swag init -g main.go --output docs
```

**What this does:**
- Scans all handler files for Swagger annotations (`@Summary`, `@Description`, `@Param`, etc.)
- Generates `docs/docs.go`, `docs/swagger.json`, and `docs/swagger.yaml`
- Output is saved to the `docs/` directory

**When to run:**
- After adding new API endpoints
- After modifying request/response structures
- Before deploying to ensure documentation is up-to-date

**Note:** Swagger docs are auto-generated. Do not manually edit files in `docs/` directory.

### 6. Start Server

```bash
go run main.go start
# or
./stock-management start
```

Server default: `http://localhost:4000`.
Swagger UI: `http://localhost:4000/swagger/index.html`.

**Access Swagger UI:**
- Open browser and navigate to: `http://localhost:4000/swagger/index.html`
- All API endpoints are documented with request/response schemas
- You can test endpoints directly from Swagger UI (requires authentication token)

---

## 🔐 Authentication & Multi-Company (Internal Design)

### Sessions & JWT

- Login generates:
  - `access_token` (JWT, HMAC) – used in `Authorization: Bearer <token>`
  - `refresh_token` – for refreshing access
- `sessions` table stores:
  - `id`, `user_id`, `company_id`, `token`, `expires_at`, `created_at`
- `AuthMiddleware` does:
  - Extract `Authorization` header → parse Bearer token
  - Find session in DB by `token`
  - Check expiry & consistency of `user_id` in JWT vs session
  - Load `User` from DB, set to `ctx.Locals("user")`
  - Set `ctx.Locals("company_id")` from session (active company)

### Multi-Company Model

- `user_companies` table: many-to-many User ↔ Company with fields:
  - `user_id`, `company_id`, `role_id`, `is_default`
- When **registering with new company**:
  - Create `company`
  - Seed global roles (if not exists): `Admin`, `Management` (roles are global, not per company)
  - First user gets `Admin` role
  - Insert into `user_companies` with `is_default = true`
- When **registering without company**:
  - User created without `company_id` and `role_id`
  - No entry in `user_companies`
  - User must be invited by a company via `company_invitations`
- When **logging in**:
  - Find default company in `user_companies`
  - If none and pending invitations exist → error: must accept invitation first
  - If none and no invitations → error: user has no company
  - Session created with default `company_id`

### Company Invitations

- `company_invitations` table stores:
  - `company_id`, `email`, `role_id`, `token`, `status`, `expires_at`, `invited_by`
- Flow:
  - Owner/Admin creates invitation (`POST /v1/invitations`)
  - Email stored, **no SMTP required** currently
  - User with that email logs in → `pending_invitations` field in login response
  - User can view details at `GET /v1/invitations/my`
  - Accept invitation at `POST /v1/invitations/accept` → create `user_companies` entry
  - Switch to new company with `POST /v1/user/companies/switch`

Detailed implementation and full payload examples can be found in `USER_README.md` (Multi-Company section) – developers only need to know the model & internal flow above.

---

## 📦 Stock Management Internals

### Core Tables

- `skus` – master products
- `facilities` – warehouses per company
- `facility_skus` – SKU-to-facility assignment + `low_stock_threshold`
- `stock_transactions` – stock transaction header
- `stock_transaction_lines` – detail per line
- `stock_balances` – **real-time** on-hand per company + facility + SKU

### Stock Transaction Service (`internal/features/stock`)

**Transaction types:**
- `IN`          – stock in (purchase, transfer in)
- `OUT`         – stock out (sales, transfer out)
- `ADJUST_IN`   – adjustment to increase stock
- `ADJUST_OUT`  – adjustment to decrease stock

**`CreateTransaction` flow:**
1. Check **idempotency** (header `X-Idempotency-Key`):
   - If transaction with same key exists for that company → return existing transaction.
2. Generate `trx_no` with format `{TYPE}-{YYYYMMDD}-{RANDOM}`.
3. Validate `trx_type` (IN/OUT/ADJUST_IN/ADJUST_OUT).
4. Begin DB transaction (`gorm.DB.Begin`).
5. For each line:
   - Parse `facility_id` and `sku_id` (UUID).
   - Get or create `stock_balances` with **row-level locking**:
     ```sql
     SELECT * FROM stock_balances
     WHERE company_id = ? AND facility_id = ? AND sku_id = ?
     FOR UPDATE;
     ```
   - If OUT/ADJUST_OUT → ensure `on_hand_qty >= qty`, otherwise → rollback + error.
   - Update `on_hand_qty` (+/- qty) and `UpdatedAt`.
   - Save balance via `UpdateBalance`.
6. Save `stock_transactions` header and `stock_transaction_lines`.
7. Commit transaction; on error → rollback.
8. Reload transaction with `Preload("Lines.Facility").Preload("Lines.SKU")` then map to `StockTransactionResponse`.

### On-Hand Stock Query

- Query in `ListOnHandStock` performs JOIN:
  - `stock_balances` + `facilities` + `skus` + `facility_skus`
- Returns:
  - `facility_id`, `facility_name`, `sku_id`, `sku_code`, `sku_name`, `on_hand_qty`, `low_stock_threshold`, `status`, `updated_at`
- `status` column calculated with CASE:
  - `out_of_stock` → `on_hand_qty = 0`
  - `low` → `0 < on_hand_qty <= threshold`
  - `available` → `on_hand_qty > threshold`

Detailed flow and payload examples are in `USER_README.md` (Stock Transaction & On-Hand Stock section), while this file focuses on design & implementation.

---

## 🧪 Testing (Summary for Developer)

Full testing guide was previously in `TESTING.md`; now summarized here.

### Running Tests

- All tests:
  ```bash
  go test ./...
  ```
- Verbose:
  ```bash
  go test ./... -v
  ```
- Coverage:
  ```bash
  go test ./... -cover
  ```
- Coverage report HTML:
  ```bash
  go test ./... -coverprofile=coverage.out
  go tool cover -html=coverage.out
  ```
- Specific package (e.g., auth):
  ```bash
  go test ./internal/features/auth -v
  ```

### Best Practices

- Use **table-driven tests**.
- Mock dependencies (repository/service) with `testify/mock`.
- Cover success & error paths.
- Isolate each test (don't share global state).

---

## ⚙️ CLI Commands (Cobra)

```bash
# Start server
go run main.go start

# Database
go run main.go db migrate
go run main.go db rollback
go run main.go db seed

# Code generation
go run main.go generate feature <FeatureName>
go run main.go generate migration <MigrationName>
go run main.go generate seeder <SeederName>

# Swagger documentation
swag init -g main.go --output docs
```

---

## 🚢 Deployment Notes (Brief)

### Docker

```bash
docker build -t stock-management:latest .
docker run -p 4000:4000 --env-file .env stock-management
```

### Jenkins

- Pipeline defined in `Jenkinsfile`:
  - Build binary
  - Build & push Docker image
  - Deploy to cluster (Swarm/k8s) – adjust to your environment

---

## 📖 Additional Documentation

- `USER_README.md` – API usage flows for frontend dev / integrator / end user
- Swagger UI – Endpoint definitions & request/response schemas
  - Access at: `http://localhost:4000/swagger/index.html` (when server is running)
  - Regenerate docs: `swag init -g main.go --output docs`

---

## 👥 Maintainers

- TransTRACK Tech Team – `support@transtrack.co`
