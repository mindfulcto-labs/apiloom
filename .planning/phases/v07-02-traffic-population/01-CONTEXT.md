# Phase Context: v07-02 Traffic-Based Population

**Phase:** v07-02 — Traffic-Based Population
**Milestone:** v0.7.0 — The Intelligent API Operating System
**Status:** Ready to plan
**Depends on:** v07-01-ontology-core (AGEStore, GraphWriter interface, domain types)

---

## What We Are Building

The traffic observation pipeline that feeds the ontology graph. Every HTTP request
through the data plane becomes a source of intelligence: schema fingerprints, consumer
behavior patterns, service dependency edges, and confidence scores that decay when
traffic stops confirming them.

This is **async intelligence collection** — zero latency impact on the request hot path.
All heavy computation runs off-path via buffered channels and background workers.

---

## Requirements Scope

| ID | Requirement | Approach |
|----|-------------|----------|
| ONT-04 | Auto-populate from traffic in 1-minute windows | TraceCollector block + WindowAggregator |
| ONT-05 | Schema fingerprints (SHA-256) per endpoint, detect drift | SchemaFingerprintBlock + drift table |
| ONT-06 | Consumer behavioral profiles (endpoint frequency, time patterns) | BehaviorAggregator writes to consumer_profiles table |
| ONT-07 | Relationship observations (source→destination, call count, latency) | RelationshipObserver writes to relationships table |
| ONT-08 | Confidence scores decay over time without reinforcing observations | ConfidenceDecayer scheduled job |

---

## What Phase 1 Delivered (Already Exists)

From `internal/ontology/`:

- **`store.go`** — `GraphReader`, `GraphWriter`, `GraphAnalyzer`, `GraphStore` interfaces
- **`age_store.go`** — AGEStore: Apache AGE-backed implementation. `UpsertNode`, `UpsertEdge`, `DeleteNode`, `GetNode`, `GetNeighbors`, `ImpactAnalysis`, `DependencyGraph`
- **`populator.go`** — `TrafficPopulator`: reads from `relationships` table on a 1-min ticker, watermarks via UUID, calls `GraphWriter.UpsertEdge`. **Already skeleton — Phase 2 makes it real.**
- **`config_sync.go`** — `ConfigSync`: LISTEN/NOTIFY-based config-to-graph sync
- **`drift.go`** — `DriftDetector`: compares config vs traffic edges, emits `DriftItem`
- **`shadow.go`** — `ShadowDetector`: finds paths in traffic not in declared routes
- **`attribution.go`** — `AttributionEngine`: latency and cost attribution via graph + Prometheus

From `internal/domain/graph.go`:
- `NodeType`, `EdgeType` constants (route, consumer, team, agent, model, policy, plugin, gateway, environment, version)
- `GraphNode`, `GraphEdge` structs with `Confidence float64`
- `ImpactResult`, `DependencyResult` for traversal results

From `internal/gateway/`:
- `Block` interface: `Name() string`, `Middleware() proxy.Middleware`
- `BlockChain`: composes blocks into a single Lura middleware
- `Server`: HTTP server with configurable timeouts

From `internal/observability/`:
- `LoggingMiddleware`: captures method, path, status, latency_ms, consumer_id per request
- OTel tracing with `trace_id` extraction

**Critical:** `populator.go` already reads from a `relationships` table. Phase 2 must:
1. Create the `relationships` table (migration) if not yet created by Phase 1
2. Create the `schema_fingerprints`, `consumer_profiles`, and `request_traces` tables
3. Build the **TraceCollector block** that writes to `request_traces` off-path
4. Build the **WindowAggregator** that processes 1-min windows into `relationships` and `consumer_profiles`
5. Build the **SchemaFingerprintBlock** that computes and persists SHA-256 fingerprints
6. Build the **ConfidenceDecayer** scheduled job

---

## Architecture: The Traffic Observation Pipeline

```
Request → [Gateway Block Chain] → Response

              ↓ (async, buffered channel, no latency)

         TraceCollector Block
              ↓
         Buffered channel (cap 10,000)
              ↓
         TraceWriter goroutine (errgroup)
              ↓ bulk INSERT (100ms flush or 500 rows)
         request_traces table

              ↓ (every 60s)

         WindowAggregator (errgroup, 60s ticker)
              ├── reads request_traces WHERE processed=false
              ├── computes consumer_endpoint frequency counts
              ├── writes consumer_profiles (upsert)
              ├── discovers source→destination relationships
              ├── writes relationships (upsert with observation_count)
              └── marks rows processed=true
                        ↓
              TrafficPopulator (existing, Phase 1)
                        ↓ reads relationships, calls GraphWriter
              Apache AGE graph (nodes + edges with confidence)

SchemaFingerprintBlock (separate block, same chain):
         Request → hash body JSON keys → lookup fingerprint → detect drift
              ↓
         schema_fingerprints table (SHA-256, endpoint, org)

ConfidenceDecayer (errgroup, 6h ticker):
         UPDATE graph edges: confidence *= 0.9
         WHERE last_observed < NOW() - 24h
         AND source = 'traffic'
```

---

## Key Design Decisions

**Zero hot-path impact:** TraceCollector never blocks the proxy. Channel full → drop with counter metric. Never `select { case ch <- trace: default: droppedCounter.Add(1) }`.

**Bulk writes:** TraceWriter flushes every 100ms OR when buffer hits 500 rows — whichever comes first. Uses `pgx` COPY protocol for maximum throughput.

