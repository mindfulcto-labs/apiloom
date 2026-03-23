# Phase 6: Partner Hub & Marketplace — Context

**Phase ID:** v08-06-partner-marketplace
**Milestone:** Apiloom v0.8.0
**Date:** 2026-03-23
**Depends On:** v08-05-monetization (for Stripe Connect), v08-04-client-portal (for catalog foundation)

## Problem Statement

There is no partner ecosystem. The marketplace stub exists in the dashboard but is hardcoded.
There is no partner registration, no API product listing workflow, no plugin marketplace, and no
Stripe Connect integration for revenue sharing. The WASM sandbox from v0.7.0 (Wazero) exists but
has no partner-facing submission or review pipeline. Partners cannot earn revenue from Apiloom.

Phase 6 builds all three partner ecosystem pillars: partner onboarding, API product marketplace,
and plugin marketplace with WASM sandbox security.

## What Already Exists (Do Not Redo)

| Asset | State | Location |
|-------|-------|----------|
| WASM sandbox | Wazero v1.11.0, CapabilitySet, fuel metering | `internal/security/` |
| Plugin gRPC host | Plugin lifecycle management | `internal/plugin/` |
| Marketplace stubs | Hardcoded marketplace page | `web/app/(partner)/marketplace/` |
| Partner portal layout | (partner) route group | `web/app/(partner)/` |
| Stripe integration | StripeClient with customer/checkout | `internal/billing/stripe.go` (Phase 5) |
| API catalog | Published APIs with health scores | `internal/controlplane/handler_catalog.go` (Phase 4) |
| Notification system | In-app notifications | `internal/notification/` |

## Gaps (What This Phase Must Close)

### PM-01: Partner Registration and Onboarding
- No partner account type (distinct from consumer and operator)
- Partner registration form at /partner/register does not exist
- No review/approval workflow for partner applications
- Stripe Connect account creation not implemented

### PM-02: API Product Marketplace
- API catalog shows Apiloom's own APIs — no partner-submitted products
- No API product submission: upload spec, define pricing, set SLA
- No review and approval pipeline for partner API products
- Partner analytics (views, subscriptions, revenue) not implemented

### PM-03: Plugin Marketplace with WASM Sandbox
- WASM sandbox exists but no partner submission portal
- Plugin listing, install, and configure UI not implemented
- Plugin security review pipeline (automated + manual) not implemented
- Runtime plugin monitoring (anomalous behavior detection) not implemented

### PM-04: Revenue Sharing via Stripe Connect
- Stripe Connect partner payouts not implemented
- 85/15 revenue split calculation not implemented
- Monthly payout cycle not automated
- Partner revenue dashboard showing earnings/subscribers/churn stubs only

### PM-05: Partner Analytics Dashboard
- Partner analytics page shows stub data
- No real views, subscriptions, revenue, churn data per partner API product
- No payout history

## Key Design Decisions

- **Partners are a separate account type** — `partner_accounts` table with fields: company_name, contact_email, tier (community|certified|strategic), stripe_connect_id, status (pending|approved|suspended). Separate from operators (Zitadel) and consumers (portal_users).
- **API products are separate from internal routes** — `api_products` table: partner-submitted APIs listed in the marketplace. When a consumer subscribes to a partner API product, Apiloom proxies to the partner's backend. The route is auto-created in the gateway pointing to the partner's URL.
- **Plugin sandbox uses existing Wazero** — plugin submission creates a `marketplace_plugins` record with WASM binary stored in Postgres as BYTEA. At install time, the binary is extracted and loaded into Wazero. Do NOT store WASM binaries in the filesystem (Kubernetes pods are ephemeral).
- **Revenue split calculation** — metering_events.cost_usd for partner API products is split: 85% partner, 15% platform. Stripe Connect transfers computed and batched monthly. Test with Stripe test mode before production.
- **Plugin security pipeline** — automated scan: check binary size (<10MB), validate WASM format, run capability declaration check. Manual review flag: `review_required: true` for plugins requesting network or storage capabilities. Automated using govulncheck equivalent for WASM when available, otherwise size + format checks only.

## Phase Requirements (IDs to Reference)

- PM-01: Partner registration and onboarding
- PM-02: API product marketplace (listing, pricing, docs)
- PM-03: Plugin marketplace with WASM sandbox security
- PM-04: Revenue sharing via Stripe Connect (85/15)
- PM-05: Partner analytics and payout dashboard

## Success Criteria

1. Partner registers at /partner/register, receives approval notification within workflow
2. Partner submits API product with spec + pricing, appears in catalog after approval
3. Consumer subscribes to partner API product, traffic proxied to partner's backend
4. Plugin marketplace: install plugin from marketplace → loads into block chain on next request
5. Revenue split: 85% of partner API revenue transferred to partner Stripe Connect account monthly
6. Partner analytics page shows real views, subscribers, revenue per API product
