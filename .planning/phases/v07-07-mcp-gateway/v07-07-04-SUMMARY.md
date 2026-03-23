---
phase: v07-07-mcp-gateway
plan: "04"
subsystem: mcp-enforcement-pipeline
tags: [mcp, enforcement, dlp, ratelimit, audit, agt-05, agt-06, agt-07, agt-08, agt-09]
dependency_graph:
  requires: [v07-07-01, v07-07-02, v07-07-03]
  provides: [mcp.handleToolsCall.pipeline, mcp.MCPRateLimiter.interface]
  affects: [internal/mcp/server.go, internal/mcp/ratelimit.go, internal/mcp/server_test.go]
tech_stack:
  added: []
  patterns: [fail-closed-security, interface-in-consumer-package, fire-and-forget-audit, nil-guard-optional-gates]
key_files:
  created: []
  modified:
    - internal/mcp/server.go
    - internal/mcp/server_test.go
    - internal/mcp/ratelimit.go
decisions:
  - "MCPRateLimiter defined as interface in server.go (consumer package); concrete struct renamed to RateLimiter in ratelimit.go to avoid redeclaration"
  - "Rate limit and recursion gates require agentSession != nil — non-agent sessions bypass per-agent enforcement (expected behavior)"
  - "DLP gate fires even without agentSession — PII protection is unconditional"
  - "recordAudit is fire-and-forget — audit failure never propagates to caller"
  - "Gate order: auth -> budget -> recursion -> depth -> scope -> DLP -> ratelimit -> execute -> DLP(response)"
metrics:
  duration_minutes: 30
  completed_date: "2026-03-23"
  tasks_completed: 2
  files_changed: 3
---

# Phase v07-07 Plan 04: Full Enforcement Pipeline Wiring Summary

Full 10-step MCP tool call enforcement pipeline wired into handleToolsCall: 6 decision gates, tool execution, response DLP masking, and fire-and-forget audit trail covering AGT-05 through AGT-09.

## What Was Built

### Task 1: Extended ServerOptions and Server struct

- `ToolCallAuditLogger` interface added to server.go (consumer package convention)
- `MCPRateLimiter` interface added to server.go (consumer package convention)
- Concrete `MCPRateLimiter` struct renamed to `RateLimiter` in ratelimit.go to resolve redeclaration
- `ServerOptions` extended with `DLPScanner`, `RateLimiter`, `AuditLogger` fields
- `Server` struct extended with `dlpScanner`, `rateLimiter`, `auditLogger` fields
- `toolsCallParams` extended with `RequestDepth int` field for AGT-07

### Task 2: Full 10-step pipeline in handleToolsCall

- Gate 1: Auth (s.authed, always enforced)
- Gate 2: Budget (BudgetManager.Consume or atomic counter fallback)
- Gate 3: Recursive call chain detection via X-FlexGW-Call-Chain (fires when agentSession != nil)
- Gate 4: X-Request-Depth enforcement via RecursionDetector.CheckDepth (fires when agentSession != nil)
- Gate 5: Tool scope check via ScopeChecker.CheckToolAccess (fires when agentSession != nil)
- Gate 6: DLP request scan — fail-closed: scan error or any findings blocks the call
- Gate 7: Rate limit check — fail-closed: store error or limit exceeded blocks the call
- Execute tool via registry
- Gate 8: DLP response scan — findings are masked (soft enforcement, not blocked)
- recordAudit: DecisionChain written to AuditLogger fire-and-forget

All gates populate the DecisionChain with GateResult{Passed, Reason}. ComputeOutcome() sets "allowed"/"denied". Every exit path calls recordAudit().

### Tests added (12 new cases)

- DLP PII rejected, clean passes
- Rate limit exceeded rejected, OK passes
- Nil DLP/rate limiter skips gate (backward compat)
- Audit logger called on allow/deny
- DLP denial reflected in DecisionChain
- LatencyMs recorded (>= 0)
- Depth check exceeded triggers depth gate

## Commits

- `0248f14` — feat(v07-07-04): wire full 10-step pipeline into server.go handleToolsCall

## Deviations from Plan

**1. [Rule 1 - Bug] MCPRateLimiter redeclared in two files**
- **Found during:** Task 2 build
- **Issue:** `MCPRateLimiter` declared as struct in `ratelimit.go` and interface in `server.go`
- **Fix:** Renamed struct to `RateLimiter` in ratelimit.go; kept `MCPRateLimiter` as interface in server.go
- **Files modified:** internal/mcp/ratelimit.go, internal/mcp/server.go

**2. [Rule 1 - Bug] TestMCP_RateLimitGate_Exceeded_Rejected missing agentSession**
- **Found during:** Task 2 test run
- **Issue:** Rate limit gate requires agentSession != nil; test had no agentSession, gate was bypassed
- **Fix:** Added `srv.agentSession` to the test so the rate limiter actually fires
- **Files modified:** internal/mcp/server_test.go

## Self-Check: PASSED

- `internal/mcp/server.go` — FOUND
- `internal/mcp/ratelimit.go` — FOUND
- `internal/mcp/server_test.go` — FOUND
- `go test -race ./internal/mcp/...` — PASSED (ok, 1.697s)
- commit `0248f14` — EXISTS
