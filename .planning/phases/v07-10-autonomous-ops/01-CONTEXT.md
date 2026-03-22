# Phase 10: Autonomous Operations — Context

**Phase:** v07-10-autonomous-ops
**Milestone:** Apiloom v0.7.0 — The Intelligent API Operating System
**PRD Section:** Autonomous Operations Engine (Weeks 16-20)
**Requirements:** AO-04, AO-05, AO-06, AO-07, AO-08, AO-09

---

## What This Phase Builds

Phase 9 (Self-Healing Core) delivers the detection infrastructure: anomaly detection, config-metric correlation, remediation action registry, and notification pipeline. Phase 10 wires those primitives into a complete operational loop and adds two new capabilities that Platform Engineers rely on day-to-day: Golden Path templates and Guardrail enforcement.

**The six requirements map to four distinct subsystems:**

| Subsystem | Requirements | Description |
|---|---|---|
| Self-Healing Pipeline | AO-04, AO-05, AO-06 | detect → diagnose → propose → execute/escalate → learn |
| Golden Paths | AO-07 | Template-driven API creation in < 30 seconds |
| Guardrail Engine | AO-08 | Block deployment of insecure API configs |
| Compliance Checker | AO-09 | Continuous runtime validation against governance rules |

---

## Dependencies

### Phase 9 Provides (assumed complete)
- `internal/anomaly` — `Detector`, `RootCauseAnalyzer`, `Store`, `Alerter` (types.go confirmed present)
- Remediation action registry — `internal/remediation` (to be scaffolded or extended from Phase 9)
- Progressive autonomy framework — risk classification per action
- Notification pipeline — in-app + webhook delivery

### Phase 1 (Ontology Core) Provides
- `internal/ontology` — `GraphStore` interface with AGE implementation, `api_graph.go`, `config_sync.go`
- Object + link type definitions for Route, Backend, Block, Consumer, Policy, etc.

### Existing Codebase
- `internal/anomaly/detector.go` — `Detector.Run()`, `DetectAnomalies()`, anomaly types
- `internal/anomaly/rootcause.go` — `RootCauseAnalyzer`, `GraphQuerier` interface
- `internal/controlplane/server.go` — chi router, `/api/v1/` pattern, OrgContext middleware
- `internal/controlplane/handler_routes.go`, `handler_backends.go` — existing CRUD patterns
- `internal/domain/errors.go` — sentinel errors
- `internal/config/` — `ConfigStore`, LISTEN/NOTIFY, hot reload
- Migrations at `internal/config/migrations/`, last is `025_seed_demo_data.up.sql`
- Block interface: `internal/block/` — auth, ratelimit, cors, transform, etc.

---

## Architectural Decisions

### Self-Healing Pipeline (AO-04/05/06)
The pipeline is a state machine with four states: `proposed`, `approved`, `executing`, `completed`/`failed`. Low-risk actions (`cert_rotation`, `config_revert_minor`, `cache_clear`, `scale_replica`) auto-advance from `proposed` to `executing` without human input. High-risk actions (`block_policy_change`, `api_deprecation`, `consumer_suspension`) stop at `proposed` and emit an approval-required notification. The "learn" step updates anomaly baselines and confidence scores in the ontology after each execution.

**Risk stratification (hardcoded, not LLM-driven):**
- Low: cert_rotation, cache_clear, config_revert_minor, scale_replica
- Medium: rate_limit_adjust, canary_rollback, budget_realloc
- High: block_policy_change, api_deprecation, consumer_suspension
- Critical: auth_system_change, data_deletion, cross_cluster_config

**60-second SLA:** Background worker polls at 10-second intervals. Low-risk actions complete within one polling cycle. The SLA is met by making execution synchronous within the worker goroutine.

### Golden Paths (AO-07)
Template definitions stored as JSON in Postgres. A template specifies: required blocks (with default configs), default backend settings, default rate limits, and required tags. The `POST /api/v1/golden-paths/{template_id}/apply` endpoint atomically creates the route, attaches all required blocks, and triggers the config NOTIFY — one HTTP call, sub-30-second latency.

