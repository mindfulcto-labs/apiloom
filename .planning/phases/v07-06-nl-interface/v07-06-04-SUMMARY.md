---
phase: v07-06-nl-interface
plan: "04"
subsystem: mcp
tags: [mcp, intelligence, http-transport, go]
dependency_graph:
  requires: [v07-06-01]
  provides: [intelligence-mcp-tools, http-mcp-transport]
  affects: [cmd/fgctl]
tech_stack:
  added: [log/slog, golang.org/x/sync/errgroup (for HTTP shutdown)]
  patterns: [per-request HTTP transport, errgroup graceful shutdown, exported HandleMessage]
key_files:
  created:
    - internal/mcp/tools_intelligence.go
    - internal/mcp/tools_intelligence_test.go
    - internal/mcp/transport_http.go
    - internal/mcp/transport_http_test.go
  modified:
    - internal/mcp/server.go
    - internal/mcp/registry.go
    - cmd/fgctl/mcp.go
decisions:
  - "Exported HandleMessage on Server (was unexported handleMessage) to allow HTTP handler to call dispatch without duplication"
  - "NewMCPHTTPHandler creates a new Server per request — stateless design matching JSON-RPC HTTP semantics"
  - "cmd/mcp/main.go does not exist; fgctl mcp serve is the entrypoint (plan had wrong path)"
  - "17 tools registered (8 CRUD + 6 ops + 1 search + 2 intelligence), exceeding plan's stated 15 target"
metrics:
  duration: "~25 min"
  completed: "2026-03-22"
  tasks_completed: 3
  files_changed: 7
---

# Phase v07-06 Plan 04: MCP Intelligence Tools + HTTP Transport Summary

MCP server extended with impact-analysis and get-insights tools and a new per-request HTTP transport; total tool count is now 17 (was 15).

## Tasks Completed

| Task | Description | Commit |
|------|-------------|--------|
| 1 | Intelligence MCP tools (impact-analysis, get-insights) | bfccbca |
| 2 | HTTP transport for MCP server (POST /mcp, GET /mcp/stream 501) | 4dc56de |
| 3 | --http flag for fgctl mcp serve with graceful shutdown | 3feebf6 |

## What Was Built

### MCP Tools (17 Total)

| Category | Tools | Count |
|----------|-------|-------|
| CRUD | list-routes, get-route, create-route, update-route, delete-route, import-openapi, list-consumers, manage-keys | 8 |
| Ops | get-traffic-stats, get-request-logs, get-config-diff, apply-config, get-health, troubleshoot | 6 |
| Search | search | 1 |
| Intelligence | impact-analysis, get-insights | 2 |

### HTTP Transport Endpoints

| Endpoint | Method | Behavior |
|----------|--------|----------|
| `/mcp` | POST | JSON-RPC dispatch, requires Content-Type: application/json, adds X-Request-Id |
| `/mcp/stream` | GET | 501 Not Implemented (SSE placeholder) |
| `/healthz` | GET | 200 `{"status":"ok"}` (HTTP mode only) |

### Server Changes

- `handleMessage` exported as `HandleMessage` for use by HTTP handler
- `Registry.Count()` added for startup logging
- `ServerOptions.Transport` field type is `*StdioTransport` (HTTP handler creates its own Server per request)
- Server version: `0.3.0`

### CLI Flag

```
fgctl mcp serve --http :8082  # HTTP mode with graceful 30s shutdown
fgctl mcp serve               # stdio mode (unchanged)
```

## Deviations from Plan

**1. [Rule 3 - Blocking] cmd/mcp/main.go does not exist**
- Found during: Task 3
- Issue: Plan referenced `cmd/mcp/main.go` but MCP is a subcommand of fgctl at `cmd/fgctl/mcp.go`
- Fix: Applied all Task 3 changes to `cmd/fgctl/mcp.go` (the actual entrypoint)
- Impact: None — behavior is identical to plan spec

**2. [Rule 1 - Bug] handleMessage was unexported, blocking HTTP transport compilation**
- Found during: Task 2
- Issue: `transport_http.go` called `srv.handleMessage()` which is unexported
- Fix: Exported as `HandleMessage`, updated `Serve()` method to use the exported name
- Files: `internal/mcp/server.go`

## Self-Check: PASSED

- [x] `internal/mcp/tools_intelligence.go` exists
- [x] `internal/mcp/transport_http.go` exists
- [x] All commits 4dc56de, 3feebf6 exist in git log
- [x] `go build ./...` passes
- [x] `go test ./internal/mcp/... -race` passes (all tests green)
