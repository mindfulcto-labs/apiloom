# Phase Context: v07-07 — MCP Gateway

**Phase:** v07-07-mcp-gateway
**Requirements:** AGT-01 through AGT-09
**Theme:** Enterprise-safe AI agent governance at the gateway layer

---

## What This Phase Builds

The MCP Gateway is the KEY DIFFERENTIATOR of Apiloom v0.7.0. Every competitor (LiteLLM, Kong AI, Portkey, Cloudflare) is a dumb proxy that routes LLM calls. None of them treat AI agents as first-class citizens. None provide agent identity, tool-call governance, behavioral budgets, or recursive loop detection.

This phase builds exactly that: a production-grade MCP protocol handler that authenticates agents, authorizes tool calls, enforces budgets, scans content for PII, rate limits per-agent-per-tool, tracks request depth, masks sensitive response data, and emits a full decision-chain audit trail.

---

## What Already Exists (Do NOT Rebuild)

The codebase already has a substantial MCP scaffold. Every plan MUST read these files before implementing:

### Core MCP Package (`internal/mcp/`)

| File | Status | Implements |
|------|--------|-----------|
| `transport.go` | COMPLETE | Stdio JSON-RPC transport (Message, StdioTransport) |
| `server.go` | COMPLETE | Server loop, handleInitialize, handleToolsList, handleToolsCall |
| `agent_auth.go` | COMPLETE | AGT-02: bcrypt compare, status check, ErrAgentSuspended/Revoked |
| `tool_scoping.go` | COMPLETE | AGT-03: FGA check + capability-list fallback |
| `budget.go` | COMPLETE | AGT-04: BudgetManager, 3 budget types, period reset |
| `recursive_detect.go` | PARTIAL | AGT-07: cycle detection + max depth — X-Request-Depth HTTP header missing |
| `registry.go` | COMPLETE | Tool registration and dispatch |
| `tools_crud.go` | COMPLETE | 15 management tools |
| `tools_search.go` | COMPLETE | Search tools |
| `tools_ops.go` | COMPLETE | Ops tools |

### Domain (`internal/domain/agent.go`)

`domain.Agent` has: `ID`, `OrgID`, `Name`, `Description`, `OwnerID`, `Capabilities []string`, `TrustLevel`, `Status`, `APIKeyHash`, `Metadata`.

**Missing** from Phase 7 requirements:
- `AutonomyLevel` (low|medium|high) — AGT-01
- `MaxCallDepth int` — AGT-01, AGT-07
- `AllowedTools []string` — AGT-01, AGT-03

### Audit Package (`internal/audit/`)

`AgentAuditEntry` has: `ID`, `AgentID`, `OrgID`, `Action`, `Details json.RawMessage`, `IP`, `CreatedAt`.

**Missing** for AGT-09 full decision chain:
- Structured `DecisionChain` (who authorized, what checked, why allowed/denied, cost)
- `ToolName string` field for tool-call entries
- `TokenCost float64` for cost attribution

### Control Plane (`internal/controlplane/handler_agent.go`)

REST API for agent CRUD exists at `/api/v1/agents`. `AgentStore`, `AgentHandler`, `RegisterAgentRoutes` all present.

### Migrations

- `019_create_agents.up.sql` — agents table
- `020_create_agent_audit_log.up.sql` — agent_audit_log table
- `021_create_agent_budgets.up.sql` — agent_budgets table (budget_type: operations|tokens|cost)
- `022_create_immutable_audit_log.up.sql` — immutable_audit_log with hash chain

---

## What Is Missing (Must Build)

### AGT-01 Extension: Agent Domain Fields
New DB columns on `agents` table: `autonomy_level TEXT`, `max_call_depth INT`, `allowed_tools TEXT[]`. Corresponding migration `026_extend_agents.up.sql`. Update `domain.Agent` struct and `handler_agent.go` create/update.

### AGT-05: DLP/PII Scanner
New package `internal/mcp/dlp/` or file `internal/mcp/dlp.go`. Presidio runs as a Python HTTP sidecar (REST API). Go client calls `POST /analyze` (detect) and `POST /anonymize` (mask). Scanner interface: `Scan(ctx, text) ([]Finding, error)` and `Mask(ctx, text, findings) (string, error)`. Called by `server.go` before proxying to upstream and on response before returning to agent.

### AGT-06: Per-Agent Rate Limiter
New file `internal/mcp/ratelimit.go`. Sliding window rate limiter per `(agentID, toolName)`. Uses Postgres UNLOGGED table (per database rules) for distributed enforcement. Fail-closed: if store unreachable, deny the request. Config: `RequestsPerMinute int`, `BurstSize int`.

