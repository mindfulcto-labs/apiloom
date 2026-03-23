---
phase: v07-10-autonomous-ops
plan: "04"
subsystem: guardrail-engine
tags: [guardrail, engine, middleware, chi, tdd, rfc7807]
dependency_graph:
  requires: [internal/guardrail/types.go, internal/domain/errors.go]
  provides: [internal/guardrail/engine.go, internal/guardrail/middleware.go, internal/guardrail/store_pg.go]
  affects: [v07-10-05, v07-10-06]
tech_stack:
  added: []
  patterns: [fail-closed-security, rfc7807-problem-details, io-tee-reader-body-buffering]
key_files:
  created:
    - internal/guardrail/engine.go
    - internal/guardrail/engine_test.go
    - internal/guardrail/middleware.go
    - internal/guardrail/middleware_test.go
    - internal/guardrail/store_pg.go
    - internal/guardrail/store_pg_test.go
  modified: []
decisions:
  - "EngineChecker interface defined in middleware.go (consumer of engine) — separates middleware from engine implementation"
  - "Body buffered with io.ReadAll + io.NopCloser reset — TeeReader not needed since we read fully then reset"
  - "evaluateRule is a pure function (no methods) — testable without engine struct"
  - "Removed unused pgx import from store_pg.go (pgx.Row interface assertion compile error)"
metrics:
  duration_minutes: 12
  tasks_completed: 3
  files_created: 6
  completed_date: "2026-03-23"
---

# Phase 10 Plan 04: Guardrail Engine and Middleware Summary

**One-liner:** Guardrail engine evaluating all 4 rule types (required_block, forbidden_block, required_tag, max_timeout_ms) with chi middleware returning RFC 7807 violations on 400 and fail-closed 500 on engine errors.

## What Was Built

- **Engine.Check()**: loads guardrails via Store.ListEnabled (includes system zero-UUID org), evaluates each rule via pure evaluateRule(), returns all violations (not just first).
- **evaluateRule()**: pure function handling required_block (slice contains check), forbidden_block (slice exclude check), required_tag (key=value parse), max_timeout_ms (strconv.Atoi comparison).
- **NewMiddleware()**: buffers body for double-read, skips GET/DELETE/OPTIONS, calls Check, returns 400 with violations JSON or 500 on engine error (fail-closed per security rules).
- **PGStore**: single combined query (`WHERE (org_id = $1 OR org_id = system_uuid) AND is_enabled = true`), violation CRUD with JSONB details.

## Deviations from Plan

**1. [Rule 1 - Bug] Unused pgx import removed from store_pg.go**
- Found during: GREEN phase
- Issue: Dead code `var _ pgx.Row = (*pgx.Row)(nil)` caused compile error (pointer to interface)
- Fix: Removed dead code and unused pgx import
- Files modified: internal/guardrail/store_pg.go

## Self-Check: PASSED

- internal/guardrail/engine.go: FOUND
- internal/guardrail/middleware.go: FOUND
- internal/guardrail/store_pg.go: FOUND
- go test -race ./internal/guardrail/...: PASSED
- go build ./...: PASSED
- Commit aebbe1f: FOUND
