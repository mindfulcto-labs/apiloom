# Phase 8: A2A & Behavioral Governance — Context

**Phase:** v07-08-a2a-governance
**Version:** v0.7.0
**Date:** 2026-03-22
**Depends on:** Phase 7 (MCP Gateway), Phase 1 (Ontology Core)

## Goal

Build the A2A (Agent-to-Agent) protocol mediation layer and behavioral governance engine for Apiloom. When one AI agent calls another, the gateway mediates, enforces per-pair rate limits, detects recursive loops within 3 iterations, prevents Denial of Wallet via pessimistic token reservation, and classifies actions by risk level. Low-risk agent actions execute automatically; high-risk require human approval. All agent behaviors are profiled and stored in the ontology.

## Requirements

| ID | Description |
|----|-------------|
| AGT-10 | A2A protocol mediation with per-pair rate limits and trust policies |
| AGT-11 | Recursive loop detection — circuit break within 3 iterations (A→B→C→A) |
| AGT-12 | Denial of Wallet prevention — hard budget ceiling with <1% overshoot |
| AGT-13 | Pessimistic token reservation — deduct estimated pre-request, refund delta post-response |
| AGT-14 | Progressive autonomy engine — classify actions by risk level (low/medium/high/critical) |
| AGT-15 | Low-risk agent actions auto-execute, high-risk require human approval |
| AGT-16 | Agent behavioral profiling — track patterns from traffic, store in ontology |

## What Exists (Phase 7 Output)

### MCP Infrastructure (internal/mcp/)
- `agent_auth.go` — AgentAuthenticator with bcrypt validation, AgentSession type
- `budget.go` — BudgetManager with BudgetStore interface (operations/tokens/cost per agent)
- `recursive_detect.go` — RecursionDetector with ParseCallChainHeader/BuildCallChainHeader
  - Uses `X-FlexGW-Call-Chain` header, checks depth and cycle presence
  - Already exists but only for MCP depth checking, NOT A2A pair-wise policy
- `server.go` — MCP JSON-RPC server with agent-aware optional components
- `tool_scoping.go` — ToolScopeChecker for per-agent tool access control
- `registry.go` — Tool registry

### AI Budget Infrastructure (internal/ai/budget/)
- `budget.go` — MemoryBudgetStore and PostgresBudgetStore with Reserve/Refund/CheckCeiling
  - PostgresBudgetStore.Reserve uses SELECT FOR UPDATE pessimistic locking
  - Tracks token_budgets table: consumer_id/team, max_tokens, max_cost_usd, enforcement
- `reservation.go` — BudgetStore interface definition

### Domain Types (internal/domain/)
- `agent.go` — Agent struct: ID, OrgID, TrustLevel (untrusted/basic/elevated/admin), Status, Capabilities
- `graph.go` — GraphNode, GraphEdge, NodeType (includes "agent"), EdgeType

### Ontology (internal/ontology/)
- `store.go` — GraphStore interface: GraphReader + GraphWriter + GraphAnalyzer
- `age_store.go` — Apache AGE implementation
- `populator.go` — Config-sync auto-population pipeline

### Rate Limiting (internal/block/ratelimit/)
- `block.go` — RateLimitBlock with LocalLimiterStore + DistributedStore (Postgres UNLOGGED)
- `store.go` — LocalLimiterStore (token bucket), DistributedStore (Postgres UNLOGGED)
- `config.go` — Config with Tiers map, DistributedEnabled flag

## What Does NOT Exist Yet

1. **A2A protocol handler** — HTTP+SSE endpoint at `/a2a/{target-agent-id}`, Agent Card at `/.well-known/agent.json`
2. **Per-pair A2A rate limiter** — rate limits keyed on (caller_agent_id, target_agent_id), not just caller
3. **A2A trust policy engine** — which agents are permitted to call which other agents
4. **Pessimistic reservation for A2A** — the existing ai/budget/ works for consumers/teams, not per-session A2A hops
5. **Hard ceiling with <1% overshoot enforcement** — existing MemoryBudgetStore soft mode allows overrun
6. **Progressive autonomy engine** — no RiskLevel type, no ActionClassifier, no ApprovalGate
7. **Behavioral profiling pipeline** — no AgentBehaviorProfile, no profiling aggregator, no ontology writer for patterns
8. **Human approval workflow** — no PendingApproval table, no REST endpoints for approve/reject, no SSE notification

