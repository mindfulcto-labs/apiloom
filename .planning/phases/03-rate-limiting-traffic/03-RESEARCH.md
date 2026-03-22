# Phase 3: Rate Limiting & Traffic Management - Research

**Researched:** 2026-03-21
**Domain:** Rate limiting (local + distributed), circuit breaker, retry with backoff, per-route timeouts in Go
**Confidence:** HIGH

---

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions
- **Local rate limiting (REQ-3.1):** Token bucket, per-consumer/route, 429 + Retry-After, rate limit headers (X-RateLimit-Limit, X-RateLimit-Remaining, X-RateLimit-Reset), in-memory state, use `golang.org/x/time/rate`
- **Distributed rate limiting (REQ-3.2):** Sliding window counter in Postgres UNLOGGED tables, local caching + periodic Postgres sync, 12,000+ checks/sec target, fail-closed (deny 429 on Postgres unreachable)
- **Per-consumer limits (REQ-3.3):** Rate limit overrides per consumer/API key; tier-based defaults (free|growth|enterprise) via consumer metadata JSONB; per-consumer overrides also in JSONB
- **Circuit breaker (REQ-3.4):** Three states (closed/open/half-open), configurable error threshold, configurable open duration, 503 when open, per-upstream-service state, use `sony/gobreaker` or hand-roll with atomic state
- **Retry with backoff (REQ-3.5):** Max retries configurable (default 3), exponential backoff + jitter using `crypto/rand`, retryable status codes 502/503/504, retry budget, no POST/PATCH retry by default, skip retry when circuit is open
- **Request timeout (REQ-3.6):** Global default 30s, per-route override in ExtraConfig, AI/LLM routes 120s, returns 504, implemented via `context.WithTimeout`
- **Block chain order:** SizeLimit -> CORS -> JWT/APIKey -> RateLimit -> Timeout -> CircuitBreaker -> Retry
- **Rate limit key format:**
  - Per-consumer: `consumer:{consumer_id}:route:{route_id}`
  - Per-IP: `ip:{client_ip}:route:{route_id}`
  - Global per-route: `route:{route_id}`
- **Migration:** Migration 004 as UNLOGGED table `rate_limit_counters(key TEXT, window_start TIMESTAMPTZ, count BIGINT)`
- **Fail-closed:** Per security.md, if rate limiter cannot check → deny (429)
- **Jitter:** Must use `crypto/rand` (never `math/rand`) per security.md and concurrency.md

### Claude's Discretion
- Token bucket library choice (x/time/rate vs hand-rolled) — research done, x/time/rate confirmed
- Circuit breaker library (sony/gobreaker vs custom)
- Sliding window SQL query optimization
- UNLOGGED table schema for rate limit counters
- Sync interval default for distributed rate limiting
- How retry integrates with the proxy pipeline

### Deferred Ideas (OUT OF SCOPE)
- Token budgets for AI (Phase 4)
- OpenMeter integration for metering/billing (Phase 3+)
- Rate limit configuration via REST API/CLI (Phase 6)
- Rate limit analytics/dashboards (Phase 5)
</user_constraints>

---

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|-----------------|
| REQ-3.1 | Local token bucket rate limiting, per-consumer/route, 429 + rate limit headers | x/time/rate `Limiter` per consumer key in sharded map; `Allow()` pattern for non-blocking hot path |
| REQ-3.2 | Distributed Postgres sliding window, 12K+ checks/sec, graceful degradation | UNLOGGED table + `INSERT ON CONFLICT DO UPDATE` upsert; local counter cache for batch sync reduces Postgres load; advisory lock alternative documented |
| REQ-3.3 | Per-consumer rate limit tiers via metadata JSONB, per-key overrides | `RateLimitOverride` already on `domain.APIKey`; consumer metadata JSONB holds plan tier; config loading at block init |
| REQ-3.4 | Circuit breaker: 3 states, configurable threshold, 503 when open | `sony/gobreaker/v2` generics API confirmed; `ReadyToTrip` func for threshold; `OnStateChange` for observability |
| REQ-3.5 | Retry with exponential backoff + jitter, retry budget, no POST/PATCH by default | `cenkalti/backoff/v4` or hand-roll; crypto/rand for jitter offset; retry budget via atomic counter |
| REQ-3.6 | Per-route timeout, 30s global default, 504 on expiry | `context.WithTimeout` wrapping proxy call; route config parsed from `ExtraConfig`/RouteConfigDetail |
</phase_requirements>

---

## Summary

Phase 3 adds six traffic-management blocks to the existing Block pipeline: local rate limiter, distributed rate limiter, per-consumer tier resolution, circuit breaker, retry-with-backoff, and per-route timeout. All are implemented as `gateway.Block` (2-method interface: `Name()`, `Middleware()`), consistent with the existing auth, CORS, and size-limit blocks.

