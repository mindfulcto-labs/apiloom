---
phase: v07-10-autonomous-ops
plan: "05"
subsystem: compliance-checker
tags: [compliance, checker, continuous, errgroup, tdd]
dependency_graph:
  requires: [internal/guardrail/engine.go, internal/guardrail/types.go]
  provides: [internal/compliance/checker.go]
  affects: [v07-10-06]
tech_stack:
  added: []
  patterns: [errgroup-goroutine-lifecycle, delta-scan-pattern, interface-in-consumer-package]
key_files:
  created:
    - internal/compliance/checker.go
    - internal/compliance/checker_test.go
  modified: []
decisions:
  - "EngineChecker and RouteScanner interfaces defined in compliance package — consumer owns interfaces"
  - "ScanOnce uses map[[2]uuid.UUID] for O(1) set membership checks for delta computation"
  - "Non-fatal errors in Run() loop — transient DB failures should not stop continuous scanning"
  - "Fatal errors from ScanOnce propagate in unit tests — fail-closed for correctness testing"
metrics:
  duration_minutes: 10
  tasks_completed: 2
  files_created: 2
  completed_date: "2026-03-23"
---

# Phase 10 Plan 05: Continuous Compliance Checker Summary

**One-liner:** Background compliance checker scanning all org routes every 60 seconds, saving new guardrail violations and resolving cleared ones via delta comparison of (RouteID, GuardrailID) pairs.

## What Was Built

- **Checker.ScanOnce()**: fetches current routes via RouteScanner, checks each against guardrail.Engine, computes delta vs stored violations, saves new and resolves cleared.
- **Checker.Run()**: errgroup-based background loop with configurable interval, logs scan errors without stopping.
- **RouteScanner interface**: abstracts ConfigStore for route enumeration, defined in compliance package.
- **EngineChecker interface**: wraps guardrail.Engine.Check() for test isolation.
- **CheckerConfig**: injectable interval for fast test execution (100ms in tests vs 60s production).

## Deviations from Plan

None — plan executed exactly as written.

## Self-Check: PASSED

- internal/compliance/checker.go: FOUND
- internal/compliance/checker_test.go: FOUND
- go test -race ./internal/compliance/...: PASSED
- go build ./...: PASSED
- Commit 09dd96b: FOUND
