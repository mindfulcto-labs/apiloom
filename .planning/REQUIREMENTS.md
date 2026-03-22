# Requirements — FlexGateway v0.2.0 Unified Control Plane

Source: PRD-PLATFORM.md (March 21, 2026, revised post-review)

## Phase 1: Multi-Tenancy Foundation (Weeks 1-3)
- MT-1.1: Organizations and teams schema (orgs, teams, members, roles) [P0]
- MT-1.2: Add organization_id to all v0.1.0 tables with Postgres RLS [P0]
- [x] MT-1.3: Update all stores and queries for org-scoping (~30+ methods) [P0]
- MT-1.4: Bulk import from OpenAPI specs (fgctl import openapi) [P0]
- MT-1.5: Declarative config CLI (fgctl apply/export/diff) [P0]

## Phase 2: Design System & Portal Shell (Weeks 3-5)
- DS-2.1: Design tokens, theme (dark-first, Inter+JBMono, CSS vars) [P0]
- DS-2.2: 15 core components (DataTable, Chart, CommandPalette, Form, etc.) [P0]
- DS-2.3: Portal shell (Zitadel auth, OpenFGA RBAC, Cmd+K, role-based sidebar) [P0]

## Phase 3: Internal Developer Portal (Weeks 5-8)
- IDP-3.1: API/route management (list, create, edit, delete, bulk actions) [P0]
- IDP-3.2: Consumer management (list, detail, keys, usage) [P0]
- IDP-3.3: Real-time traffic dashboard (RPS, latency, errors, auto-refresh SSE) [P0]
- IDP-3.4: AI gateway dashboard (tokens, cost, budget utilization) [P0]
- IDP-3.5: Request log viewer / debugging workbench [P0]
- IDP-3.6: Audit log timeline [P0]
- IDP-3.7: Plugin management (enable/disable/configure/reorder) [P1]

## Phase 4: MCP Server & Platform API (Weeks 6-9)
- MCP-4.1: FlexGateway MCP server (15 tools for Claude Code) [P0]
- MCP-4.2: Webhook event system (route/consumer/plugin/budget events) [P0]
- MCP-4.3: Config versioning and rollback [P1]

## Phase 5: Minimal Client Experience (Weeks 8-11)
- CLI-5.1: Scalar API documentation embed with Try It sandbox [P0]
- CLI-5.2: Minimal client portal (sign up, catalog, subscribe, key, usage) [P0]

## Phase 6: Documentation & Polish (Weeks 10-13)
- DOC-6.1: Fumadocs site (getting started, architecture, API ref, MCP guide) [P0]
- DOC-6.2: Onboarding flows (first-run wizard, empty states, tooltips) [P0]
- DOC-6.3: Error design (what/why/action on every error) [P0]
- [x] DOC-6.4: E2E testing (Playwright, multi-tenant isolation, performance) [P0]

## Day 1 Data Capture (Continuous)
- DATA-1: Request trace pairs [P0]
- DATA-2: Schema fingerprints [P0]
- DATA-3: Consumer behavioral profiles [P1]
- DATA-4: Latency percentile baselines [P0]
- DATA-5: Config change events [P0]
- DATA-6: Cost attribution tuples [P0]
- DATA-7: Relationship observations [P0]
