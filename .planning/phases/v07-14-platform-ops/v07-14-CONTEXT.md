# Phase 24: Platform Operations & Integrations — Context

**Phase ID:** v07-14-platform-ops
**Milestone:** Apiloom v0.7.0
**Date:** 2026-03-22

## Problem Statement

The platform is fully featured but operationally fragile for a solo founder. Running the entire show
means zero manual toil: one command to develop locally, one tag to ship a release, automated
backups, self-healing CI, and a docs site that sells the platform without a sales team. External
integrations (Slack, PagerDuty, webhooks) need to snap in like Lego bricks — configured, not coded.

## What Already Exists (Do Not Redo)

| Asset | State | Location |
|-------|-------|----------|
| GitHub Actions CI | Working — lint, test, build, security scan | `.github/workflows/ci.yml`, `security.yml` |
| Release pipeline | Working — tag → GHCR push + GitHub Release + Helm OCI | `.github/workflows/release.yml` |
| Dockerfile | Multi-stage distroless (gateway + controlplane + fgctl) | `Dockerfile` |
| docker-compose.yml | 4 services: postgres, gateway, controlplane, portal | `docker-compose.yml` |
| Helm chart | Deployed to GHCR OCI registry, has PDB + security context | `charts/flexgateway/` |
| Fumadocs | Integrated in Next.js portal, 7 docs pages exist | `web/content/docs/`, `web/source.config.ts` |
| seed-demo-data.ts | Seed script for demo personas via control plane API | `web/scripts/seed-demo-data.ts` |
| tracecollector block | OTel trace emission pattern established | `internal/block/tracecollector/` |
| Health endpoints | `/healthz` exists on gateway and controlplane | cmd/gateway, cmd/controlplane |

## Gaps (What This Phase Must Close)

### CI/CD Gaps (OPS-01)
- No staging deploy step on merge to main
- No Docker push on merge (only on tag)
- Missing `web` lint/typecheck/build job
- AGE extension not wired in test postgres service
- No benchmark regression gate (benchstat comparison)

### Local Dev Gaps (OPS-02)
- No `.env.example` with all required vars documented
- No `make dev` shortcut that runs compose + seed
- Portal build args not matching dev vs prod env
- No OTel collector sidecar in compose for local trace viewing

### Migrations (OPS-03)
- Migrations exist but not auto-applied at startup (manual `make migrate-up` required)
- No migration status endpoint or startup validation

### Health Endpoint Gaps (OPS-04)
- `/healthz` exists but dependency checks (AGE, OTel, plugins) are stubs
- No machine-readable dependency health JSON

### Self-Monitoring (OPS-05)
- Apiloom does not monitor its own control plane or gateway endpoints
- No internal route registered for `localhost:18081/api/v1/apis` health probe
- No alert on own health degradation

### Backup/Restore (OPS-06)
- No automated pg_dump job, no restore script, no retention policy
- No CronJob in Helm chart

### Logging (OPS-07)
- slog is wired but log level is set at startup only, not hot-reloadable via signal
- No log sampling for high-volume debug paths
- `web` (Next.js) has no structured logging

### Docs Site (OPS-08)
- 7 docs pages exist but content is thin (getting-started, architecture, api-reference, etc.)
- Missing: contributing guide, plugin dev guide, deploy guide (K8s + docker-compose)
- Missing: auto-generated API reference from OpenAPI spec via Scalar embed

### Helm Chart (OPS-09)
- No HPA defined
- No ingress template
- No TLS template
- No resource limits for controlplane (only gateway)
- No liveness/readiness probes in templates for controlplane

### Docker Images (OPS-10)
- Already distroless, but image sizes not verified to be under target
- No multi-arch build verification in CI for both targets
- No SBOM attestation check in CI

### Seed Data (OPS-11)
- `seed-demo-data.ts` exists but covers limited entities
- Missing: all 4 personas (admin, developer, consumer, partner), realistic AI model budgets, routes by type (GraphQL/WebSocket/gRPC/SSE), compliance records

### OTel Collector UI (OPS-12)
- No UI for configuring OTLP export destination
- No control plane API for managing OTel collector config
- tracecollector block writes internal only, no external OTLP push

### Support Infrastructure (OPS-13)
- No in-app help widget
- No FAQ page in docs
- No community links (Discord, GitHub Discussions)