The two highest-risk areas are (1) the per-consumer sharded map for the local rate limiter — naive `sync.Map` is prohibited by concurrency.md; a shard-per-key-hash approach with `sync.RWMutex` per shard is required — and (2) the Postgres sliding-window sync: UNLOGGED tables eliminate WAL overhead, but race conditions under concurrent increment require careful upsert design (either advisory locks or an atomic `ON CONFLICT DO UPDATE` increment pattern).

For circuit breaking, `sony/gobreaker/v2` (generics API, import `github.com/sony/gobreaker/v2`) is the right choice over hand-rolling. For retry backoff, `cenkalti/backoff/v4` is already an indirect dependency (pulled in by testcontainers) and handles jitter via `RandomizationFactor`; however, the crypto/rand requirement from concurrency.md means the final jitter offset must use `crypto/rand` not math/rand — the simplest pattern is to compute jitter offset with `crypto/rand.Int` independently rather than relying on backoff library's internal seeding.

**Primary recommendation:** Use `golang.org/x/time/rate` (stdlib-adjacent, already in `golang.org/x` ecosystem) for local limiting, `sony/gobreaker/v2` for circuit breaking, hand-roll the retry loop using `cenkalti/backoff/v4` intervals + `crypto/rand` jitter, and implement distributed sync via periodic flush goroutine to Postgres UNLOGGED table.

---

## Standard Stack

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `golang.org/x/time/rate` | latest (x/time) | Token bucket limiter | Official Go stdlib extension, goroutine-safe, zero deps |
| `github.com/sony/gobreaker/v2` | v2.3.0 | Circuit breaker state machine | 1300+ importers, MIT, generics in v2, no deps |
| `github.com/cenkalti/backoff/v4` | v4.3.0 | Exponential backoff intervals | Already indirect dep (via testcontainers), Google-algorithm port |
| `crypto/rand` | stdlib | Jitter entropy | Required by security.md/concurrency.md; NEVER math/rand |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `sync.RWMutex` | stdlib | Per-shard limiter map locking | Hot path — one mutex per 256 shards |
| `atomic.Int64` | stdlib | Retry budget counter, circuit breaker counters | Avoid mutex on absolute counters |
| `context.WithTimeout` | stdlib | Per-route timeout | Wrap proxy call in request handler |
| `pgxpool.Pool` | already in project | Distributed counter sync | Batch upsert to UNLOGGED table |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| `sony/gobreaker/v2` | hand-rolled atomic state machine | gobreaker handles edge cases (half-open concurrency, panic recovery); hand-roll is ~200 lines with same result |
| `cenkalti/backoff/v4` | `avast/retry-go` | cenkalti already in dep tree, Google-backed algorithm, better context support |
| Postgres UNLOGGED | Redis sliding window | Decision is locked to Postgres; UNLOGGED avoids Redis operational cost |

**Installation:**
```bash
go get golang.org/x/time/rate
go get github.com/sony/gobreaker/v2@v2.3.0
# cenkalti/backoff/v4 is already an indirect dep — promote to direct:
go get github.com/cenkalti/backoff/v4
```

---

## Architecture Patterns

### Recommended Project Structure
```
internal/block/ratelimit/
├── config.go          # RateLimitConfig (local + distributed settings, tier defaults)
├── limiter.go         # LocalRateLimiter: sharded map of x/time/rate.Limiter
├── store.go           # DistributedStore: Postgres upsert + local cache sync
├── block.go           # RateLimitBlock: Block interface, reads consumer from auth context
├── block_test.go      # Unit tests (table-driven, race detector)
└── store_test.go      # Integration tests (//go:build integration, testcontainer)

internal/block/circuitbreaker/
├── config.go          # CircuitBreakerConfig
├── block.go           # CircuitBreakerBlock: wraps sony/gobreaker/v2
└── block_test.go

internal/block/retry/
├── config.go          # RetryConfig (max attempts, retryable codes, budget)
├── block.go           # RetryBlock: exponential backoff + crypto/rand jitter
└── block_test.go

internal/block/timeout/
├── config.go          # TimeoutConfig (default 30s, AI override 120s)
├── block.go           # TimeoutBlock: context.WithTimeout wrapping
└── block_test.go
```

Migration:
```
internal/config/migrations/
└── 004_create_rate_limit_counters.up.sql   # UNLOGGED table
└── 004_create_rate_limit_counters.down.sql
```

### Pattern 1: Sharded Per-Consumer Local Limiter

**What:** Maintain `N` shards (e.g., 256), each shard is a `map[string]*rate.Limiter` protected by `sync.RWMutex`. Shard index = `fnv32(key) % N`. On miss, write-lock shard, check again (double-checked locking), then create limiter.

