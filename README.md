# 📦 Stock Management System - Server

Multi-tenant stock management system dengan dukungan multi-company, role-based access control, dan company invitation system.

---

## ✨ Key Features

- 🏢 **Multi-Company Support**: Satu user dapat menjadi anggota dari multiple companies
- 👥 **Company Invitation System**: Undang user lain tanpa memerlukan SMTP
- 🔐 **Role-Based Access Control**: Roles yang berbeda untuk setiap company
- 🔄 **Company Switching**: Switch between companies dengan mudah
- 📊 **Stock Management**: Comprehensive stock tracking dengan multi-facility support
- 🏭 **Facility Management**: Manage multiple warehouses/facilities per company
- 📦 **SKU Management**: Product/SKU management dengan stock balances
- 📈 **Dashboard & Analytics**: Real-time stock movement dan analytics
- 🔍 **API Documentation**: Auto-generated Swagger documentation
- 🧪 **Comprehensive Testing**: Unit tests dengan coverage tinggi

---

## 🧠 Tech Stack

| Layer | Technology |
|-------|-------------|
| **Language** | Go 1.24+ (Golang) |
| **Framework** | Fiber v2 |
| **ORM** | GORM |
| **Database** | PostgreSQL |
| **Authentication** | JWT Bearer Tokens |
| **API Documentation** | Swagger/Swag |
| **Testing** | Testify (assert & mock) |
| **Containerization** | Docker & Docker Compose |
| **CI/CD** | Jenkins |
| **Configuration** | `.env` files + internal config loader |
| **Logging** | Custom structured logger |

---

## 🧩 Project Structure

```
├── cmd/                     # Application commands (entrypoints)
├── internal/                # Core business logic
│   ├── config/              # App configuration files
│   ├── database/            # Database initialization & migration
│   ├── features/            # Modular business features (e.g., product, stock)
│   ├── lang/                # Localization and language handling
│   ├── middleware/          # Fiber middleware (auth, logging, etc.)
│   ├── model/               # Database models and entities
│   ├── routes/              # Route definitions
│   └── scheduler/           # Scheduled background jobs
│
├── ops/                     # DevOps & deployment configs
│   ├── docker-compose.yml   # Main Docker Compose setup
│   ├── docker-compose.deployment.*.yml
│   ├── Dockerfile           # Docker build config
│   ├── .gitlab-ci.yml       # GitLab CI pipeline config
│   ├── notifier.sh          # Notification script
│   └── report.sh            # Reporting script
│
├── pkg/                     # Shared utility packages
│   ├── helper/              # Common helper functions
│   ├── logger/              # Logging utilities
│   ├── server/              # Server setup & lifecycle management
│   └── utils/               # General utilities
│
├── web/                     # Web-related files (static, templates)
│   ├── assets/              # Frontend assets
│   └── views/               # HTML templates or view files
│
├── .env.example             # Environment variable sample
├── go.mod / go.sum          # Go dependencies
├── main.go                  # Application entrypoint
├── sonar-project.properties # SonarQube config for code quality
└── README.md
```

---

## 🚀 Quick Start

### 📋 Prerequisites

- Go 1.24+ installed
- PostgreSQL 12+ running
- `.env` file configured (copy from `.env.example`)

### 🧩 First-time Setup

1. **Clone repository**
   ```bash
   git clone <repository-url>
   cd tt-stock-management
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Configure environment**
   ```bash
   cp .env.example .env
   # Edit .env file with your database credentials
   ```

4. **Run migrations**
   ```bash
   go run main.go db migrate
   ```

5. **Generate Swagger docs**
   ```bash
   swag init -g main.go --output docs
   ```

6. **Start the server**
   ```bash
   go run main.go start
   ```

Server akan berjalan di `http://localhost:4000` (atau sesuai `APP_PORT` di `.env`)

### 🧑‍💻 Development Mode
```bash
go run main.go start
```

### 🏭 Production Mode
```bash
# Build binary
go build -o stock-management main.go

# Run
./stock-management start
```

### 🐳 Docker Mode
```bash
# Build image
docker build -t stock-management .

# Run container
docker run -p 4000:4000 --env-file .env stock-management
```

---

## 📚 API Documentation

Akses Swagger UI di: `http://localhost:4000/swagger/index.html`

### 🔑 Authentication Flow

1. **Register user baru dengan company baru:**
   ```bash
   POST /v1/auth/register
   {
     "email": "owner@example.com",
     "password": "password123",
     "first_name": "John",
     "last_name": "Doe",
     "company_data": {
       "name": "New Company"
     }
   }
   ```

2. **Login:**
   ```bash
   POST /v1/auth/login
   {
     "email": "owner@example.com",
     "password": "password123"
   }
   ```

3. **Gunakan access_token untuk request berikutnya:**
   ```bash
   Authorization: Bearer <access_token>
   ```

### 🏢 Multi-Company Features

- **Get user companies:** `GET /v1/user/companies`
- **Switch company:** `POST /v1/user/companies/switch`
- **Create invitation:** `POST /v1/invitations`
- **List my invitations:** `GET /v1/invitations/my`
- **Accept invitation:** `POST /v1/invitations/accept`

