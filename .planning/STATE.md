---
gsd_state_version: 1.0
milestone: v0.1
milestone_name: milestone
status: unknown
stopped_at: Completed 08-04-PLAN.md
last_updated: "2026-03-21T20:29:33.840Z"
progress:
  total_phases: 8
  completed_phases: 7
  total_plans: 32
  completed_plans: 31
---

# Project State — FlexGateway

## Current Phase
Phase 8: Documentation & Launch (4/4 plans complete)

## Current Plan
Plan 4 of 4 (complete)

## Completed Phases
- Phase 1: Gateway Core (4/4 plans)
- Phase 2: Authentication & Security (4/4 plans)
- Phase 3: Rate Limiting & Traffic (4/4 plans)
- Phase 4: AI Gateway (5/5 plans)
- Phase 5: Observability (3/3 plans)
- Phase 6: Control Plane API (4/4 plans)
- Phase 7: Plugin System (4/4 plans)

## Key Decisions
- ProblemError uses URN format urn:flexgateway:error:{type} for error type field
- API key is 32 bytes crypto/rand hex-encoded to 64-char string, prefix first 8 chars
- RotateAPIKey sets deprecated_at on old key; auth block enforces grace period
- KeyHash field uses json:"-" tag to prevent accidental serialization
- ADR-001: Lura framework as data plane foundation (fork and extend)
- ADR-002: PostgreSQL as single data store
- ADR-003: Block interface pattern for all features beyond core routing
- Development infrastructure: Progressive approach (Approach B)
- TDD mandatory for all implementation
- No claude-mem; MEMORY.md sufficient for context persistence
- Embedded migrations in config.Migrations (not testutil) to avoid import cycles
- SetupTestDB accepts fs.FS parameter to decouple testutil from config package
- Backends hard delete; routes soft-delete (is_active=false)
- NOTIFY trigger on both routes and backends tables
- ConfigLoader interface defined in consumer (config package) for testability
- Dedicated pgx.Conn for LISTEN/NOTIFY, never from pool
- Debounce 100ms default for NOTIFY event coalescing
- Background context for Reload after NOTIFY to prevent cancellation race
- TTL cache keyed by 8-char prefix; bcrypt comparison only on cache miss
- lastUsedCh buffered channel (256) with errgroup drain; dropped updates acceptable for analytics
- Default 1-hour grace period for deprecated keys during rotation
- ConsumerStore interface in apikey package per interfaces-in-consumer rule
- Block interface: 2 methods (Name, Middleware) -- simpler than research doc's 5-method version
- Chi router used directly instead of Lura's full router factory for simplicity
- Health endpoints on separate ServeMux, not in Lura pipeline
- Round-robin with simple counter; weighted balancing deferred
- errgroup.WithContext for all goroutine lifecycle in main.go
- distroless base-debian12:nonroot (not static) for CA certs needed by HTTPS upstreams
- Helm init container uses pg_isready loop for Postgres readiness
- FLEXGW_ env var prefix for all gateway configuration
- JWT alg filtering via keyset filtering -- prevents alg:none by only matching keys with allowed alg
- Single JWKS refresh retry on parse failure handles unknown kid without separate kid detection
- Server lifecycle context for JWKS cache, not per-request context
- CORS implemented directly in proxy middleware without go-chi/cors dependency
- CORS wildcard in AllowedOrigins ignored unless AllowAllOrigins explicitly true
- SizeLimit uses io.LimitReader(maxBytes+1) to detect oversized bodies in streaming
- mTLS tls.Config stored in context via typed key; GetTLSConfig accessor for server.go
- GetClientCertificate callback loads cert from disk per connection for rotation support
- TimeoutBlock uses context.WithTimeout wrapping around nextProxy, converting DeadlineExceeded to 504 ProblemError
- Per-route timeout override via typed context key (WithTimeoutOverride); server.go injection deferred to wiring
- Rate limit config defaults: 10 rps, burst 20, 1m window, 250ms sync, fail-closed=true
- UNLOGGED table for rate_limit_counters -- acceptable data loss on crash since counters are ephemeral
- gobreaker.Execute wraps proxy call; 5xx responses returned as errors so gobreaker counts them as failures
- Retry budget uses prospective check (retrying+1)/total <= budget with atomic counters
- POST/PATCH not retried by default; controlled by RetryNonIdempotent config flag
- cryptoJitter uses crypto/rand.Int with big.NewInt; falls back to max/2 on error
- 256 shards with FNV-1a hash for rate limiter store distribution
- GetWithOverride updates existing limiters in place (SetLimit/SetBurst) preserving token state
- Added SetAPIKey/GetAPIKey to auth context for downstream rate limit override resolution
- Tier lookup uses "plan" field from consumer.Metadata JSON
- Sharded counter map (not sync.Map) for distributed rate limit cache per concurrency.md
- pgx.Batch for multi-key upsert flush in single Postgres round-trip
- Pending counts restored on flush failure to prevent silent count loss
- Variadic pool parameter on NewRateLimitBlock for backward compatibility
- Dual-layer rate limiting: local token bucket for burst + distributed sliding window for aggregate
- ChatMessage.Content uses any type for string and structured content array support
- Temperature/TopP use *float64 to distinguish zero from unset in JSON
- tiktoken cl100k_base shared codec initialized in init() for concurrent use
- SSRF validation resolves DNS hostnames to check resolved IPs against private ranges
- token_budgets CHECK constraint requires either consumer_id or team to be non-null
- MemoryBudgetStore for unit testing, PostgresBudgetStore for production
- RequiredCapabilities on ChatRequest with json:"-" tag (gateway-only, never sent to providers)
- Refund clamps current_tokens to 0 to prevent negative counts from over-refunding
- newAdapter helper (unexported) for test-only construction bypassing SSRF validation of httptest loopback URLs
- Gemini uses geminiCallPayload struct to carry model name and streaming flag through Translate->Call boundary
- Gemini auth_mode configured via Models map key to avoid expanding ProviderConfig struct
- FallbackChain uses sequential retry without gobreaker at handler layer; circuit breaker wired at server/block level
- Budget refund uses detached context.Background with 5s timeout to survive client disconnects
- StreamSSE sets headers and WriteHeader(200) before first write to prevent response buffering
- Anthropic/Gemini event translation happens inline during streaming, not buffered
- DBExecer interface abstracts pgxpool.Pool.Exec for unit testing without real database
- BuildHandler uses variadic BuildHandlerOption for backward-compatible AI handler registration
- logRequest uses detached context.Background with 5s timeout for usage DB writes
- PII redaction via compiled regex patterns (email, phone, SSN, CC) applied before any log output
- Lazy tracer resolution (inside handler func, not at middleware creation) avoids global state races in tests
- semconv v1.40.0 to match OTel SDK resource.Default() schema URL
- Histogram buckets: 5ms to 10s covering p50/p95/p99 for typical API latency
- Per-request logging at configurable slog.Level (debug default) to prevent log flood at high RPS
- statusWriter shared between tracing and metrics middleware for response code capture
- Middleware wrapping order: Logging outermost so trace_id available in logs
- AIMetrics passed from Handler to FallbackChain via struct field, not constructor param
- Cost passed as 0 in ObserveRequest; actual cost deferred to budget reconciliation
- Store wraps pgxpool.Pool directly, not ConfigStore -- control plane has its own query patterns
- AIStoreInterface combines AI model + token budget methods in single interface for handler convenience
- StatusDB uses Ping + CountActive abstraction for health check testability
- Status endpoint always returns 200; unhealthy DB reflected in response body, not status code
- Cursor = base64(RFC3339Nano|UUID) with (created_at, id) composite ordering
- Fetch limit+1 rows to determine has_more without separate COUNT query
- AI model deletion is soft delete (is_active=false); token budget deletion is hard delete
- Generic buildPagedResponse[T] helper with cursorFn callback for type-safe pagination
- Handlers use interface-based stores (RouteConfigStore, RouteStore, etc.) for unit testability with mocks
- BOLA prevention returns 404 (not 403) to avoid leaking resource existence
- API key rotation uses 1-hour default grace period in handler
- Shared handler helpers (parseUUIDParam, decodeBody, extractErrType) in handler_routes.go
- NewServer creates configStore and cpStore internally from pool; nop stores for nil-pool testing
- Control plane binary uses FLEXCP_DSN (fallback FLEXGW_DSN), FLEXCP_ADDR default :8081
- poolStatusDB uses table-name switch (not string interpolation) to prevent SQL injection
- Hand-rolled JSON schema validation for plugin config -- supports required fields and type checking without heavy dependency
- Block interface redefined in pkg/flex (not imported from internal) so external devs have zero internal dependency
- TestContext uses mock backend proxy pattern -- no gateway infrastructure needed for plugin testing
- grpc.NewClient (not deprecated grpc.Dial) with insecure credentials; extra dial opts accepted via variadic
- GRPCBlock fail-open mode: plugin errors skip plugin and continue to backend for graceful degradation
- Response data round-trips through JSON marshal/unmarshal for protobuf bytes compatibility
- PluginStore interface in internal/plugin (consumer) per interfaces-in-consumer convention
- Dynamic query building for plugin List filters using parameterized args (no string interpolation)
- gRPC plugins get placeholder pass-through Block until gRPC host wired in later plan
- PATCH semantics for plugin update: config and ordering updated independently
- Benchmarks in internal/gateway/bench_test.go (not benchmarks/ dir) to access internal packages
- k6 load test uses 20/40/40 scenario distribution (healthz/GET proxy/POST proxy)
- Comparison table cites Kong, KrakenD, APISIX published benchmarks with source URLs

