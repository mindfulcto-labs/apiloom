# Phase 13: Documentation & Support — Context

**Phase ID:** v08-13-docs-support
**Milestone:** Apiloom v0.8.0
**Date:** 2026-03-23

## Problem Statement

Apiloom has a Fumadocs-powered docs site with basic content from v07-14. But "basic" means a
developer coming to Apiloom cold cannot go from zero to first API call without reading scattered
README files. There is no CE-specific docs site, no enterprise docs behind auth, no installation
guides for each target platform, no cloud marketplace listings, no CNCF sandbox application
package, and no support system. Without documentation, adoption stalls. Without a support system,
the solo founder is the support team. This phase closes all of it.

## What Already Exists (Do Not Redo)

| Asset | State | Location |
|-------|-------|----------|
| Fumadocs | Integrated in Next.js portal, framework configured | `web/content/docs/`, `web/source.config.ts` |
| Docs pages (7) | getting-started, architecture, api-reference, contributing, plugin-dev, deployment, FAQ | `web/content/docs/` |
| Scalar embed | API reference embed in docs | v07-14 |
| In-app help widget | Help button + FAQ | v07-14 |
| docker-compose | 5 services working | `docker-compose.yml` |
| Helm chart | Production-grade chart with HPA, Ingress, PDB | `charts/flexgateway/` |
| GitHub Actions | CI/CD with release pipeline | `.github/workflows/` |
| AI Providers | OpenAI, Anthropic adapters | `internal/ai/` |

## Gaps (What This Phase Must Close)

### CE Docs Site (DOCS-01)
- Existing docs cover architecture but not hands-on installation
- No CE-specific getting started guide (gateway only, no commercial features)
- No block reference documentation (each block's config options documented)
- No plugin SDK development guide with working examples
- Missing: platform comparisons, migration guides

### Enterprise Docs (DOCS-02)
- No enterprise docs section with gating
- No multi-cluster federation guide
- No compliance engine configuration guide
- No SSO/SCIM setup guide

### Install Guides (DOCS-03)
- Deployment guide exists but is a single page covering all platforms superficially
- No dedicated Docker install guide (step-by-step including first route creation)
- No dedicated Helm/Kubernetes guide (values.yaml reference)
- No AWS ECS install guide
- No GCP Cloud Run guide
- No Azure Container Apps guide

### One-Line Install Scripts (DOCS-04)
- No curl-pipe-bash install scripts per OS
- No Homebrew tap for macOS fgctl install
- No deb/rpm packages for Linux

### Cloud Marketplace (DOCS-05)
- No AWS Marketplace listing preparation
- No GCP Marketplace listing
- No Azure Marketplace listing
- These require specific deployment templates and listing content

### CNCF Application (DOCS-06)
- No CNCF Sandbox application package prepared
- Requires: architecture documentation, governance model, security disclosures, community health files

### Support System (DOCS-07)
- No support ticket system
- In-app help widget exists but has no ticket creation path
- SupportAgent referenced in PRD but not implemented
- No knowledge base

## Scope Decisions

### In Scope
- DOCS-01: CE docs site — complete block reference, 3 new guides (quick start, plugin SDK, comparisons)
- DOCS-03: Dedicated Docker and Kubernetes/Helm install guides (detailed step-by-step)
- DOCS-04: One-line install scripts for macOS (brew), Linux (deb/rpm), and generic curl
- DOCS-05: AWS Marketplace listing assets (deployment template + listing content) — GCP/Azure prep only
- DOCS-06: CNCF Sandbox application package — governance model, architecture doc, community health files
- DOCS-07: Support ticketing — GitHub Issues template-based workflow + SupportAgent triage via AI classification

### Deferred
- DOCS-02: Enterprise docs behind auth (v0.9.0 — requires auth-gated routing for docs)
- GCP Cloud Marketplace actual listing (requires manual GCP process — guide only)
- Azure Marketplace actual listing (requires manual process — guide only)
- deb/rpm packages (v0.9.0 — requires package signing infrastructure)

## Architecture Notes

### Docs Site Structure
```
web/content/docs/
  quick-start.mdx          — CE: from zero to first proxied request in 5 minutes
  blocks/
    auth-jwt.mdx           — JWT auth block config reference
    auth-apikey.mdx        — API key auth block
    ratelimit.mdx          — Rate limiting block
    cors.mdx               — CORS block
    transform.mdx          — Request/response transform
    dlp.mdx                — DLP/PII scanning
    compliance.mdx         — Compliance block
    feature-flags.mdx      — Feature flags block
  plugin-sdk.mdx           — Building plugins (Go native, gRPC, WASM)
  comparisons.mdx          — Apiloom vs Kong vs AWS API Gateway vs Backstage
  install/
    docker.mdx             — Docker Compose install
    kubernetes.mdx         — Helm install
    aws-ecs.mdx            — AWS ECS deploy
```

### SupportAgent Design
```
POST /api/v1/support/tickets
{
    "subject": "Getting 401 on all routes after upgrading to v0.8.0",
    "description": "...",
    "category": "technical|billing|feature"
}
```

SupportAgent flow:
1. Receive ticket
2. AI classification: technical / billing / feature / bug
3. Similarity search against resolved tickets knowledge base (pgvector)
4. If similarity > 0.85: auto-reply with matched resolution
5. If < 0.85: create GitHub Issue (via GitHub API), assign label, notify via email
6. Return ticket_id to caller
