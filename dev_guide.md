# Development Guide

## Architecture Overview

This project is a Go HTTP API built on the standard library's `net/http` with GORM for persistence, Redis for caching/locking, and structured logging. The codebase follows a clean separation: `cmd/` holds entry points, `internal/platform/` groups infrastructure code (config, database, middleware, model, server), `internal/user/` is a domain feature package, and `pkg/` provides reusable abstractions (cache, lock, logger) with swappable implementations (Redis and in-memory).

### Package Layout

| Package | Path | Purpose |
|---|---|---|
| **config** | `internal/platform/config/` | TOML + env var configuration via Viper |
| **database** | `internal/platform/database/` | MySQL connection via GORM with pooling |
| **middleware** | `internal/platform/middleware/` | Composable middleware chain (recovery, request logging) |
| **model** | `internal/platform/model/` | Shared base types (BaseModel) |
| **server** | `internal/platform/server/` | HTTP server, route registration, health checks, graceful shutdown |
| **user** | `internal/user/` | User feature: model, repository, HTTP handler |
| **cache** | `pkg/cache/` | Key-value cache interface + Redis/memory implementations |
| **lock** | `pkg/lock/` | Distributed lock interface + Redis/memory implementations |
| **logger** | `pkg/logger/` | Structured logger interface + slog implementation |

## Interfaces

### cache.Cache

```go
type Cache interface {
    Get(ctx context.Context, key string) (string, error)
    Set(ctx context.Context, key, value string, ttl time.Duration) error // 0 = no expiry
    Delete(ctx context.Context, key string) error
    Ping(ctx context.Context) error
    Close() error
}
// Errors: cache.ErrNotFound, cache.ErrClosed
```

### lock.Locker

```go
type Locker interface {
    Acquire(ctx context.Context, key string, ttl time.Duration) (Lock, error)
}
// Errors: lock.ErrNotAcquired
```

### lock.Lock

```go
type Lock interface {
    Release(ctx context.Context) error
}
// Errors: lock.ErrLockReleased
```

### logger.Logger

```go
type Logger interface {
    Debug(msg string, keysAndValues ...any)
    Info(msg string, keysAndValues ...any)
    Warn(msg string, keysAndValues ...any)
    Error(msg string, keysAndValues ...any)
    With(keysAndValues ...any) Logger
}
```

## Development Workflow

Complete example: adding a **User** resource with full CRUD.

---

### Step 1 — Migration

Create the migration file:

```bash
make migrate-create NAME=create_users
```

Edit the generated file in `migrations/`:

```sql
-- +goose Up
CREATE TABLE users (
    -- define columns matching the model
    -- include id, created_at, updated_at, deleted_at for BaseModel
    -- add unique index on (email, deleted_at) for soft-delete support
);

-- +goose Down
DROP TABLE IF EXISTS users;
```

Apply the migration:

```bash
make migrate-up
```

---

### Step 2 — Model

The shared `BaseModel` lives in `internal/platform/model/model.go` (already exists). Feature-specific models go in the feature package.

Create `internal/user/model.go`:

```go
package user

type User struct {
	model.BaseModel
	// define fields with gorm, json, and validate struct tags
}
```

---

### Step 3 — Repository

Define the interface and GORM implementation together in `internal/user/repository.go`:

```go
package user

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id uint) (*User, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id uint) error
	List(ctx context.Context) ([]User, error)
}

func NewUserRepository(db *gorm.DB) UserRepository {
	// return GORM-backed implementation
}
```

GORM's soft delete is automatic: `Delete` sets `deleted_at` instead of removing the row, and queries automatically add `WHERE deleted_at IS NULL`.

---

### Step 4 — Handler

Install the validator:

```bash
go get github.com/go-playground/validator/v10
```

Create `internal/user/handler.go`:

```go
package user

type Handler struct {
	Repo UserRepository
	Log  logger.Logger
}

func NewHandler(repo UserRepository, log logger.Logger) *Handler { /* ... */ }

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) { /* decode, validate, repo.Create */ }
func (h *Handler) Get(w http.ResponseWriter, r *http.Request)    { /* parse id, repo.GetByID */ }
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) { /* parse id, decode, validate, repo.Update */ }
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) { /* parse id, repo.Delete */ }
func (h *Handler) List(w http.ResponseWriter, r *http.Request)   { /* repo.List */ }
```

---

### Step 5 — Routes

Register the new handler in `internal/platform/server/routes.go`. `HealthHandler` lives in the same package.

```go
func NewRouter(log logger.Logger, db *gorm.DB, c cache.Cache) http.Handler {
	mux := http.NewServeMux()

	// register health endpoints (HealthHandler is in the server package)
	// register resource CRUD endpoints
	// wrap with middleware.Chain(mux, Recovery, RequestLogger)
}
```

---

## Make Commands

| Command | Description |
|---|---|
| `make build` | Compile `api` and `migration` binaries to `./bin` |
| `make run` | Build and start the API server |
| `make migrate-up` | Apply all pending migrations |
| `make migrate-down` | Rollback the last migration |
| `make migrate-status` | Show current migration state |
| `make migrate-create NAME=...` | Create a new SQL migration file |
| `make tidy` | Run `go mod tidy` |
| `make test` | Run all tests (`go test ./...`) |
| `make lint` | Run golangci-lint (auto-installs via brew) |
| `make lint-fix` | Run golangci-lint with `--fix` |
