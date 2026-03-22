# Pitfalls Research

**Domain:** API gateway platform — adding real-time analytics, workflow automation, API testing to existing Go + PostgreSQL system
**Researched:** 2026-03-22
**Confidence:** HIGH (architecture-specific), MEDIUM (workflow automation patterns)

---

## Critical Pitfalls

### Pitfall 1: PostgreSQL LISTEN/NOTIFY Does Not Fan-Out to Dashboard Clients

**What goes wrong:**
The project already uses a dedicated `pgx.Conn` for LISTEN/NOTIFY to push config changes to the data plane. When adding real-time analytics dashboards (live traffic, SSE streams to browser), developers replicate this pattern — one LISTEN connection per dashboard client. At 200+ concurrent dashboard users this exhausts the Postgres connection limit. Transaction pooling (PgBouncer) is incompatible with LISTEN/NOTIFY entirely, so the pattern cannot be saved with pooling.

**Why it happens:**
The existing LISTEN/NOTIFY code works fine for the single-consumer data plane case. It feels natural to extend it to multiple consumers. The failure mode only appears at scale, not in development.

**How to avoid:**
Use a single LISTEN goroutine that fans out to an in-memory broker (a simple map of `chan []byte` per subscriber, protected by `sync.RWMutex`). The broker receives the Postgres notification once and multicasts to all registered SSE connections. Never give dashboard clients direct Postgres connections for live streaming.

```go
type Broker struct {
    mu          sync.RWMutex
    subscribers map[string]chan []byte
}

func (b *Broker) Subscribe(id string) <-chan []byte {
    ch := make(chan []byte, 64)
    b.mu.Lock()
    b.subscribers[id] = ch
    b.mu.Unlock()
    return ch
}

func (b *Broker) Publish(payload []byte) {
    b.mu.RLock()
    defer b.mu.RUnlock()
    for _, ch := range b.subscribers {
        select {
        case ch <- payload:
        default: // subscriber is slow — drop rather than block
        }
    }
}
```

**Warning signs:**
- `max_connections` errors appearing under dashboard load tests
- Postgres connection count climbing linearly with active dashboard sessions
- LISTEN/NOTIFY delivery delays >1s under concurrent load

**Phase to address:** Real-time analytics phase — must be the first architectural decision before any SSE endpoint is written.

---

### Pitfall 2: Goroutine Leak on SSE Client Disconnect

**What goes wrong:**
Each SSE connection spawns a goroutine to push events. When the browser tab closes or a network drop occurs, `ctx.Done()` may not fire immediately — the TCP FIN may not reach the server for seconds or minutes (especially behind proxies/load balancers). The goroutine sits alive, holding a channel slot in the broker, indefinitely. At scale, this becomes an OOM failure.

**Why it happens:**
Relying solely on `context.Done()` is insufficient. Abrupt client disconnects (network failure, browser crash, NAT timeout) do not always deliver a clean TCP close. The bug is invisible in local development where disconnect is always clean.

**How to avoid:**
Combine context cancellation with write-error detection. After every `fmt.Fprintf` to the response writer, check the error. Also implement heartbeat pings every 15s — a write failure on the ping is the reliable signal that the client is gone.

```go
func sseHandler(w http.ResponseWriter, r *http.Request, ch <-chan []byte) {
    w.Header().Set("Content-Type", "text/event-stream")
    w.Header().Set("Cache-Control", "no-cache")
    w.Header().Set("X-Accel-Buffering", "no") // disable nginx buffering

    flusher, ok := w.(http.Flusher)
    if !ok {
        http.Error(w, "streaming unsupported", http.StatusInternalServerError)
        return
    }

    ticker := time.NewTicker(15 * time.Second)
    defer ticker.Stop()

    for {
        select {
        case <-r.Context().Done():
            return
        case payload := <-ch:
            if _, err := fmt.Fprintf(w, "data: %s\n\n", payload); err != nil {
                return // client gone
            }
            flusher.Flush()
        case <-ticker.C:
            if _, err := fmt.Fprintf(w, ": ping\n\n"); err != nil {
                return // client gone on heartbeat
            }
            flusher.Flush()
        }
    }
}
```

