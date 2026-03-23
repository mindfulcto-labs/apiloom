# Phase 11: Low-Code/No-Code API Studio — Context

**Phase ID:** v08-11-lowcode-studio
**Milestone:** Apiloom v0.8.0
**Date:** 2026-03-23

## Problem Statement

Building an API currently requires writing YAML, editing JSON configs, or using raw REST API calls.
Non-technical product managers and business analysts cannot participate. Even for experienced
engineers, configuring Apiloom blocks requires reading docs to understand the ExtraConfig schema.
The API Studio replaces this with a visual drag-and-drop canvas where anyone can design, configure,
test, and deploy an API — without touching a text editor.

## What Already Exists (Do Not Redo)

| Asset | State | Location |
|-------|-------|----------|
| Visual API Canvas (v06-07) | React Flow drag-and-drop topology viewer | `web/app/platform/canvas/` |
| Block registry | 10+ registered blocks with ConfigSchema | `internal/block/registry.go` |
| OpenAPI spec | Routes, backends, consumers documented | `api/openapi/v1.yaml` |
| Route CRUD API | POST/PUT/DELETE /api/v1/routes | `internal/controlplane/handler_routes.go` |
| NL interface (v07-06) | Cmd+K + chat panel with NL-to-action | `web/components/cmd-k/` |
| fgctl CLI | Import/export config via control plane | `cmd/fgctl/` |

## Gaps (What This Phase Must Close)

### Visual API Designer (STUDIO-01)
- Canvas (v06-07) is read-only topology viewer — cannot create/edit routes
- No block palette: can't drag blocks from a list onto a route
- No visual endpoint builder: no way to configure listen_path, method, upstream from a form
- No block config forms: ConfigSchema exists but no UI renders it as a form

### NL-to-API Design (STUDIO-02)
- NL interface can query and display information, but cannot generate API designs
- No "Describe your API in English → generate OpenAPI spec + blocks" flow
- No template gallery for common patterns

### Live Preview (STUDIO-03)
- No request/response preview: can't send a test request from the canvas
- No visual debugging: no way to see which block processed a request and why it was allowed/rejected
- No real-time block trace visualization

### One-Click Deploy (STUDIO-04)
- Creating a route still requires navigating to Routes page and filling a form
- No "deploy from canvas" button that creates route + blocks + backend in one action

## Scope Decisions

### In Scope
- STUDIO-01: Block palette (drag blocks), endpoint form (listen_path, method, upstream), block config forms from ConfigSchema
- STUDIO-02: NL-to-API: text input → OpenAPI spec draft → rendered on canvas for review
- STUDIO-03: Request preview panel: send test request from canvas, see block-by-block trace
- STUDIO-04: Deploy button: create route + attach blocks from canvas state in one API call

### Deferred
- Template gallery (v0.9.0 — need more templates from real usage patterns)
- Multi-protocol support in canvas (GraphQL, gRPC drag-and-drop — v0.9.0)
- Collaborative editing (multiple users editing same canvas — v0.9.0)
- Import from Figma API designs (v0.9.0)

## Architecture Notes

### Canvas Extension Strategy
The existing canvas uses `@xyflow/react` (React Flow). The API Studio extends it:
- Add a left panel: BlockPalette with block categories and draggable block cards
- Canvas nodes: two types now: EndpointNode (new) and BlockNode (new)
- EndpointNode: represents a route (listen_path, method, upstream_url)
- BlockNode: represents a block attached to a route
- Edges: connect EndpointNode → BlockNode in pipeline order
- Right panel: PropertiesPanel that shows config form for selected node

### Block Config Form Generation
ConfigSchema (JSON Schema) → React form using `react-jsonschema-form` or manual field rendering.
Each block's ConfigSchema is fetched from GET /api/v1/blocks (new endpoint listing all registered blocks with their schemas).

### NL-to-API Generation
Input: "I need an API for managing customer subscriptions with JWT auth and rate limiting"
Processing:
1. Send to intelligence pipeline NL endpoint
2. LLM generates OpenAPI spec fragment (just the path + schemas, not full spec)
3. Response also includes suggested blocks (auth-jwt, ratelimit)
4. Studio renders this on canvas as provisional (grayed out) nodes
5. User reviews, adjusts parameters, clicks "Deploy"

### Deploy Action
Single POST to /api/v1/studio/deploy:
```json
{
  "route": {"listen_path": "/subscriptions", "method": "ANY", "upstream_url": "http://..."},
  "blocks": [
    {"name": "auth-jwt", "config": {...}},
    {"name": "ratelimit", "config": {"limit": 100, "window": "1m"}}
  ]
}
```
Control plane creates route + associates blocks in a transaction.