**When to use:** Any time multiple goroutines access per-consumer limiters concurrently. `sync.Map` is prohibited by concurrency.md for rate-limit counters.

```go
// Source: concurrency.md + golang.org/x/time/rate docs
const numShards = 256

type shard struct {
    mu       sync.RWMutex
    limiters map[string]*rate.Limiter
}

type LocalLimiterStore struct {
    shards [numShards]shard
    r      rate.Limit
    burst  int
}

func (s *LocalLimiterStore) get(key string) *rate.Limiter {
    idx := fnv32(key) % numShards
    sh := &s.shards[idx]

    sh.mu.RLock()
    lim, ok := sh.limiters[key]
    sh.mu.RUnlock()
    if ok {
        return lim
    }

    sh.mu.Lock()
    defer sh.mu.Unlock()
    if lim, ok = sh.limiters[key]; ok {
        return lim // double-check after acquiring write lock
    }
    lim = rate.NewLimiter(s.r, s.burst)
    sh.limiters[key] = lim
    return lim
}
```

### Pattern 2: Rate Limit Key Construction

**What:** Build the key from consumer identity (from auth context) or IP fallback, combined with route ID.

```go
// Source: CONTEXT.md specifics
func buildRateLimitKey(ctx context.Context, routeID string, clientIP string) string {
    consumer := auth.GetConsumer(ctx) // internal/block/auth/context.go
    if consumer != nil {
        return "consumer:" + consumer.ID.String() + ":route:" + routeID
    }
    return "ip:" + clientIP + ":route:" + routeID
}
```

**Important:** `clientIP` must come from `r.RemoteAddr` by default. `X-Forwarded-For` is trusted only from configured proxy addresses (security.md rule). Use `net.SplitHostPort(r.RemoteAddr)` to strip port.

### Pattern 3: Rate Limit Middleware (Block.Middleware)

**What:** The rate limit block reads consumer from context, builds key, calls `Allow()`, returns 429 with headers on rejection.

```go
// Source: golang.org/x/time/rate docs + project Block pattern
func (b *RateLimitBlock) Middleware() proxy.Middleware {
    return func(next ...proxy.Proxy) proxy.Proxy {
        nextProxy := firstOrNoop(next)
        return func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
            key := buildRateLimitKey(ctx, routeIDFromCtx(ctx), clientIPFromReq(req))
            lim := b.localStore.get(key)
            if !lim.Allow() {
                retryAfter := lim.Reserve().Delay() // for Retry-After header
                lim.Reserve().Cancel()              // don't consume reservation
                return nil, newRateLimitError(retryAfter)
            }
            return nextProxy(ctx, req)
        }
    }
}
```

**Note:** Use `lim.Reserve()` + `r.Delay()` to compute Retry-After, then call `r.Cancel()` so the reservation is not consumed (the Allow() call already consumed a token).

### Pattern 4: Distributed Sliding Window Upsert

**What:** Atomic increment in UNLOGGED table with window boundary reset. No advisory lock needed if the window reset logic is inside the upsert itself.

```sql
-- Source: database.md + CONTEXT.md schema
-- Window key = rate limit key string
-- window_duration = your window size (e.g., '1 minute')
INSERT INTO rate_limit_counters (key, window_start, count)
VALUES ($1, date_trunc('minute', NOW()), 1)
ON CONFLICT (key, window_start)
DO UPDATE SET count = rate_limit_counters.count + 1
RETURNING count;
```

**Sliding window across two buckets:**
```sql
SELECT COALESCE(SUM(count), 0) AS total
FROM rate_limit_counters
WHERE key = $1
  AND window_start >= NOW() - $2::interval;
```

**Pitfall:** Using `date_trunc` gives you a fixed window, not a true sliding window. For true sliding window, sum the last N-second buckets. The CONTEXT.md decision calls this "sliding window counter" which means bucket-based approximation (acceptable per the 5-10% accuracy requirement).

**Cleanup:** Add a periodic cleanup goroutine that deletes stale rows:
```sql
DELETE FROM rate_limit_counters WHERE window_start < NOW() - INTERVAL '1 hour';
```

### Pattern 5: Local Cache + Periodic Postgres Sync

**What:** Accumulate increments locally in an `atomic.Int64` counter per key, flush to Postgres every N milliseconds. Reduces Postgres round-trips to 1 per sync interval per active key rather than 1 per request.

```go
// Source: CONTEXT.md distributed RL decision
type localCounter struct {
    pending atomic.Int64
    limit   int64
}

// syncLoop flushes local counters to Postgres on interval
func (s *DistributedStore) syncLoop(ctx context.Context) error {
    ticker := time.NewTicker(s.config.SyncInterval)
    defer ticker.Stop()
    for {
        select {
        case <-ticker.C:
            s.flushAll(ctx)
        case <-ctx.Done():
            s.flushAll(ctx) // final flush on shutdown
            return ctx.Err()
        }
    }
}
```

