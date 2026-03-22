---
phase: v07-05
plan: "01"
subsystem: anomaly
tags: [baseline, storage, postgresql, timeseries]
dependency_graph:
  requires: [v07-04-graph-rag-core]
  provides: [baseline_store, baseline_job, baseline_metrics]
  affects: [anomaly_detector, intelligence_service]
tech_stack:
  added: []
  patterns: [postgres_upsert_on_conflict, background_job_errgroup, injectable_querier]
key_files:
  created:
    - internal/config/migrations/033_create_baselines.up.sql
    - internal/config/migrations/033_create_baselines.down.sql
    - internal/anomaly/baseline.go
    - internal/anomaly/baseline_test.go
    - internal/anomaly/baseline_store.go
    - internal/anomaly/baseline_store_test.go
    - internal/anomaly/baseline_job.go
    - internal/anomaly/baseline_job_test.go
  modified:
    - internal/anomaly/detector.go
decisions:
  - Migration 033 used instead of plan's 026 (026 was already taken by materialized views)
  - IsStale threshold set to 2x WindowHours to allow for job timing jitter
  - BaselineJob uses separate RouteQuerier and BaselinePromQuerier interfaces for testability
metrics:
  duration: "~45 minutes"
  completed: "2026-03-22"
  tasks_completed: 4
  files_created: 8
  files_modified: 1
---

# Phase v07-05 Plan 01: Baseline Storage Summary

PostgreSQL-backed baseline metrics store with background recomputation job and Detector integration for anomaly z-score checks against stored baselines.

## Completed Tasks

| Task | Description | Commit |
|------|-------------|--------|
| 1 | Migration 033 — baselines table with entity_type check and composite unique | ed22ff1 |
| 2 | Baseline domain type + IsStale method | ed22ff1 |
| 3 | PostgresBaselineStore with Upsert/Get/ListForOrg/ListForOrgByType | ed22ff1 |
| 4 | BaselineJob with errgroup ticker + Detector.CheckRoute integration | ed22ff1 |

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocker] Migration numbering conflict**
- **Found during:** Task 1
- **Issue:** Plan specified migration numbers 026 and 027, but both were already taken (026=materialized_views, 027=traffic_tables)
- **Fix:** Used 033 and 034 as next available migration numbers
- **Files modified:** Migration files renamed to 033/034
- **Commit:** ed22ff1

## Self-Check: PASSED