### Release Pipeline (OPS-14)
- Release workflow exists but missing: changelog generation from conventional commits, Helm publish step verification, platform-specific fgctl binaries

### Order-to-Cash Automation (OPS-15)
- Signup → subscribe → key flow is manual (no self-service UI wired)
- No OpenMeter metering integration
- No Stripe webhook handler for subscription lifecycle

### Integration Blocks (EXT-01..05)
- OTel export block: tracecollector writes spans internally; no external OTLP push
- Webhook delivery block: does not exist
- Slack notification block: does not exist
- PagerDuty block: does not exist
- GitHub/GitLab integration: does not exist

## Scope Decisions

### In Scope (This Phase)
- OPS-01: Extend CI with staging deploy, web checks, benchmark regression
- OPS-02: Add `.env.example`, `make dev`, OTel collector in compose
- OPS-03: Auto-migrate on startup (controlplane calls migrate on boot)
- OPS-04: Real dependency health checks in `/healthz`
- OPS-05: Self-monitoring route + alert config
- OPS-06: Backup CronJob (Helm) + pg_dump script
- OPS-07: SIGHUP log level reload, log sampling config
- OPS-08: Complete docs site (5 new pages + Scalar API reference embed)
- OPS-09: HPA + Ingress + TLS in Helm chart
- OPS-10: Image size CI gate (<50MB gateway, <60MB controlplane)
- OPS-11: Full seed script (all personas, all entity types)
- OPS-12: OTel collector export config UI + control plane API
- OPS-13: In-app help widget + FAQ + community links
- OPS-14: Changelog generation + verify release artifacts
- OPS-15: Self-service signup flow (stripe+openmeter wiring — UI only, business logic deferred to v0.8.0)
- EXT-01: OTel export block (external OTLP push from gateway)
- EXT-02: Webhook delivery block (event HTTP POST with retry + signing)
- EXT-03: Slack notification block
- EXT-04: PagerDuty integration block
- EXT-05: GitHub/GitLab integration (PR comments on breaking changes)

### Deferred (Not In This Phase)
- Full OpenMeter+Stripe billing pipeline (v0.8.0: MON-01, MON-02)
- Terraform provider (v0.8.0: INF-03)
- Multi-cluster federation (v0.8.0: INF-01)

## Dependency on Prior Phases
- Phase v07-11 (Security Foundation): audit log, DLP, credential vault — complete
- Phase v07-12 (Zero Trust): mTLS control-data plane — in progress
- Phase v07-13 (Observability): OTel metrics, trace, logs pipelines — in progress

## Architecture Notes

### Integration Blocks
All integration blocks implement the standard Block interface:
```go
type Block interface {
    OnRequest(ctx context.Context, req *proxy.Request) (*proxy.Request, error)
    OnResponse(ctx context.Context, req *proxy.Request, resp *proxy.Response) (*proxy.Response, error)
    Name() string
    Version() string
    ConfigSchema() json.RawMessage
}
```

### OTel Export Block (EXT-01)
Extends tracecollector pattern. Reads OTLP endpoint + auth from ExtraConfig. Uses
`go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp` (already in go.mod).
Never blocks the request path — async export via buffered channel.

### Webhook Block (EXT-02)
Queue-based delivery: OnResponse enqueues event to internal channel. Background worker
delivers with exponential backoff (max 3 retries). Signs payload with HMAC-SHA256.
Stores delivery log in Postgres `webhook_deliveries` table.

### Slack Block (EXT-03)
Calls Slack Incoming Webhooks URL. Alert conditions configurable (error rate > N%, latency > Nms).
Uses same alert evaluation as AO-10 (notification pipeline from Phase v07-09).

### PagerDuty Block (EXT-04)
Creates PagerDuty Events API v2 incidents. Severity mapped from Apiloom alert level
(critical/high/medium/low → critical/error/warning/info).

### GitHub Integration (EXT-05)
Control plane webhook receiver: listens for push events, runs oasdiff against stored spec,
posts PR comment if breaking changes detected. No gateway block needed — pure control plane.

## Solo Founder Constraints
- Zero manual toil: every operational task must have an automated path
- `docker-compose up` must be the entire local dev experience
- `git tag v0.7.0 && git push --tags` must trigger the full release pipeline
- Docs must be self-serve: a developer should be able to go from zero to first API call
  without talking to anyone