**Recommended sync interval:** 250ms. At 12K checks/sec with 250ms interval, each flush batches ~3000 increments into a single upsert batch per key.

### Pattern 6: Circuit Breaker with sony/gobreaker/v2

**What:** One `CircuitBreaker[*proxy.Response]` per upstream service name. Wrap the proxy call inside `cb.Execute()`.

```go
// Source: pkg.go.dev/github.com/sony/gobreaker/v2
import gobreaker "github.com/sony/gobreaker/v2"

cb := gobreaker.NewCircuitBreaker[*proxy.Response](gobreaker.Settings{
    Name:        "upstream:" + upstreamName,
    MaxRequests: 3,
    Interval:    10 * time.Second,
    Timeout:     30 * time.Second,
    ReadyToTrip: func(counts gobreaker.Counts) bool {
        // Open if >= 50% failure rate with at least 10 requests
        if counts.Requests < 10 {
            return false
        }
        failureRate := float64(counts.TotalFailures) / float64(counts.Requests)
        return failureRate >= 0.5
    },
    OnStateChange: func(name string, from, to gobreaker.State) {
        slog.Info("circuit breaker state change",
            "name", name,
            "from", from.String(),
            "to", to.String(),
        )
    },
})

// In Middleware():
resp, err := cb.Execute(func() (*proxy.Response, error) {
    return nextProxy(ctx, req)
})
if err != nil {
    if errors.Is(err, gobreaker.ErrOpenState) {
        return nil, domain.NewProblemError(503, "circuit_open", "service unavailable")
    }
    return nil, err
}
```

### Pattern 7: Retry with Exponential Backoff + crypto/rand Jitter

**What:** Wrap nextProxy call in a retry loop using cenkalti/backoff for interval calculation, but compute the jitter component using `crypto/rand`.

```go
// Source: cenkalti/backoff/v4 docs + security.md (crypto/rand requirement)
import (
    "crypto/rand"
    "math/big"
    "github.com/cenkalti/backoff/v4"
)

func cryptoJitter(max time.Duration) time.Duration {
    n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
    if err != nil {
        return max / 2 // safe fallback — no panic, no math/rand
    }
    return time.Duration(n.Int64())
}

func (b *RetryBlock) attempt(ctx context.Context, req *proxy.Request, next proxy.Proxy, attempt int) (*proxy.Response, error) {
    bo := backoff.NewExponentialBackOff(
        backoff.WithInitialInterval(100*time.Millisecond),
        backoff.WithMultiplier(2.0),
        backoff.WithMaxInterval(5*time.Second),
        backoff.WithMaxElapsedTime(30*time.Second),
    )
    var resp *proxy.Response
    err := backoff.Retry(func() error {
        var callErr error
        resp, callErr = next(ctx, req)
        if callErr != nil || isRetryableStatus(resp) {
            return callErr
        }
        return nil
    }, backoff.WithContext(bo, ctx))
    return resp, err
}
```

**Non-idempotent methods:** Check `req.Method` before entering retry loop. POST and PATCH are not retried by default unless explicitly configured.

**Retry budget:** Atomic counter of in-flight retries relative to total requests. If `retryingCount/totalCount > maxRetryBudget`, skip retry and return the error immediately.

### Pattern 8: Timeout Block

**What:** Simplest block in the phase. Wrap the proxy call with `context.WithTimeout`.

```go
// Source: concurrency.md context timeout rules
func (b *TimeoutBlock) Middleware() proxy.Middleware {
    return func(next ...proxy.Proxy) proxy.Proxy {
        nextProxy := firstOrNoop(next)
        return func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
            timeout := b.config.DefaultTimeout // 30s
            // Per-route override would come from ExtraConfig parsed into ctx at route build time
            ctx, cancel := context.WithTimeout(ctx, timeout)
            defer cancel()
            resp, err := nextProxy(ctx, req)
            if err != nil && errors.Is(err, context.DeadlineExceeded) {
                return nil, domain.NewProblemError(
                    http.StatusGatewayTimeout, "timeout", "upstream request timed out",
                )
            }
            return resp, err
        }
    }
}
```

### Per-Route Configuration: ExtraConfig Pattern

Route-level overrides (timeout, rate limit per-route) are stored in `RouteConfig.Metadata` JSONB (the `Config` field already stores the RouteConfigDetail). The planner should pick one canonical field. The existing `RouteConfigDetail` struct already has a `Timeout` field — extend it for rate limit config.

