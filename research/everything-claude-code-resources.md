# Everything Claude Code - Resources for Go API Gateway Project

> Extracted from https://github.com/affaan-m/everything-claude-code
> Date: 2026-03-20

---

## TABLE OF CONTENTS

1. [CLAUDE.md Templates](#1-claudemd-templates)
   - [Go Microservice CLAUDE.md](#go-microservice-claudemd)
2. [Skills](#2-skills)
   - [golang-patterns](#golang-patterns)
   - [golang-testing](#golang-testing)
   - [backend-patterns](#backend-patterns)
   - [api-design](#api-design)
   - [postgres-patterns](#postgres-patterns)
   - [docker-patterns](#docker-patterns)
   - [deployment-patterns](#deployment-patterns)
   - [autonomous-loops](#autonomous-loops)
   - [plankton-code-quality](#plankton-code-quality)
3. [Agents](#3-agents)
   - [go-reviewer](#go-reviewer)
   - [go-build-resolver](#go-build-resolver)
   - [security-reviewer](#security-reviewer)
   - [architect](#architect)
4. [Rules (Golang)](#4-rules-golang)
5. [Hooks Configuration](#5-hooks-configuration)
6. [Installation](#6-installation)

---

# 1. CLAUDE.md TEMPLATES

## Go Microservice CLAUDE.md

**Source:** `examples/go-microservice-CLAUDE.md`

```markdown
# Go Microservice — Project CLAUDE.md

> Real-world example for a Go microservice with PostgreSQL, gRPC, and Docker.
> Copy this to your project root and customize for your service.

## Project Overview

**Stack:** Go 1.22+, PostgreSQL, gRPC + REST (grpc-gateway), Docker, sqlc (type-safe SQL), Wire (dependency injection)

**Architecture:** Clean architecture with domain, repository, service, and handler layers. gRPC as primary transport with REST gateway for external clients.

## Critical Rules

### Go Conventions

- Follow Effective Go and the Go Code Review Comments guide
- Use `errors.New` / `fmt.Errorf` with `%w` for wrapping — never string matching on errors
- No `init()` functions — explicit initialization in `main()` or constructors
- No global mutable state — pass dependencies via constructors
- Context must be the first parameter and propagated through all layers

### Database

- All queries in `queries/` as plain SQL — sqlc generates type-safe Go code
- Migrations in `migrations/` using golang-migrate — never alter the database directly
- Use transactions for multi-step operations via `pgx.Tx`
- All queries must use parameterized placeholders (`$1`, `$2`) — never string formatting

### Error Handling

- Return errors, don't panic — panics are only for truly unrecoverable situations
- Wrap errors with context: `fmt.Errorf("creating user: %w", err)`
- Define sentinel errors in `domain/errors.go` for business logic
- Map domain errors to gRPC status codes in the handler layer

```go
// Domain layer — sentinel errors
var (
    ErrUserNotFound  = errors.New("user not found")
    ErrEmailTaken    = errors.New("email already registered")
)

// Handler layer — map to gRPC status
func toGRPCError(err error) error {
    switch {
    case errors.Is(err, domain.ErrUserNotFound):
        return status.Error(codes.NotFound, err.Error())
    case errors.Is(err, domain.ErrEmailTaken):
        return status.Error(codes.AlreadyExists, err.Error())
    default:
        return status.Error(codes.Internal, "internal error")
    }
}
```

### Code Style

- No emojis in code or comments
- Exported types and functions must have doc comments
- Keep functions under 50 lines — extract helpers
- Use table-driven tests for all logic with multiple cases
- Prefer `struct{}` for signal channels, not `bool`

## File Structure

```
cmd/
  server/
    main.go              # Entrypoint, Wire injection, graceful shutdown
internal/
  domain/                # Business types and interfaces
    user.go              # User entity and repository interface
    errors.go            # Sentinel errors
  service/               # Business logic
    user_service.go
    user_service_test.go
  repository/            # Data access (sqlc-generated + custom)
    postgres/
      user_repo.go
      user_repo_test.go  # Integration tests with testcontainers
  handler/               # gRPC + REST handlers
    grpc/
      user_handler.go
    rest/
      user_handler.go
  config/                # Configuration loading
    config.go
proto/                   # Protobuf definitions
  user/v1/
    user.proto
queries/                 # SQL queries for sqlc
  user.sql
migrations/              # Database migrations
  001_create_users.up.sql
  001_create_users.down.sql
```

## Key Patterns

### Repository Interface

```go
type UserRepository interface {
    Create(ctx context.Context, user *User) error
    FindByID(ctx context.Context, id uuid.UUID) (*User, error)
    FindByEmail(ctx context.Context, email string) (*User, error)
    Update(ctx context.Context, user *User) error
    Delete(ctx context.Context, id uuid.UUID) error
}
```

### Service with Dependency Injection

```go
type UserService struct {
    repo   domain.UserRepository
    hasher PasswordHasher
    logger *slog.Logger
}

func NewUserService(repo domain.UserRepository, hasher PasswordHasher, logger *slog.Logger) *UserService {
    return &UserService{repo: repo, hasher: hasher, logger: logger}
}
```

### Table-Driven Tests

```go
func TestUserService_Create(t *testing.T) {
    tests := []struct {
        name    string
        req     CreateUserRequest
        setup   func(*MockUserRepo)
        wantErr error
    }{
        {
            name: "valid user",
            req:  CreateUserRequest{Name: "Alice", Email: "alice@example.com", Password: "secure123"},
            setup: func(m *MockUserRepo) {
                m.On("FindByEmail", mock.Anything, "alice@example.com").Return(nil, domain.ErrUserNotFound)
                m.On("Create", mock.Anything, mock.Anything).Return(nil)
            },
            wantErr: nil,
        },
        {
            name: "duplicate email",
            req:  CreateUserRequest{Name: "Alice", Email: "taken@example.com", Password: "secure123"},
            setup: func(m *MockUserRepo) {
                m.On("FindByEmail", mock.Anything, "taken@example.com").Return(&domain.User{}, nil)
            },
            wantErr: domain.ErrEmailTaken,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            repo := new(MockUserRepo)
            tt.setup(repo)
            svc := NewUserService(repo, &bcryptHasher{}, slog.Default())
            _, err := svc.Create(context.Background(), tt.req)
            if tt.wantErr != nil {
                assert.ErrorIs(t, err, tt.wantErr)
            } else {
                assert.NoError(t, err)
            }
        })
    }
}
```

## Environment Variables

```bash
DATABASE_URL=postgres://user:pass@localhost:5432/myservice?sslmode=disable
GRPC_PORT=50051
REST_PORT=8080
JWT_SECRET=           # Load from vault in production
TOKEN_EXPIRY=24h
LOG_LEVEL=info        # debug, info, warn, error
OTEL_ENDPOINT=        # OpenTelemetry collector
```

## Testing Strategy

```bash
# Unit tests (fast, no external deps)
go test ./internal/... -short -count=1

# Integration tests (requires Docker for testcontainers)
go test ./internal/repository/... -count=1 -timeout 120s

# All tests with coverage
go test ./... -coverprofile=coverage.out -count=1
go tool cover -func=coverage.out

# Race detector
go test ./... -race -count=1
```

## Git Workflow

- `feat:` new features, `fix:` bug fixes, `refactor:` code changes
- Feature branches from `main`, PRs required
- CI: `go vet`, `staticcheck`, `go test -race`, `golangci-lint`
- Deploy: Docker image built in CI, deployed to Kubernetes
```

---

# 2. SKILLS

## golang-patterns

**Source:** `skills/golang-patterns/SKILL.md`

### Metadata
```yaml
name: golang-patterns
description: Idiomatic Go patterns, best practices, and conventions for building robust, efficient, and maintainable Go applications.
origin: ECC
```

### Core Principles

1. **Simplicity and Clarity** - Go favors simplicity over cleverness. Code should be obvious and easy to read.
2. **Make the Zero Value Useful** - Design types so their zero value is immediately usable without initialization.
3. **Accept Interfaces, Return Structs** - Functions should accept interface parameters and return concrete types.

### Error Handling Patterns

- **Error Wrapping with Context:** `fmt.Errorf("load config %s: %w", path, err)`
- **Custom Error Types:** Define domain-specific errors with `ValidationError` structs
- **Error Checking:** Use `errors.Is()` and `errors.As()`, never `err == target`
- **Never Ignore Errors:** No `_` to discard errors except documented best-effort cleanup

### Concurrency Patterns

**Worker Pool:**
```go
func WorkerPool(jobs <-chan Job, results chan<- Result, numWorkers int) {
    var wg sync.WaitGroup
    for i := 0; i < numWorkers; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for job := range jobs {
                results <- process(job)
            }
        }()
    }
    wg.Wait()
    close(results)
}
```

**Context for Cancellation and Timeouts:**
```go
func FetchWithTimeout(ctx context.Context, url string) ([]byte, error) {
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()
    req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    // ...
}
```

**Graceful Shutdown:**
```go
func GracefulShutdown(server *http.Server) {
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    if err := server.Shutdown(ctx); err != nil {
        log.Fatalf("Server forced to shutdown: %v", err)
    }
}
```

**errgroup for Coordinated Goroutines:**
```go
g, ctx := errgroup.WithContext(ctx)
results := make([][]byte, len(urls))
for i, url := range urls {
    i, url := i, url
    g.Go(func() error {
        data, err := FetchWithTimeout(ctx, url)
        if err != nil { return err }
        results[i] = data
        return nil
    })
}
if err := g.Wait(); err != nil { return nil, err }
```

**Avoiding Goroutine Leaks:** Use buffered channels and select with ctx.Done()

### Interface Design

- **Small, Focused Interfaces:** 1-3 methods
- **Define Interfaces Where They're Used:** In the consumer package, not the provider
- **Optional Behavior with Type Assertions**

### Package Organization

```
myproject/
├── cmd/myapp/main.go
├── internal/
│   ├── handler/
│   ├── service/
│   ├── repository/
│   └── config/
├── pkg/client/
├── api/v1/
├── testdata/
├── go.mod, go.sum, Makefile
```

**Package Naming:** Short, lowercase, no underscores. No `userService` -- just `user`.

### Functional Options Pattern

```go
type Option func(*Server)

func WithTimeout(d time.Duration) Option {
    return func(s *Server) { s.timeout = d }
}

func NewServer(addr string, opts ...Option) *Server {
    s := &Server{addr: addr, timeout: 30 * time.Second}
    for _, opt := range opts { opt(s) }
    return s
}
```

### Memory and Performance

- **Preallocate Slices:** `make([]T, 0, len(items))`
- **Use sync.Pool** for frequent allocations
- **Avoid String Concatenation in Loops:** Use `strings.Builder` or `strings.Join`

### Essential Tooling

```bash
go build ./...
go test -race ./...
go vet ./...
staticcheck ./...
golangci-lint run
gofmt -w .
goimports -w .
go mod tidy
```

### Quick Reference: Go Idioms

| Idiom | Description |
|-------|-------------|
| Accept interfaces, return structs | Functions accept interface params, return concrete types |
| Errors are values | Treat errors as first-class values, not exceptions |
| Don't communicate by sharing memory | Use channels for coordination |
| Make the zero value useful | Types should work without explicit init |
| Clear is better than clever | Prioritize readability |
| Return early | Handle errors first, keep happy path unindented |

### Anti-Patterns to Avoid

- Naked returns in long functions
- Using panic for control flow
- Passing context in struct (should be first param)
- Mixing value and pointer receivers on same type

---

## golang-testing

**Source:** `skills/golang-testing/SKILL.md`

### Metadata
```yaml
name: golang-testing
description: Go testing patterns including table-driven tests, subtests, benchmarks, fuzzing, and test coverage. Follows TDD methodology.
origin: ECC
```

### TDD Workflow: RED-GREEN-REFACTOR

1. Write a failing test first (RED)
2. Write minimal code to pass (GREEN)
3. Improve code while keeping tests green (REFACTOR)

### Table-Driven Tests

```go
func TestParseConfig(t *testing.T) {
    tests := []struct {
        name    string
        input   string
        want    *Config
        wantErr bool
    }{
        {name: "valid config", input: `{"host": "localhost"}`, want: &Config{Host: "localhost"}},
        {name: "invalid JSON", input: `{invalid}`, wantErr: true},
        {name: "empty input", input: "", wantErr: true},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got, err := ParseConfig(tt.input)
            if tt.wantErr { if err == nil { t.Error("expected error") }; return }
            if err != nil { t.Fatalf("unexpected error: %v", err) }
            if !reflect.DeepEqual(got, tt.want) { t.Errorf("got %+v; want %+v", got, tt.want) }
        })
    }
}
```

### Test Helpers

```go
func setupTestDB(t *testing.T) *sql.DB {
    t.Helper()
    db, err := sql.Open("sqlite3", ":memory:")
    if err != nil { t.Fatalf("failed to open database: %v", err) }
    t.Cleanup(func() { db.Close() })
    return db
}
```

### Interface-Based Mocking

```go
type MockUserRepository struct {
    GetUserFunc  func(id string) (*User, error)
    SaveUserFunc func(user *User) error
}
func (m *MockUserRepository) GetUser(id string) (*User, error) {
    return m.GetUserFunc(id)
}
```

### Benchmarks

```go
func BenchmarkProcess(b *testing.B) {
    data := generateTestData(1000)
    b.ResetTimer()
    for i := 0; i < b.N; i++ { Process(data) }
}
```

### Fuzzing (Go 1.18+)

```go
func FuzzParseJSON(f *testing.F) {
    f.Add(`{"name": "test"}`)
    f.Fuzz(func(t *testing.T, input string) {
        var result map[string]interface{}
        err := json.Unmarshal([]byte(input), &result)
        if err != nil { return }
        _, err = json.Marshal(result)
        if err != nil { t.Errorf("Marshal failed after successful Unmarshal: %v", err) }
    })
}
```

### HTTP Handler Testing

```go
func TestHealthHandler(t *testing.T) {
    req := httptest.NewRequest(http.MethodGet, "/health", nil)
    w := httptest.NewRecorder()
    HealthHandler(w, req)
    resp := w.Result()
    defer resp.Body.Close()
    if resp.StatusCode != http.StatusOK { t.Errorf("got status %d; want %d", resp.StatusCode, http.StatusOK) }
}
```

### Coverage Targets

| Code Type | Target |
|-----------|--------|
| Critical business logic | 100% |
| Public APIs | 90%+ |
| General code | 80%+ |
| Generated code | Exclude |

### Best Practices

**DO:** Write tests FIRST (TDD), use table-driven tests, test behavior not implementation, use `t.Helper()`, use `t.Parallel()`, use `t.Cleanup()`, meaningful test names

**DON'T:** Test private functions directly, use `time.Sleep()` in tests, ignore flaky tests, mock everything, skip error path testing

---

## backend-patterns

**Source:** `skills/backend-patterns/SKILL.md`

### Key Patterns

- **Repository Pattern:** Abstract data access behind interfaces
- **Service Layer:** Business logic separated from data access
- **Middleware Pattern:** Request/response processing pipeline (auth, logging, rate limiting)
- **N+1 Query Prevention:** Batch fetch with maps instead of loops
- **Transaction Pattern:** Database functions for atomic multi-step operations
- **Cache-Aside Pattern:** Check cache first, cache miss fetches from DB, update cache
- **Retry with Exponential Backoff:** `Math.pow(2, i) * 1000` delay
- **Centralized Error Handler:** ApiError class with status codes, Zod validation errors
- **Role-Based Access Control:** Permission maps per role
- **Rate Limiting:** In-memory or Redis, per-IP or per-user
- **Structured Logging:** JSON format with requestId, timestamps

---

## api-design

**Source:** `skills/api-design/SKILL.md`

### URL Structure

```
GET    /api/v1/users           # List
GET    /api/v1/users/:id       # Get
POST   /api/v1/users           # Create
PUT    /api/v1/users/:id       # Replace
PATCH  /api/v1/users/:id       # Partial update
DELETE /api/v1/users/:id       # Delete
POST   /api/v1/orders/:id/cancel  # Actions (verbs sparingly)
```

### Status Code Reference

- 200 OK, 201 Created, 204 No Content
- 400 Bad Request, 401 Unauthorized, 403 Forbidden, 404 Not Found, 409 Conflict, 422 Unprocessable Entity, 429 Too Many Requests
- 500 Internal Server Error, 502 Bad Gateway, 503 Service Unavailable

### Response Format

```json
{"data": {...}, "meta": {"total": 142, "page": 1}, "links": {"self": "...", "next": "..."}}
```

### Error Response

```json
{"error": {"code": "validation_error", "message": "...", "details": [{"field": "email", "message": "...", "code": "invalid_format"}]}}
```

### Pagination: Cursor vs Offset

- **Offset:** Simple, supports "jump to page N", slow on large offsets
- **Cursor:** Consistent O(1) performance, stable with concurrent inserts, opaque cursor

### Go API Handler Pattern

```go
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
    var req CreateUserRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        writeError(w, http.StatusBadRequest, "invalid_json", "Invalid request body")
        return
    }
    if err := req.Validate(); err != nil {
        writeError(w, http.StatusUnprocessableEntity, "validation_error", err.Error())
        return
    }
    user, err := h.service.Create(r.Context(), req)
    if err != nil {
        switch {
        case errors.Is(err, domain.ErrEmailTaken):
            writeError(w, http.StatusConflict, "email_taken", "Email already registered")
        default:
            writeError(w, http.StatusInternalServerError, "internal_error", "Internal error")
        }
        return
    }
    w.Header().Set("Location", fmt.Sprintf("/api/v1/users/%s", user.ID))
    writeJSON(w, http.StatusCreated, map[string]any{"data": user})
}
```

### Rate Limit Tiers

| Tier | Limit | Window |
|------|-------|--------|
| Anonymous | 30/min | Per IP |
| Authenticated | 100/min | Per user |
| Premium | 1000/min | Per API key |
| Internal | 10000/min | Per service |

### Versioning: URL Path (Recommended)

```
/api/v1/users
/api/v2/users
```

Maintain at most 2 active versions. Non-breaking changes (new fields, new endpoints) don't need new version. Breaking changes (removing fields, changing types) require new version.

---

## postgres-patterns

**Source:** `skills/postgres-patterns/SKILL.md`

### Index Cheat Sheet

| Query Pattern | Index Type | Example |
|--------------|------------|---------|
| `WHERE col = value` | B-tree | `CREATE INDEX idx ON t (col)` |
| `WHERE a = x AND b > y` | Composite | `CREATE INDEX idx ON t (a, b)` |
| `WHERE jsonb @> '{}'` | GIN | `CREATE INDEX idx ON t USING gin (col)` |
| Time-series ranges | BRIN | `CREATE INDEX idx ON t USING brin (col)` |

### Data Type Quick Reference

| Use Case | Correct Type | Avoid |
|----------|-------------|-------|
| IDs | `bigint` | `int`, random UUID |
| Strings | `text` | `varchar(255)` |
| Timestamps | `timestamptz` | `timestamp` |
| Money | `numeric(10,2)` | `float` |

### Key Patterns

- **Composite Index Order:** Equality columns first, then range columns
- **Covering Index:** `CREATE INDEX idx ON users (email) INCLUDE (name, created_at)`
- **Partial Index:** `CREATE INDEX idx ON users (email) WHERE deleted_at IS NULL`
- **Cursor Pagination:** `SELECT * FROM products WHERE id > $last_id ORDER BY id LIMIT 20` (O(1) vs OFFSET O(n))
- **Queue Processing:** `FOR UPDATE SKIP LOCKED`
- **UPSERT:** `ON CONFLICT ... DO UPDATE SET`

### Anti-Pattern Detection SQL

```sql
-- Find unindexed foreign keys
SELECT conrelid::regclass, a.attname
FROM pg_constraint c
JOIN pg_attribute a ON a.attrelid = c.conrelid AND a.attnum = ANY(c.conkey)
WHERE c.contype = 'f'
  AND NOT EXISTS (
    SELECT 1 FROM pg_index i WHERE i.indrelid = c.conrelid AND a.attnum = ANY(i.indkey)
  );

-- Find slow queries
SELECT query, mean_exec_time, calls
FROM pg_stat_statements WHERE mean_exec_time > 100 ORDER BY mean_exec_time DESC;
```

---

## docker-patterns

**Source:** `skills/docker-patterns/SKILL.md`

### Standard Web App Stack (docker-compose.yml)

```yaml
services:
  app:
    build: {context: ., target: dev}
    ports: ["3000:3000"]
    volumes: [".:/app", "/app/node_modules"]
    depends_on:
      db: {condition: service_healthy}
  db:
    image: postgres:16-alpine
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 5s
    volumes: [pgdata:/var/lib/postgresql/data]
  redis:
    image: redis:7-alpine
volumes:
  pgdata:
```

### Go Multi-Stage Dockerfile

```dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /server ./cmd/server

FROM alpine:3.19 AS runner
RUN apk --no-cache add ca-certificates
RUN adduser -D -u 1001 appuser
USER appuser
COPY --from=builder /server /server
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://localhost:8080/health || exit 1
CMD ["/server"]
```

### Container Security

- Use specific version tags (never :latest)
- Run as non-root user
- `security_opt: [no-new-privileges:true]`
- `cap_drop: [ALL]`, add only what's needed
- Use .dockerignore to exclude node_modules, .git, tests, .env

### Network Isolation

```yaml
services:
  frontend: {networks: [frontend-net]}
  api: {networks: [frontend-net, backend-net]}
  db: {networks: [backend-net]}  # Only reachable from api
```

---

## deployment-patterns

**Source:** `skills/deployment-patterns/SKILL.md`

### Deployment Strategies

- **Rolling:** Gradual replacement, zero downtime, requires backward-compatible changes
- **Blue-Green:** Two identical envs, atomic traffic switch, instant rollback, 2x infrastructure
- **Canary:** Small % traffic to new version first, catches issues with real traffic

### Go Dockerfile (Production)

```dockerfile
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /server ./cmd/server

FROM alpine:3.19 AS runner
RUN apk --no-cache add ca-certificates
RUN adduser -D -u 1001 appuser
USER appuser
COPY --from=builder /server /server
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://localhost:8080/health || exit 1
CMD ["/server"]
```

### GitHub Actions CI/CD Pipeline

```yaml
jobs:
  test:
    steps: [checkout, setup-go, go test -race -coverprofile=coverage.out ./...]
  build:
    needs: test
    steps: [docker/build-push-action with GHCR]
  deploy:
    needs: build
    environment: production
```

### Health Check Endpoint

```go
app.get("/health/detailed", async (req, res) => {
  checks = { database, redis, externalApi }
  status = allHealthy ? 200 : 503
})
```

### Kubernetes Probes

```yaml
livenessProbe:  {httpGet: /health, initialDelaySeconds: 10, periodSeconds: 30}
readinessProbe: {httpGet: /health, initialDelaySeconds: 5, periodSeconds: 10}
startupProbe:   {httpGet: /health, failureThreshold: 30}
```

### Production Readiness Checklist

- All tests pass
- No hardcoded secrets
- Health check endpoint
- Docker image builds reproducibly
- Environment variables validated at startup
- Resource limits set
- Alerts configured for error rate
- Rollback plan documented and tested

---

## autonomous-loops

**Source:** `skills/autonomous-loops/SKILL.md`

### Loop Pattern Spectrum

| Pattern | Complexity | Best For |
|---------|-----------|----------|
| Sequential Pipeline (`claude -p`) | Low | Daily dev steps, scripted workflows |
| NanoClaw REPL | Low | Interactive persistent sessions |
| Infinite Agentic Loop | Medium | Parallel content generation |
| Continuous Claude PR Loop | Medium | Multi-day iterative projects with CI gates |
| De-Sloppify Pattern | Add-on | Quality cleanup after any step |
| Ralphinho / RFC-Driven DAG | High | Large features, multi-unit parallel work |

### Sequential Pipeline

```bash
#!/bin/bash
set -e
claude -p "Read the spec. Implement OAuth2 login. Write tests first (TDD)."
claude -p "Review all changes. Remove unnecessary tests. Run test suite."
claude -p "Run full build, lint, type check, test suite. Fix failures."
claude -p "Create conventional commit."
```

### De-Sloppify Pattern

Instead of constraining the implementer with negative instructions, let it be thorough and add a separate cleanup agent:

```bash
claude -p "Implement the feature with full TDD."
claude -p "Cleanup pass: remove test/code slop, run tests."
```

### Continuous Claude PR Loop

```bash
continuous-claude --prompt "Add unit tests" --max-runs 10 --max-cost 5.00
```

Uses `SHARED_TASK_NOTES.md` for cross-iteration context persistence. Auto-fixes CI failures.

### Decision Matrix

- Single focused change -> Sequential Pipeline
- Written spec, parallel implementation -> Ralphinho
- Written spec, no parallel -> Continuous Claude
- Many variations of same thing -> Infinite Agentic Loop

---

## plankton-code-quality

**Source:** `skills/plankton-code-quality/SKILL.md`

### Three-Phase Architecture

1. **Auto-Format (Silent):** Runs formatters, fixes 40-50% of issues
2. **Collect Violations (JSON):** Linters collect unfixable violations
3. **Delegate + Verify:** Spawns `claude -p` subprocess with tiered model routing:
   - Haiku: formatting, imports, style (120s timeout)
   - Sonnet: complexity, refactoring (300s timeout)
   - Opus: type system, deep reasoning (600s timeout)

### Config Protection

LLMs will modify linter configs to disable rules. Plankton blocks this with:
1. PreToolUse hook blocks edits to linter configs
2. Stop hook detects config changes via `git diff`

### Go Integration

- Go: `gofmt` for formatting
- Quality gate with `ECC_HOOK_PROFILE=strict`

---

# 3. AGENTS

## go-reviewer

**Source:** `agents/go-reviewer.md`

```yaml
name: go-reviewer
description: Expert Go code reviewer specializing in idiomatic Go, concurrency patterns, error handling, and performance.
tools: ["Read", "Grep", "Glob", "Bash"]
model: sonnet
```

### Review Priorities

**CRITICAL -- Security:**
- SQL injection, command injection, path traversal
- Race conditions, unsafe package, hardcoded secrets
- Insecure TLS (`InsecureSkipVerify: true`)

**CRITICAL -- Error Handling:**
- Ignored errors (using `_`), missing error wrapping
- Panic for recoverable errors, missing errors.Is/As

**HIGH -- Concurrency:**
- Goroutine leaks (no cancellation), unbuffered channel deadlock
- Missing sync.WaitGroup, mutex misuse (no `defer mu.Unlock()`)

**HIGH -- Code Quality:**
- Functions over 50 lines, deep nesting (>4 levels)
- Non-idiomatic `if/else` instead of early return
- Package-level mutable variables, interface pollution

**MEDIUM -- Performance:**
- String concatenation in loops, missing slice pre-allocation
- N+1 queries, unnecessary allocations

**MEDIUM -- Best Practices:**
- Context not first param, no table-driven tests
- Error messages with uppercase/punctuation
- Deferred call in loop

### Diagnostic Commands

```bash
go vet ./...
staticcheck ./...
golangci-lint run
go build -race ./...
go test -race ./...
govulncheck ./...
```

### Approval Criteria

- **Approve:** No CRITICAL or HIGH issues
- **Warning:** MEDIUM issues only
- **Block:** CRITICAL or HIGH issues found

---

## go-build-resolver

**Source:** `agents/go-build-resolver.md`

```yaml
name: go-build-resolver
description: Go build, vet, and compilation error resolution specialist. Fixes build errors with minimal changes.
tools: ["Read", "Write", "Edit", "Bash", "Grep", "Glob"]
model: sonnet
```

### Resolution Workflow

```
1. go build ./...     -> Parse error message
2. Read affected file -> Understand context
3. Apply minimal fix  -> Only what's needed
4. go build ./...     -> Verify fix
5. go vet ./...       -> Check for warnings
6. go test ./...      -> Ensure nothing broke
```

### Common Fix Patterns

| Error | Fix |
|-------|-----|
| `undefined: X` | Add import or fix casing |
| `cannot use X as type Y` | Type conversion or dereference |
| `X does not implement Y` | Implement method with correct receiver |
| `import cycle not allowed` | Extract shared types to new package |
| `cannot find package` | `go get pkg@version` or `go mod tidy` |
| `cannot assign to struct field in map` | Pointer map or copy-modify-reassign |

### Key Principles

- Surgical fixes only -- don't refactor
- Never add `//nolint` without explicit approval
- Never change function signatures unless necessary
- Always run `go mod tidy` after adding/removing imports
- Stop after 3 failed fix attempts on same error

---

## security-reviewer

**Source:** `agents/security-reviewer.md`

```yaml
name: security-reviewer
description: Security vulnerability detection and remediation. OWASP Top 10, secrets detection, input validation.
tools: ["Read", "Write", "Edit", "Bash", "Grep", "Glob"]
model: sonnet
```

### OWASP Top 10 Check

1. Injection -- Queries parameterized? Input sanitized?
2. Broken Auth -- Passwords hashed? JWT validated?
3. Sensitive Data -- HTTPS enforced? Secrets in env vars?
4. XXE -- XML parsers configured securely?
5. Broken Access -- Auth checked on every route? CORS configured?
6. Misconfiguration -- Default creds changed? Debug mode off?
7. XSS -- Output escaped? CSP set?
8. Insecure Deserialization -- Safe deserialization?
9. Known Vulnerabilities -- Dependencies up to date?
10. Insufficient Logging -- Security events logged?

### Critical Patterns to Flag

| Pattern | Severity |
|---------|----------|
| Hardcoded secrets | CRITICAL |
| Shell command with user input | CRITICAL |
| String-concatenated SQL | CRITICAL |
| Plaintext password comparison | CRITICAL |
| No auth check on route | CRITICAL |
| Balance check without lock | CRITICAL |
| No rate limiting | HIGH |

---

## architect

**Source:** `agents/architect.md`

```yaml
name: architect
description: Software architecture specialist for system design, scalability, and technical decisions.
tools: ["Read", "Grep", "Glob"]
model: opus
```

### Architecture Review Process

1. **Current State Analysis:** Review existing architecture, identify patterns, document tech debt
2. **Requirements Gathering:** Functional, non-functional, integration points, data flow
3. **Design Proposal:** Architecture diagram, component responsibilities, data models, API contracts
4. **Trade-Off Analysis:** For each decision document Pros, Cons, Alternatives, Decision rationale

### Architectural Principles

1. **Modularity:** Single Responsibility, high cohesion, low coupling
2. **Scalability:** Horizontal scaling, stateless design, caching
3. **Maintainability:** Clear organization, consistent patterns, easy to test
4. **Security:** Defense in depth, least privilege, input validation
5. **Performance:** Efficient algorithms, minimal network requests, caching

### Backend Patterns

- Repository Pattern, Service Layer, Middleware, Event-Driven, CQRS

### ADR Template

```markdown
# ADR-001: [Decision Title]
## Context - What problem are we solving?
## Decision - What did we choose?
## Consequences - Positive, Negative, Alternatives Considered
## Status - Accepted/Rejected/Superseded
```

---

# 4. RULES (GOLANG)

**Source:** `rules/golang/`

### coding-style.md
```yaml
paths: ["**/*.go", "**/go.mod", "**/go.sum"]
```
- gofmt and goimports are mandatory
- Accept interfaces, return structs
- Keep interfaces small (1-3 methods)
- Always wrap errors with context

### patterns.md
- Functional Options pattern for configurable constructors
- Define interfaces where they are used, not where implemented
- Constructor-based dependency injection

### security.md
- Load secrets from environment variables
- Use gosec for static security analysis: `gosec ./...`
- Always use `context.Context` for timeout control

### testing.md
- Use standard `go test` with table-driven tests
- Always run with `-race` flag
- Coverage: `go test -cover ./...`

### hooks.md
- PostToolUse hooks for Go: gofmt/goimports auto-format, go vet, staticcheck

---

# 5. HOOKS CONFIGURATION

**Source:** `hooks/hooks.json`

### PreToolUse Hooks

| Matcher | Purpose |
|---------|---------|
| `Bash` | Block `--no-verify` git flag |
| `Bash` | Auto-start dev servers in tmux |
| `Bash` | Reminder to use tmux for long-running commands |
| `Bash` | Reminder before git push |
| `Write` | Doc file warning for non-standard docs |
| `Edit\|Write` | Suggest manual compaction at intervals |
| `*` | Capture tool use for continuous learning (async) |
| `Bash\|Write\|Edit\|MultiEdit` | InsAIts security monitor (optional) |
| `Bash\|Write\|Edit\|MultiEdit` | Governance capture (optional) |
| `*` | MCP server health check before execution |

### PostToolUse Hooks

| Matcher | Purpose |
|---------|---------|
| `Bash` | Log PR URL after PR creation |
| `Bash` | Async build analysis |
| `Edit\|Write\|MultiEdit` | Quality gate checks after file edits |
| `Edit` | Auto-format JS/TS (Biome or Prettier) |
| `Edit` | TypeScript check after .ts/.tsx edits |
| `Edit` | Warn about console.log statements |
| `*` | Capture tool results for continuous learning (async) |

### SessionStart Hook

- Load previous context and detect package manager

### PreCompact Hook

- Save state before context compaction

### Stop Hooks

| Purpose |
|---------|
| Check for console.log in modified files |
| Persist session state (async) |
| Evaluate session for extractable patterns (async) |
| Track token and cost metrics (async) |

### SessionEnd Hook

- Session end lifecycle marker (non-blocking)

---

# 6. INSTALLATION

```bash
# macOS/Linux
curl -fsSL https://raw.githubusercontent.com/affaan-m/everything-claude-code/main/install.sh | bash

# Or install as plugin from Claude Code
# (via marketplace)
```

The system includes:
- 28 specialized agents for delegation
- 116+ skills organized by domain
- 59 commands for quick execution
- Language-specific rules for Go, TypeScript, Python, Rust, etc.
- Cross-platform hooks for automation
- MCP configurations for external tool integration