Lihat [MULTI_COMPANY.md](MULTI_COMPANY.md) untuk dokumentasi lengkap tentang fitur multi-company.

---

## 🧪 Testing

### Run all tests
```bash
go test ./...
```

### Run tests dengan verbose
```bash
go test ./... -v
```

### Run tests dengan coverage
```bash
go test ./... -cover
```

### Generate coverage report
```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Run specific package tests
```bash
go test ./internal/features/auth -v
go test ./internal/features/user_company -v
go test ./internal/features/company_invitation -v
```

Lihat [TESTING.md](TESTING.md) untuk panduan testing lengkap.

---

## ⚙️ CLI Commands

### 🔧 Generate Commands

**Generate a new feature (scaffold)**
```bash
go run main.go generate feature <FeatureName>
```

**Generate a new migration**
```bash
go run main.go generate migration <MigrationName>
```

**Generate a new seeder**
```bash
go run main.go generate seeder <SeederName>
```

### 🗄️ Database Commands

**Run all pending migrations**
```bash
go run main.go db migrate
```

**Rollback the last migration**
```bash
go run main.go db rollback
```

**Seed database data**
```bash
go run main.go db seed
```

### 📖 Generate Swagger Documentation
```bash
swag init -g main.go --output docs
```

---

## 📁 Project Structure Overview

```
├── cmd/                        # CLI commands
├── docs/                       # Swagger documentation (auto-generated)
├── internal/
│   ├── config/                 # Configuration management
│   ├── database/migrations/    # Database migrations
│   ├── features/               # Business features (modular)
│   │   ├── auth/               # Authentication & authorization
│   │   ├── user_company/       # Multi-company user management (NEW)
│   │   ├── company_invitation/ # Company invitation system (NEW)
│   │   ├── company/            # Company management
│   │   ├── role/               # Role management
│   │   ├── sku/                # SKU/Product management
│   │   ├── facility/           # Facility/Warehouse management
│   │   ├── stock/              # Stock transaction management
│   │   └── dashboard/          # Dashboard & analytics
│   ├── middleware/             # HTTP middlewares
│   ├── model/                  # Database models
│   └── routes/                 # Route definitions
├── pkg/
│   ├── helper/                 # Helper utilities
│   ├── logger/                 # Logging utilities
│   └── server/                 # Server setup
├── .env.example                # Environment variables template
├── Dockerfile                  # Docker configuration
├── Jenkinsfile                 # CI/CD pipeline
├── MULTI_COMPANY.md            # Multi-company feature docs (NEW)
├── TESTING.md                  # Testing guide
└── main.go                     # Application entrypoint
```

---

## 🔐 Environment Variables

Key environment variables yang perlu dikonfigurasi di `.env`:

```env
# Application
APP_PORT=4000
APP_ENV=development

# Database
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=password
DB_NAME=stock_management_db

# JWT
JWT_SECRET_KEY=your-secret-key
JWT_SECRET_REFRESH_KEY=your-refresh-secret-key

# Swagger (optional)
SWAGGER_HOST=localhost:4000
# Or with protocol (auto-detects scheme):
# SWAGGER_HOST=https://api.example.com
# SWAGGER_HOST=http://localhost:4000
SWAGGER_BASE_PATH=/
# Swagger schemes (optional, default: http https)
# Can be: "http", "https", or "http,https" (comma-separated)
# If SWAGGER_HOST includes protocol (https:// or http://), scheme will be auto-detected
SWAGGER_SCHEMES=https

# AWS (optional, for S3 storage)
AWS_ACCESS_KEY_ID=
AWS_SECRET_ACCESS_KEY=
AWS_REGION=
AWS_BUCKET=
```

---

## 🚢 Deployment

### Docker Build
```bash
docker build -t stock-management:latest .
```

### Jenkins CI/CD
Pipeline sudah dikonfigurasi di `Jenkinsfile`. Push ke repository akan trigger automatic deployment.

### Manual Deployment
```bash
# Build binary
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o stock-management main.go

# Copy binary dan .env ke server
scp stock-management .env user@server:/app/

# SSH ke server dan run
ssh user@server
cd /app
./stock-management start
```

---

## 📊 Code Quality

- **Test Coverage**: Gunakan `go test ./... -cover` untuk check coverage
- **Linting**: Kode menggunakan Go standard linter
- **Code Review**: Semua PR harus di-review sebelum merge

---

## 🤝 Contributing

1. Fork repository
2. Create feature branch (`git checkout -b feature/amazing-feature`)
3. Commit changes (`git commit -m 'Add amazing feature'`)
4. Push to branch (`git push origin feature/amazing-feature`)
5. Open Pull Request

**Coding Standards:**
- Follow Go conventions
- Write tests untuk new features
- Update documentation
- Keep commits atomic dan descriptive

---

## 📝 License

Copyright © 2025 TransTRACK Tech Team. All rights reserved.

---

## 👥 Contributors

**TransTRACK Tech Team**

For support or questions, contact: support@transtrack.co

---

## 📖 Additional Documentation

- [Multi-Company Feature Guide](MULTI_COMPANY.md) - Comprehensive guide untuk fitur multi-company
- [Testing Guide](TESTING.md) - Unit testing best practices
- [API Documentation](http://localhost:4000/swagger/index.html) - Interactive Swagger UI
