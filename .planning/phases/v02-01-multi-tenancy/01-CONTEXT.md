# Phase 1: Multi-Tenancy Foundation - Context

**Gathered:** 2026-03-21
**Status:** Ready for planning
**Source:** PRD-PLATFORM.md (revised)

<domain>
## Phase Boundary

Phase 1 retrofits multi-tenancy into the v0.1.0 codebase: organizations, teams, members with roles, organization_id on ALL existing tables, Postgres Row-Level Security for tenant isolation, org-scoped LISTEN/NOTIFY, and a bulk import system (fgctl apply/import/export/diff) so the first customer can import 60 APIs in minutes, not days.

**What ships:** Multi-tenant data model, RLS isolation (verified with 2-org test), org-scoped stores, fgctl CLI with OpenAPI import, declarative config apply/export/diff.

**What does NOT ship:** Portal UI (Phase 2), Zitadel/OpenFGA integration (Phase 2), client portal (Phase 5).

**CRITICAL:** No other phase starts until multi-tenancy has integration tests proving zero cross-tenant data leakage.
</domain>

<decisions>
## Implementation Decisions

### Organizations Schema
- organizations (id UUID, name, slug UNIQUE, metadata JSONB, settings JSONB, billing_email, created_at, updated_at)
- teams (id, organization_id FK, name, metadata JSONB, created_at)
- members (id, organization_id FK, team_id FK nullable, user_id TEXT, role TEXT, created_at)
- Roles: platform_admin, org_admin, developer, viewer

### Multi-Tenancy Retrofit
- Add organization_id to: routes, backends, consumers, api_keys, rate_limit_counters, ai_models, ai_usage_log, token_budgets, plugins, relationships
- Migration strategy: add nullable → create default org → backfill → NOT NULL → indexes
- Unique constraints: (name) → (organization_id, name) for routes, backends, consumers
- RLS policy: USING (organization_id = current_setting('app.current_org')::uuid)
- SET app.current_org in connection/transaction context

### Store Updates
- ~30+ query methods across: config/store.go, config/consumer_store.go, controlplane/store.go, block/ratelimit/store.go, plugin/store.go
- All LISTEN/NOTIFY payloads include organization_id
- Org-scoped notification channels

### Bulk Import (P0 — first customer needs this)
- fgctl import openapi ./specs/payments.yaml → auto-generate routes + backends
- fgctl apply -f routes.yaml → create/update from declarative config
- fgctl export -o routes.yaml → dump current config
- fgctl diff → show pending changes before apply
- Portal UI import: drag-and-drop OpenAPI spec (Phase 3)

### RLS Testing
- Create 2 organizations in test
- Populate both with different routes, consumers, keys
- Verify EVERY query returns only the correct org's data
- Verify LISTEN/NOTIFY delivers only to the correct org's listeners

### Claude's Discretion
- Exact migration SQL
- fgctl CLI framework (cobra already stubbed in cmd/fgctl/)
- OpenAPI spec parsing library choice
- Config YAML schema design
- How to set app.current_org in pgx connection context
</decisions>

<deferred>
## Deferred
- Portal UI for import (Phase 3)
- Zitadel user-to-org mapping (Phase 2)
- OpenFGA permission checks (Phase 2)
</deferred>

---

*Phase: v02-01-multi-tenancy*
*Context gathered: 2026-03-21 via PRD Express Path*
