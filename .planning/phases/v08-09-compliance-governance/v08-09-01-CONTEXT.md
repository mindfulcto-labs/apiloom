# Phase 9: Compliance & Governance — Context

**Phase ID:** v08-09-compliance-governance
**Milestone:** Apiloom v0.8.0
**Date:** 2026-03-23

## Problem Statement

Compliance is currently a static dashboard with readiness scores (built in v0.5.0). It shows
percentages but doesn't collect real evidence, doesn't enforce controls at runtime, and doesn't
support GDPR erasure cascades. Regulated industry customers (fintech, healthcare, government) require
continuous evidence collection, runtime enforcement, and auditable reports — not just scorecard
numbers. This phase replaces the static compliance dashboard with a living compliance engine.

## What Already Exists (Do Not Redo)

| Asset | State | Location |
|-------|-------|----------|
| Compliance dashboard (stub) | SOC 2 / GDPR readiness scores, 40 controls, search/filter UI | `web/app/platform/compliance/` |
| SystemProber / GDPRProber interfaces | v0.5.0 compliance evaluation interfaces | `internal/compliance/` |
| Audit log (SHA-256 hash chain) | Immutable append-only audit log | `internal/audit/` |
| DLP/PII scanner | Per-consumer per-field masking, request/response scan | `internal/block/dlp/` |
| Credential vault | AES-256-GCM secrets store | `internal/secrets/` |
| Block interface | Standard OnRequest/OnResponse | `internal/block/` |
| K8s Operator | CRD watcher for governance rules | `internal/k8s/` |

## Gaps (What This Phase Must Close)

### Compliance Engine (COMP-01)
- SystemProber evaluates controls but evidence is not persisted — no audit trail of evidence collection
- No continuous evidence collection job (just on-demand evaluation)
- No SOC 2 / GDPR / HIPAA / PCI DSS / EU AI Act control mapping in code
- Compliance dashboard shows stubbed data, not live evaluation results

### Automatic API Discovery (COMP-02)
- Gateway sees all traffic but no automatic cataloging of new endpoints
- Shadow API detection: undocumented endpoints are not flagged
- Zombie API detection: endpoints with no traffic for 30+ days not detected
- No automatic API inventory maintained

### Runtime Governance Enforcement (COMP-03)
- Guardrail engine (v07-10) blocks deployments with missing auth/ratelimit at deploy time
- But no runtime enforcement: an operator could delete a block post-deploy
- No runtime compliance scanning that alerts when a live route drifts out of compliance

### GDPR Right-to-Erasure (COMP-04)
- GDPR controls are evaluated (v0.5.0) but erasure cascade is not implemented
- "Delete all data about Consumer X" does NOT cascade to audit logs, traces, metrics, ontology
- Ontology graph traversal for data flow mapping not wired to erasure

### Continuous Evidence Collection (COMP-05)
- Audit log exists but is not automatically correlated with compliance framework controls
- No evidence collection job that periodically checks controls and records results
- No compliance report export (PDF / JSON for auditors)

## Scope Decisions

### In Scope
- COMP-01: Compliance engine — 5 frameworks (SOC 2, GDPR, HIPAA, PCI DSS, EU AI Act), 40+ controls, live evaluation, evidence storage, readiness scores
- COMP-02: API discovery pipeline — TrafficObserver writes shadow/zombie flags to Postgres, discovery page in dashboard
- COMP-03: Runtime governance enforcement — ComplianceBlock in block chain that rejects requests violating active governance rules
- COMP-04: GDPR erasure cascade — ErasureService that traverses ontology to cascade deletion across all subsystems
- COMP-05: Continuous evidence collection — scheduled job, JSON evidence export, readiness report generation

### Deferred
- ISO 27001 control mapping (v0.9.0 — requires external audit integration)
- DPIA automation (v0.9.0 — requires ontology data-flow analysis maturity from v0.7.0 phases)
- Consent management per-consumer per-API (v0.9.0)

## Architecture Notes

### Compliance Engine Control Mapping
```go
type Framework string
const (
    SOC2    Framework = "soc2"
    GDPR    Framework = "gdpr"
    HIPAA   Framework = "hipaa"
    PCIDSS  Framework = "pcidss"
    EUAIAct Framework = "eu_ai_act"
)

type Control struct {
    ID          string    // e.g., "SOC2-CC6.1"
    Framework   Framework
    Title       string
    Description string
    Evaluate    func(ctx context.Context, store Store) (ControlResult, error)
}

type ControlResult struct {
    ControlID  string
    Status     ControlStatus // passing | failing | not_applicable
    Score      float64       // 0.0 - 1.0
    Evidence   []Evidence
    EvaluatedAt time.Time
}
```

### GDPR Erasure Cascade
```go
type ErasureService interface {
    Erase(ctx context.Context, consumerID string) (ErasureReport, error)
}
```
Traversal order:
1. Revoke all API keys for consumer
2. Delete consumer record + metadata
3. Anonymize audit log entries (replace consumer ID with SHA-256 hash of consumerID + erasure timestamp — cannot re-identify but preserves log integrity)
4. Delete request traces
5. Prune consumer node from ontology (and all edges)
6. Anonymize metrics labels for consumer
7. Return ErasureReport listing all affected subsystems and row counts

Target: complete in < 60 seconds for a typical consumer.

### Runtime Governance ComplianceBlock
ComplianceBlock runs as OnRequest — checks if the route has mandatory blocks in its block chain.
If a required block (auth, ratelimit) is missing from the chain at request time, it can:
- `mode: enforce` — reject with 503 + governance violation header
- `mode: audit` — allow but emit compliance violation event to audit log

Shadow API detection: TrafficObserver (from v07-02 traffic population) writes to `shadow_apis` table
when it sees a path not registered in the `routes` table. ComplianceBlock reads this table and
flags unregistered routes in the compliance dashboard.