```go
// Extend existing RouteConfigDetail in internal/gateway/server.go
type RouteConfigDetail struct {
    Path        string   `json:"path"`
    Method      string   `json:"method"`
    BackendURLs []string `json:"backend_urls"`
    Timeout     string   `json:"timeout,omitempty"`
    Headers     []string `json:"headers_to_pass,omitempty"`
    // NEW in Phase 3:
    RateLimit   *RouteRateLimitConfig `json:"rate_limit,omitempty"`
    UpstreamName string               `json:"upstream_name,omitempty"` // for circuit breaker keying
}
```

### Anti-Patterns to Avoid

- **`sync.Map` for limiter store:** concurrency.md explicitly prohibits it for rate limit counters. Use sharded `map + sync.RWMutex`.
- **`math/rand` for jitter:** security.md and concurrency.md prohibit it. All randomness in retry jitter must use `crypto/rand`.
- **Global single mutex for all limiters:** Becomes lock contention at 10K RPS. Must shard.
- **Postgres round-trip per request for distributed limiting:** Fatal at 12K RPS. Local accumulation + periodic sync is mandatory.
- **Retrying POST/PATCH by default:** Violates idempotency contract. Non-idempotent methods must be explicitly opted in.
- **Retrying when circuit is open:** Retry block must check circuit breaker state before attempting. Since circuit breaker sits after retry in the chain, this is handled by ordering — circuit breaker rejects before proxy is called.
- **Clock skew in sliding windows:** CONTEXT.md calls out this risk. Use Postgres `NOW()` not Go `time.Now()` for window boundaries.
- **Missing `defer cancel()` on `context.WithTimeout`:** Leaks goroutine timers. Always defer cancel.
- **X-Forwarded-For without proxy allowlist:** Security vulnerability (IP spoofing for rate limit bypass). Only trust XFF from explicitly configured proxy CIDRs.

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Token bucket state machine | Custom bucket with float math | `golang.org/x/time/rate.Limiter` | Handles sub-second precision, goroutine-safe, handles burst correctly |
| Circuit breaker state transitions | Atomic int with manual state machine | `sony/gobreaker/v2` | Half-open concurrency, panic handling, state callbacks already handled |
| Backoff interval calculation | Custom pow(2,n) loop | `cenkalti/backoff/v4` with `ExponentialBackOff` | Handles max elapsed time, context cancellation, randomization factor |
| Rate limit sliding window in Postgres | Custom timestamp query | `INSERT ... ON CONFLICT DO UPDATE SET count = count + 1` | Atomic in single statement, no transaction needed for increment |

**Key insight:** All four of these problems have subtle correctness requirements (sub-ms precision, concurrent half-open testing, jitter distribution, atomic increment) that are easy to get wrong and have extensive existing test suites in the libraries.

---

## Common Pitfalls

### Pitfall 1: Limiter Leak — Growing Map Never Evicted

**What goes wrong:** Per-consumer limiters are created on first request and never deleted. Over time, the map grows unboundedly with stale consumer IDs.

**Why it happens:** The x/time/rate.Limiter has no built-in expiry. Projects add limiter creation logic but forget eviction.

**How to avoid:** Add a background sweep goroutine that evicts limiters where `lim.Tokens() == float64(lim.Burst())` (limiter is full — no activity). Run every 5 minutes. Requires write lock on shard.

**Warning signs:** `runtime.MemStats.HeapInuse` growing proportionally to unique consumer count; never returns to baseline.

### Pitfall 2: Reserve() Without Cancel() Consuming Tokens

**What goes wrong:** Calling `lim.Reserve()` to inspect `Delay()` for the Retry-After header, but forgetting to call `r.Cancel()`. This consumes an extra token on every rejected request, making the limiter appear stricter than configured.

**Why it happens:** `Reserve()` always consumes a token reservation. `Cancel()` returns it.

**How to avoid:** Pattern: compute `Retry-After` value via `rate.NewLimiter` math directly, or call `Reserve()`, read `Delay()`, then immediately call `Cancel()`.

### Pitfall 3: Postgres Sync Goroutine Not Tracked

**What goes wrong:** The periodic Postgres sync goroutine is started with bare `go func()`, which is prohibited by concurrency.md.

**Why it happens:** Sync loop feels "background" — easy to launch it standalone.

**How to avoid:** All goroutines must use `errgroup.Group` tied to block's lifecycle context. Block must expose `Start(ctx) error` and `Stop()` or participate in server's errgroup.

### Pitfall 4: Circuit Breaker Keyed on Route, Not Upstream

**What goes wrong:** A circuit breaker per route means 100 routes to the same upstream each have separate counters. The upstream crashes but only the busy routes open. Low-traffic routes continue to hammer the down service.

**Why it happens:** Route ID is most convenient key in the block chain.