**Warning signs:**
- Goroutine count climbing in `/debug/pprof/goroutine` that never decreases
- Memory growth correlated with SSE disconnects (client refresh cycles)
- Broker subscriber map growing unboundedly

**Phase to address:** Real-time analytics phase — write the goroutine lifecycle and heartbeat pattern before any SSE endpoint ships.

---

### Pitfall 3: Nginx Buffering Silently Breaking SSE

**What goes wrong:**
Nginx (or any reverse proxy) buffers the response body by default. SSE events accumulate in the proxy buffer and are flushed in a burst seconds later rather than in real time. The server code works perfectly; the bug appears only in production behind the proxy. Developers waste hours debugging the Go side.

**Why it happens:**
`proxy_buffering on` is the Nginx default. SSE requires `proxy_buffering off` and `X-Accel-Buffering: no` header. This is not documented in most SSE tutorials.

**How to avoid:**
Set `X-Accel-Buffering: no` in every SSE response handler (Go side) AND configure the Nginx upstream block with `proxy_buffering off`. Both are required — the header alone is insufficient if the Nginx config overrides it.

Required Nginx snippet:
```nginx
location /api/v1/stream/ {
    proxy_pass http://backend;
    proxy_buffering off;
    proxy_cache off;
    proxy_read_timeout 3600s;  # SSE connections are long-lived
    proxy_send_timeout 3600s;
    chunked_transfer_encoding on;
}
```

**Warning signs:**
- SSE works in local dev, breaks behind proxy
- Events arrive in batches not in real time
- `curl -N http://localhost:8080/stream` works but browser EventSource lags

**Phase to address:** Real-time analytics phase — infrastructure configuration must be part of the acceptance criteria, not an afterthought.

---

### Pitfall 4: Analytics Write Amplification on the Hot Path

**What goes wrong:**
Every gateway request writes an analytics event synchronously before returning the response. At 1,000 req/s across all tenants, this turns into 1,000 synchronous `INSERT`s/second into Postgres. The analytics write becomes the latency bottleneck for actual API traffic — analytics instrumentation slows down the production gateway.

**Why it happens:**
The data plane Block interface calls `OnRequest` and `OnResponse` synchronously. Developers add the analytics write directly in `OnResponse` because it feels like the right place. This works in development at low concurrency and fails gradually in production.

**How to avoid:**
Write analytics events to an in-memory ring buffer (bounded channel) and drain asynchronously in a background goroutine with micro-batched inserts. Use `COPY` protocol or `pgx` batch inserts rather than individual `INSERT` statements. Use UNLOGGED tables for raw analytics events (no WAL overhead, acceptable on crash — data is reconstructable from next request).

```go
type AnalyticsWriter struct {
    queue chan AnalyticsEvent // buffered: 8192
}

func (a *AnalyticsWriter) Record(e AnalyticsEvent) {
    select {
    case a.queue <- e:
    default:
        // queue full — drop and increment a counter; never block the hot path
        analyticsDropped.Add(1)
    }
}

// Background goroutine: batch flush every 500ms or 256 events
func (a *AnalyticsWriter) flush(ctx context.Context) {
    batch := make([]AnalyticsEvent, 0, 256)
    ticker := time.NewTicker(500 * time.Millisecond)
    defer ticker.Stop()
    for {
        select {
        case e := <-a.queue:
            batch = append(batch, e)
            if len(batch) >= 256 {
                a.writeBatch(ctx, batch)
                batch = batch[:0]
            }
        case <-ticker.C:
            if len(batch) > 0 {
                a.writeBatch(ctx, batch)
                batch = batch[:0]
            }
        case <-ctx.Done():
            a.writeBatch(ctx, batch) // flush remainder on shutdown
            return
        }
    }
}
```

**Warning signs:**
- p99 gateway latency increases after analytics code is merged
- Postgres `INSERT` query latency appearing in slow query log
- Gateway throughput inversely correlated with analytics volume

**Phase to address:** Real-time analytics phase — the async write pattern must be established before the analytics Block is written.

---