**Window processing:** WindowAggregator uses `processed` flag on `request_traces`. Single worker (not parallel) to avoid double-counting. Uses advisory lock to be safe in multi-instance deployment.

**Confidence decay formula:**
- Every 6 hours: multiply by 0.9 for edges not observed in 24h
- After ~15 days without observation: confidence drops below 0.05 (effectively removed from queries)
- Config-sourced edges (confidence=1.0) are exempt from decay

**Schema fingerprinting:** SHA-256 of sorted JSON key paths (not values). Only structure matters, not data. Detects: new fields added, fields removed, field type changes.

**Consumer profiles:** Tracks (consumer_id, org_id, route_id) → (request_count, last_seen, hourly_pattern[24]). Hour buckets for time-of-day patterns.

---

## Database Schema (New Tables)

```sql
-- Captures every request for 1-min window aggregation
CREATE TABLE request_traces (
    id          BIGSERIAL PRIMARY KEY,
    org_id      UUID NOT NULL,
    consumer_id UUID,
    route_id    UUID NOT NULL,
    method      TEXT NOT NULL,
    path        TEXT NOT NULL,
    status      INT NOT NULL,
    latency_ms  FLOAT NOT NULL,
    backend_id  UUID,
    traced_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed   BOOLEAN NOT NULL DEFAULT FALSE
);
CREATE INDEX ON request_traces (org_id, processed, traced_at);

-- Schema fingerprint per (org, method, path)
CREATE TABLE schema_fingerprints (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id          UUID NOT NULL,
    method          TEXT NOT NULL,
    path            TEXT NOT NULL,
    fingerprint     TEXT NOT NULL,        -- SHA-256 hex of sorted key paths
    key_paths       TEXT[] NOT NULL,      -- sorted list of JSON key paths
    first_seen      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    observation_count BIGINT NOT NULL DEFAULT 1,
    UNIQUE (org_id, method, path)
);

-- Consumer behavioral profiles
CREATE TABLE consumer_profiles (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id           UUID NOT NULL,
    consumer_id      UUID NOT NULL,
    route_id         UUID NOT NULL,
    request_count    BIGINT NOT NULL DEFAULT 0,
    error_count      BIGINT NOT NULL DEFAULT 0,
    avg_latency_ms   FLOAT NOT NULL DEFAULT 0,
    last_seen        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    hourly_buckets   INT[] NOT NULL DEFAULT ARRAY[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0],
    window_start     TIMESTAMPTZ NOT NULL,
    UNIQUE (org_id, consumer_id, route_id)
);

-- Observed relationships (source→destination with traffic metrics)
-- Already referenced by TrafficPopulator in Phase 1
CREATE TABLE IF NOT EXISTS relationships (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    org_id          UUID NOT NULL,
    source_type     TEXT NOT NULL,
    source_id       UUID NOT NULL,
    relationship    TEXT NOT NULL,
    target_type     TEXT NOT NULL,
    target_id       UUID NOT NULL,
    metadata        JSONB NOT NULL DEFAULT '{}',
    first_seen      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (org_id, source_id, relationship, target_id)
);
```

---

## Goroutine Lifecycle (errgroup, no bare go func())

```go
// In cmd/gateway/main.go (or wherever gateway is started):
g, ctx := errgroup.WithContext(ctx)

g.Go(func() error { return traceWriter.Run(ctx) })
g.Go(func() error { return windowAggregator.Run(ctx) })
g.Go(func() error { return schemaFingerprintFlusher.Run(ctx) })
g.Go(func() error { return confidenceDecayer.Run(ctx) })
g.Go(func() error { return trafficPopulator.Run(ctx) }) // existing Phase 1

if err := g.Wait(); err != nil {
    log.Error("traffic pipeline error", "error", err)
}
```

---

## What Phase 2 Does NOT Build

- GraphRAG or NL queries (Phase 4)
- REST API for ontology queries (Phase 3)
- Visualization (Phase 3)
- Impact analysis UI (Phase 5)
- Shadow API detection UI (Phase 3)

These depend on the data this phase produces but are out of scope here.

---

## Files Modified/Created

| Plan | Files |
|------|-------|
| 01: DB + Domain | `internal/config/migrations/026_*.sql`, `internal/domain/trace.go`, `internal/domain/consumer_profile.go` |
| 02: TraceCollector Block | `internal/block/tracecollector/`, `internal/block/tracecollector/tracecollector_test.go` |
| 03: WindowAggregator | `internal/ontology/window_aggregator.go`, `internal/ontology/window_aggregator_test.go` |
| 04: Schema Fingerprinting | `internal/block/schemafp/`, `internal/ontology/fingerprint.go`, `internal/ontology/fingerprint_test.go` |
| 05: Confidence Decay | `internal/ontology/decay.go`, `internal/ontology/decay_test.go` |
| 06: Wire + Integration | `cmd/gateway/main.go` (or gateway startup), integration tests |

---

## Success Criteria for Phase 2

1. A request through the gateway appears in `request_traces` within 200ms (async)
2. After 1 minute, that request's (consumer, route) appears as an edge in the AGE graph
3. `schema_fingerprints` has a SHA-256 row for every unique (org, method, path) combo
4. A drift alert fires when a previously-fingerprinted endpoint changes JSON structure
5. `consumer_profiles` has hourly bucket data after traffic flows
6. Confidence on a traffic-inferred edge decays from 0.9 to below 0.1 after ~14 days
7. `go test -race ./internal/block/tracecollector/... ./internal/ontology/...` passes
8. `make build` passes with `CGO_ENABLED=0`
