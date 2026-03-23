# Phase 2: Deploy & Version Intelligence — Context

**Phase ID:** v08-02-deploy-version
**Milestone:** Apiloom v0.8.0
**Date:** 2026-03-23
**Depends On:** v08-01-lifecycle-core (for spec + ontology foundations)

## Problem Statement

API deployments are currently blind. When you deploy v3 of /payments you don't know: which consumers
are still on v2, which have active webhooks, how response shapes compare between versions, or whether
the canary is performing semantically better or worse. Breaking changes are discovered when consumers
complain. Multi-environment drift is invisible. Config management is done by hand via the dashboard
UI — no GitOps, no `plan before apply`, no diff.

Phase 2 adds the layer of intelligence that connects deployment events to the ontology: every
deployment is annotated with consumer impact, canary analysis is semantic (response shape, not just
error rate), and the platform becomes GitOps-native with `apiloom plan/apply/diff`.

## What Already Exists (Do Not Redo)

| Asset | State | Location |
|-------|-------|----------|
| Declarative importer | GitOps-style config import from YAML | `internal/declarative/` |
| Route/backend CRUD | Full REST API for routes and backends | `internal/controlplane/` |
| Ontology graph | Consumer subscriptions, route ownership | `internal/ontology/` |
| Schema fingerprints | Track response shape changes | `internal/block/schemafp/` |
| Audit log | Every mutation recorded with before/after diff | `internal/audit/` |
| fgctl binary | CLI framework exists | `cmd/fgctl/` |
| Migration infra | golang-migrate, numbered SQL files | `internal/config/migrations/` |
| A/B traffic splitting | Not implemented as canary — needs extension | N/A |

## Gaps (What This Phase Must Close)

### DV-01: Ontology-Aware Deployment Annotation
- Deployments do not query ontology for consumer impact before executing
- No consumer impact summary generated on deploy: "7 consumers on v2, 3 have webhooks"
- Migration guide auto-generation not implemented
- `GET /api/v1/deployments/{id}/impact` endpoint does not exist

### DV-02: Intelligent Canary with Semantic Comparison
- No canary/traffic-splitting feature exists
- No semantic comparison between canary and stable (response shape diff, not just error rates)
- Auto-rollback on quality degradation not implemented
- `POST /api/v1/canaries` and `GET /api/v1/canaries/{id}/analysis` endpoints do not exist

### DV-03: API-Native GitOps (apiloom plan/apply/diff)
- `internal/declarative/` exists but fgctl CLI does not expose plan/apply/diff subcommands
- `apiloom plan` (Terraform-style preview) not implemented
- `apiloom diff` (live state vs declared state) not implemented
- Drift detection (alert when live config diverges from last-applied declarative state) not implemented

### DV-04: Version Lifecycle Management
- No version tracking: routes do not have a version field
- No graduated sunset pipeline (Active → Deprecated → Degraded → Gone → Removed)
- No migration guide generation (code examples per consumer)
- `Sunset` HTTP header not injected on deprecated routes

### DV-05: Environment Promotion
- No dev/staging/prod environment concept
- No environment-to-environment promotion (promote route config from staging to prod)
- Consistency enforcement between environments not implemented

## Key Design Decisions

- **Canary is a block, not a separate service** — `internal/block/canary/` implements traffic splitting using request hashing. The canary block reads the canary config (split percentage, analysis window) from ExtraConfig.
- **Semantic comparison uses schema fingerprints** — diff fingerprints between canary and stable to detect response shape changes, not just status code distribution.
- **Version field added to routes table** — migration adds `version TEXT NOT NULL DEFAULT 'v1'` and `status TEXT NOT NULL DEFAULT 'active'` (active | deprecated | degraded | gone | removed).
- **Sunset header injection** — a new SunsetBlock reads route status from config and injects `Sunset: <date>` and `Deprecation: true` headers for deprecated routes. Link header points to migration guide.
- **GitOps plan = dry-run import** — `apiloom plan` calls `internal/declarative/` import with `dryRun=true` flag and returns a structured diff. No new import logic needed.
- **Environments are first-class orgs** — dev/staging/prod are separate org records with a `parent_org_id` for grouping. Promotion copies route configs from source org to target org with a confirmation step.

## Phase Requirements (IDs to Reference)

- DV-01: Ontology-aware deployment with consumer impact analysis
- DV-02: Intelligent canary with semantic comparison and auto-rollback
- DV-03: API-native GitOps (`apiloom plan/apply/diff`)
- DV-04: Version lifecycle management with graduated sunset pipeline
- DV-05: Environment promotion (dev → staging → prod)

## Success Criteria

1. `GET /api/v1/deployments/{id}/impact` returns affected consumers with daily call volumes and webhook counts
2. Canary block splits traffic by configured percentage and records response shape fingerprints per variant
3. `apiloom plan config.yaml` shows Terraform-style diff without applying changes
4. `apiloom apply config.yaml` applies declarative config and returns convergence time
5. Route `Sunset` header injected automatically for deprecated routes
6. `POST /api/v1/routes/{id}/promote` copies route to target environment with consistency check
