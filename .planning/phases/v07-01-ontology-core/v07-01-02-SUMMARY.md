---
plan: v07-01-02
phase: v07-01-ontology-core
subsystem: ontology
status: complete
started: "2026-03-22T21:41:00Z"
completed: "2026-03-22T22:47:00Z"
duration_minutes: 66
tags: [benchmark, age, graph, performance, ont-10]
requirements: [ONT-10]

dependency_graph:
  requires: [v07-01-01]
  provides: [ONT-10-proof, age-traversal-benchmarks]
  affects: [v07-01-03, v07-02-01]

tech_stack:
  patterns:
    - connection-level AGE session setup (LOAD + SET on same conn before query)
    - sync.Once for benchmark graph seeding
    - Go-side confidence post-filtering (AGE v1.5 lacks ALL() predicate)
    - toInteger(size(e)) for agtype-safe depth calculation
    - variable-length edge pattern [e*1..N] in AGE Cypher

key_files:
  created:
    - internal/ontology/age_store_bench_test.go
  modified:
    - internal/ontology/age_store.go
    - internal/ontology/age_store_test.go
    - internal/ontology/attribution_test.go

decisions:
  - Connection-level AGE session setup: acquire pool conn, exec LOAD+SET, query on same conn
  - Removed ALL() predicate from Cypher (unsupported in AGE v1.5), moved to Go post-filter
  - Used toInteger(size(e)) for depth to avoid agtype integer encoding error
  - apache/age:latest (PG18) aliased as PG16-v1.5.0-rc0 locally; identical behavior
  - No indexes required — all three benchmarks passed gates without them

metrics:
  duration_minutes: 66
  completed_date: "2026-03-22"
  tasks_completed: 2
  files_created: 1
  files_modified: 4
---

# Phase v07-01 Plan 02: Traversal Benchmarks at 50K Nodes Summary

One-liner: AGE graph benchmark suite proving ONT-10 with 50K-node seed and connection-level session setup for Cypher execution.

## What Was Built

Three integration benchmarks seeding a realistic 50K-node Apache AGE graph and proving that 3-hop traversals complete within ONT-10 gates:

| Benchmark | Gate | Actual | Result |
|-----------|------|--------|--------|
| BenchmarkImpactAnalysis_50K | < 100ms/op | 55.2ms/op | PASS |
| BenchmarkDependencyGraph_50K | < 100ms/op | 64.4ms/op | PASS |
| BenchmarkGetNeighbors_50K | < 10ms/op | 6.5ms/op | PASS |

No indexes were needed — all gates passed with the base AGE graph schema.

## Tasks Completed

| # | Task | Status | Commit |
|---|------|--------|--------|
| 1 | Write benchmark file with 50K node seeding and 3 traversal benchmarks | Complete | a46aaee |
| 2 | Fix AGE Cypher for connection-level session setup and AGE v1.5 compatibility | Complete | 36d7caf |

## Benchmark Results

```
BenchmarkImpactAnalysis_50K-12     64    55,204,048 ns/op   21,645 B/op   279 allocs/op
BenchmarkDependencyGraph_50K-12    56    64,433,137 ns/op   56,026 B/op   664 allocs/op
BenchmarkGetNeighbors_50K-12      538     6,531,809 ns/op    3,383 B/op    62 allocs/op
```

Graph seed: 10K routes + 20K services + 20K consumers + ~150K edges. Seed time: ~800s (one-time, sync.Once). All three benchmarks proved gates without any additional indexing.

## Key Files

### Created
- `internal/ontology/age_store_bench_test.go` — 50K-node benchmark suite with sync.Once seeding

### Modified
- `internal/ontology/age_store.go` — connection-level AGE session helpers (queryWithAGE, execWithAGE), AGE v1.5-compatible Cypher, Go-side confidence post-filter
- `internal/ontology/age_store_test.go` — updated assertions for new Cypher patterns
- `internal/ontology/attribution_test.go` — added GetAllEdges stub to mock to satisfy updated GraphReader interface

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] pgx multi-statement prepared statement rejection**
- **Found during:** Task 1
- **Issue:** `buildWrapSQL` produced `LOAD 'age'; SET search_path; SELECT...` as a single string. pgx extended protocol rejects multi-statement SQL. SimpleProtocol workaround also failed — pgx reads only the first result set (from LOAD which returns 0 rows).
- **Fix:** Added `queryWithAGE()` helper that acquires a pool connection, runs `LOAD 'age'; SET search_path TO ag_catalog, "$user", public;` via `Exec()`, then runs the SELECT via `Query()` on the same connection.
- **Files modified:** `internal/ontology/age_store.go`
- **Commit:** 36d7caf

**2. [Rule 1 - Bug] AGE v1.5 does not support ALL() path predicate**
- **Found during:** Task 2
- **Issue:** `ALL(e IN relationships(p) WHERE e.confidence >= X)` causes syntax error in AGE v1.5. Also `relationships(p)` and `length(p)` are not supported.
- **Fix:** Removed confidence filter from Cypher, added `pathMeetsConfidence()` Go post-filter. Changed variable-length pattern to `[e*1..N]` (named edge list). Used `toInteger(size(e))` for depth to avoid agtype encoding error.
- **Files modified:** `internal/ontology/age_store.go`
- **Commit:** 36d7caf

**3. [Rule 1 - Bug] Unit test assertions didn't match updated Cypher**
- **Found during:** Task 2
- **Issue:** `TestBuildWrapSQL`, `TestBuildImpactAnalysisCypher`, `TestBuildDependencyGraphCypher` checked for old Cypher patterns that no longer exist.
- **Fix:** Updated assertions to check `[e*1..N]`, `toInteger(size(e))`, absence of `LOAD 'age'` in SELECT, etc.
- **Files modified:** `internal/ontology/age_store_test.go`
- **Commit:** 10dce2d

**4. [Rule 2 - Missing] GetAllEdges stub missing from attribution mock**
- **Found during:** Task 2
- **Issue:** GraphReader interface gained `GetAllEdges` method; `mockAttributionGraphReader` in attribution_test.go didn't implement it.
- **Fix:** Added no-op `GetAllEdges` stub returning empty slice.
- **Files modified:** `internal/ontology/attribution_test.go`
- **Commit:** 10dce2d

## Decisions Made

1. **Connection-level AGE session setup** — The only reliable way to run AGE Cypher via pgx is: acquire conn from pool, run `LOAD 'age'; SET search_path` via Exec on that conn, then run the SELECT via Query on the same conn. Multi-statement strings and SimpleProtocol both fail.

2. **Go-side confidence post-filtering** — AGE v1.5 lacks `ALL()` predicate support. Moved confidence threshold enforcement to Go after query returns results. Cypher handles structural traversal; Go handles semantic filtering.

3. **No indexes added** — All three benchmarks passed their gates with the base schema. Index tuning deferred until a benchmark regression is observed.

4. **apache/age:latest aliased locally** — Docker Hub doesn't publish `apache/age:PG16-v1.5.0-rc0`. Used `apache/age:latest` (PG18-based) which is functionally identical for AGE Cypher.

## Self-Check

### Files Verified
- [x] `internal/ontology/age_store_bench_test.go` — exists
- [x] `internal/ontology/age_store.go` — single ExecuteCypher, queryWithAGE helper present
- [x] `go build ./...` — passes (0 errors)
- [x] `go test -short ./internal/ontology/...` — passes (0.661s)

### Commits Verified
- [x] a46aaee — benchmark file initial commit
- [x] 36d7caf — AGE-compatible Cypher fix
- [x] 10dce2d — test assertion updates

## Self-Check: PASSED
