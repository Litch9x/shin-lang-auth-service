# shin-lang / auth-service

Authentication service cho nền tảng Shin-Lang. Phụ trách đăng ký, đăng nhập, phát hành JWT.

## Stack
- Go 1.22 + Gin
- GORM + PostgreSQL 16
- golang-migrate (qua go:embed)
- bcrypt + golang-jwt/v5
- go-i18n/v2 (vi / en / ja / zh)

## Endpoints

| Method | Path                      | Mô tả                         |
|--------|---------------------------|-------------------------------|
| GET    | `/healthz`                | Health check                  |
| POST   | `/api/v1/auth/register`   | Đăng ký                       |
| POST   | `/api/v1/auth/login`      | Đăng nhập, trả JWT            |
| GET    | `/api/v1/auth/me`         | Lấy profile từ JWT            |
| GET    | `/swagger/auth`           | Swagger UI                    |

Tất cả response error/message có i18n qua header `Accept-Language: vi|en|ja|zh`.

## Chạy local (standalone)

```bash
cp .env.example .env
# chỉnh DB connection nếu cần
docker compose -f ../docker-compose.yml up -d auth-db
go run ./cmd/server
```

Hoặc qua docker-compose chung của Shin-Lang:

```bash
cd .. && docker compose up -d auth-service
```

## Tests

```bash
# Unit tests (sqlite in-memory)
go test ./...

# Integration test (Postgres thật qua testcontainers)
# Sub-module riêng nên không bloat main go.mod
cd tests && go test -tags=integration ./...
```

## Migrations

```
migrations/000001_init.up.sql
migrations/000001_init.down.sql
migrations/embed.go        # go:embed *.sql
```

Migration tự chạy lúc service start (idempotent).

## ENV

| Var            | Default                | Mô tả                          |
|----------------|------------------------|--------------------------------|
| APP_PORT       | 8081                   | HTTP port                      |
| DB_HOST        | localhost              | Postgres host                  |
| DB_PORT        | 5432                   | Postgres port                  |
| DB_USER        | auth                   |                                |
| DB_PASSWORD    | authpass               |                                |
| DB_NAME        | auth_db                |                                |
| JWT_SECRET     | (required)             | Phải đồng bộ giữa các service  |
| JWT_TTL_HOURS  | 24                     |                                |

## Cấu trúc

```
auth-service/
├── cmd/server/main.go
├── internal/
│   ├── config/         # env vars
│   ├── database/       # GORM + golang-migrate
│   ├── handler/        # HTTP handlers + unit tests
│   ├── middleware/     # i18n
│   ├── model/          # GORM models
│   ├── router/         # Gin routes + Swagger UI
│   └── service/        # business logic
├── pkg/jwt/            # JWT issuance/validation
├── migrations/         # SQL + go:embed
├── i18n/               # TOML translations
├── docs/openapi.yaml   # API spec
└── tests/              # Integration tests (separate module)
```