## Blockers
None

## Performance Metrics

| Phase-Plan | Duration | Tasks | Files |
|-----------|----------|-------|-------|
| 01-01     | 12min    | 2     | 12    |
| 01-02     | 4min     | 2     | 5     |
| 01-03     | 8min     | 2     | 9     |
| 01-04     | 15min    | 3     | 16    |
| 02-01     | 7min     | 2     | 17    |
| 02-03     | 13min    | 2     | 6     |
| 02-02     | 6min     | 2     | 3     |
| 02-04     | 16min    | 3     | 9     |
| 03-01     | 3min     | 2     | 6     |
| Phase 03 P02 | 4min | 2 tasks | 6 files |
| 03-03     | 4min     | 2     | 7     |
| 03-04     | 5min     | 2     | 5     |
| 04-01     | 4min     | 2     | 16    |
| Phase 04 P03 | 5min | 2 tasks | 9 files |
| Phase 04 P02 | 8min | 2 tasks | 6 files |
| 04-04     | 7min     | 2     | 7     |
| 04-05     | 4min     | 2     | 6     |
| 05-01     | 5min     | 2     | 8     |
| Phase 05 P03 | 4min | 2 tasks | 3 files |
| Phase 05 P02 | 5min | 2 tasks | 5 files |
| 06-01     | 5min     | 2     | 5     |
| 06-02     | 5min     | 2     | 6     |
| 06-03     | 7min     | 2     | 4     |
| Phase 06 P02 | 7min | 2 tasks | 7 files |
| 06-04     | 5min     | 2     | 5     |
| Phase 07 P01 | 4min | 2 tasks | 10 files |
| 07-02     | 5min     | 2     | 10    |
| 07-03     | 5min     | 2     | 10    |
| Phase 07 P04 | 4min | 2 tasks | 10 files |
| 08-03     | 4min     | 2     | 8     |
| Phase 08 P01 | 6min | 2 tasks | 25 files |
| Phase 08 P04 | 8min | 2 tasks | 10 files |

## Last Session
- **Stopped at:** Completed 08-04-PLAN.md
- **Timestamp:** 2026-03-21T17:59:03Z

## Notes
- Project initialized 2026-03-21
- Full PRD at PRD.md (70KB)
- Architecture research at research/architecture-research.md
- Development infrastructure spec at docs/superpowers/specs/2026-03-21-dev-infrastructure-design.md
