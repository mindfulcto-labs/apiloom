---
phase: v04-03-agent-governance
plan: 03
subsystem: mcp
tags: [openfga, agent-governance, recursion-detection, tool-scoping, prometheus]

requires:
  - phase: v04-03-agent-governance-01
    provides: "Agent domain model with Capabilities []string field"
provides:
  - "ToolScopeChecker with FGAClient interface and capability-list fallback"
  - "RecursionDetector with configurable max depth and Prometheus metrics"
  - "Call chain propagation via X-FlexGW-Call-Chain header"
  - "Both checks integrated into MCP server handleToolsCall"
affects: [v04-03-agent-governance]

tech-stack:
  added: [prometheus/client_golang]
  patterns: [consumer-defined-interfaces, openfga-with-fallback, header-based-call-chain]

key-files:
  created:
    - internal/mcp/tool_scoping.go
    - internal/mcp/tool_scoping_test.go
    - internal/mcp/recursive_detect.go
    - internal/mcp/recursive_detect_test.go
  modified:
    - internal/mcp/server.go

key-decisions:
  - "FGAClient as consumer-defined interface (2 methods: Check) with nil = disabled pattern"
  - "FGA check first, then capability-list fallback; FGA error gracefully degrades to capabilities"
  - "Tool-to-capability mapping configurable via NewToolScopeChecker customCaps parameter"
  - "Call chain tracked via _callChain field in MCP params (not HTTP headers, since MCP is stdio)"
  - "Recursion detection placed between budget and scope checks in handleToolsCall pipeline"

patterns-established:
  - "Optional server components: nil check pattern (scopeChecker, recursionDetector)"
  - "Prometheus counter with agent_id label for security-relevant metrics"

requirements-completed: [AGT-3.4, AGT-3.5]

duration: 10min
completed: 2026-03-22
---

# Phase v04-03 Plan 03: Tool Access Scoping & Recursive Call Detection Summary

**OpenFGA-backed tool access scoping with capability fallback, plus header-propagated recursive call chain detection with Prometheus metrics**

## Performance

- **Duration:** 10 min
- **Started:** 2026-03-22T11:00:18Z
- **Completed:** 2026-03-22T11:10:50Z
- **Tasks:** 2
- **Files modified:** 5

## Accomplishments
- Tool access control enforced at call time via ToolScopeChecker with OpenFGA + capability-list dual path
- Recursive call chain detection across agent sessions with configurable max depth
- Both checks integrated into MCP server handleToolsCall pipeline (budget -> recursion -> scope -> execute)
- 20 new tests covering all access patterns, recursion scenarios, and header parsing

## Task Commits

Each task was committed atomically:

1. **Task 1: Tool access scoping with OpenFGA** - `6be5657` (feat)
2. **Task 2: Recursive call chain detection** - `30945ea` (feat)

_Both tasks followed TDD: RED (tests fail) -> GREEN (implement) -> verify_

## Files Created/Modified
- `internal/mcp/tool_scoping.go` - ToolScopeChecker with FGAClient interface, capability matching, audit logging
- `internal/mcp/tool_scoping_test.go` - 11 tests: read/write caps, wildcard admin, FGA allow/deny/error, custom caps
- `internal/mcp/recursive_detect.go` - RecursionDetector, call chain header parsing, Prometheus counter
- `internal/mcp/recursive_detect_test.go` - 9 tests: simple/indirect recursion, max depth, header parsing/building
- `internal/mcp/server.go` - Integrated both checks into handleToolsCall, added RecursionDetector and ScopeChecker to ServerOptions

## Decisions Made
- FGAClient defined as consumer-side interface with nil = disabled; production wires real OpenFGA SDK
- FGA denial falls through to capability-list check (not fail-closed on FGA) since FGA is optional enhancement
- Call chain propagated via `_callChain` field in toolsCallParams rather than HTTP headers (MCP uses stdio, not HTTP)
- Recursion check runs before scope check to terminate runaway chains as early as possible

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- Tool scoping and recursion detection are live in the MCP server pipeline
- OpenFGA integration ready when FGA infrastructure is deployed (nil FGAClient degrades to capability checks)
- Agent governance phase has all three plans complete: identity/audit (01), budgets/auth (02), scoping/recursion (03)

---
*Phase: v04-03-agent-governance*
*Completed: 2026-03-22*
