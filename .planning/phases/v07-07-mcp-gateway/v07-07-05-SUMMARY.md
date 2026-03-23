---
phase: v07-07-mcp-gateway
plan: "05"
subsystem: mcp-http-transport
tags: [mcp, http, sse, transport, agt-02, agt-03, agt-07, gateway-mount]
dependency_graph:
  requires: [v07-07-04]
  provides: [mcp.MCPHTTPHandler, mcp.NewMCPHTTPHandler, gateway./mcp/sse, gateway./mcp/messages]
  affects: [internal/mcp/transport_http.go, internal/mcp/http_transport_test.go, cmd/gateway/main.go, cmd/fgctl/mcp.go]
tech_stack:
  added: []
  patterns: [factory-per-connection, sse-streaming, rfc-7807-errors, feature-flag-env-var, nil-guard-optional]
key_files:
  created:
    - internal/mcp/http_transport_test.go
  modified:
    - internal/mcp/transport_http.go
    - internal/mcp/transport_http_test.go
    - cmd/gateway/main.go
    - cmd/fgctl/mcp.go
decisions:
  - "MCPHTTPHandler struct replaces old NewMCPHTTPHandler(opts) function — factory pattern enables per-connection isolation"
  - "ServeHTTP added to MCPHTTPHandler for http.Handler compatibility with ServeMux"
  - "buildCombinedHandler extended with *mcp.MCPHTTPHandler parameter (nil = disabled) — no chi dependency needed"
  - "MCP_ENABLED=false is the default — gateway starts cleanly without Presidio sidecar"
  - "X-Request-Depth header injects _requestDepth into params JSON before pipeline dispatch via injectRequestDepth helper"
metrics:
  duration_minutes: 25
  completed_date: "2026-03-23"
  tasks_completed: 2
  files_changed: 5
---

# Phase v07-07 Plan 05: HTTP/SSE Transport and Gateway Mount Summary

MCPHTTPHandler with full SSE + messages HTTP transport, X-Request-Depth header injection, and feature-flagged mounting in the gateway data plane. Production MCP deployments can now connect via HTTP/SSE rather than stdio.

## What Was Built

### Task 1: MCPHTTPHandler struct (transport_http.go)

- `MCPHTTPHandler` struct with `serverFactory func() *Server` and `maxBodyBytes int64`
- `NewMCPHTTPHandler(factory func() *Server) *MCPHTTPHandler` — factory-based constructor
- `HandleSSE(w, r)` — sets `text/event-stream` + `Cache-Control: no-cache` + `X-Accel-Buffering: no`, creates isolated Server, blocks on context cancellation
- `HandleMessages(w, r)` — reads body (10MB limit), validates/injects X-Request-Depth, dispatches through full 10-step pipeline
- `ServeHTTP(w, r)` — routes GET→HandleSSE, POST→HandleMessages for http.Handler compatibility
- `injectRequestDepth(params, depth)` — merges `_requestDepth` into params JSON
- `writeProblemJSON(w, status, detail)` — RFC 7807 Problem Details for 400 errors
- `fgctl/mcp.go` updated: `runMCPHTTP` uses factory-based constructor, registers tools in factory

### Task 2: Gateway mount (cmd/gateway/main.go)

- New env vars: `MCP_ENABLED` (default false), `MCP_PRESIDIO_URL` (default http://localhost:5002), `MCP_RATE_LIMIT_RPM` (default 60), `MCP_MAX_DEPTH` (default 10)
- When `MCP_ENABLED=true`: creates DLP scanner, audit logger, recursion detector, wires factory, creates `MCPHTTPHandler`
- `buildCombinedHandler` extended with optional `*mcp.MCPHTTPHandler` parameter
- Routes `/mcp/sse` → `HandleSSE`, `/mcp/messages` → `HandleMessages` when MCP enabled
- `MCP_ENABLED=false` (default): no MCP routes mounted, no Presidio dependency

### Tests (9 new cases in http_transport_test.go)

- SSE Content-Type and Cache-Control headers set
- SSE closes on context cancellation
- Each SSE connection gets isolated Server (factory called 3 times for 3 connections)
- POST /mcp/messages: valid call returns 200
- POST /mcp/messages: malformed JSON returns 400
- X-Request-Depth "3" injected, request succeeds (depth < max)
- X-Request-Depth "-1" returns 400
- X-Request-Depth "abc" returns 400
- No X-Request-Depth header injects 0 (root call), succeeds

## Commits

- `f03f974` — feat(v07-07-05): MCPHTTPHandler with SSE + messages endpoints and X-Request-Depth injection
- `22fdefb` — feat(v07-07-05): mount MCP handler at /mcp/sse and /mcp/messages in gateway

## Deviations from Plan

**1. [Rule 1 - Bug] Old NewMCPHTTPHandler(opts) signature conflict**
- **Found during:** Task 1 build
- **Issue:** `cmd/fgctl/mcp.go` used `mcp.NewMCPHTTPHandler(opts ServerOptions)` — old function signature replaced by factory-based one
- **Fix:** Updated `runMCPHTTP` to build factory closure with tool registration; removed duplicate `countReg` tool registration
- **Files modified:** cmd/fgctl/mcp.go

**2. [Rule 2 - Missing] ServeHTTP needed for http.Handler compat**
- **Found during:** Task 1 — fgctl uses `mux.Handle("/mcp", mcpHandler)` expecting `http.Handler`
- **Fix:** Added `ServeHTTP` method to `MCPHTTPHandler` routing GET→SSE, POST→Messages
- **Files modified:** internal/mcp/transport_http.go

## Self-Check: PASSED

- `internal/mcp/transport_http.go` — FOUND
- `internal/mcp/http_transport_test.go` — FOUND
- `cmd/gateway/main.go` — FOUND (contains `/mcp/sse`, `/mcp/messages`)
- `go build ./...` — PASSED
- `go test -race ./internal/mcp/...` — PASSED
- commit `f03f974` — EXISTS
- commit `22fdefb` — EXISTS
