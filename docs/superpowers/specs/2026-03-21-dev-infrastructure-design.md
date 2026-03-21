# FlexGateway: AI-Assisted Development Infrastructure Spec

**Date:** 2026-03-21
**Status:** Draft
**Approach:** Progressive Infrastructure (Approach B)

---

## 1. Overview

This spec defines the complete development infrastructure for building FlexGateway using Claude Code agents. The infrastructure ensures:
- Correct Go code on first pass (no trial-and-error)
- TDD discipline enforced via hooks and rules
- Multi-day autonomous operation with context persistence
- Security-first development for an API gateway
- Quality gates that prevent regressions

**Approach:** Build the foundation (CLAUDE.md, rules, hooks, scaffold), start Epic 1 within day 1, then evolve skills and rules as patterns emerge from real code.

---

## 2. File Layout

```
flex-gateway/
├── CLAUDE.md                              # Main constitution (<200 lines)
├── .claude/
│   ├── settings.json                      # Shared settings (permissions, hooks)
│   ├── settings.local.json                # Personal overrides (gitignored)
│   ├── rules/
│   │   ├── go-standards.md               # Go coding conventions
│   │   ├── error-handling.md             # Error wrapping, sentinel errors, mapping
│   │   ├── testing.md                    # TDD, table-driven, race, fuzz, benchmarks
│   │   ├── security.md                  # Crypto, input validation, secrets, OWASP
│   │   ├── concurrency.md              # Goroutine lifecycle, channels, sync
│   │   ├── api-design.md               # REST conventions, pagination, versioning
│   │   └── gateway/
│   │       ├── lura-patterns.md         # Lura proxy chain, factories
│   │       ├── middleware.md            # Block interface, composition, hot-swap
│   │       └── performance.md           # sync.Pool, cache lines, pprof
│   ├── skills/
│   │   ├── add-block/SKILL.md           # Add a new block/middleware
│   │   ├── add-grpc-plugin/SKILL.md     # Add a gRPC external plugin
│   │   └── security-review/SKILL.md     # Security review workflow
│   ├── agents/
│   │   ├── go-reviewer.md               # Go code review
│   │   ├── go-build-resolver.md         # Build error fixing
│   │   └── security-reviewer.md         # OWASP security review
│   └── hooks/
│       ├── post-edit-lint.sh             # golangci-lint on changed files only
│       ├── pre-stop-verify.sh            # go build + go test -short + go mod tidy
│       └── protect-config.sh             # Block edits to config files
├── docs/
│   ├── ARCHITECTURE.md                    # Detailed architecture
│   └── DECISIONS.md                       # ADR log
├── .golangci.yml                          # Linter config (protected from agent edits)
├── .goreleaser.yml                        # Release configuration
├── buf.yaml                               # Protobuf configuration
├── buf.gen.yaml                           # Protobuf generation config
├── Makefile                               # Build targets
├── Dockerfile                             # Multi-stage production build
├── Dockerfile.debug                       # Debug image with shell
├── docker-compose.yml                     # Dev environment
├── go.mod                                 # Module definition
├── tools.go                               # Pin code generation tool versions
├── cmd/
│   ├── gateway/
│   │   ├── main.go
│   │   └── CLAUDE.md                     # Data plane specifics
│   ├── controlplane/
│   │   ├── main.go
│   │   └── CLAUDE.md                     # Control plane specifics
│   └── fgctl/
│       ├── main.go
│       └── CLAUDE.md                     # CLI specifics
├── internal/
│   ├── gateway/                           # Data plane (Lura integration, block chain)
│   ├── controlplane/                      # Control plane (REST API, config mgmt)
│   ├── block/                             # Block implementations
│   │   ├── auth/                         # JWT, API key auth
│   │   ├── ratelimit/                    # Local + distributed rate limiting
│   │   ├── aiproxy/                      # LLM proxy, multi-provider, token budget
│   │   ├── cors/                         # CORS configuration
│   │   ├── transform/                    # Request/response transformation
│   │   └── circuitbreaker/              # Circuit breaker
│   ├── config/                            # Postgres config store, LISTEN/NOTIFY
│   ├── plugin/                            # Plugin SDK, gRPC host, lifecycle
│   ├── ai/                                # LLM provider adapters, token counting
│   │   ├── provider/                     # OpenAI, Anthropic, Google adapters
│   │   ├── router/                       # Model routing strategies
│   │   └── budget/                       # Token/cost budget enforcement
│   ├── k8s/                               # K8s operator, CRD types, reconcilers
│   ├── domain/                            # Domain types, sentinel errors
│   ├── observability/                     # OTel setup, metrics, logging
│   └── testutil/                          # Shared test fixtures
│       ├── postgres.go                   # Shared Postgres testcontainer
│       ├── gateway.go                    # Mock gateway for plugin testing
│       └── fixtures.go                   # Test data factories
├── api/                                    # Protobuf definitions
│   └── plugin/v1/                        # gRPC plugin interface
├── pkg/flex/                              # Public plugin SDK (only exported pkg)
├── charts/
│   └── flexgateway/                       # Helm chart
│       ├── Chart.yaml
│       ├── values.yaml
│       ├── templates/
│       └── NOTES.txt
├── deploy/
│   └── grafana/                           # Grafana dashboard JSON
├── .github/
│   ├── workflows/
│   │   ├── ci.yml                        # Lint, test, build, bench on PR
│   │   ├── release.yml                   # Container build, sign, SBOM on tag
│   │   └── security.yml                  # govulncheck, trivy, CodeQL nightly
│   ├── ISSUE_TEMPLATE/
│   ├── PULL_REQUEST_TEMPLATE.md
│   └── dependabot.yml
├── GOVERNANCE.md
├── CONTRIBUTING.md
├── CODE_OF_CONDUCT.md
└── LICENSE                                # Apache 2.0
```

