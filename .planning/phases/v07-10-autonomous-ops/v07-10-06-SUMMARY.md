---
phase: v07-10-autonomous-ops
plan: "06"
subsystem: controlplane-wiring
tags: [controlplane, rest-api, wiring, integration, server]
dependency_graph:
  requires: [internal/healing/pipeline.go, internal/golden/applier.go, internal/guardrail/engine.go, internal/compliance/checker.go]
  provides: [internal/controlplane/handler_healing.go, internal/controlplane/handler_golden.go, internal/controlplane/handler_guardrail.go, internal/controlplane/handler_compliance.go]
  affects: []
tech_stack:
  added: []
  patterns: [nop-stores-for-test-safety, errgroup-background-workers, interface-method-delegation]
key_files:
  created:
    - internal/controlplane/handler_healing.go
    - internal/controlplane/handler_healing_test.go
    - internal/controlplane/handler_golden.go
    - internal/controlplane/handler_golden_test.go
    - internal/controlplane/handler_guardrail.go
    - internal/controlplane/handler_guardrail_test.go
    - internal/controlplane/handler_compliance.go
    - internal/controlplane/handler_compliance_test.go
  modified:
    - internal/controlplane/server.go
decisions:
  - "nopHealingStore/nopGoldenStore/nopGuardrailStore added so Handler() registers routes without panic when pool is nil (test mode)"
  - "StartBackgroundWorkers() is a separate method (not part of Handler) — caller decides when to start workers"
  - "compChecker.Run() uses uuid.Nil as orgID in background worker — production would iterate orgs"
  - "GoldenApplier interface defined in handler_golden.go to avoid importing golden package types through Server struct"
  - "HealingPipeline interface defined in handler_healing.go wraps only Approve() — minimal surface"
metrics:
  duration_minutes: 20
  tasks_completed: 2
  files_created: 8
  files_modified: 1
  completed_date: "2026-03-23"
---

# Phase 10 Plan 06: REST API Wiring + Integration Summary

**One-liner:** Eight REST endpoints for healing pipeline, golden paths, guardrails, and compliance violations wired into the control plane server, with StartBackgroundWorkers() launching healing.Run and compliance.Run via errgroup.

## What Was Built

- **handler_healing.go**: GET /healing/events (lists pending for org), POST /healing/events/{id}/approve (calls pipeline.Approve, returns 404/409 on errors).
- **handler_golden.go**: GET /golden-paths (lists org + system templates), POST /golden-paths/{slug}/apply (returns 201 ApplyResult, 404 on unknown slug, 400 on invalid config).
- **handler_guardrail.go**: GET /guardrails (lists enabled for org), POST /guardrails (validates rule_type enum, returns 201), DELETE /guardrails/{id} (403 for system guardrails, 404 if not found).
- **handler_compliance.go**: GET /compliance/violations (?active_only=true default).
- **server.go**: New deps (healingStore, goldenStore, guardrailStore, guardrailEngine, compChecker, healingPipeline), StartBackgroundWorkers(), 4 RegisterX() calls in Handler(), nop implementations for all new stores.

## Deviations from Plan

**1. [Rule 2 - Missing critical functionality] Nop stores for pool=nil test safety**
- Found during: Task 2
- Issue: RegisterX() calls in Handler() would panic with nil store when pool is nil (test mode)
- Fix: Added nopHealingStore, nopGoldenStore, nopGuardrailStore, nopRouteScanner; initialized in NewServer when pool is nil
- Files modified: internal/controlplane/server.go

**2. [Rule 1 - Bug] newUUID() undefined — replaced with uuid.New()**
- Found during: Task 1 (GREEN phase)
- Issue: handler_guardrail.go used `newUUID()` which doesn't exist in package
- Fix: Replaced with `uuid.New()` and added uuid import
- Files modified: internal/controlplane/handler_guardrail.go

## Self-Check: PASSED

- internal/controlplane/handler_healing.go: FOUND
- internal/controlplane/handler_golden.go: FOUND
- internal/controlplane/handler_guardrail.go: FOUND
- internal/controlplane/handler_compliance.go: FOUND
- go test -race -short ./...: PASSED
- go build ./...: PASSED
- Commit 513346e: FOUND
