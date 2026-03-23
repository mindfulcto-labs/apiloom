---
phase: v07-10-autonomous-ops
plan: "01"
subsystem: autonomous-ops-foundation
tags: [migrations, domain-types, healing, golden-paths, guardrails, compliance]
dependency_graph:
  requires: [internal/anomaly/types.go, internal/domain/errors.go]
  provides: [internal/healing/types.go, internal/golden/types.go, internal/guardrail/types.go, migrations/037-040]
  affects: [v07-10-02, v07-10-03, v07-10-04, v07-10-05]
tech_stack:
  added: []
  patterns: [interface-in-consumer-package, migration-numbered-sequentially]
key_files:
  created:
    - internal/config/migrations/037_create_healing_pipeline.up.sql
    - internal/config/migrations/037_create_healing_pipeline.down.sql
    - internal/config/migrations/038_create_golden_paths.up.sql
    - internal/config/migrations/038_create_golden_paths.down.sql
    - internal/config/migrations/039_create_guardrails.up.sql
    - internal/config/migrations/039_create_guardrails.down.sql
    - internal/config/migrations/040_create_compliance_violations.up.sql
    - internal/config/migrations/040_create_compliance_violations.down.sql
    - internal/healing/types.go
    - internal/golden/types.go
    - internal/guardrail/types.go
  modified: []
decisions:
  - "Migrations numbered 037-040 (not 026-029 as planned) — 026-036 already taken by prior phases"
  - "ApplyRequest.TemplateSlug field name corrected from TemplatSlug typo in plan"
  - "StateProposed const renamed from StatePropOsed (typo in plan)"
metrics:
  duration_minutes: 8
  tasks_completed: 2
  files_created: 11
  completed_date: "2026-03-23"
---

# Phase 10 Plan 01: Migrations + Domain Type Contracts Summary

**One-liner:** Four Postgres migrations (037-040) plus Go domain type contracts establishing the healing pipeline, golden path, guardrail, and compliance violation schemas for wave-2 plans.

## What Was Built

- **8 migration files** (037-040, up+down): healing_pipeline_events (with ENUM types for risk level and state), golden_path_templates (with 3 seeded built-in templates), guardrails (with 2 seeded default rules), compliance_violations (FK to guardrails).
- **internal/healing/types.go**: Event, RiskLevel (low/medium/high/critical), ActionType (10 constants), PipelineState (6 states), Store interface (8 methods), Executor interface, Learner interface.
- **internal/golden/types.go**: Template, TemplateBlock, ApplyRequest, ApplyResult, Store interface (4 methods).
- **internal/guardrail/types.go**: Guardrail, RuleType (4 constants), Violation, ViolationRecord, RouteConfig (minimal projection), Store interface (6 methods), ErrGuardrailViolation sentinel.

## Deviations from Plan

**1. [Rule 1 - Bug] Migration numbering 037-040 instead of 026-029**
- Found during: Task 1
- Issue: Migrations 026-036 are already occupied by prior phases (masking, vault, pgvector, baselines, intelligence, pending_approvals, notifications)
- Fix: Numbered new migrations 037-040 sequentially after last existing migration (036)
- Files modified: All 8 migration files

**2. [Rule 1 - Bug] TemplateSlug field name corrected**
- Found during: Task 2
- Issue: Plan had `TemplatSlug` (missing 'e') in ApplyRequest struct
- Fix: Corrected to `TemplateSlug` for proper Go naming
- Files modified: internal/golden/types.go

**3. [Rule 1 - Bug] PipelineState constant name corrected**
- Found during: Task 2
- Issue: Plan had `StatePropOsed` (capitalization typo) for proposed state
- Fix: Corrected to `StateProposed`
- Files modified: internal/healing/types.go

## Self-Check: PASSED

- internal/healing/types.go: FOUND
- internal/golden/types.go: FOUND
- internal/guardrail/types.go: FOUND
- Migration 037-040 up/down: FOUND (8 files)
- go build ./internal/healing/... ./internal/golden/... ./internal/guardrail/...: PASSED
- Commit ae302fb: FOUND