---

## 3. CLAUDE.md (Root Constitution)

~95 lines. Stable content at top (prompt caching). See Section 2 of the design presentation for full content.

Key principles:
- First ~4096 tokens are completely stable (enables 90% cost reduction via caching)
- 8 Critical/Mandatory/Never rules that are never violated
- `@docs/ARCHITECTURE.md` import for deep detail without bloating
- Common pitfalls section prevents the top 7 Lura-specific mistakes

---

## 4. Rules Files

8 rules files in `.claude/rules/`, each focused on one concern:

### 4.1 go-standards.md
- Effective Go + Go Code Review Comments as baseline
- No init() functions, no global mutable state
- Import ordering: stdlib, blank, external, blank, internal
- Exported types/functions must have doc comments
- Functions under 50 lines

### 4.2 error-handling.md
- Wrap with context: `fmt.Errorf("doing X: %w", err)`
- Sentinel errors in `internal/domain/errors.go`
- Structured error types carry: HTTP status, retry-ability, log level
- Map domain errors to HTTP/gRPC status in handler layer only
- Never panic, never string-match errors

### 4.3 testing.md (scoped to *_test.go)
- Table-driven tests with descriptive subtest names
- t.Parallel() on all stateless unit tests
- Integration tests behind //go:build integration
- Shared Postgres testcontainer per package via TestMain
- require.Eventually for async, never time.Sleep
- Benchmarks for hot-path, fuzz for parsers
- Coverage targets: 80%+ on internal/block/** and internal/gateway/**, 90%+ on auth and ratelimit

### 4.4 security.md
- crypto/rand only, never math/rand for security
- subtle.ConstantTimeCompare for secrets, never ==
- io.LimitReader on all untrusted reads
- tls.Config must set MinVersion: tls.VersionTLS12
- InsecureSkipVerify never in production code
- All HTTP server timeouts explicit
- Security components fail-closed
- Never log secrets, never forward raw LLM provider errors
- SSRF: block private IPs for upstream URLs
- JWT: reject alg:none, validate alg matches expected
- CORS defaults to no origins. AllowAllOrigins never in production.
- bcrypt cost >= 12

### 4.5 database.md (scoped to internal/config/**, internal/block/ratelimit/**)
- Use pgx/v5 directly, not database/sql
- context.Context on every query
- Connection pool configuration: min 5, max 20, health check period 30s
- LISTEN/NOTIFY on dedicated pgx.Conn (NOT from pool)
- Transactions: use pgx.Tx, defer tx.Rollback, commit explicitly
- sqlc for all query generation — no hand-written query execution
- Migrations via golang-migrate: `internal/config/migrations/` numbered SQL files
- UNLOGGED tables for rate limit counters (acceptable data loss)
- MVP uses plain Postgres for cost tracking. TimescaleDB deferred to Phase 2.

### 4.6 concurrency.md
- Every goroutine: errgroup.Group or sync.WaitGroup with context
- Hot-path data channels (event pipelines): buffered >= 64. Control channels (done, shutdown): unbuffered or 1.
- Config reload debounced 100ms
- defer resp.Body.Close() + drain immediately after nil-error check
- Cache line padding on hot-path atomic fields
- context.WithTimeout on every external call
- No sync.Map for security state

### 4.6 api-design.md (scoped to internal/controlplane/**)
- REST: POST /v1/resources, cursor-based pagination
- RFC 7807 Problem Details for errors
- Never expose internal errors to callers
- BOLA: every endpoint verifies caller owns resource
- OpenAPI 3.0 spec is the contract
- oasdiff in CI for breaking change detection

### 4.7 gateway/lura-patterns.md (scoped to internal/gateway/**, internal/block/**)
- Three factory layers: BackendFactory → ProxyFactory → RouterFactory
- Block interface: OnRequest + OnResponse + Name + Version + ConfigSchema (max 5 methods)
- Optional capabilities via composition: BlockWithMetrics, BlockWithHealthCheck, BlockWithShutdown
- Config extension via ExtraConfig map only
- Custom merge for AI fallback chains
- LISTEN/NOTIFY on dedicated pgx connection (not pool)

---

## 5. Hooks

### 5.1 PostToolUse: Lint on changed files (matcher: Write|Edit)
Runs `golangci-lint` only on files changed by the edit (not full codebase — prevents slowdown). Uses `git diff --name-only` to scope.

### 5.2 Stop: Lightweight build verification (pre-stop-verify.sh)
Before any response completes (only if .go files changed since last check):
- `go vet ./...`
- `go build ./...`
Fast-path: if no .go files changed since last verification, skip entirely.
Full test suite (`go test -race ./...`) runs as explicit TDD step and in CI, NOT in Stop hook.
`go mod tidy` runs only when go.mod/go.sum changed.

### 5.x Pre-commit gate (not a hook — run manually or via git hook)
Before committing:
- `make lint` (golangci-lint)
- `make test` (go test -race -count=1 ./...)
- `make build` (CGO_ENABLED=0 production build)

### 5.3 PreToolUse: Config protection (matcher: Edit|Write)
Blocks agent edits to protected files:
- `.golangci.yml` — "Fix the code, not the linter"
- `go.mod` (in teammate worktrees) — coordinate through lead
- `.github/workflows/` — CI changes require explicit approval
- `Makefile` — build system changes require explicit approval
- `Dockerfile`, `Dockerfile.debug` — container changes require approval

### 5.4 Existing hooks preserved
- PreCompact, SessionStart (4 variants), Stop (memory), PostToolUse (GSD context monitor)

---

## 6. Settings (.claude/settings.json)

### Permissions
```
allow:
  Bash(go build ./...)
  Bash(go test *)
  Bash(go vet ./...)
  Bash(golangci-lint run *)
  Bash(make *)
  Bash(docker compose *)
  Bash(helm lint *)
  Bash(helm template *)
  Bash(buf generate)
  Bash(buf lint)
  Bash(govulncheck ./...)
  Bash(benchstat *)
  Bash(go install *)
  Bash(go generate ./...)
  Bash(docker build *)
  Bash(psql *)
  Bash(curl *)

deny:
  Read(.env)
  Read(.env.*)
  Read(**/secrets/**)
  Read(**/*_secret*)
