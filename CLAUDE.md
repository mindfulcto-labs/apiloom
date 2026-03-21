# FlexGateway

Open-source API intelligence platform. Go + Lura framework + PostgreSQL.
Data plane (gateway) + Control plane (API) + CLI (fgctl) + K8s Operator + Dashboard (Next.js).

This is NOT a service mesh. NOT a CDN. NOT a billing engine. The gateway is the kernel, the ontology is the product.

## Build & Test

```
make build              # CGO_ENABLED=0, all binaries -> bin/
make test               # go test -race -count=1 ./...
make test-integration   # go test -race -tags=integration ./...
make test-short         # go test -short ./... (no Postgres required)
make lint               # golangci-lint run ./...
make bench              # go test -bench=. -benchmem -count=5
make generate           # go generate ./... (sqlc, mockgen)
make docker             # multi-stage build, distroless
make helm-lint          # helm lint + helm template
make migrate-up         # apply pending Postgres migrations
make migrate-create     # create new migration file
make security           # govulncheck + gosec
make all                # lint test build
```

## Architecture

```
Control Plane (REST+gRPC) -> Postgres -> LISTEN/NOTIFY -> Data Plane (Lura)
K8s Operator watches CRDs -> writes Postgres -> triggers NOTIFY
CLI (fgctl) -> Control Plane API

Data Plane pipeline: Router -> Block Chain -> Proxy -> Backend
Blocks: Auth | RateLimit | AIProxy | CORS | Transform | CircuitBreaker
```

> **ARCHITECTURAL INVARIANT:** Everything beyond core routing is a Block implementing
> the Block interface. No feature logic in the gateway kernel. Ever.

## Critical Rules

1. **MANDATORY:** TDD. Write failing test first, implement, refactor. No exceptions.
2. **MANDATORY:** `go build ./...` must pass before any task is marked complete.
3. **CRITICAL:** `CGO_ENABLED=0` for all production builds. No CGO deps in data plane.
4. **CRITICAL:** All interfaces max 1-3 methods. Use composition for optional capabilities.
5. **NEVER:** bare `go func()` — use `errgroup.Group` or `sync.WaitGroup` with context.
6. **NEVER:** `math/rand` for security. Use `crypto/rand`. **NEVER:** `==` for secret comparison.
7. **NEVER:** `fmt.Sprintf` for SQL. Parameterized queries (`$1`, `$2`) only. Zero tolerance.
8. **NEVER:** `time.Sleep` in tests. Use `require.Eventually` or channel sync.

## Code Standards

- Error wrapping: `fmt.Errorf("doing X: %w", err)`. Sentinel errors in `internal/domain/errors.go`
- Context: first parameter, propagated through all layers, timeout on every external call
- Context values: unexported typed keys (`type ctxKey struct{}`), accessor functions
- Interfaces: defined in consumer package, not provider
- Imports: stdlib, blank line, external, blank line, internal
- Functions: under 50 lines. Extract helpers.
- `golangci-lint` MUST pass. Do not modify `.golangci.yml` — fix the code instead.

## Testing

- Table-driven tests for all logic with multiple cases
- Race detector: always `-race` in unit and integration tests
- Integration tests: `//go:build integration` tag, shared testcontainer via `TestMain`
- Benchmarks: every hot-path function (proxy handler, middleware, rate limit check)
- Fuzz: every parser (JWT, URL routing, JSON config, gRPC plugin messages)
- Coverage: 80%+ on `internal/block/**`, 90%+ on auth and ratelimit
- NEVER mock what you can test with testcontainers

## Project Structure

```
cmd/gateway/         — data plane binary
cmd/controlplane/    — control plane binary
cmd/fgctl/           — CLI binary
internal/gateway/    — data plane internals (Lura integration, block chain)
internal/controlplane/ — control plane internals (REST API, config mgmt)
internal/block/      — block implementations (auth, ratelimit, aiproxy, cors...)
internal/config/     — Postgres config store, LISTEN/NOTIFY, hot reload
internal/plugin/     — plugin SDK, gRPC plugin host, lifecycle management
internal/ai/         — LLM provider adapters, token counting, budget enforcement
internal/k8s/        — operator, CRD types, reconcilers
internal/domain/     — domain types, sentinel errors
internal/observability/ — OTel setup, metrics, logging
internal/testutil/   — shared test fixtures (Postgres testcontainer, mock gateway)
api/                 — protobuf definitions (gRPC plugin interface)
pkg/flex/            — public plugin SDK (the ONLY exported package)
```

## Common Pitfalls

1. Lura uses `Proxy func(ctx, *Request) (*Response, error)` — NOT `http.Handler`
2. Lura middleware: `func(next ...Proxy) Proxy` — wraps proxies, not handlers
3. Lura config: extend via `ExtraConfig` map — NEVER create parallel config structs
4. LISTEN/NOTIFY: use a DEDICATED `pgx.Conn`, not from the pool (deadlock risk)
5. SSE streaming: disable Lura's response body reading, use `http.Flusher` directly
6. Rate limit sliding windows: handle clock skew between gateway and Postgres
7. JWT JWKS: cache with TTL + background refresh, not fetch-once-at-startup

## Workflow

- Branch: `feature/<epic>-<short-description>` (e.g., `feature/epic1-gateway-core`)
- Commits: conventional commits (`feat:`, `fix:`, `test:`, `docs:`, `refactor:`)
- After each epic: extract patterns -> update `.claude/rules/`, update `docs/DECISIONS.md`

@docs/ARCHITECTURE.md
