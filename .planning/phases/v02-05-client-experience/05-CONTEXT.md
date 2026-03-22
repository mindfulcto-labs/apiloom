# Phase 5: Minimal Client Experience - Context

**Gathered:** 2026-03-22
**Source:** PRD-PLATFORM.md

<domain>
## Phase Boundary

Phase 5 creates the minimal external developer experience: Scalar API docs embedded in the portal, a simple client portal (sign up, browse API catalog, subscribe to free tier, generate API key, see usage). This is the MVP for external developers.

**What ships:** Scalar API reference embed, API catalog page, subscription flow, API key self-service, basic usage dashboard. All under the (client) route group.

**What does NOT ship:** Full billing (v0.3.0), team management (v0.3.0), SDK generation (v0.3.0), webhook subscription UI (v0.3.0).
</domain>

<decisions>
## Implementation Decisions

### Scalar API Docs (CLI-5.1)
- Embed Scalar as an iframe or script tag per API
- Auto-generated from OpenAPI specs in the API catalog
- "Try It" sandbox pre-filled with user's test API key
- Code examples in curl, Python, Go, JavaScript

### Client Portal (CLI-5.2)
- Sign up / sign in via mock auth (same as internal, different role)
- Fast path: skip org creation for solo devs, auto-free-tier
- API catalog: browse published APIs with search, categories
- API detail: description, health score, Scalar docs embed
- Subscribe to free tier (one click)
- Generate test + production API keys
- Usage dashboard: requests, errors, latency per API

### Pages (under (client) route group)
1. /catalog — API catalog with search and categories
2. /catalog/[id] — API detail with Scalar docs, subscribe button
3. /keys — API key management (create, rotate, revoke)
4. /usage — Usage dashboard
5. /getting-started — Quick start guide

### Claude's Discretion
- Scalar embed configuration
- API catalog data model (published APIs)
- How subscription works without billing (just flag + key generation)
- Usage dashboard chart configuration
</decisions>

---
*Phase: v02-05-client-experience*
