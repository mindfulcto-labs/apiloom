# Phase 10: Agentic Commerce & Polish — Context

**Phase ID:** v08-10-agentic-commerce
**Milestone:** Apiloom v0.8.0
**Date:** 2026-03-23

## Problem Statement

v0.7.0 built the agentic gateway — agents have identity, token budgets, DLP scanning, A2A mediation,
and behavioral governance. But agents still cannot subscribe to APIs themselves. They must ask a
human to do it for them. v0.8.0 closes this gap: agents become autonomous economic actors who can
discover, subscribe to, and manage their own API access programmatically — within pre-approved
governance guardrails. Additionally, API governance analytics need to surface cross-API patterns
that are invisible without the ontology.

## What Already Exists (Do Not Redo)

| Asset | State | Location |
|-------|-------|----------|
| Agent domain types | AutonomyLevel, MaxCallDepth, AllowedTools | `internal/domain/agent.go` |
| MCP gateway | Tool-call authorization, DLP, budget enforcement | `internal/mcp/` |
| A2A mediator | Trust policy, per-pair rate limits, loop detection | `internal/a2a/` |
| Progressive autonomy engine | Risk classifier, autonomy gate, approval store | `internal/a2a/autonomy.go` |
| Ontology graph | AGE-backed graph with consumer, route, policy nodes | `internal/ontology/` |
| API keys | Scoped keys with consumer association | `internal/controlplane/handler_apikeys.go` |
| Marketplace UI | 9 listings, 6 plugins (stub data) | `web/app/platform/marketplace/` |
| Feature flags (stub) | No real implementation | — |

## Gaps (What This Phase Must Close)

### Agent Self-Service (AGCOM-01)
- Agents can authenticate but cannot subscribe to APIs programmatically
- No MCP tool exposed for API discovery and subscription
- No API discovery endpoint suitable for machine consumption (MCP tool format)
- Budget pre-approval system: agent cannot subscribe beyond pre-approved spend envelope

### Agent-to-Agent Commerce (AGCOM-02)
- A2A protocol exists but agents cannot offer capabilities to other agents as API products
- No Agent Card service that describes an agent's offered capabilities with pricing
- No settlement mechanism when Agent A calls Agent B's capability

### Cross-API Governance Intelligence (AGCOM-03)
- No API governance scorecards per team or per API
- No cross-API naming inconsistency detection (user_id vs userId vs userID)
- No duplicate endpoint detection across teams
- API maturity model not implemented

### Feature Flags (AGCOM-04)
- No feature flag system (per-org, per-environment, per-consumer)
- Needed for gradual rollout of agentic commerce features
- Referenced in v0.8.0 PRD as needed for per-org feature gating

## Scope Decisions

### In Scope
- AGCOM-01: Agent self-service — 3 MCP tools: `discover_apis`, `subscribe_to_api`, `manage_api_key`
- AGCOM-02: Agent-to-agent commerce — AgentCard API, capability pricing, A2A settlement ledger
- AGCOM-03: Cross-API governance scorecards and naming inconsistency analysis
- AGCOM-04: Feature flags system — per-org, per-env, boolean + percentage rollout

### Deferred
- Automated procurement within governance guardrails beyond MCP tools (full ML agent autonomy — v0.9.0)
- Full revenue sharing between agent owners (v0.9.0 — requires accounting system)
- API maturity model certification (v0.9.0)

## Architecture Notes

### Agent Self-Service MCP Tools
```
Tool: discover_apis
Input: {query: string, tags: []string, max_results: int}
Output: [{api_id, name, description, pricing, sla, mcp_schema}]
Authorization: Any authenticated agent (read-only)
Budget: no budget consumed (discovery is free)

Tool: subscribe_to_api
Input: {api_id: string, plan: string}
Output: {subscription_id, api_key, rate_limit, budget_allocated}
Authorization: Progressive autonomy gate — low risk (< $10/month plan) → auto-approve; high risk → human approval queue
Budget: deduct allocation from agent's pre-approved budget envelope

Tool: manage_api_key
Input: {action: "rotate"|"revoke"|"scope", key_id: string, scopes?: []string}
Output: {success: bool, new_key?: string}
Authorization: Agent can only manage keys it owns
```

### Agent Card Service
```
AgentCard {
    AgentID      string
    DisplayName  string
    Capabilities []Capability
    Pricing      []PricingTier
    SLA          SLADefinition
}

Capability {
    Name        string
    Description string // MCP tool description format
    InputSchema json.RawMessage
    OutputSchema json.RawMessage
    PricePerCall float64
}
```

### Feature Flag Design
```
type FeatureFlag struct {
    Key         string
    OrgID       *string // nil = all orgs
    Environment *string // nil = all envs
    Enabled     bool
    Rollout     float64 // 0.0-1.0 percentage
    Overrides   map[string]bool // consumer/agent ID -> enabled
}
```
Evaluation order: specific override > env > org > global default.
Stored in Postgres, cached in-memory with 30-second TTL.
Exposed via HTTP header injection by a FeatureFlagBlock.