### AGT-07: Request Depth Header (HTTP transport)
`recursive_detect.go` handles call-chain cycle detection. Missing: HTTP `X-Request-Depth` integer counter. In HTTP/SSE transport (to be built in Plan 04), read `X-Request-Depth`, parse as int, reject if `>= agent.MaxCallDepth`. Increment and propagate on proxy calls.

### AGT-08: Response Content Inspection + Masking
Wire DLP scanner into `server.go`'s `handleToolsCall` on the response path. After tool executes and before writing result back to agent, call `dlp.Scan` + `dlp.Mask`. Log masked fields in audit entry details.

### AGT-09: Decision Chain Audit Trail
New struct `DecisionChainEntry` in `internal/audit/agent_trail.go`. Fields: `AgentID`, `SessionID`, `ToolName`, `AuthResult`, `ScopeResult`, `BudgetResult`, `RateLimitResult`, `DLPResult`, `Outcome`, `TokenCost`, `LatencyMs`, `Timestamp`. Append to audit after every `tools/call`. `AgentAuditEntry.Details` carries the full chain as JSON.

### HTTP/SSE Transport (MCP over HTTP)
New file `internal/mcp/http_transport.go`. HTTP handler implementing MCP over SSE (Server-Sent Events) per MCP spec. Agents connect via `GET /mcp/sse`, server sends SSE events. Tool calls arrive via `POST /mcp/messages`. Required for production deployment (stdio is for local Claude Code / Cursor only).

---

## Architecture: The 10-Step MCP Request Pipeline

```
Agent sends tools/call
  1. Authenticate    (agent_auth.go — bcrypt compare)     [AGT-02]
  2. Authorize tool  (tool_scoping.go — FGA + caps)       [AGT-03]
  3. Check budget    (budget.go — ops/tokens/cost limits)  [AGT-04]
  4. DLP scan req    (dlp.go — Presidio HTTP sidecar)     [AGT-05]
  5. Rate limit      (ratelimit.go — per agent+tool)       [AGT-06]
  6. Depth check     (recursive_detect.go + X-Req-Depth)  [AGT-07]
  7. Proxy to tool   (registry.go → tool impl)
  8. DLP scan resp   (dlp.go — mask before return)        [AGT-08]
  9. Log decision    (audit.DecisionChain)                 [AGT-09]
 10. Return result   (server.go response write)
```

---

## Technology Constraints

- Go 1.25+, `CGO_ENABLED=0` — no C deps in data plane
- Presidio runs as HTTP sidecar (Python, called via `net/http`) — NOT embedded
- `crypto/subtle.ConstantTimeCompare` for any string comparison of secrets
- `crypto/rand` for token generation — NEVER `math/rand`
- Parameterized SQL ($1, $2) — zero exceptions
- All interfaces max 3 methods (core) with composition for extras
- TDD mandatory: failing test before any implementation
- Postgres UNLOGGED tables for rate limit counters

---

## Key File Paths

```
internal/mcp/
  server.go              # Wire new components (DLP, rate limiter) here
  agent_auth.go          # Existing — do not modify core auth
  tool_scoping.go        # Existing — do not modify
  budget.go              # Existing — do not modify
  recursive_detect.go    # Extend for X-Request-Depth
  dlp.go                 # NEW: Presidio client + scanner
  ratelimit.go           # NEW: per-agent-per-tool rate limiter
  http_transport.go      # NEW: HTTP/SSE transport

internal/domain/agent.go # Extend Agent struct
internal/audit/agent_trail.go  # Extend with DecisionChain

internal/config/migrations/
  026_extend_agents.up.sql     # NEW: autonomy_level, max_call_depth, allowed_tools
  026_extend_agents.down.sql
  027_create_mcp_rate_limits.up.sql  # NEW: UNLOGGED rate limit table
  027_create_mcp_rate_limits.down.sql
  028_extend_agent_audit.up.sql      # NEW: tool_name, token_cost columns
  028_extend_agent_audit.down.sql
```

---

## Testing Approach

- **Unit tests first**: Every new file gets a `_test.go` with table-driven tests before implementation
- **Integration tests**: `//go:build integration` for Postgres-backed rate limiter and budget store
- **DLP tests**: Mock the Presidio HTTP sidecar using `httptest.NewServer`
- **No `time.Sleep`**: Use `require.Eventually` or channels for async assertions
- **Race detector**: All tests run with `-race`