Three built-in templates shipped with the platform:
1. `rest-api-standard` — auth-jwt + ratelimit + cors + sizelimit, standard timeouts
2. `ai-agent-api` — auth-jwt + ratelimit + aiproxy + sizelimit, agent budget enforcement
3. `internal-service` — mTLS + ratelimit, no CORS, internal-only timeouts

### Guardrail Engine (AO-08)
Guardrails are evaluated at route write time (POST/PUT/PATCH to `/api/v1/routes`). A guardrail is a rule: `{ "type": "required_block", "block_name": "auth-jwt" }`. If a new or updated route config would violate any active guardrail, the control plane returns `400 Bad Request` with RFC 7807 detail listing the violated rules. Guardrails are per-org, stored in Postgres, with a sensible default set seeded at org creation.

The guardrail check is injected as middleware on the routes handler — NOT embedded in handler logic — to keep the check reusable.

### Compliance Checker (AO-09)
A background goroutine runs every 60 seconds per org. It reads all active routes, checks each route's current block configuration against all active guardrails for that org. Violations are written to a `compliance_violations` table with a `detected_at` timestamp. The REST API exposes `GET /api/v1/compliance/violations` for the dashboard.

This is distinct from guardrail enforcement (which is write-time) — compliance checking is read-time, continuous, and catches drift that happens outside the API (e.g., direct DB mutations, migration side effects).

---

## What Is Explicitly Out of Scope

- LLM-generated remediation proposals (use deterministic action registry from Phase 9)
- Additional golden path templates beyond the 3 built-in (configurable via API)
- Compliance framework mapping (SOC 2, GDPR) — that is Phase 11/12
- Multi-cluster compliance checking — Phase 8 (federation)
- Dashboard UI for compliance/golden paths — frontend phase

---

## Key Files to Create

```
internal/healing/
  pipeline.go          — self-healing state machine + background runner
  pipeline_test.go

internal/healing/remediation/
  registry.go          — action registry with risk levels (may come from Phase 9)
  executor.go          — executes low-risk actions
  executor_test.go

internal/golden/
  template.go          — template domain type + store interface
  template_test.go
  applier.go           — atomic route creation from template
  applier_test.go

internal/guardrail/
  engine.go            — rule evaluation engine
  engine_test.go
  middleware.go        — chi middleware wrapping route writes
  middleware_test.go

internal/compliance/
  checker.go           — background continuous compliance scan
  checker_test.go

internal/controlplane/
  handler_healing.go         — REST API for healing pipeline events
  handler_golden.go          — REST API for golden path apply
  handler_guardrail.go       — REST API for guardrail CRUD
  handler_compliance.go      — REST API for compliance violations

internal/config/migrations/
  026_create_healing_pipeline.up.sql
  026_create_healing_pipeline.down.sql
  027_create_golden_paths.up.sql
  027_create_golden_paths.down.sql
  028_create_guardrails.up.sql
  028_create_guardrails.down.sql
  029_create_compliance_violations.up.sql
  029_create_compliance_violations.down.sql
```

---

## Plan Breakdown

| Plan | Subsystem | Wave | Autonomous |
|---|---|---|---|
| 10-01 | Migrations + domain contracts | 1 | yes |
| 10-02 | Self-healing pipeline | 2 | yes |
| 10-03 | Golden paths | 2 | yes |
| 10-04 | Guardrail engine | 2 | yes |
| 10-05 | Compliance checker | 2 | yes |
| 10-06 | REST API wiring + integration test | 3 | yes |

Wave 1 (plan 01) establishes migrations and shared types. Wave 2 (plans 02-05) implements the four subsystems in parallel — they share no files. Wave 3 (plan 06) wires everything into the control plane server and runs integration tests.

---

*Created: 2026-03-22*