**How to avoid:** Key circuit breakers on `upstream_name` or backend hostname, not route ID. Multiple routes sharing a backend share one circuit breaker. Requires `upstream_name` field in RouteConfigDetail (see Architecture Patterns above).

### Pitfall 5: Retry Storm on Circuit Open

**What goes wrong:** Block chain order is wrong: if Retry is placed BEFORE CircuitBreaker, retries will all pass through the circuit breaker and accelerate its trip.

**Why it happens:** Block chain order is not obvious.

**How to avoid:** Block chain order MUST be: `... -> Timeout -> CircuitBreaker -> Retry`. Retry wraps the outward call, which passes through CircuitBreaker. When circuit is open, `gobreaker.ErrOpenState` is returned and Retry should treat this as a non-retryable error.

Wait — the CONTEXT.md specifies the order as `Timeout -> CircuitBreaker -> Retry`. Since Lura middleware wraps in reverse (last added = outermost), the **registration order** in the BlockChain must be `Retry -> CircuitBreaker -> Timeout` (Retry registered last so it wraps outermost). Verify BlockChain wrapping direction from existing code.

### Pitfall 6: Window Boundary Race in Postgres

**What goes wrong:** Two concurrent requests for the same key both see count=9 (limit=10) and both succeed. Actual count becomes 11.

**Why it happens:** The non-atomic read-then-write pattern. Using `SELECT count` then separate `UPDATE` allows a race.

**How to avoid:** Single-statement atomic upsert: `INSERT ... ON CONFLICT DO UPDATE SET count = count + 1 RETURNING count`. The returned count is authoritative. If count > limit in the same transaction, return 429. No separate SELECT needed.

---

## Code Examples

### Rate Limit 429 Response with Headers

```go
// Source: CONTEXT.md locked decisions
func newRateLimitError(retryAfter time.Duration) *domain.ProblemError {
    pe := domain.NewProblemError(
        http.StatusTooManyRequests,
        "rate_limit_exceeded",
        "Request rate limit exceeded",
    )
    // Caller must also set response headers:
    // X-RateLimit-Limit, X-RateLimit-Remaining, X-RateLimit-Reset
    // Retry-After: <seconds>
    return pe
}
```

The `proxy.Middleware` returns errors, not `http.ResponseWriter`. Rate limit response headers must be set on the `http.ResponseWriter` in `server.go`'s handler. Since the Block pipeline returns a `*domain.ProblemError`, the headers need to be attached to it. Extend `ProblemError` with an optional `Headers map[string]string` field, or handle in a special case in `buildEndpointHandler`.

Recommended: Add `ExtraHeaders map[string]string` to `domain.ProblemError` that `buildEndpointHandler` writes to the response.

### Tier Resolution from Consumer Metadata

```go
// Source: domain.Consumer.Metadata (JSONB), CONTEXT.md REQ-3.3
type ConsumerPlan struct {
    Plan string `json:"plan"` // "free" | "growth" | "enterprise"
}

func planFromConsumer(c *domain.Consumer) string {
    if c == nil {
        return "free"
    }
    var p ConsumerPlan
    if err := json.Unmarshal(c.Metadata, &p); err != nil {
        return "free"
    }
    return p.Plan
}

// Per-key override is stored in domain.APIKey.RateLimitOverride JSONB
type RateLimitOverride struct {
    Rate  float64 `json:"rate"`   // requests per second
    Burst int     `json:"burst"`
}
```

### Migration 004: UNLOGGED Table

```sql
-- 004_create_rate_limit_counters.up.sql
CREATE UNLOGGED TABLE rate_limit_counters (
    key          TEXT        NOT NULL,
    window_start TIMESTAMPTZ NOT NULL,
    count        BIGINT      NOT NULL DEFAULT 0,
    PRIMARY KEY (key, window_start)
);

CREATE INDEX idx_rl_key ON rate_limit_counters (key);
```

```sql
-- Atomic increment and return new count
INSERT INTO rate_limit_counters (key, window_start, count)
VALUES ($1, date_trunc('second', NOW()), 1)
ON CONFLICT (key, window_start)
DO UPDATE SET count = rate_limit_counters.count + EXCLUDED.count
RETURNING count;
```

**Note on window_start granularity:** Using `date_trunc('second', ...)` gives 1-second buckets. For a 60-request-per-minute limit, sum all buckets within the last 60 seconds. Granularity trades accuracy vs. row count: 1-second granularity = 60 rows per key per minute, cleaned up hourly.

### Block Chain Wrapping Direction

From `internal/gateway/block.go` (BlockChain.Middleware must be checked):
```go
// If BlockChain wraps left-to-right (first block = outermost):
// Registration order: SizeLimit, CORS, JWT, RateLimit, Timeout, CB, Retry
// -> SizeLimit wraps everything, Retry is innermost (closest to proxy)

// If BlockChain wraps right-to-left (last block = outermost):
// Registration order is reversed
```

