---
phase: v07-02-traffic-population
plan: "06"
subsystem: gateway-wiring
tags: [gateway, traffic-pipeline, integration, block-chain, errgroup]
dependency_graph:
  requires:
    - v07-02-02  # TraceCollector block + TraceWriter
    - v07-02-03  # WindowAggregator
    - v07-02-04  # SchemaFingerprintBlock + SchemaFingerprintStore
    - v07-02-05  # ConfidenceDecayer
  provides:
    - operational-traffic-pipeline  # all components wired and running
  affects:
    - cmd/gateway/main.go
tech_stack:
  added: []
  patterns:
    - errgroup for all goroutine lifecycle (5 workers total)
    - buffered channel (cap 10,000) bridging TraceCollector block to TraceWriter
    - TraceCollector + SchemaFingerprintBlock first in block chain (before auth)
    - environment variable configuration for all worker intervals
key_files:
  created:
    - internal/block/tracecollector/writer_integration_test.go
    - internal/ontology/window_aggregator_integration_test.go
  modified:
    - cmd/gateway/main.go
decisions:
  - TraceCollector and SchemaFingerprintBlock registered first in block chain so they
    capture all traffic regardless of auth/ratelimit rejection
  - Worker intervals exposed via env vars (FLEXGW_AGGREGATOR_INTERVAL, FLEXGW_POPULATOR_INTERVAL,
    FLEXGW_DECAY_INTERVAL) for operational flexibility without code changes
  - Window aggregator integration test creates traffic tables inline (AGE testcontainer
    does not run migrations); tables dropped in t.Cleanup to avoid cross-test interference
  - TraceWriter integration test uses its own TestMain with standard postgres:16-alpine
    container and full migrations, since tracecollector package had no prior integration tests
metrics:
  duration: ~15 minutes
  completed: "2026-03-22"
  tasks_completed: 2
  files_changed: 3
---

# Phase v07-02 Plan 06: Gateway Wiring + Integration Tests Summary

Wire all Phase 2 traffic pipeline components into gateway startup with errgroup, and add integration tests verifying the full TraceWriter flush and WindowAggregator aggregation flows.

## What Was Built

### Task 1: Gateway Wiring (cmd/gateway/main.go)

Added the complete traffic observation pipeline to the gateway startup sequence:

**Block chain additions** — `TraceCollector` and `SchemaFingerprintBlock` inserted as the first two blocks in the chain, before any auth or rate-limit blocks. This ensures every request is observed regardless of whether it is accepted or rejected.

**Background worker startup** — Four workers added to the existing `errgroup.WithContext` lifecycle:
- `traceWriter.Run(gCtx)` — drains the trace channel, bulk-inserts into `request_traces` (100ms flush, batch 500)
- `aggregator.Run(gCtx)` — 1-minute window aggregation into `consumer_profiles` and `relationships`
- `populator.Run(gCtx)` — reads `relationships` table, upserts graph nodes/edges via AGEStore
- `decayer.Run(gCtx)` — 6-hour confidence decay for stale traffic-inferred edges

**Channel wiring** — `tracecollector.NewChannel()` creates the shared buffered channel (capacity 10,000) that connects the `TraceCollector` block to the `TraceWriter` worker.

**Environment variable configuration:**

| Env Var | Default | Controls |
|---|---|---|
| `FLEXGW_AGGREGATOR_INTERVAL` | `60s` | WindowAggregator tick |
| `FLEXGW_POPULATOR_INTERVAL` | `60s` | TrafficPopulator tick |
| `FLEXGW_DECAY_INTERVAL` | `6h` | ConfidenceDecayer tick |

### Task 2: Integration Tests

**`internal/block/tracecollector/writer_integration_test.go`** (`//go:build integration`):
- Own `TestMain` — spins up `postgres:16-alpine` testcontainer, runs all migrations
- `TestTraceWriter_FlushesToDB` — sends 12 traces through the channel, asserts COUNT=12 within 500ms using `require.Eventually`, verifies `processed=FALSE` for all rows, verifies clean shutdown via channel drain

**`internal/ontology/window_aggregator_integration_test.go`** (`//go:build integration`):
- Reuses the existing `testPool` from the package's `TestMain` (AGE container)
- Creates traffic tables inline (migration 027 schema) since AGE container doesn't run migrations
- `TestWindowAggregatorProcessWindow` — inserts 15 traces across 3 groups, calls `processWindow` directly, asserts:
  - 2 `consumer_profiles` rows (C1 and C2)
  - C1: `request_count=10`, `error_count=5`, `avg_latency_ms=40.0`
  - 1 `relationships` row (R1 → B1, data_flows_to) with `observation_count=15`
  - All 15 traces marked `processed=true`

## Verification Results

```
CGO_ENABLED=0 go build ./...                         PASS
go test -race -short ./internal/block/tracecollector  PASS
go test -race -short ./internal/ontology              PASS
go test -race -short ./internal/block/schemafp        PASS
go build -tags=integration ./...                      PASS (files compile)
go vet ./cmd/gateway/... ./internal/block/...          PASS
```

## Deviations from Plan

None — plan executed exactly as written.

The integration test files compile cleanly with `-tags=integration`. The `tracecollector` package required a full `TestMain` implementation since it had no prior integration tests; the `ontology` package reused the existing `TestMain` and created the traffic tables inline.

## Self-Check: PASSED

Files created:
- `/Users/venkat/venkat-code/flex-gateway/internal/block/tracecollector/writer_integration_test.go` FOUND
- `/Users/venkat/venkat-code/flex-gateway/internal/ontology/window_aggregator_integration_test.go` FOUND
- `/Users/venkat/venkat-code/flex-gateway/cmd/gateway/main.go` FOUND (modified)

Commits:
- `051aed6` feat(v07-02-06): wire traffic pipeline into gateway startup — FOUND
- `e744af8` test(v07-02-06): add integration tests for TraceWriter and WindowAggregator — FOUND
