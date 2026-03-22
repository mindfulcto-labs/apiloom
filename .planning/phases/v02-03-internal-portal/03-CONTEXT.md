# Phase 3: Internal Developer Portal - Context

**Gathered:** 2026-03-22
**Status:** Ready for planning
**Source:** PRD-PLATFORM.md

<domain>
## Phase Boundary

Phase 3 builds the actual internal portal pages — the views that platform engineers use daily to manage their API ecosystem. Uses the design system and portal shell from Phase 2, fetches data from the control plane API built in v0.1.0.

**What ships:** Route management (CRUD + bulk), consumer management, real-time traffic dashboard, AI gateway dashboard, request log viewer (debugging workbench), audit log, plugin management UI.

**What does NOT ship:** Client portal pages (Phase 5), partner portal (v0.3.0+), ontology visualization (v0.4.0).
</domain>

<decisions>
## Implementation Decisions

### Data Fetching
- TanStack Query for all API calls to control plane
- Control plane API at http://localhost:18081/api/v1/ (docker compose) or configurable
- Server components where possible, client components for interactive elements
- SSE for real-time traffic dashboard updates

### Pages (all under (internal) route group)
1. /dashboard — overview with key metrics, recent activity
2. /routes — route list with DataTable, CRUD operations
3. /routes/[id] — route detail (config, traffic, consumers)
4. /consumers — consumer list, key management
5. /consumers/[id] — consumer detail (keys, usage, subscriptions)
6. /traffic — real-time traffic dashboard
7. /ai — AI gateway dashboard (tokens, cost, budgets)
8. /logs — request log viewer (debugging workbench)
9. /audit — audit log timeline
10. /plugins — plugin management

### API Client
- TypeScript API client for control plane REST API
- Auto-typed from Go structs or OpenAPI spec
- Handles pagination, error mapping, auth headers

### Claude's Discretion
- Exact page layout and component composition
- How to structure the API client
- SSE implementation for real-time updates
- Chart configurations for dashboards
</decisions>

<deferred>
- Ontology graph visualization (v0.4.0)
- Full-text search across entities (v0.4.0)
- Alert configuration UI (v0.4.0)
</deferred>

---

*Phase: v02-03-internal-portal*
