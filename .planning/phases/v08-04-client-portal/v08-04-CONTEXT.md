# Phase 4: Client Portal — Context

**Phase ID:** v08-04-client-portal
**Milestone:** Apiloom v0.8.0
**Date:** 2026-03-23
**Depends On:** v08-03-monitor-deprecate (for consumer health foundation)

## Problem Statement

External developers have no self-service surface. They cannot browse APIs, sign up, get a key, and
make their first call without contacting someone. The client portal stubs that exist today return
hardcoded data. There is no real authentication for external consumers (the existing auth is for
internal operators). There is no API catalog, no guided onboarding flow, no team management, and
no webhook management UI.

The PRD target is: signup → first successful API call < 5 minutes.

## What Already Exists (Do Not Redo)

| Asset | State | Location |
|-------|-------|----------|
| Client portal layout | (client) route group with sidebar | `web/app/(client)/` |
| Consumer CRUD API | Create/read/update/delete consumers | `internal/controlplane/` |
| API key management | Key generation, rotation, CRUD | `internal/controlplane/` |
| Webhook delivery | Registry + delivery pipeline | `internal/webhook/` |
| Zitadel integration | SSO/OIDC for internal operators | `internal/identity/` |
| Consumer health page | From Phase 3 | `web/app/(client)/health/` |
| Notification system | In-app notifications | `internal/notification/` |
| OpenFGA authz stub | StubAuthorizer exists | `internal/authz/` |

## Gaps (What This Phase Must Close)

### CP-01: API Catalog with AI-Powered Search
- No public API catalog endpoint — only internal org-scoped routes
- No AI-powered search ("I need an API for payments in Europe")
- No health score per published API
- No recommendation engine
- Published API listing at `GET /api/v1/portal/catalog` does not exist

### CP-02: Self-Service Onboarding
- External consumer signup route does not exist
- No guided first-call experience (spec → key → try-it → code snippet)
- Signup page at `/login` only handles internal operators (Zitadel redirect)
- Consumer JWT issuance for external users not implemented

### CP-03: Consumer Dashboard (usage, errors, billing, keys)
- Consumer dashboard stubs exist but data is hardcoded
- Real usage data from request_traces not wired
- Billing summary (current usage, plan, next invoice) not implemented (pre-monetization)
- Key rotation UI exists but does not call real API

### CP-04: Team Management + RBAC
- No team concept for external consumers
- OpenFGA authz is stubbed (StubAuthorizer)
- No team invite flow
- `POST /api/v1/portal/teams` does not exist

### CP-05: Webhook Management + SDK Downloads
- Webhook management stub exists but no real CRUD in client portal context
- SDK download links are placeholder — no actual generated SDKs yet (Phase 7)
- Webhook test (fire a test event) not implemented

## Key Design Decisions

- **Consumer auth is separate from operator auth** — external consumers authenticate with API keys (symmetric key + org scoping), not Zitadel. The client portal pages use the same Next.js app but with a separate auth provider (NextAuth with API key credential provider, or simple JWT issued by the control plane at signup).
- **API catalog is org-scoped public view** — published APIs are those with `published: true` flag on the API record. The catalog endpoint requires no auth for read access.
- **Self-service signup creates a Consumer record** — not a Zitadel user. Email + password stored in consumers table (bcrypt, cost >= 12 per security rules). JWT signed by control plane.
- **OpenFGA integration** — Phase 4 promotes StubAuthorizer to a real OpenFGA client for team RBAC. OpenFGA is self-hosted (already mentioned in v0.5.0 compliance phase). Fallback: if OpenFGA URL not configured, use StubAuthorizer (allow-all for solo dev mode).
- **Webhook test event** — "test" button on webhook page calls `POST /api/v1/webhooks/{id}/test` which fires a `ping` event with `{"type": "ping", "timestamp": "..."}` payload to the registered URL.
- **Scalar integration for Try-It** — the catalog detail page embeds a Scalar `<script>` tag pointing at the API's OpenAPI spec URL. Consumer's test API key is pre-filled via Scalar's `defaultHttpClient.headers` config.

## Phase Requirements (IDs to Reference)

- CP-01: API catalog with AI-powered search and recommendations
- CP-02: Self-service onboarding (signup → first call < 5 minutes)
- CP-03: Consumer dashboard (usage, errors, billing, keys)
- CP-04: Team management and RBAC via OpenFGA
- CP-05: Webhook management and SDK downloads

## Success Criteria

1. External developer can sign up at /portal/signup and receive a JWT within 30 seconds
2. API catalog loads at /portal/catalog with real published APIs, health scores, pricing
3. Consumer can get a test API key and see pre-filled Scalar Try-It sandbox in < 5 minutes from signup
4. Consumer dashboard shows real error rates and usage from request_traces
5. Team invite sends email (or in-app notification) and new member can access the org's portal
6. Webhook test button fires ping event and shows delivery result
