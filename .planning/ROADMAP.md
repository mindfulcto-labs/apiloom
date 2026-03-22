# Roadmap — FlexGateway

## Milestone: v0.1.0 — Gateway Core (COMPLETE)

All 8 phases complete. Shipped.

## Milestone: v0.2.0 — Unified Control Plane (CURRENT)

### Phase 1: Multi-Tenancy Foundation
**Goal:** Add organization_id to all tables, Postgres RLS, teams/roles, bulk import, fgctl apply/export/diff.
**Requirements:** MT-1.1, MT-1.2, MT-1.3, MT-1.4, MT-1.5
**Plans:** 4 plans
**Weeks:** 1-3

Plans:
- [x] v02-01-01-PLAN.md — Organizations schema, org_id migration, RLS policies, domain types
- [x] v02-01-02-PLAN.md — Org-scope all stores (43 methods), LISTEN/NOTIFY, RLS isolation test (15 subtests)
- [ ] v02-01-03-PLAN.md — fgctl cobra CLI + OpenAPI import command
- [ ] v02-01-04-PLAN.md — fgctl apply/export/diff declarative config commands

### Phase 2: Design System & Portal Shell
**Goal:** Next.js 15 app with shadcn/ui design system (15 components), dark-first theme, portal shell with mock Zitadel auth, role-based sidebar, Cmd+K command palette.
**Requirements:** DS-2.1, DS-2.2, DS-2.3
**Plans:** 3 plans
**Weeks:** 3-5

Plans:
- [ ] v02-02-01-PLAN.md — Next.js 15 scaffold, design tokens, 9 base shadcn/ui components
- [ ] v02-02-02-PLAN.md — DataTable, Chart, MetricCard, StatusIndicator components
- [ ] v02-02-03-PLAN.md — Portal shell with auth stub, role-based sidebar, Cmd+K

### Phase 3: Internal Developer Portal
**Goal:** Route/consumer CRUD, traffic dashboard, AI dashboard, request log viewer, audit log, plugin management.
**Requirements:** IDP-3.1, IDP-3.2, IDP-3.3, IDP-3.4, IDP-3.5, IDP-3.6, IDP-3.7
**Plans:** 4/4 plans complete
**Weeks:** 5-8

Plans:
- [x] v02-03-01-PLAN.md — API client, types, TanStack Query hooks, dashboard overview
- [ ] v02-03-02-PLAN.md — Route management (list, CRUD, bulk actions, detail page)
- [ ] v02-03-03-PLAN.md — Consumer management (list, CRUD, API key lifecycle)
- [ ] v02-03-04-PLAN.md — Real-time traffic dashboard (SSE) + AI gateway dashboard
- [ ] v02-03-05-PLAN.md — Request log viewer, audit log timeline, plugin management

### Phase 4: MCP Server & Platform API
**Goal:** FlexGateway MCP server (15 tools), webhook events, config versioning.
**Requirements:** MCP-4.1, MCP-4.2, MCP-4.3
**Plans:** 5/5 plans complete
**Weeks:** 6-9

Plans:
- [ ] v02-04-01-PLAN.md — Config versioning (migration, store, REST API, fgctl history/rollback)
- [ ] v02-04-02-PLAN.md — Webhook event system (schema, delivery engine, emitter, management API)
- [ ] v02-04-03-PLAN.md — MCP server core + 9 CRUD/search tools (JSON-RPC, auth, registry)
- [ ] v02-04-04-PLAN.md — MCP operational tools (6 tools) + fgctl mcp serve command

### Phase 5: Minimal Client Experience
**Goal:** Scalar API docs embed, minimal client portal (sign up, catalog, subscribe, key, usage).
**Requirements:** CLI-5.1, CLI-5.2
**Plans:** 3/3 plans complete
**Weeks:** 8-11

Plans:
- [ ] v02-05-01-PLAN.md — Client portal layout, API catalog with search/categories, Scalar docs embed with Try It sandbox
- [ ] v02-05-02-PLAN.md — Subscription flow, API key self-service, usage dashboard, getting-started guide

### Phase 6: Documentation & Polish
**Goal:** Fumadocs documentation site, onboarding flows (first-run wizard, checklist), error design (ErrorBoundary, API error display), Docker Compose integration, Playwright E2E scaffold.
**Requirements:** DOC-6.1, DOC-6.2, DOC-6.3, DOC-6.4
**Plans:** 4/4 plans complete
**Weeks:** 10-13

Plans:
- [ ] 06-01-PLAN.md — Fumadocs setup with 6 MDX documentation sections (getting started, architecture, API ref, MCP guide, config, deployment)
- [ ] 06-02-PLAN.md — Error handling components (ErrorBoundary, ApiError, EmptyState) and onboarding flows (first-run wizard, checklist)
- [x] 06-03-PLAN.md — Docker Compose portal integration and Playwright E2E scaffold with smoke tests