**Action for planner:** Verify BlockChain wrapping direction in the existing code before specifying registration order in tasks.

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| `sony/gobreaker` v1 (non-generic) | `sony/gobreaker/v2` (generics) | Oct 2025 | Type-safe Execute; no interface{} cast |
| Redis for distributed rate limiting | Postgres UNLOGGED tables | Project decision | Eliminates Redis operational dependency |
| `math/rand` for jitter | `crypto/rand` | Project security.md | Prevents timing bias exploitation |
| Per-request Postgres sync | Local accumulation + batch sync | Architecture decision | Scales to 12K+ checks/sec without Redis |

**Deprecated/outdated:**
- `sony/gobreaker` v1 (`github.com/sony/gobreaker`): Works but no generics. v2 (`github.com/sony/gobreaker/v2`) is current.
- `time.Sleep` for backoff in tests: prohibited by CLAUDE.md rule 8. Use `require.Eventually` or channel sync.

---

## Open Questions

1. **BlockChain wrapping direction**
   - What we know: The `BlockChain` type exists in `internal/gateway/block.go` but only the `Block` interface is in that file. The actual `BlockChain` struct and `Middleware()` implementation is elsewhere.
   - What's unclear: Whether the first registered block is the outermost (wraps all) or innermost. This changes the registration order for the chain.
   - Recommendation: Planner must read the full `block.go` or `blockchain.go` file to determine wrapping direction before specifying task for block chain ordering.

2. **ProblemError Headers for 429**
   - What we know: `domain.ProblemError` is used for all error responses. Rate limit requires response headers (X-RateLimit-*, Retry-After) on the 429.
   - What's unclear: `ProblemError` may not currently carry response headers. `buildEndpointHandler` in server.go handles `ProblemError` writes but doesn't read extra headers.
   - Recommendation: Add `ExtraHeaders map[string]string` field to `ProblemError` in Phase 3 Wave 0, OR handle rate-limit headers as a special case in server.go.

3. **Route ID in proxy.Request context**
   - What we know: Rate limit keys include `route:{route_id}`. The `proxy.Request` has `URL` and `Path` but no typed route ID.
   - What's unclear: How to propagate `RouteConfig.ID` into the middleware context without coupling blocks to internal config types.
   - Recommendation: Store route ID in context via a typed key at handler build time, similar to how auth context stores consumer.

---

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Go testing + testify v1.11.1 |
| Config file | none (project uses `go test` directly) |
| Quick run command | `go test -race -short ./internal/block/ratelimit/... ./internal/block/circuitbreaker/... ./internal/block/retry/... ./internal/block/timeout/...` |
| Full suite command | `make test && make test-integration` |

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| REQ-3.1 | Token bucket allows up to burst, rejects when exhausted | unit | `go test -race ./internal/block/ratelimit/... -run TestLocalRateLimit` | ❌ Wave 0 |
| REQ-3.1 | 429 response with X-RateLimit-* and Retry-After headers | unit | `go test -race ./internal/block/ratelimit/... -run TestRateLimitHeaders` | ❌ Wave 0 |
| REQ-3.1 | Per-consumer key isolation | unit | `go test -race ./internal/block/ratelimit/... -run TestPerConsumerIsolation` | ❌ Wave 0 |
| REQ-3.1 | IP fallback when no consumer in context | unit | `go test -race ./internal/block/ratelimit/... -run TestIPFallback` | ❌ Wave 0 |
| REQ-3.2 | Postgres counter increments atomically | integration | `go test -race -tags=integration ./internal/block/ratelimit/... -run TestDistributedStore` | ❌ Wave 0 |
| REQ-3.2 | Graceful degradation to local on Postgres error | unit | `go test -race ./internal/block/ratelimit/... -run TestGracefulDegradation` | ❌ Wave 0 |
| REQ-3.2 | 12K checks/sec throughput | bench | `go test -bench=BenchmarkRateLimit -benchmem ./internal/block/ratelimit/...` | ❌ Wave 0 |
| REQ-3.3 | Tier-based defaults from consumer metadata | unit | `go test -race ./internal/block/ratelimit/... -run TestTierDefaults` | ❌ Wave 0 |
| REQ-3.3 | Per-key override from RateLimitOverride JSONB | unit | `go test -race ./internal/block/ratelimit/... -run TestPerKeyOverride` | ❌ Wave 0 |
| REQ-3.4 | Circuit opens after threshold failures | unit | `go test -race ./internal/block/circuitbreaker/... -run TestCircuitOpens` | ❌ Wave 0 |
| REQ-3.4 | 503 returned when circuit is open | unit | `go test -race ./internal/block/circuitbreaker/... -run TestOpenReturns503` | ❌ Wave 0 |
| REQ-3.4 | Half-open allows test request, closes on success | unit | `go test -race ./internal/block/circuitbreaker/... -run TestHalfOpenTransition` | ❌ Wave 0 |
| REQ-3.5 | Retries on 502/503/504, not on 200 | unit | `go test -race ./internal/block/retry/... -run TestRetryableCodes` | ❌ Wave 0 |
| REQ-3.5 | POST/PATCH not retried by default | unit | `go test -race ./internal/block/retry/... -run TestNonIdempotentSkip` | ❌ Wave 0 |
| REQ-3.5 | Backoff intervals grow exponentially | unit | `go test -race ./internal/block/retry/... -run TestBackoffGrowth` | ❌ Wave 0 |
| REQ-3.5 | Retry budget prevents storm | unit | `go test -race ./internal/block/retry/... -run TestRetryBudget` | ❌ Wave 0 |
| REQ-3.6 | Context DeadlineExceeded returns 504 | unit | `go test -race ./internal/block/timeout/... -run TestTimeoutReturns504` | ❌ Wave 0 |
| REQ-3.6 | Per-route override respected | unit | `go test -race ./internal/block/timeout/... -run TestPerRouteTimeout` | ❌ Wave 0 |

