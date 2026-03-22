# Phase 6: Control Plane API - Context

**Gathered:** 2026-03-21
**Status:** Ready for planning
**Source:** PRD Express Path (PRD.md)

<domain>
## Phase Boundary

Phase 6 delivers the REST API for managing all gateway resources. This is the control plane — the management layer that platform engineers and automation tools interact with. It exposes CRUD for routes, backends, consumers, API keys, AI models, rate limit configs, and token budgets.

**What ships:** REST API at /api/v1/ with full CRUD, OpenAPI 3.0 spec, input validation, cursor-based pagination, filtering, auth via API key or JWT, versioned endpoints.

**What does NOT ship:** Web dashboard (FR-6.2, P1 — Next.js, defer to later), consumer self-service (FR-6.3, P2), Kong config import (FR-6.4, P2). These build on top of the API.
</domain>

<decisions>
## Implementation Decisions

### REST API (REQ-6.1) [P0]
- Base path: /api/v1/
- Resources: routes, backends, consumers, api-keys, ai-models, rate-limit-configs, token-budgets
- Full CRUD: POST (create), GET (list + get), PUT (update), DELETE
- OpenAPI 3.0 spec at api/openapi/v1.yaml
- Input validation with descriptive field-level errors
- Cursor-based pagination (not offset)
- Filtering and sorting on list endpoints
- Auth: reuse JWT and API key blocks from Phase 2
- RFC 7807 Problem Details for errors (reuse ProblemError from Phase 2)
- chi router (consistent with gateway server)

### Architecture
- Separate binary: cmd/controlplane/main.go (already stubbed)
- Talks to same Postgres as gateway (shared config store)
- Uses existing ConfigStore and ConsumerStore from Phase 1-2
- Adds new store methods as needed for CRUD operations
- Control plane does NOT process live traffic — management only

### Claude's Discretion
- Handler/service/store layering within internal/controlplane/
- OpenAPI spec authoring approach
- Pagination cursor encoding
- Sort/filter query parameter conventions
- How to structure the controlplane binary startup
</decisions>

<specifics>
## API Endpoints

### Routes
- POST   /api/v1/routes
- GET    /api/v1/routes
- GET    /api/v1/routes/:id
- PUT    /api/v1/routes/:id
- DELETE /api/v1/routes/:id

### Backends
- POST   /api/v1/backends
- GET    /api/v1/backends
- GET    /api/v1/backends/:id
- PUT    /api/v1/backends/:id
- DELETE /api/v1/backends/:id

### Consumers
- POST   /api/v1/consumers
- GET    /api/v1/consumers
- GET    /api/v1/consumers/:id
- PUT    /api/v1/consumers/:id
- DELETE /api/v1/consumers/:id

### API Keys (under consumers)
- POST   /api/v1/consumers/:id/keys
- GET    /api/v1/consumers/:id/keys
- POST   /api/v1/consumers/:id/keys/:keyId/rotate
- DELETE /api/v1/consumers/:id/keys/:keyId

### AI Models
- POST   /api/v1/ai/models
- GET    /api/v1/ai/models
- PUT    /api/v1/ai/models/:id
- DELETE /api/v1/ai/models/:id

### Token Budgets
- POST   /api/v1/ai/budgets
- GET    /api/v1/ai/budgets
- PUT    /api/v1/ai/budgets/:id
- DELETE /api/v1/ai/budgets/:id

### Status
- GET    /api/v1/status (gateway health, stats)
</specifics>

<deferred>
## Deferred
- Web dashboard (FR-6.2, P1 — Next.js, separate project)
- Consumer self-service portal (FR-6.3, P2)
- Kong config import (FR-6.4, P2)
- Rate limit config endpoints (can be added later)
</deferred>

---

*Phase: 06-control-plane-api*
*Context gathered: 2026-03-21 via PRD Express Path*