```

### Environment
```
FLEXGW_TEST_TIMEOUT: "30s"
```

Note: CGO_ENABLED=0 is set ONLY in Makefile/Dockerfile for production builds, not globally.
Race detector (-race) is used in explicit test commands, not via GOFLAGS (race requires cgo).

---

## 7. Skills

### 7.1 add-block/SKILL.md
Guided workflow for adding a new block/middleware:
1. Define the block config struct in `internal/block/<name>/config.go`
2. Write failing tests in `internal/block/<name>/<name>_test.go`
3. Implement Block interface in `internal/block/<name>/<name>.go`
4. Optional: implement BlockWithMetrics, BlockWithHealthCheck
5. Register in block registry
6. Run security-review skill on new code
7. Update docs

### 7.2 add-grpc-plugin/SKILL.md
Guided workflow for gRPC external plugins:
1. Define proto service in `api/plugin/v1/`
2. `buf generate`
3. Write plugin server implementation
4. Write integration test with testcontainer
5. Register in plugin manager
6. Create example client in Go and Python

### 7.3 security-review/SKILL.md
Adapted from Trail of Bits insecure-defaults + differential-review:
1. Grep for known-bad patterns (math/rand, InsecureSkipVerify, string SQL, ==secret)
2. Trace code paths for auth, crypto, external calls
3. Check SSRF, header injection, path traversal vectors
4. Verify fail-closed on all security components
5. Report with evidence and severity

---

## 8. Agents

### 8.1 go-reviewer.md (from everything-claude-code, adapted)
Severity-based review:
- CRITICAL: SQL injection, race conditions, goroutine leaks, secret exposure
- HIGH: missing error handling, unbounded reads, interface pollution
- MEDIUM: missing pre-allocation, string concatenation in loops
Approval requires: zero CRITICAL, zero HIGH, all tests pass.

### 8.2 go-build-resolver.md
Surgical build error fixing:
- Common fix pattern table (import cycles, type mismatches, missing methods)
- Stop after 3 failed attempts on same error — escalate to human
- Never modify interfaces to fix build errors without reviewing all implementors

### 8.3 security-reviewer.md
OWASP API Top 10 checklist per PR:
- Input validation on all boundaries
- Auth on all endpoints
- No secret leakage in logs/errors
- Rate limiting on all public endpoints

---

## 9. Project Scaffold

### 9.1 Makefile
All targets listed in CLAUDE.md section 2, plus:
- `make proto` — buf generate (deferred to Epic 7)
- `make generate` — go generate (sqlc, mockgen)
- `make migrate-create` — create new migration (golang-migrate)
- `make migrate-up` — apply pending migrations
- `make migrate-down` — rollback last migration
- `make docker` — multi-stage with CGO_ENABLED=0
- `make docker-debug` — alpine-based with shell
- `make helm-lint` — helm lint + template
- `make security` — govulncheck + gosec
- `make bench-compare` — benchstat against baseline
- `make clean` — rm bin/ coverage.out

### 9.2 Dockerfile (multi-stage, multi-binary)
- Stage 1 (base): golang:1.24-alpine, install build deps
- Stage 2 (gateway): CGO_ENABLED=0 go build -ldflags="-s -w" ./cmd/gateway
- Stage 3 (controlplane): CGO_ENABLED=0 go build -ldflags="-s -w" ./cmd/controlplane
- Stage 4 (fgctl): CGO_ENABLED=0 go build -ldflags="-s -w" ./cmd/fgctl
- Runtime stages: gcr.io/distroless/static-debian12:nonroot per binary
- Labels: version, commit, build-date
- Health check: /healthz

### 9.3 Dockerfile.debug
- Same build stages, but alpine:3.19 runtime with busybox, curl, wget
- For debugging in development/staging

### 9.4 docker-compose.yml
```yaml
services:
  postgres:
    image: postgres:16-alpine
    healthcheck: pg_isready
    ports: ["15432:5432"]       # Non-default to avoid conflicts
    volumes: [flexgw-pgdata]
    deploy.resources.limits.memory: 512m
    logging: json-file, max-size=10m, max-file=3

  gateway:
    build: { dockerfile: Dockerfile.debug }
    depends_on: { postgres: { condition: service_healthy } }
    ports: ["18080:8080", "18443:8443"]
    volumes: ["./:/app"]        # Mount source for hot reload
    deploy.resources.limits.memory: 256m

  controlplane:
    build: { dockerfile: Dockerfile.debug, target: controlplane }
    depends_on: { postgres: { condition: service_healthy } }
    ports: ["18081:8081"]

