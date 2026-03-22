---
gsd_state_version: 1.0
milestone: v0.1
milestone_name: milestone
status: unknown
stopped_at: Completed v02-06-01-PLAN.md
last_updated: "2026-03-22T01:31:00Z"
progress:
  total_phases: 6
  completed_phases: 6
  total_plans: 26
  completed_plans: 26
---

# Project State — FlexGateway

## Current Milestone
v0.2.0 — Unified Control Plane

## Current Phase
Phase 6: Docs and Polish (In Progress)

## Progress
Plan 3 of 3 complete | [====================] 100%

## Last Session
- **Timestamp:** 2026-03-22T01:37:03Z
- **Stopped At:** Completed v02-06-03-PLAN.md

## Completed Phases (v0.2.0)
- Phase 1: Multi-Tenancy Foundation (4 plans, complete)
- Phase 2: Design System Foundation (3 plans, complete)
- Phase 3: Internal Portal (5/5 plans complete)
- Phase 4: MCP Server (4/4 plans complete)
- Phase 5: Client Experience (2/2 plans complete)
- Phase 6: Docs and Polish (3/3 plans complete)

## Completed Milestones
- v0.1.0 — Gateway Core (8 phases, 32 plans, all complete)

## Key Decisions
- SET LOCAL for app.current_org uses string formatting (Postgres SET doesn't support $1 params)
- flexgateway_app non-superuser role created for RLS enforcement (superusers bypass RLS)
- Org context helpers stay in config package (no circular imports, simpler than internal/tenant)
- Rate limit keys prefixed with org UUID via OrgScopedKey for per-org isolation
- rate_limit_counters skips FK constraint (UNLOGGED table, WAL overhead not worth it)
- Default org uses well-known UUID 00000000-0000-0000-0000-000000000001 for deterministic backfill
- Composable architecture: Zitadel, OpenFGA, OpenMeter, Scalar, Fumadocs
- Lago dropped (AGPL) — replaced with OpenMeter (Apache 2.0)
- Ontology deferred to v0.4.0 — v0.2.0 focuses on unified control plane
- Multi-tenancy via Postgres RLS
- Auth boundary: data plane = JWT/APIKey blocks, portal = Zitadel, authz = OpenFGA
- Day 1 data capture: 7 data types for future intelligence
- First customer: 60 APIs, ready to pay
- kin-openapi library for OpenAPI parsing (supports 3.0 and 3.1, well-maintained)
- Route config uses Lura-compatible JSON structure (endpoint, method, backend host array)
- Importer package kept pure (no HTTP) -- CLI handles API interaction
- APIClient interface uses name-based operations for declarative config (not UUID)
- JSON normalization for config comparison handles cross-parser type differences
- Apply executes in ordered phases: create backends, update backends, create/update routes, delete routes, delete backends
- Next.js 16 (latest) used for web portal -- shadcn/ui v4 with base-ui primitives and OKLCH color tokens
- Dark-first theme: html class="dark", #326CE5 primary accent, #0A0A0B background
- shadcn/ui v4 base-nova style uses render prop composition (not Radix asChild)
- Sonner replaces deprecated toast in shadcn v4
- shadcn chart primitives (ChartContainer/ChartTooltip) as base, custom LineChart/BarChart wrappers in charts.tsx
- CHART_COLORS uses CSS custom properties (var(--chart-N)) for theme-consistent chart palette
- Cookie-based mock sessions (fg-session) for dev, Zitadel OIDC deferred to production deployment
- 4 auth roles: owner > admin > developer > viewer with ROLE_PERMISSIONS map
- cmdk command palette with custom overlay (not Radix Dialog) for base-ui compatibility
- Sidebar/theme state persisted to localStorage via Zustand persist middleware
- API client reads Bearer token from Zustand auth store via getState() (non-reactive, per-request)
- crudResource generic reduces boilerplate for 6 resource types with consistent list/get/create/update/delete
- Mutation hooks invalidate both resource and status query keys for dashboard count consistency
- createColumns factory pattern for DataTable column defs with edit/delete callbacks
- Native HTML checkbox for row selection (no Checkbox component dependency needed)
- DataTable enhanced with row selection support via onRowSelectionChange prop
- date-fns added for relative time formatting (formatDistanceToNow) in consumer and key tables
- ConsumerForm stores plan/team in metadata object fields matching existing API structure
- One-time key display pattern: Dialog with readonly Input + Copy + warning, key never shown again after close
- SSE mock fallback triggers after 3s connection failure, generates data every 2s with random variance
- Traffic history capped at 120 points to prevent memory growth
- Budget utilization color thresholds: green <50%, amber 50-80%, red >80%
- Audit timeline uses flexbox vertical layout with colored dots, not a third-party timeline library
- Plugins rendered as cards (not DataTable) for richer visual layout with toggle/reorder controls
- Switch component built from @base-ui/react/switch to match project's base-ui conventions
- Rollback is append-only: creates new version with old snapshot, never deletes history
- Config version numbers auto-increment per org via COALESCE(MAX(version), 0) + 1 subquery
- List endpoint strips snapshot JSONB for bandwidth, get endpoint returns full version
- Webhook signing secrets generated server-side with crypto/rand (whsec_ prefix), shown once on creation
- SSRF prevention blocks private IPs, localhost, and cloud metadata endpoints at webhook URL validation
- Webhook emitter uses non-blocking buffered channel (256) -- drops events rather than blocking request handlers
- Newline-delimited JSON for MCP stdio transport (simpler than Content-Length framing)
- MCP budget exceeded returns tool isError result (not JSON-RPC error) for clear client feedback
- MCP search does client-side keyword filtering (no server-side search endpoint yet)
- Traffic stats and request logs synthesized from /api/v1/status until dedicated metrics endpoint ships
- Config diff uses top-level JSON key comparison (added/removed/changed) without recursive diffing
- Zustand store in mock-catalog.ts for client subscriptions, keys, and usage (co-located with mock data)
- Client API key format: fgk_{type}_{random24chars}, prefix displayed, full key shown once on creation
- FLEXGATEWAY_MCP_KEY env var provides API key fallback for fgctl mcp serve
- Scalar loaded via next/dynamic ssr:false (requires browser APIs)
- Client sidebar is separate component tree from internal portal sidebar
- Login page detects client role and redirects to /catalog instead of /dashboard
- 5 auth roles now: owner > admin > developer > viewer + client (client is separate portal)

- ErrorBoundary uses class component (React requirement for error boundaries)
- Onboarding state persisted in localStorage with fg- prefixed keys
- what/why/action pattern for all error display components (ApiError, ErrorBoundary fallback)
- fumadocs-mdx v14 uses defineDocs + source.config.ts (not deprecated createMDXSource)
- RootProvider from fumadocs-ui/provider/next required for framework integration
- Import from @/.source/server for generated type-safe content bindings
- Portal Dockerfile: 3-stage standalone build (deps, build, runner) with node:20-alpine
- Portal docker-compose port 13000 (consistent 1XXXX pattern)
- Playwright chromium-only for E2E speed (firefox/webkit deferred)
- webServer config in playwright auto-starts pnpm dev for local runs

## Blockers
None