## Technical Decisions

### A2A Protocol
The Google A2A protocol uses HTTP+SSE. Agent Cards are published at `/.well-known/agent.json`. When Agent A calls Agent B, it POSTs to Agent B's A2A endpoint. The gateway mediates this:
- Intercepts at `POST /a2a/{target-agent-id}`
- Validates caller identity (from AgentAuthenticator)
- Checks per-pair trust policy
- Applies per-pair rate limits (new: keyed on caller:target pair, not just caller)
- Propagates `X-FlexGW-Call-Chain` header for recursion detection
- Enforces budget via pessimistic reservation on the session
- Proxies to target agent's actual endpoint
- Updates ontology with `consumes` edge (caller → target)

### Loop Detection (AGT-11)
The existing `RecursionDetector` already handles the header-based check. The A2A handler must:
- Read `X-FlexGW-Call-Chain` from incoming request
- Call `RecursionDetector.CheckRecursion(targetAgentID, chain)` with max iterations = 3
- On cycle: return 508 Loop Detected, emit `agent_recursion_detected_total` metric
- On pass: extend chain, forward to target with updated header

### Pessimistic Reservation (AGT-12, AGT-13)
The `ai/budget` PostgresBudgetStore already implements pessimistic reservation for LLM calls. A2A sessions need the same pattern:
- Pre-request: `Reserve(ctx, agentSessionKey, estimatedTokens, estimatedCost)` — hard enforcement, fail if ceiling exceeded
- Post-response: `Refund(ctx, agentSessionKey, estimated, actual, actualCost)` — credit back delta
- <1% overshoot: enforce via per-request ceiling on the session budget, not just aggregate

### Progressive Autonomy (AGT-14, AGT-15)
New `internal/governance/` package:
- `RiskLevel` type: low | medium | high | critical
- `ActionClassifier` — maps (AgentTrustLevel, ActionType, ResourceScope) → RiskLevel
  - Low: read-only, no state change, bounded cost
  - Medium: state mutation, bounded scope
  - High: financial, data deletion, cross-system
  - Critical: auth system, bulk operations, cross-cluster
- `AutonomyGate` — decides auto-execute vs. queue for approval
- `ApprovalQueue` — stores PendingApprovals in Postgres, REST API for human approve/reject

### Behavioral Profiling (AGT-16)
New `internal/governance/profile.go`:
- `AgentBehaviorProfile` — aggregates per-agent: top tools called, call frequency, avg cost, error rate, typical call depth, peer agents called
- Profiles computed from agent_audit_log in 1-hour windows
- Written to ontology as GraphNode properties on the Agent node

## Key Invariants

- A2A mediator is a **Block** implementing the Block interface — no feature logic in gateway kernel
- Rate limiting keyed on `a2a:{callerID}:{targetID}` pair — reuses DistributedStore
- All budget operations use the existing PostgresBudgetStore — no new budget store
- Loop detection max iterations = 3 (A→B→C→A = circuit break) — configurable, default 3
- Progressive autonomy: low-risk executes within the same request, high-risk returns 202 with approval URL
- Behavioral profiles written to ontology via GraphWriter interface — not a separate store

## File Boundaries for Plans

| Plan | Files | Wave |
|------|-------|------|
| v07-08-01 | `internal/gateway/a2a/` (new package) | 1 |
| v07-08-02 | `internal/governance/` (new package) | 1 |
| v07-08-03 | `internal/governance/profile.go`, migrations, control plane endpoints | 2 |
| v07-08-04 | `web/app/agents/` portal pages for approvals + behavioral dashboard | 3 |