### Pitfall 5: Time-Series Queries Scanning Full Table at Tenant Scale

**What goes wrong:**
Analytics queries like "traffic for org X over last 7 days" work fast when the `request_logs` table has 10K rows. They collapse when it has 500M rows. The `WHERE org_id = $1 AND created_at > NOW() - interval '7 days'` query scans billions of rows for large tenants even with individual column indexes.

**Why it happens:**
Developers test against dev databases with small data. The composite index needed is `(org_id, created_at DESC)` — not separate indexes on each column. And even with the correct index, unbounded growth of the table eventually outpaces index efficiency.

**How to avoid:**
1. Composite index: `CREATE INDEX CONCURRENTLY idx_request_logs_org_time ON request_logs (org_id, created_at DESC)`. Add this in the migration that creates the table, not after.
2. Partition the table by time range (monthly `RANGE` partitioning on `created_at`). Drop old partitions rather than `DELETE` (partition drop is O(1)).
3. Pre-aggregate into a `request_metrics_1min` rollup table. Raw logs are for drill-down; dashboards hit rollups.
4. Set a 90-day retention policy with a scheduled cleanup job — analytics data that users never look at still pays query overhead.

**Warning signs:**
- Dashboard "last 7 days" queries taking >5s for large tenants
- `EXPLAIN ANALYZE` showing `Seq Scan` on `request_logs`
- Table size growing unboundedly (`pg_total_relation_size`)

**Phase to address:** Real-time analytics phase — partitioning and rollup table schema must be in the initial migration. Retrofitting partitioning on a live table with 500M rows is a multi-day operation.

---

### Pitfall 6: Workflow Rules That Trigger Themselves (Infinite Loop)

**What goes wrong:**
A workflow rule like "when error rate > 5%, block the route" fires. The block action causes some internal health check to emit another error event, which re-triggers the rule, which fires the block action again. In a multi-tenant system this creates a cascade that saturates the rule evaluation queue and blocks rule processing for all tenants.

**Why it happens:**
Rule condition evaluation and rule effect execution share the same event pipeline. There is no guard against an action generating an event that satisfies the same rule's condition.

**How to avoid:**
1. Tag every event with its origin: `source: "rule-engine"`. Rules must explicitly opt in to processing rule-engine-sourced events — the default is to ignore them.
2. Enforce a rule execution depth counter per request chain. If depth > 3, log and abort.
3. At rule creation time, statically validate that the rule's action cannot produce an event matching the rule's own trigger condition (simple topological check, not full cycle detection, which is NP-hard for general graphs).
4. Rate-limit rule firing: each rule can fire at most N times per minute per tenant. Excess firings are logged but not executed.

**Warning signs:**
- Rule evaluation queue depth growing without bound
- Same rule ID appearing repeatedly in audit log within seconds
- CPU spike on the control plane correlated with rule saves

**Phase to address:** Workflow automation phase — the event origin tagging and firing rate limit must be in the initial rules engine design. Adding them after a production loop incident is painful.

---

### Pitfall 7: RLS Policy Bypassed by Aggregate Queries in Analytics

**What goes wrong:**
`SELECT COUNT(*) FROM request_logs` with RLS enabled checks row visibility for every row in the table — even for an org with 100K rows this is slow. Worse: if a developer writes a raw SQL aggregate that joins across tables and one table lacks RLS, cross-tenant data leaks in the join result even though individual tables are protected.

**Why it happens:**
RLS policies are attached per-table. A join query that touches table A (has RLS) and table B (missing RLS) returns A's filtered rows joined against B's full rows. The RLS on A does not protect data leaking through B.

**How to avoid:**
1. Enable RLS on every table in the analytics schema — not just the primary `request_logs` table. Use a schema-level policy enforcement checklist as part of migration review.
2. For aggregate queries on large tables, use pre-aggregated rollup tables that contain only `(org_id, metric, value, window)` — RLS on a small rollup table is fast.
3. Add an integration test that creates two tenant orgs, seeds data for both, and asserts that queries run as tenant A return zero rows from tenant B. Run this test against every new analytics query.

