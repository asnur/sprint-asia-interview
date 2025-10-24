# Todo List API

RESTful API untuk aplikasi Todo List dengan fitur manajemen tasks dan subtasks. Dibangun menggunakan Go dengan arsitektur Clean Architecture.

## 📋 Daftar Isi

- [Fitur](#fitur)
- [Teknologi](#teknologi)
- [Arsitektur](#arsitektur)
- [Instalasi](#instalasi)
- [Konfigurasi](#konfigurasi)
- [Menjalankan Aplikasi](#menjalankan-aplikasi)
- [API Documentation](#api-documentation)
- [Database Migration](#database-migration)
- [Testing](#testing)
- [Project Structure](#project-structure)

## ✨ Fitur

### Authentication
- ✅ User Registration
- ✅ User Login dengan JWT
- ✅ User Profile

### Task Management
- ✅ Create Task
- ✅ Get Task by ID
- ✅ Get List Tasks (dengan filter status)
- ✅ Update Task
- ✅ Delete Task
- ✅ Complete Task
- ✅ Ownership validation (user hanya bisa akses task miliknya)

### Subtask Management
- ✅ Create Subtask
- ✅ Update Subtask
- ✅ Delete Subtask
- ✅ Complete Subtask
- ✅ Auto-complete parent task ketika semua subtasks selesai

### Caching
- ✅ Redis caching untuk tasks dan subtasks
- ✅ Cache invalidation strategy
- ✅ Automatic cache refresh

## 🛠 Teknologi

- **Language**: Go 1.23.1
- **Framework**: Fiber v2
- **Database**: PostgreSQL
- **Cache**: Redis
- **ORM**: GORM
- **Authentication**: JWT (golang-jwt)
- **Documentation**: Swagger/OpenAPI (swaggo)
- **Migration**: golang-migrate

## 🏗 Arsitektur

Project ini menggunakan **Clean Architecture** dengan pembagian layer sebagai berikut:

```
┌─────────────────────────────────────────┐
│         Inbound Layer (HTTP)            │
│   - Controllers                         │
│   - Request Models                      │
│   - Routes                              │
└─────────────┬───────────────────────────┘
              │
┌─────────────▼───────────────────────────┐
│         Usecase Layer                   │
│   - Business Logic                      │
│   - Validation                          │
│   - Authorization                       │
└─────────────┬───────────────────────────┘
              │
┌─────────────▼───────────────────────────┐
│         Outbound Layer                  │
│   - Repository (Database)               │
│   - Cache (Redis)                       │
│   - External Services                   │
└─────────────────────────────────────────┘
```

## 📦 Instalasi

### Prerequisites

- Go 1.23.1 atau lebih tinggi
- PostgreSQL 14+
- Redis 7+
- Make (optional)

### Clone Repository

```bash
git clone <repository-url>
cd todo-list-be
```

### Install Dependencies

```bash
go mod download
```

### Install Migration Tool

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

### Install Swagger

```bash
go install github.com/swaggo/swag/cmd/swag@latest
```

## ⚙️ Konfigurasi

### Environment Variables

Copy file `.env.sample` menjadi `.env` dan sesuaikan dengan konfigurasi Anda:

```bash
cp .env.sample .env
```

Kemudian edit file `.env`:

```env
# .env file for sprint asia todo application
APP_NAME=sprint-asia-todo
APP_VERSION=1.0.0
APP_KEY=your-app-key-here

# Server Configuration
SERVER_HOST=0.0.0.0
SERVER_PORT=8080

# Redis Configuration
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# PostgreSQL Configuration
POSTGRES_HOST=localhost
POSTGRES_PORT=5432
POSTGRES_DATABASE=todo_db
POSTGRES_USERNAME=postgres
POSTGRES_PASSWORD=your_postgres_password

# JWT/Token Configuration
JWK_KID=sprint-asia-todo-key-1

# RSA Keys for JWT signing and verification
# Note: Replace these with your actual RSA keys in production
ACCESS_TOKEN_RSA256_PRIVATE_KEY="-----BEGIN RSA PRIVATE KEY-----
YOUR_RSA_PRIVATE_KEY_HERE
-----END RSA PRIVATE KEY-----"

ACCESS_TOKEN_RSA256_PUBLIC_KEY="-----BEGIN PUBLIC KEY-----
YOUR_RSA_PUBLIC_KEY_HERE
-----END PUBLIC KEY-----"

# Token timing configuration
TOKEN_IAT_LEEWAY=5m                      # Time leeway for issued at time
ACCESS_TOKEN_VALID_FOR=15m               # Access token validity period
REFRESH_TOKEN_VALID_FOR=168h             # Refresh token validity period (7 days)

# Token issuer and audience configuration
TOKEN_ISSUER=sprint-asia-todo-api
TOKEN_AUDIENCES=sprint-asia-todo-client
```

### Generate RSA Keys untuk JWT

Untuk production, Anda perlu generate RSA keys:

```bash
# Generate private key
openssl genrsa -out private.pem 2048

# Generate public key
openssl rsa -in private.pem -pubout -out public.pem

# View private key (copy ini ke ACCESS_TOKEN_RSA256_PRIVATE_KEY)
cat private.pem

# View public key (copy ini ke ACCESS_TOKEN_RSA256_PUBLIC_KEY)
cat public.pem
```

**PENTING**: Jangan commit private key ke repository! Tambahkan `*.pem` ke `.gitignore`.

### Konfigurasi untuk Production

Untuk production environment, pastikan untuk:

1. **Generate RSA Keys Baru**
   ```bash
   openssl genrsa -out private.pem 2048
   openssl rsa -in private.pem -pubout -out public.pem
   ```
   Copy isi file ke environment variables yang sesuai.

2. **Set Strong Password untuk PostgreSQL**
   ```env
   POSTGRES_PASSWORD=<generate-strong-password>
   ```

3. **Set Password Redis** (jika diaktifkan)
   ```env
   REDIS_PASSWORD=<your-redis-password>
   ```

4. **Update Token Configuration**
   ```env
   TOKEN_IAT_LEEWAY=1m
   ACCESS_TOKEN_VALID_FOR=15m
   REFRESH_TOKEN_VALID_FOR=168h
   ```

5. **Set Production Values**
   ```env
   APP_VERSION=1.0.0
   SERVER_HOST=0.0.0.0
   TOKEN_ISSUER=your-production-issuer
   TOKEN_AUDIENCES=your-production-audience
   ```

### Variabel Konfigurasi

| Variable | Type | Example | Description |
|----------|------|---------|-------------|
| `APP_NAME` | string | sprint-asia-todo | Nama aplikasi |
| `APP_VERSION` | string | 1.0.0 | Versi aplikasi |
| `APP_KEY` | string | - | Application key |
| `SERVER_HOST` | string | 0.0.0.0 | Host server (0.0.0.0 untuk listen all interfaces) |
| `SERVER_PORT` | int | 8080 | Port server |
| `REDIS_HOST` | string | localhost | Redis host |
| `REDIS_PORT` | int | 6379 | Redis port |
| `REDIS_PASSWORD` | string | - | Redis password (optional) |
| `REDIS_DB` | int | 0 | Redis database number |
| `POSTGRES_HOST` | string | localhost | PostgreSQL host |
| `POSTGRES_PORT` | int | 5432 | PostgreSQL port |
| `POSTGRES_DATABASE` | string | todo_db | Nama database |
| `POSTGRES_USERNAME` | string | postgres | Database user |
| `POSTGRES_PASSWORD` | string | - | Database password |
| `JWK_KID` | string | sprint-asia-todo-key-1 | JWT Key ID |
| `ACCESS_TOKEN_RSA256_PRIVATE_KEY` | string | - | RSA private key untuk signing JWT |
| `ACCESS_TOKEN_RSA256_PUBLIC_KEY` | string | - | RSA public key untuk verify JWT |
| `TOKEN_IAT_LEEWAY` | duration | 5m | Time leeway untuk issued at |
| `ACCESS_TOKEN_VALID_FOR` | duration | 15m | Durasi access token |
| `REFRESH_TOKEN_VALID_FOR` | duration | 168h | Durasi refresh token |
| `TOKEN_ISSUER` | string | sprint-asia-todo-api | JWT issuer |
| `TOKEN_AUDIENCES` | string | sprint-asia-todo-client | JWT audience |

### Docker Configuration (Optional)

Jika menggunakan Docker, gunakan `docker-compose.yml`:

```yaml
version: '3.8'

services:
  app:
    build: .
    ports:
      - "8080:8080"
    environment:
      - POSTGRES_HOST=postgres
      - REDIS_HOST=redis
    env_file:
      - .env
    depends_on:
      - postgres
      - redis

  postgres:
    image: postgres:14-alpine
    environment:
      - POSTGRES_USER=postgres
      - POSTGRES_PASSWORD=postgres
      - POSTGRES_DB=todo_db
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data

  redis:
    image: redis:7-alpine
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data

volumes:
  postgres_data:
  redis_data:
```

Jalankan dengan:
```bash
docker-compose up -d
```

## 🚀 Menjalankan Aplikasi

### 1. Setup Database

Pastikan PostgreSQL sudah berjalan, kemudian buat database:

```bash
createdb todo_db
```

### 2. Run Migration

```bash
make migrate.up
```

Atau manual:

```bash
migrate -path migration/sql -database "postgresql://postgres:password@localhost:5432/todo_db?sslmode=disable" up
```

### 3. Start Redis

```bash
redis-server
```

### 4. Generate Swagger Documentation

```bash
make swagger
```

### 5. Run Application

```bash
make run
```

Atau manual:

```bash
go run cmd/http/main.go
```

Server akan berjalan di `http://localhost:8080`

## 📚 API Documentation

Setelah aplikasi berjalan, akses Swagger UI di:

```
http://localhost:8080/swagger/index.html
```

### Base URL

```
http://localhost:8080/sprint-asia-todo/v1
```

### Authentication

API menggunakan JWT Bearer Token. Setelah login, gunakan token di header:

```
Authorization: Bearer <your-token>
```

### Endpoints

#### Authentication

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/user/register` | Register user baru | ❌ |
| POST | `/user/login` | Login user | ❌ |
| GET | `/user/profile` | Get user profile | ✅ |

#### Tasks

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/tasks` | Create task baru | ✅ |
| GET | `/tasks` | Get list tasks | ✅ |
| GET | `/tasks/{id}` | Get task by ID | ✅ |
| PUT | `/tasks/{id}` | Update task | ✅ |
| DELETE | `/tasks/{id}` | Delete task | ✅ |
| POST | `/tasks/{id}/complete` | Mark task as complete | ✅ |

#### Subtasks

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/subtasks` | Create subtask baru | ✅ |
| PUT | `/subtasks/{id}` | Update subtask | ✅ |
| DELETE | `/subtasks/{id}` | Delete subtask | ✅ |
| POST | `/subtasks/{id}/complete` | Mark subtask as complete | ✅ |

### Contoh Request

#### Register

```bash
curl -X POST http://localhost:8080/sprint-asia-todo/v1/user/register \
  -H "Content-Type: application/json" \
  -d '{
    "username": "johndoe",
    "email": "john@example.com",
    "password": "password123"
  }'
```

#### Login

```bash
curl -X POST http://localhost:8080/sprint-asia-todo/v1/user/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "johndoe",
    "password": "password123"
  }'
```

#### Create Task

```bash
curl -X POST http://localhost:8080/sprint-asia-todo/v1/tasks \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -d '{
    "title": "Complete Project",
    "description": "Finish the todo list API",
    "priority": 5,
    "deadline": "2025-12-31T23:59:59Z"
  }'
```

#### Create Subtask

```bash
curl -X POST http://localhost:8080/sprint-asia-todo/v1/subtasks \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -d '{
    "task_id": 1,
    "title": "Write documentation"
  }'
```

## 🗄 Database Migration

### Available Commands

```bash
# Run all up migrations
make migrate.up

# Rollback all migrations
make migrate.down

# Create new migration
make migrate.create NAME=your_migration_name

# Force migration version
make migrate.force VERSION=1
```

### Migration Files

Migration files berada di `migration/sql/`:

- `20251024023330_create_table_users.up.sql` - Buat table users
- `20251024060203_create_table_tasks.up.sql` - Buat table tasks
- `20251024061022_create_table_subtasks.up.sql` - Buat table subtasks

## 🧪 Testing

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with verbose output
go test -v ./...
```

## 📁 Project Structure

```
todo-list-be/
├── cmd/
│   └── http/
│       └── main.go                 # Entry point aplikasi
├── docs/                           # Swagger documentation (auto-generated)
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── internal/
│   ├── inbound/                    # HTTP layer
│   │   ├── http/
│   │   │   ├── model/             # Request models
│   │   │   │   ├── tasks/
│   │   │   │   ├── subtasks/
│   │   │   │   └── user/
│   │   │   ├── tasks/             # Task controllers
│   │   │   ├── subtasks/          # Subtask controllers
│   │   │   ├── user/              # User controllers
│   │   │   └── routes.go          # Route definitions
│   │   └── di.go                  # Dependency injection
│   ├── usecase/                    # Business logic layer
│   │   ├── model/                 # Usecase models
│   │   │   ├── tasks/
│   │   │   ├── subtasks/
│   │   │   └── user/
│   │   ├── tasks/                 # Task usecases
│   │   ├── subtasks/              # Subtask usecases
│   │   ├── user/                  # User usecases
│   │   └── shared/                # Shared usecases (auth, hash, etc)
│   └── outbound/                   # Data access layer
│       ├── model/                 # Database models
│       ├── repository/            # Database repositories
│       │   ├── tasks/
│       │   ├── subtasks/
│       │   └── user/
│       └── cache/                 # Redis cache
│           ├── tasks/
│           └── subtasks/
├── migration/
│   └── sql/                       # Database migrations
├── pkg/
│   ├── config/                    # Configuration
│   ├── di/                        # Main dependency injection
│   ├── errors/                    # Error handling
│   ├── middleware/                # HTTP middlewares (auth, etc)
│   ├── resource/                  # External resources (DB, Redis, etc)
│   └── utils/                     # Utility functions
├── .env                           # Environment variables
├── Makefile                       # Build commands
├── go.mod                         # Go dependencies
└── README.md                      # This file
```

## 🔧 Makefile Commands

```bash
# Run application
make run

# Build application
make build

# Generate Swagger docs
make swagger

# Install Swagger tool
make swagger.install

# Format Swagger annotations
make swagger.fmt

# Database migrations
make migrate.up
make migrate.down
make migrate.create NAME=migration_name
make migrate.force VERSION=1
```

## 🔐 Security Features

- ✅ JWT-based authentication
- ✅ Password hashing dengan bcrypt
- ✅ Ownership validation (users hanya bisa akses resource miliknya)
- ✅ Input validation
- ✅ Error handling yang aman (tidak expose sensitive info)

## 📝 Status Enum

### Task Status

- `pending` - Task belum dikerjakan
- `in_progress` - Task sedang dikerjakan
- `completed` - Task sudah selesai

### Subtask Status

- `pending` - Subtask belum dikerjakan
- `completed` - Subtask sudah selesai

## 🎯 Business Rules

1. **Task Ownership**: User hanya bisa mengakses, mengupdate, dan menghapus task miliknya sendiri
2. **Subtask Validation**: Subtask harus terkait dengan task yang valid dan dimiliki oleh user yang sama
3. **Auto-Complete**: Ketika semua subtasks dari sebuah task diselesaikan, parent task akan otomatis complete
4. **Cache Strategy**: Task dan subtask di-cache di Redis dengan automatic invalidation pada update/delete
5. **Priority**: Task memiliki priority 1-5 (1=lowest, 5=highest)

## 🐛 Troubleshooting

### Database Connection Error

```bash
# Check PostgreSQL is running
pg_isready

# Check connection
psql -U postgres -h localhost -p 5432
```

### Redis Connection Error

```bash
# Check Redis is running
redis-cli ping
# Should return: PONG
```

### Migration Error

```bash
# Force migration to specific version
make migrate.force VERSION=1

# Then run up again
make migrate.up
```

### Port Already in Use

```bash
# Find process using port 8080
lsof -i :8080

# Kill the process
kill -9 <PID>
```

## 📄 License

This project is licensed under the MIT License.

## 👥 Author

Sprint Asia Interview - Study Case 2

## 🤝 Contributing

Contributions, issues, and feature requests are welcome!

## 📞 Contact

For questions or support, please contact the development team.
