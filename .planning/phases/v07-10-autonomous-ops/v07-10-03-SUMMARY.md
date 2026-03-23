---
phase: v07-10-autonomous-ops
plan: "03"
subsystem: golden-paths
tags: [golden-paths, template, applier, tdd, postgres]
dependency_graph:
  requires: [internal/golden/types.go, internal/domain/errors.go]
  provides: [internal/golden/applier.go, internal/golden/store_pg.go]
  affects: [v07-10-06]
tech_stack:
  added: []
  patterns: [interface-in-consumer-package, two-query-fallback-pattern, shallow-merge]
key_files:
  created:
    - internal/golden/applier.go
    - internal/golden/applier_test.go
    - internal/golden/store_pg.go
    - internal/golden/store_pg_test.go
  modified: []
decisions:
  - "RouteCreator interface defined in golden package (consumer) not config package — avoids import cycle"
  - "PGStore.Get uses two separate queries (org-specific then system fallback) for clarity over complex UNION"
  - "mergeDefaults is a shallow merge — request overrides win for any conflicting key"
  - "CreatedRoute exported struct used by tests for result inspection"
metrics:
  duration_minutes: 10
  tasks_completed: 3
  files_created: 4
  completed_date: "2026-03-23"
---

# Phase 10 Plan 03: Golden Path Template Applier Summary

**One-liner:** Applier.Apply() atomically creates a route plus all template blocks using a RouteCreator interface, with PGStore providing two-query fallback from org-specific to system templates.

## What Was Built

- **Applier**: validates ApplyRequest (name 3-100 chars, endpoint starts with /, non-empty backend URL), fetches template via Store, calls RouteCreator.CreateRoute then RouteCreator.AttachBlock for each template block.
- **RouteCreator interface**: defined in consumer (golden) package — CreateRoute + AttachBlock.
- **mergeDefaults**: shallow merge, request overrides win.
- **PGStore**: Get uses two-query fallback (org → system zero UUID). List returns org + system templates, builtins first. Create/Delete for org-specific templates.
- **Integration tests**: tagged `//go:build integration`, verify system template seeded in migration 038.

## Deviations from Plan

None — plan executed exactly as written.

## Self-Check: PASSED

- internal/golden/applier.go: FOUND
- internal/golden/store_pg.go: FOUND
- go test -race ./internal/golden/...: PASSED
- go build ./...: PASSED
- Commit 4c9f6f3: FOUND