### Sampling Rate
- **Per task commit:** `go test -race -short ./internal/block/...`
- **Per wave merge:** `make test`
- **Phase gate:** `make test && make test-integration && make lint` green before `/gsd:verify-work`

### Wave 0 Gaps
- [ ] `internal/block/ratelimit/block_test.go` — covers REQ-3.1, REQ-3.3
- [ ] `internal/block/ratelimit/store_test.go` — covers REQ-3.2 (integration)
- [ ] `internal/block/ratelimit/limiter.go` — sharded local store
- [ ] `internal/block/circuitbreaker/block_test.go` — covers REQ-3.4
- [ ] `internal/block/retry/block_test.go` — covers REQ-3.5
- [ ] `internal/block/timeout/block_test.go` — covers REQ-3.6
- [ ] `internal/config/migrations/004_create_rate_limit_counters.up.sql`
- [ ] `internal/config/migrations/004_create_rate_limit_counters.down.sql`
- [ ] `go get github.com/sony/gobreaker/v2@v2.3.0` — add to go.mod
- [ ] Verify/extend `domain.ProblemError` with `ExtraHeaders` field (or alternative for 429 headers)
- [ ] Determine BlockChain wrapping direction before ordering tasks

---

## Sources

### Primary (HIGH confidence)
- `pkg.go.dev/golang.org/x/time/rate` — Limiter API, Allow/Reserve/Wait methods, thread safety confirmation
- `pkg.go.dev/github.com/sony/gobreaker/v2` — v2 generics API, Settings struct, state machine
- `pkg.go.dev/github.com/cenkalti/backoff/v4` — ExponentialBackOff, WithMaxRetries, options pattern
- Project source: `internal/block/auth/context.go` — consumer context accessors (auth.GetConsumer)
- Project source: `internal/domain/consumer.go` — Consumer.Metadata, APIKey.RateLimitOverride JSONB fields
- Project source: `internal/gateway/server.go` — RouteConfigDetail structure, BlockChain usage
- Project source: `CLAUDE.md` — TDD requirement, CGO_ENABLED=0, function size limits
- Project source: `.claude/rules/concurrency.md` — sharded map requirement, no sync.Map, crypto/rand
- Project source: `.claude/rules/security.md` — fail-closed requirement, XFF trust rules
- Project source: `.claude/rules/database.md` — UNLOGGED tables, pgx/v5 direct, 5s query timeout

### Secondary (MEDIUM confidence)
- `neon.com/guides/rate-limiting` — PostgreSQL sliding window upsert patterns, advisory lock alternative
- `github.com/sony/gobreaker` search results — v2 confirmed at `github.com/sony/gobreaker/v2`, published Oct 2025

### Tertiary (LOW confidence)
- WebSearch: sharded map pattern for per-consumer limiters — consistent with concurrency.md rules, pattern is well-established
- WebSearch: retry budget concept — standard industry pattern (Envoy, Istio), needs project-specific implementation

---

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — all libraries confirmed via pkg.go.dev with current versions
- Architecture: HIGH — derived from existing project patterns (auth blocks, server.go) + locked CONTEXT.md decisions
- Pitfalls: HIGH for code-level pitfalls (Reserve/Cancel, sync.Map prohibition) — derived from concurrency.md rules and library docs; MEDIUM for Postgres race condition pattern (standard SQL knowledge, not project-specific test)

**Research date:** 2026-03-21
**Valid until:** 2026-04-21 (stable libraries; gobreaker/v2 published Oct 2025 is recent but stable)
