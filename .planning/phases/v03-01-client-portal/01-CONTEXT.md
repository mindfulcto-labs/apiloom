# Phase 1: Full Client Portal - Context (v0.3.0)

**Gathered:** 2026-03-22
**Source:** PRD-PLATFORM.md

<domain>
## Phase Boundary

Phase 1 of v0.3.0 extends the minimal client portal from v0.2.0 into a full self-service experience: organization and team management, restricted API key permissions with granular scopes, webhook subscription management, SDK generation from OpenAPI specs, and per-API getting started guides.

**What ships:** Org/team CRUD in client portal, restricted API keys, webhook endpoint management + delivery logs, auto-generated SDK code, per-API quick start guides.

**Builds on:** v0.2.0 Phase 5 (minimal client portal with catalog, keys, usage).
</domain>

<decisions>
## Implementation Decisions

### Organization & Team Management (CP-1.1)
- Client portal users can create organizations (already in Zitadel mock)
- Team creation within org
- Invite members (email-based, role assignment)
- Org settings page (name, slug, billing email)
- Team settings page

### Per-Org Branding (CP-1.2) [P1]
- Logo upload (stored as URL, displayed in portal header)
- Custom accent color (CSS variable override)
- Applied to client portal only (not internal portal)

### Restricted API Keys (CP-1.3)
- Key permissions: read, write, or specific API scopes
- Scope format: api:{api_id}:{permission} (e.g., api:payments:read)
- Permission check in gateway auth middleware
- Key creation UI with scope selector
- Migration: add permissions JSONB column to api_keys table

### Webhook Subscriptions (CP-1.4)
- Client portal page for managing webhook endpoints
- Register URL, select event types, view signing secret
- Delivery log viewer (status, response code, latency, retry count)
- Test webhook button (sends a test event)
- Uses webhook system from v0.2.0 Phase 4

### SDK Generation (CP-1.5) [P1]
- Auto-generate client SDKs from OpenAPI spec
- Languages: curl, Python, Go, JavaScript/TypeScript
- Display inline on API detail page
- Download as zip per language

### Per-API Guides (CP-1.6)
- Auto-generated getting started for each API
- Steps: subscribe → get key → install SDK → first call
- Code examples pre-filled with user's API key
- Custom content support (markdown editor for API owners)

### Claude's Discretion
- Exact UI layout for org/team management
- SDK code template structure
- Webhook delivery log pagination
- How restricted keys integrate with existing auth middleware
</decisions>

---
*Phase: v03-01-client-portal*