**Warning signs:**
- `EXPLAIN ANALYZE` showing `Seq Scan` with filter on `org_id` (index not used for RLS check)
- New tables added in migrations without RLS policies
- Analytics API returning counts that exceed the calling tenant's own data volume

**Phase to address:** Real-time analytics phase — the RLS enforcement checklist and cross-tenant isolation test must be part of the analytics schema definition.

---

### Pitfall 8: Synthetic Monitor Probes Polluting Production Tenant Data

**What goes wrong:**
The API testing suite runs uptime checks every 60s against customer-facing endpoints. Each probe creates a request log entry. After 30 days, 30% of a tenant's "traffic" in their analytics dashboard is probe traffic. Customers report incorrect RPS numbers and false anomaly alerts triggered by probe patterns (perfectly regular 60s intervals look anomalous).

**Why it happens:**
Synthetic probes are indistinguishable from real traffic at the data plane level. Nobody adds probe-tagging until a customer complains.

**How to avoid:**
1. All synthetic probe requests carry a header: `X-Apiloom-Probe: synthetic`. The data plane analytics Block reads this header and tags the event `is_synthetic: true`.
2. All analytics queries exclude synthetic events by default (`WHERE is_synthetic = false`). Add a UI toggle "include synthetic traffic" for debugging.
3. Probes run under a dedicated `system` tenant org (not the customer's org) so they never appear in tenant analytics regardless of filtering.

**Warning signs:**
- Customer traffic charts showing perfectly regular sawtooth patterns
- Anomaly detection firing on consistent 60s intervals
- Tenant request counts growing even when tenant has no activity

**Phase to address:** API testing suite phase — the `is_synthetic` flag and probe org isolation must be designed before the first synthetic check runs in production.

---

### Pitfall 9: Contract Test Assertions Too Strict, Becoming Maintenance Burden

**What goes wrong:**
Contract tests are written to assert the exact response body structure including optional fields, field ordering, and metadata fields that change frequently (e.g., `updated_at` timestamps, internal IDs). Every backend refactor breaks dozens of contract tests, and developers start ignoring or skipping them.

**Why it happens:**
Contract tests written without a clear policy on what constitutes a "breaking change" naturally drift toward asserting everything they can see. Full response body assertions feel more thorough.

**How to avoid:**
Apply the Postel principle: assert the minimum the consumer actually uses. For Apiloom's API testing suite:
1. Assert required fields exist and have correct types, not exact values.
2. Assert status codes and error structures (RFC 7807 format).
3. Do NOT assert field ordering, timestamps, generated IDs, or server-computed metadata.
4. Use JSON Schema validation rather than exact equality checks.

Keep contract tests in the provider repository (not a separate contract repo). Run them in CI on every PR that touches the OpenAPI spec.

**Warning signs:**
- Contract test failures with zero functional impact
- Developers adding `except: [updated_at, id]` to every assertion
- CI contract tests frequently skipped with "flaky" label

**Phase to address:** API testing suite phase — define the assertion policy before writing the first contract test, not after 50 tests exist.

---

### Pitfall 10: CGO Dependency Creeping Into Analytics or Rules Engine

**What goes wrong:**
A developer adds a dependency for the analytics pipeline — perhaps a SIMD-accelerated JSON parser, a regex engine, or a time-zone library that uses C bindings. `CGO_ENABLED=0` silently succeeds on a Mac (where the C library is available) and fails in the Docker multi-stage build or Kubernetes deployment. The binary silently falls back to a stub or panics at runtime.

**Why it happens:**
`CGO_ENABLED=0` constraint is documented in CLAUDE.md but easy to forget when pulling in a new analytics library. The problem does not surface until the Docker build or deployment.

**How to avoid:**
1. Run `CGO_ENABLED=0 go build ./...` as a mandatory CI step (it already is per CLAUDE.md — keep it).
2. Add `CGO_ENABLED=0 go build ./cmd/gateway/... ./cmd/controlplane/...` explicitly in the Makefile's `build` target.
3. When evaluating new libraries for analytics or rules engine, check for CGO with: `go list -f '{{.CgoFiles}}' [package]`. Any non-empty result is a red flag.
4. Use `govulncheck` and `gomod tidy` — CGO deps often show up as transitive dependencies.

**Warning signs:**
- `import "C"` anywhere in the dependency tree of new analytics packages
- `go build` succeeding locally but failing in CI Docker build
- `runtime.GOOS` or `runtime.GOARCH` checks in library code (often wraps CGO)

**Phase to address:** All three new capability phases — add a CGO dependency check as part of the PR template for any new `go.mod` changes.

---

## Technical Debt Patterns

| Shortcut | Immediate Benefit | Long-term Cost | When Acceptable |
|----------|-------------------|----------------|-----------------|
| Mock analytics data in dashboard | Ship UI faster | Real data reveals schema/query bugs late | Never — wire real data immediately |
| One LISTEN/NOTIFY per SSE client | Simpler code | Postgres connection exhaustion | Never — use in-memory broker from day one |
| Synchronous analytics write in hot path | No async complexity | Gateway latency degrades under load | Never — async write is required |
| No time partitioning on request_logs | Simpler schema | Cannot partition retroactively at scale | MVP only if <10M rows/month expected |
| Single global rules evaluation queue | Simple implementation | One runaway tenant starves all others | Never in multi-tenant context |
| Synthetic probes in customer tenant | Simpler setup | Corrupts customer analytics | Never |
| Polling instead of SSE for dashboard | Avoids SSE complexity | 10x more Postgres query load | Only for low-frequency metrics (>30s intervals) |

---

## Integration Gotchas

| Integration | Common Mistake | Correct Approach |
|-------------|----------------|------------------|
| Postgres LISTEN/NOTIFY + SSE dashboard | One dedicated conn per client | Single listener goroutine, in-memory fan-out |
| Nginx + SSE | Default proxy buffering | `proxy_buffering off` + `X-Accel-Buffering: no` header |
| RLS + analytics aggregates | Missing RLS on rollup tables | Apply RLS to every table in analytics schema |
| OpenFGA + workflow rules | Checking permissions inside the hot rule evaluation loop | Pre-authorize rule creation; cache authz decisions with short TTL |
| OTel + analytics | Double-counting gateway metrics and analytics metrics | Analytics Block reads from its own async buffer; OTel reads from span data — separate paths |
| Zitadel + synthetic probes | Probes authenticating as real users | Dedicated service account for probes; filter by `sub` claim |
| pgx batch + UNLOGGED tables | Falling back to row-by-row INSERT on error | Wrap batch in explicit `COPY` with error handler; never silent fallback |

---

## Performance Traps

| Trap | Symptoms | Prevention | When It Breaks |
|------|----------|------------|----------------|
| Full table scan on `request_logs` | Dashboard "7 days" query >5s | Composite index `(org_id, created_at DESC)` + partitioning | >50M rows (~3 months for active tenant) |
| RLS `COUNT(*)` on large table | Admin tenant overview page slow | Pre-aggregated rollup table for counts | >1M rows per tenant |
| Unbounded SSE goroutines | Memory growth, eventual OOM | Heartbeat + write-error eviction | >500 concurrent dashboard users |
| Rule evaluation hot loop | CPU spike, queue backup | Per-tenant rule concurrency limit, origin tagging | >1 rule per tenant firing >10x/min |
| Synchronous analytics INSERT | Gateway p99 latency spike | Async ring buffer, batched writes | >200 req/s through gateway |
| Polling-based uptime checks vs SSE | N×M Postgres queries where N=checks, M=tenants | Schedule-driven goroutine with result push via broker | >100 monitored endpoints |
| No data retention policy | Storage exhaustion, query slowdown | 90-day rollup + delete policy, partition drop | After 6 months in production |

---

## Security Mistakes

| Mistake | Risk | Prevention |
|---------|------|------------|
| SSE endpoint without auth check | Any user can subscribe to any tenant's live stream | Verify org_id claim from JWT before registering subscriber; broker keyed by org_id |
| Workflow rule action executes HTTP call to user-supplied URL | SSRF — internal service calls, metadata endpoint exposure | Apply same SSRF blocklist as upstream URL validation (RFC 1918 ranges) |
| Synthetic probe credentials stored in tenant config | Credential exfiltration if tenant config is leaked | Probes use system-level service accounts; credentials stored in control plane secrets, not tenant records |
| Analytics event payload includes request body | PII/secret exposure in logs | Analytics Block records only headers subset (stripped), status code, latency, size — never body content |
| Rules engine eval using `reflect` or `eval` on user input | Remote code execution | Use a sandboxed expression evaluator (e.g., `expr-lang/expr`) with allowlisted functions only |
| Contract test runner with prod credentials | Accidental data modification in prod | Dedicated test tenant + read-only scoped API keys for contract tests; never use admin keys |

---

## UX Pitfalls

| Pitfall | User Impact | Better Approach |
|---------|-------------|-----------------|
| Real-time dashboard updates every tick (100ms) | React re-render storm, browser CPU spike | Debounce UI updates to 1s; buffer events in client state before render |
| Analytics date range default "last 7 days" with no tenant data | Empty dashboard on first login — looks broken | Default to "last 24 hours" with synthetic/demo data visible for new tenants |
| Workflow rule test mode missing | User creates rule, breaks production to test it | Rule dry-run mode: evaluate rule against recent historical events, show what would have triggered — no side effects |
| API test results stored per-run only | Cannot see test history or trend | Store last 90 days of synthetic check results; show uptime % and p95 latency trend chart |
| Live SSE disconnect not surfaced to user | Dashboard shows stale data silently | Show "Live" indicator; turn red on disconnect, reconnect automatically with exponential backoff |
| Anomaly threshold same for all tenants | High-traffic tenants always trigger, low-traffic tenants never do | Tenant-relative anomaly detection (% deviation from own baseline, not absolute threshold) |

---

## "Looks Done But Isn't" Checklist

- [ ] **Real-time analytics:** Verify SSE disconnects evict broker subscriber within 30s — check goroutine count via pprof before and after disconnect stress test
- [ ] **Analytics data isolation:** Run cross-tenant query test (seed org A and org B, query as org A, assert org B data is absent) — must be automated, not manual
- [ ] **Workflow rules:** Trigger a rule that produces an event matching its own condition — verify depth limiter fires and logs, does not loop
- [ ] **Synthetic monitoring:** Confirm probe traffic is absent from tenant analytics dashboard and from anomaly detection input — verify `is_synthetic` filter is applied
- [ ] **Contract tests:** Verify tests catch an intentional breaking change (remove a required field from API response) — tests should fail
- [ ] **Nginx SSE:** Deploy behind Nginx in staging and verify events arrive in real time (not in bursts) — use `curl -N` with timestamps
- [ ] **CGO constraint:** Run `CGO_ENABLED=0 go build ./...` in CI and confirm it passes — confirm new analytics deps have no CGO
- [ ] **Analytics write latency:** Run `make bench` with analytics Block enabled; verify p99 overhead <1ms on the proxy handler benchmark
- [ ] **Time-series partitioning:** Confirm `request_logs` migration includes partitioning DDL and composite index — check with `\d+ request_logs` in psql

---

## Recovery Strategies

| Pitfall | Recovery Cost | Recovery Steps |
|---------|---------------|----------------|
| Goroutine leak at SSE scale | MEDIUM | Deploy goroutine-eviction fix; restart gateway (goroutines don't drain, must restart); add pprof monitoring alert |
| Full table scan at scale | HIGH | Add index `CONCURRENTLY` (non-blocking but slow on 500M rows); create rollup table and backfill; update queries to hit rollup |
| Workflow infinite loop in production | MEDIUM | Kill the rule (soft-delete, not hard-delete); drain the evaluation queue; deploy depth limiter fix; restore rule with fix |
| Probe data corrupting tenant analytics | MEDIUM | Add `is_synthetic` column backfill (UPDATE with probe request IDs from audit log); rebuild rollup tables; deploy filter |
| CGO dep in production binary | HIGH | Pin to known-good version of dep; rebuild with CGO_ENABLED=0; if dep is essential, find pure-Go alternative (usually exists) |
| RLS bypass leaking cross-tenant data | CRITICAL | Immediate: restrict the leaking query endpoint; Audit: identify affected tenants and rows; Fix: add RLS policy, add isolation test; Notify: affected customers per GDPR obligation |

---

## Pitfall-to-Phase Mapping

| Pitfall | Prevention Phase | Verification |
|---------|------------------|--------------|
| LISTEN/NOTIFY fan-out exhaustion | Real-time analytics — Phase 1, task 1 | Load test with 200 concurrent SSE clients; Postgres `max_connections` stays below 50% |
| SSE goroutine leak | Real-time analytics — Phase 1, task 1 | Disconnect 100 clients; pprof goroutine count returns to baseline within 60s |
| Nginx SSE buffering | Real-time analytics — Phase 1 infrastructure | `curl -N` in staging shows per-event timing, not bursts |
| Analytics write amplification | Real-time analytics — Phase 1, Block implementation | Benchmark: proxy handler p99 within 1ms of baseline without analytics Block |
| Time-series table scan | Real-time analytics — Phase 1 schema migration | `EXPLAIN ANALYZE` shows index scan on `request_logs` for 7-day tenant query |
| Workflow infinite loop | Workflow automation — Phase 2, rules engine | Create self-triggering rule; verify depth limiter log entry, no cascade |
| RLS bypass in analytics | Real-time analytics — Phase 1 | Cross-tenant isolation test passes in CI |
| Synthetic probe data pollution | API testing suite — Phase 3, data model | Zero synthetic rows in tenant analytics after 24h of probe operation |
| Contract tests too strict | API testing suite — Phase 3, test framework setup | Intentional breaking change caught; non-breaking field rename does not break tests |
| CGO creep | All three phases — CI enforcement | `CGO_ENABLED=0 go build ./...` runs in CI on every PR |

---

## Sources

- [Postgres LISTEN/NOTIFY does not scale — recall.ai](https://www.recall.ai/blog/postgres-listen-notify-does-not-scale)
- [Scaling Postgres LISTEN/NOTIFY — PgDog](https://pgdog.dev/blog/scaling-postgres-listen-notify)
- [PgBouncer Feature Issue: Listen/Notify Support with Transaction Pooling](https://github.com/pgbouncer/pgbouncer/issues/655)
- [Goroutine Leak in Abacus SSE Implementation (CVE)](https://github.com/JasonLovesDoggo/abacus/security/advisories/GHSA-vh64-54px-qgf8)
- [How to Detect Client Disconnection in EventSource (Golang)](https://www.codegenes.net/blog/eventsource-golang-how-to-detect-client-disconnection/)
- [NGINX Optimization for Server-Sent Events — DigitalOcean](https://www.digitalocean.com/community/questions/nginx-optimization-for-server-sent-events-sse)
- [Real-Time Analytics in Postgres: Why It's Hard — Timescale](https://medium.com/timescale/real-time-analytics-in-postgres-why-its-hard-and-how-to-solve-it-bd28fa7314c7)
- [Designing High-Performance Time Series Tables on RDS PostgreSQL — AWS](https://aws.amazon.com/blogs/database/designing-high-performance-time-series-data-tables-on-amazon-rds-for-postgresql/)
- [PostgreSQL RLS in Go: Architecting Secure Multi-tenancy](https://dev.to/__8fa66572/postgresql-rls-in-go-architecting-secure-multi-tenancy-4ifm)
- [Common Pitfalls in Event-Driven Architectures — Medium/Insider](https://medium.com/insiderengineering/common-pitfalls-in-event-driven-architectures-de84ad8f7f25)
- [API Monitoring: A False Sense of Security — Nordic APIs](https://nordicapis.com/api-monitoring-a-false-sense-of-security/)
- [Avoid Integration Testing Against Shared Environments — Medium](https://medium.com/@ievgen.degtiarenko/avoid-integration-testing-against-shared-environments-5b04de9d933c)

---
*Pitfalls research for: API gateway platform — real-time analytics, workflow automation, API testing addition*
*Researched: 2026-03-22*
