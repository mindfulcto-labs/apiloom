# Phase 6: Natural Language Interface — Context

**Phase:** v07-06-nl-interface
**Milestone:** v0.7.0 — The Intelligent API Operating System
**Date:** 2026-03-22
**Depends on:** Phase 4 (Graph RAG Core), Phase 5 (Intelligence Features)

---

## What This Phase Builds

Phase 6 completes the user-facing surface of the intelligence platform. Phases 4 and 5 built
the intelligence engine (NL parser, Cypher generation, impact analysis, root cause, anomaly
detection). Phase 6 exposes that engine through three interfaces:

1. **Cmd+K command palette** — unified entry point for entity search AND NL queries with
   action execution and diff preview
2. **Chat panel upgrades** — multi-turn conversational investigation with history, saved
   queries, and suggested actions with undo
3. **MCP server completion** — finish the 15 MCP tools scaffold at `internal/mcp/` and wire
   the intelligence tools (`impact-analysis`, `get-insights`) that require Phase 4/5 backend

---

## What Already Exists

### Frontend (web/)

**Chat panel** — `web/components/chat/` is complete as a sliding drawer (Cmd+. to toggle).
- `chat-provider.tsx` — state management, calls `apiClient.graph.query()`, no history persistence
- `chat-panel.tsx` — UI with example prompts, message list, input
- `chat-message.tsx`, `chat-input.tsx` — message bubbles and input
- **Missing:** multi-turn context threading, history persistence, suggested actions with
  preview/undo, saved queries

**Intelligence page** — `web/app/(internal)/intelligence/` has graph visualization and
`nl-query-bar.tsx` (standalone inline bar, not Cmd+K).
- **Missing:** Cmd+K command palette (no component exists — must build from scratch)
- **Missing:** Action execution from NL results

**API types** — `GraphQueryRequest/Response` in `types.ts` are minimal:
```typescript
interface GraphQueryRequest { query: string; context?: Record<string, unknown> }
interface GraphQueryResponse { answer: string; sources?: string[] }
```
Need to extend with `suggested_actions`, `query_type`, `confidence`, and `turn_id`.

### Backend (internal/mcp/)

MCP server scaffold is complete with 15 tools registered across three files:
- `tools_crud.go` — 6 CRUD tools: `list-routes`, `get-route`, `create-route`,
  `update-route`, `delete-route`, `import-openapi`, `list-consumers`, `manage-keys`
  (8 tools total, counts as CRUD + consumer tools)
- `tools_ops.go` — 6 ops tools: `get-traffic-stats`, `get-request-logs`,
  `get-config-diff`, `apply-config`, `get-health`, `troubleshoot`
- `tools_search.go` — 1 search tool: `search`

**Missing to reach 15:** `impact-analysis` and `get-insights` tools need intelligence
layer integration (Phase 4/5). Transport is stdio-only. Need HTTP/SSE transport for
Claude.ai web integration.

### API surface

`/api/v1/graph/query` exists (consumed by NL query bar and chat provider).
Missing endpoints:
- `POST /api/v1/nl/query` — full NL interface with suggested actions, action execution
- `POST /api/v1/nl/actions/execute` — execute a suggested action
- `POST /api/v1/nl/queries/save` — save a query
- `GET  /api/v1/nl/queries/history` — per-user history (last 50)

---

## Key Decisions (Locked)

| Decision | Rationale |
|----------|-----------|
| Extend existing chat panel, do NOT rebuild | Shell exists, works, users know it |
| Cmd+K = new component using cmdk library | shadcn/ui already ships `command` component wrapping cmdk |
| History persistence = localStorage per org+user | No backend schema for this; localStorage is adequate for MVP |
| Saved queries = Postgres via control plane API | Saved (starred) queries need to survive device changes |
| Action preview = diff modal before execution | User sees exactly what changes before committing |
| MCP HTTP transport = SSE streaming | Enables Claude.ai web integration (not just CLI) |
| `impact-analysis` + `get-insights` MCP tools wrap existing HTTP endpoints | Intelligence engine lives in control plane, MCP calls it |

---

## Deferred (Out of Scope for Phase 6)

- Agent-specific MCP governance (Phase 7)
- MCP authorization via OpenFGA policy engine (Phase 7)
- Voice input for NL queries
- Query sharing across users (only history + personal saves in phase 6)
- Streaming NL responses (phase 6 uses request/response; streaming is phase 7)

---

## Phase Goal

A user at a keyboard can type a natural language question or action, receive a structured
answer with evidence, preview any mutation before it applies, undo it if needed, and save
useful queries for later. An AI coding assistant (Claude Code, Cursor) can call 15 Apiloom
MCP tools to read and manipulate gateway configuration without leaving the editor.

---

## Technical Constraints

- No CGO in any Go code touched. CGO_ENABLED=0 for all builds.
- TDD mandatory. Write failing test first. `go test ./...` must pass after each plan.
- cmdk is already in package.json (ships with shadcn/ui `command` component).
- `localStorage` key namespace: `apiloom:nl:history:{orgId}` and `apiloom:nl:saved:{orgId}`.
- Action execution MUST show diff preview before applying. Never execute silently.
- MCP server version bumps from `0.2.0` to `0.3.0` when intelligence tools are added.
- Suggested actions from NL responses MUST include an `undo_payload` for reversibility.

---

## Wave Structure

```
Wave 1 (parallel):
  Plan 01 — NL API types + backend endpoints (Go control plane)
  Plan 02 — Cmd+K command palette (Next.js frontend)

Wave 2 (sequential, depends on Wave 1):
  Plan 03 — Chat panel upgrades (history, actions, multi-turn) — depends on Plan 01

Wave 3 (sequential, depends on Wave 1):
  Plan 04 — MCP intelligence tools + HTTP transport — depends on Plan 01

Wave 4:
  Plan 05 — Integration checkpoint (visual verify + end-to-end test)
```

Plans 01 and 02 are fully independent (Go backend vs Next.js frontend with no shared runtime).
Plan 03 needs the API types from Plan 01 to wire suggested actions correctly.
Plan 04 needs the NL endpoint from Plan 01 to call from MCP tools.