profiles:
  observability:                # Optional: docker compose --profile observability up
    otel-collector: ...
    prometheus: ...
    grafana: ...
```

### 9.5 .golangci.yml
Linters enabled: errcheck, govet, revive, ineffassign, staticcheck, unused, gocritic, gosec, bodyclose, contextcheck, noctx, exhaustive, nilerr, unparam

### 9.6 go.mod
```
module github.com/flexgateway/flexgateway
go 1.22
```

### 9.7 tools.go
Blank imports pinning: sqlc, mockgen, golang-migrate, golangci-lint
(buf and wire deferred to Epic 7)

### 9.8 buf.yaml + buf.gen.yaml
DEFERRED to Epic 7 (Plugin System, Weeks 9-10). Placeholder directories created but no tooling installed.

### 9.9 .github/workflows/ci.yml
On PR: lint → test (unit) → test (integration with Postgres service) → build → bench
Parallelism: `-p 2` for integration tests (prevent Docker OOM on GitHub runners)
Postgres version matrix: 15, 16, 17

### 9.10 .github/workflows/release.yml
On tag: build multi-arch (amd64 + arm64) → sign with cosign → generate SBOM with syft → push to GHCR → helm package + sign → publish chart

### 9.11 .github/workflows/security.yml
Nightly: govulncheck → trivy image scan → CodeQL analysis → dependabot alerts check

---

## 10. Workflow Integration

### Development flow per feature:
1. GSD phase tracks the epic from PRD
2. For each feature requirement (FR-X.Y):
   a. Write failing test (TDD red)
   b. Implement minimum code to pass (TDD green)
   c. Refactor (TDD refactor)
   d. Hooks enforce: lint passes, build passes, tests pass
3. After each epic: run go-reviewer agent on full diff
4. After each epic: run security-reviewer agent
5. Extract patterns → update `.claude/rules/` and DECISIONS.md

### Multi-agent coordination:
- Lead agent (Opus): architecture decisions, interface definitions, merging
- Implementation agents (Sonnet): feature work within defined interfaces
- Reviewer agents (Sonnet): go-reviewer, security-reviewer
- Phase 1 (Epic 1) is SERIAL — establishes all patterns and interfaces
- Subsequent epics can parallelize independent blocks

### Memory protocol:
- MEMORY.md updated on every file-changing tool call
- Contains: current task, what's done, what's in progress, next step, key file paths
- Survives compaction and session boundaries
- Stop hook reminds to checkpoint

---

## 11. What's Deferred (Added After Epic 1)

These are NOT built upfront — they're created after Epic 1 establishes real patterns:
- Refined Lura middleware skill (based on actual middleware code)
- AI proxy patterns rule (based on actual provider adapter code)
- K8s operator patterns rule (based on actual reconciler code)
- Performance benchmarking baselines
- Additional fuzz corpus from real traffic patterns

---

## 12. Key Risks Addressed

From the adversarial review, these critical risks are mitigated:

| Risk | Mitigation |
|------|-----------|
| Goroutine leaks | concurrency.md rule + bodyclose linter |
| Lura pattern confusion | lura-patterns.md + common pitfalls in CLAUDE.md |
| LISTEN/NOTIFY deadlock | Explicit dedicated connection rule |
| SSE buffering | Common pitfall #5 in CLAUDE.md |
| JWT alg:none bypass | security.md rule |
| SSRF via upstream URLs | security.md rule |
| Agent modifies linter config | protect-config.sh hook |
| Context loss on compaction | Memory protocol + Stop hook |
| Performance regression | Benchmark targets + benchstat in CI |
| Supply chain compromise | govulncheck + trivy + cosign + SBOM |
| math/rand for security | security.md rule + gosec linter |
| SQL injection | error-handling.md zero-tolerance rule |
| Config drift across sessions | go mod tidy in Stop hook |
| Flaky testcontainers | Shared fixture per package, no time.Sleep |

---

## 13. Installation Checklist

External tools/plugins to install:
1. **everything-claude-code** — Go skills, agents, rules (install via Claude Code plugin marketplace)
2. **Trail of Bits security skills** — insecure-defaults, differential-review, supply-chain-risk-auditor (copy SKILL.md files)
3. **cc-devops-skills** — Dockerfile, Helm, GitHub Actions validators (install selectively)
4. **golangci-lint** — `brew install golangci-lint`
5. **buf** — `brew install bufbuild/buf/buf`
6. **k6** — `brew install k6` (load testing)
7. **benchstat** — `go install golang.org/x/perf/cmd/benchstat@latest`
8. **govulncheck** — `go install golang.org/x/vuln/cmd/govulncheck@latest`
9. **cosign** — `brew install cosign` (container signing)
10. **syft** — `brew install syft` (SBOM generation)
