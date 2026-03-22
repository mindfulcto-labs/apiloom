---
phase: v04-03-agent-governance
plan: 02
subsystem: api
tags: [agents, budgets, mcp, bcrypt, trust-levels, behavioral-governance]

requires:
  - phase: v04-03-agent-governance
    provides: "Agent domain model, AgentStore, AgentAuditLogger from plan 01"
provides:
  - "AgentAuthenticator for MCP sessions with bcrypt key validation"
  - "AgentSession carrying authenticated agent identity"
  - "BudgetManager with operations/tokens/cost enforcement"
  - "Trust-level default budgets (untrusted/basic/elevated/admin)"
  - "Per-agent budget overrides"
  - "Postgres migration for agent_budgets table"
affects: [v04-03-03, agent-scoping, mcp-server, cost-tracking]

tech-stack:
  added: [internal/mcp/agent_auth, internal/mcp/budget]
  patterns: [consumer-defined-interfaces, trust-level-budget-tiers, period-based-reset, fire-and-forget-audit]

key-files:
  created:
    - internal/mcp/agent_auth.go
    - internal/mcp/agent_auth_test.go
    - internal/mcp/budget.go
    - internal/mcp/budget_test.go
    - internal/config/migrations/021_create_agent_budgets.up.sql
    - internal/config/migrations/021_create_agent_budgets.down.sql
  modified:
    - internal/mcp/server.go

key-decisions:
  - "AgentAuthenticator iterates all agents with bcrypt compare (no lookup-by-hash column needed for small agent counts)"
  - "BudgetStore as consumer-defined interface in mcp package for Postgres-backed persistence"
  - "Budget period auto-reset on expiration rather than cron-based cleanup"
  - "Simple atomic counter retained as fallback for non-agent MCP sessions (backward compatible)"

patterns-established:
  - "AgentLookup interface: consumer-defined in mcp package for agent store abstraction"
  - "AuditLogger interface: consumer-defined in mcp package for audit abstraction"
  - "BudgetStore interface: GetBudget, UpsertBudget, IncrementUsage, ResetUsage"
  - "DefaultBudgets(trust) returns three budget types per trust level"

requirements-completed: [AGT-3.2, AGT-3.3]

duration: 12min
completed: 2026-03-22
---

# Phase v04-03 Plan 02: Agent-Aware MCP Auth & Behavioral Budgets Summary

**Agent-aware MCP authentication via bcrypt key matching with trust-level behavioral budgets (operations/tokens/cost) enforced per-session with automatic period reset**

## Performance

- **Duration:** 12 min
- **Started:** 2026-03-22T10:59:52Z
- **Completed:** 2026-03-22T11:11:30Z
- **Tasks:** 2
- **Files modified:** 8

## Accomplishments
- AgentAuthenticator validates API keys by iterating registered agents and bcrypt-comparing, returning specific errors for suspended/revoked agents
- AgentSession struct carries authenticated agent identity (ID, trust level, session ID) through the MCP session
- BudgetManager enforces operations, tokens, and cost budgets with trust-level defaults and per-agent overrides
- Budget periods auto-reset at expiration; clear error messages include remaining quota and reset time
- Server handleToolsCall uses BudgetManager for agent sessions, falls back to simple atomic counter for non-agent sessions

## Task Commits

Each task was committed atomically:

1. **Task 1: Agent-aware MCP authentication** - `335651c` (feat)
2. **Task 2: Behavioral budget enforcement** - `c6c67cd` (feat)

## Files Created/Modified
- `internal/mcp/agent_auth.go` - AgentAuthenticator, AgentSession, AgentLookup/AuditLogger interfaces
- `internal/mcp/agent_auth_test.go` - 7 test cases: active/suspended/revoked/invalid/empty key, multiple agents, session fields
- `internal/mcp/budget.go` - BudgetManager, AgentBudget, BudgetStore interface, DefaultBudgets, period auto-reset
- `internal/mcp/budget_test.go` - 11 test cases: check/consume/exceeded/defaults/periods/reset/tokens/cost/unlimited/override/error messages
- `internal/config/migrations/021_create_agent_budgets.up.sql` - agent_budgets table with composite PK, CHECK constraints, updated_at trigger
- `internal/config/migrations/021_create_agent_budgets.down.sql` - Drop migration
- `internal/mcp/server.go` - AgentSession accessor, agent-aware handleInitialize, BudgetManager in handleToolsCall

## Decisions Made
- AgentAuthenticator iterates all agents with bcrypt compare rather than adding a lookup-hash column. Agent counts per deployment are small (tens), so linear scan is acceptable and avoids schema complexity.
- BudgetStore defined as consumer interface in mcp package following project convention (interfaces at consumer, not provider).
- Budget period auto-resets on Check/Consume when PeriodEnd is past, rather than requiring a background cron job.
- Simple atomic counter retained as fallback for non-agent MCP sessions, maintaining full backward compatibility.

## Deviations from Plan

None -- plan executed exactly as written. The plan mentioned "in-memory per session" budget tracking in the important_context but the plan body specified Postgres-backed storage, which was implemented.

## Issues Encountered
None

## User Setup Required
None -- no external service configuration required.

## Next Phase Readiness
- Agent authentication and budgets integrated into MCP server, ready for plan 03 (tool scoping) to layer on
- BudgetManager ready for integration with token counting and cost attribution from v04-02 intelligence layer
- Migration 021 ready to apply when deploying

## Self-Check: PASSED

All 6 created files verified present. Both task commits (335651c, c6c67cd) verified in git log. Build and tests pass.

---
*Phase: v04-03-agent-governance*
*Completed: 2026-03-22*
