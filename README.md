# 📦 Stock Management System - Server

---

## 🧠 Tech Stack

| Layer | Technology |
|-------|-------------|
| **Language** | Go (Golang) |
| **Framework** | Fiber |
| **ORM** | GORM |
| **Database** | PostgreSQL / MySQL |
| **Containerization** | Docker & Docker Compose |
| **CI/CD** | GitLab CI |
| **Configuration** | `.env` files + internal config loader |
| **Logging** | Custom structured logger |
| **Scheduling** | Cron jobs via internal scheduler |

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

## 🚀 Usage

### 🧩 First-time setup
Run the following commands to initialize your environment:

```bash
go run . migrate && go run . db seed && go run . start
```

---

### 🧑‍💻 Development mode
```bash
go run . start
```

### 🏭 Production mode
```bash
StockManagementServer start
```

---

## ⚙️ Other Commands

### 🔧 Generate a new feature
```bash
go run . generate feature <FeatureName>
```

### 🗃️ Generate a new migration
```bash
go run . generate migration <MigrationName>
```

### 🌱 Generate a new seeder
```bash
go run . generate seeder <SeederName>
```

### ⬆️ Run database migrations
```bash
go run . db migrate
```

### ⬇️ Rollback the last migration
```bash
go run . db rollback
```

### 🌾 Seed database data
```bash
go run . db seed <SeederName>
```

---

## 👥 Contributor
**TransTRACK Tech Team**
