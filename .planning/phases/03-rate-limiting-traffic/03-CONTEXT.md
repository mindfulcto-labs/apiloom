# Phase 3: Rate Limiting & Traffic Management - Context

**Gathered:** 2026-03-21
**Status:** Ready for planning
**Source:** PRD Express Path (PRD.md)

<domain>
## Phase Boundary

Phase 3 delivers rate limiting (local and distributed), circuit breaker, retry with backoff, and per-route timeout blocks. These are traffic management primitives that protect upstream services and enforce fair usage. All implemented as Blocks using the Block interface from Phase 1. Rate limiting uses consumer identity from Phase 2 auth blocks.

**What ships:** Local token bucket rate limiter, distributed Postgres-backed sliding window rate limiter, per-consumer rate limit tiers, circuit breaker (3-state), retry with exponential backoff + jitter, and per-route timeout configuration.

**What does NOT ship:** Metering/billing integration (Phase 3+), token-level AI budgets (Phase 4), advanced governance (Phase 3+).
</domain>

<decisions>
## Implementation Decisions

### Local Rate Limiting (REQ-3.1) [P0]
- Token bucket algorithm with configurable rate and burst size
- Per-consumer limits (identified by consumer from auth context, or IP fallback)
- Per-route limits
- Returns 429 with Retry-After header
- Rate limit headers: X-RateLimit-Limit, X-RateLimit-Remaining, X-RateLimit-Reset
- In-memory state (fast, per-gateway-node)
- Use golang.org/x/time/rate (standard token bucket)

### Distributed Rate Limiting (REQ-3.2) [P0]
- Sliding window counter in Postgres UNLOGGED tables (skip WAL, acceptable data loss)
- Consistent across all data plane nodes (within 5-10% accuracy)
- Local caching with periodic Postgres sync (configurable interval)
- Target: 12,000+ rate limit checks/second per Postgres instance
- Graceful degradation: fall back to local rate limiting if Postgres unreachable
- Fail-closed per security.md: if rate limiter can't check, deny (429)

### Per-Consumer Rate Limits (REQ-3.3) [P1]
- Rate limit overrides per consumer/API key
- Tier-based defaults via consumer metadata (plan: free|growth|enterprise)
- Tier config in route ExtraConfig
- Per-consumer overrides in consumer metadata JSONB

### Circuit Breaker (REQ-3.4) [P1]
- Three states: closed (normal), open (blocking), half-open (testing)
- Configurable error threshold (e.g., 50% errors in 10-second sliding window)
- Configurable open duration before half-open transition
- Returns 503 Service Unavailable when open
- Per-upstream-service state
- State observable via health endpoint and metrics
- Use sony/gobreaker or hand-roll with atomic state

### Retry with Backoff (REQ-3.5) [P1]
- Max retries configurable (default: 3)
- Exponential backoff with jitter (crypto/rand per concurrency.md)
- Retryable status codes: 502, 503, 504 (configurable)
- Retry budget: max % of requests that can be retries (prevent storms)
- Non-idempotent methods (POST, PATCH) NOT retried by default
- Integrates with circuit breaker (don't retry if circuit is open)

### Request Timeout (REQ-3.6) [P0]
- Global default: 30 seconds
- Per-route override via ExtraConfig
- AI/LLM routes: 120 seconds default for streaming
- Returns 504 Gateway Timeout
- Implemented via context.WithTimeout in proxy handler

### Claude's Discretion
- Token bucket library choice (x/time/rate vs hand-rolled)
- Circuit breaker library (sony/gobreaker vs custom)
- Sliding window SQL query optimization
- UNLOGGED table schema for rate limit counters
- Sync interval default for distributed rate limiting
- How retry integrates with the proxy pipeline
</decisions>

<specifics>
## Specific Ideas

### Rate Limit Migration
```sql
-- 004: rate limit counters (UNLOGGED for performance)
CREATE UNLOGGED TABLE rate_limit_counters (
    key TEXT NOT NULL,
    window_start TIMESTAMPTZ NOT NULL,
    count BIGINT DEFAULT 0,
    PRIMARY KEY (key, window_start)
);
CREATE INDEX idx_rate_limit_key ON rate_limit_counters (key);
```

### Block Chain Order (updated)
1. SizeLimit (cheapest check)
2. CORS (preflight before auth)
3. JWT / APIKey (authenticate)
4. RateLimit (uses consumer identity) <-- NEW
5. Timeout (wraps proxy call) <-- NEW
6. CircuitBreaker (wraps upstream call) <-- NEW
7. Retry (wraps upstream call) <-- NEW

### Rate Limit Key Construction
- Per-consumer: `consumer:{consumer_id}:route:{route_id}`
- Per-IP: `ip:{client_ip}:route:{route_id}`
- Global per-route: `route:{route_id}`
</specifics>

<deferred>
## Deferred Ideas
- Token budgets for AI (Phase 4 — separate from request rate limiting)
- OpenMeter integration for metering/billing (Phase 3+)
- Rate limit configuration via REST API/CLI (Phase 6)
- Rate limit analytics/dashboards (Phase 5)
</deferred>

---

*Phase: 03-rate-limiting-traffic*
*Context gathered: 2026-03-21 via PRD Express Path*
