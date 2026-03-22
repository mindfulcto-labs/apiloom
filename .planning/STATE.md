---
gsd_state_version: 1.0
milestone: v0.1
milestone_name: milestone
current_plan: 2 of 2
status: unknown
stopped_at: Completed v04-04-02-PLAN.md
last_updated: "2026-03-22T11:47:36.633Z"
progress:
  total_phases: 5
  completed_phases: 5
  total_plans: 20
  completed_plans: 20
---

# Project State — FlexGateway

## Current Milestone
v0.4.0 — Intelligence & Agents

## Current Phase
Phase 4: Anomaly Detection
Current Plan: 2 of 2

## Progress
[==============================] Plan 2/2 complete

## Completed Milestones
- v0.1.0 — Gateway Core (8 phases, 32 plans)
- v0.2.0 — Unified Control Plane (6 phases, 21 plans)
- v0.3.0 — Client Portal & Billing (5 phases, 17 plans)

## Key Decisions
- Apache AGE for ontology graph (Postgres extension, no separate DB)
- GraphStore interface for future escape hatch
- Day 1 data (relationship observations) captured since v0.2.0
- Agent governance: MCP gateway, behavioral budgets, tool scoping
- Anomaly detection via ontology-powered root cause analysis
- [v04-01-ontology-01] NodeType/EdgeType as string types for AGE cypher readability
- [v04-01-ontology-01] GraphStore composed from 3 sub-interfaces (Reader/Writer/Analyzer)
- [v04-01-ontology-01] Property indexes on entity_id + org_id for all 13 vertex labels
- [v04-01-ontology-02] AGE cypher queries built via fmt.Sprintf with validated UUIDs (safe, AGE has limited parameterization)
- [v04-01-ontology-02] agtype parsed by stripping ::vertex/::edge suffix then JSON unmarshaling
- [v04-01-ontology-02] Edge properties store source_id/target_id/edge_id as domain UUIDs for round-trip fidelity
- [v04-01-ontology-03] Used id > last_seen_id watermark for TrafficPopulator (relationships table lacks updated_at)
- [v04-01-ontology-03] Package-local debouncer in ontology to avoid circular dependency with config
- [v04-01-ontology-03] Config-declared edges get confidence 1.0; traffic-inferred edges get 0.5/0.7/0.9
- [v04-02-01] GraphQueryService wraps GraphStore rather than adding methods to AGEStore
- [v04-02-01] Impact score = 1.0/depth for simple inverse-distance weighting
- [v04-02-01] DriftDetector uses pre-loaded edge sets for testability
- [v04-02-01] ShadowDetector uses TrafficObservation struct for grouping by path+method
- [v04-02-03] PromQuerier uses Go-native types instead of Prometheus client model.Value
- [v04-02-03] Latency percent-of-total calculated from p50 values
- [v04-02-03] Cost attribution sorted by totalCostDollars descending
- [v04-02-04] LLMClient and CypherExecutor as consumer-defined interfaces (decoupled from provider.Provider)
- [v04-02-04] Query classifier uses regex patterns: RAG for why/explain/summarize, Cypher for structured queries
- [v04-02-04] Semantic metric catalog embedded in LLM system prompt for grounded responses
- [v04-02-04] In-memory sliding window rate limiter (10 req/min per org) for NL queries
- [v04-02-04] Write operation sanitization via regex (CREATE, DELETE, SET, MERGE, REMOVE, DROP, DETACH)
- [v04-03-01] Agent store uses direct pgxpool queries (not config.ConfigStore transactions) for agent-specific logic
- [v04-03-01] Audit log append-only enforced via Postgres triggers (BEFORE UPDATE/DELETE raise exception)
- [v04-03-01] Revoked status is terminal - no transitions allowed from revoked state
- [v04-03-01] API key returned once on agent creation, only bcrypt hash stored (cost 12)
- [v04-03-02] AgentAuthenticator iterates all agents with bcrypt compare (no lookup-hash column needed for small agent counts)
- [v04-03-02] BudgetStore as consumer-defined interface in mcp package for Postgres-backed persistence
- [v04-03-02] Budget period auto-reset on expiration rather than cron-based cleanup
- [v04-03-02] Simple atomic counter retained as fallback for non-agent MCP sessions (backward compatible)
- [v04-03-03] FGAClient as consumer-defined interface with nil = disabled pattern
- [v04-03-03] FGA check first, then capability-list fallback; FGA error degrades gracefully
- [v04-03-03] Call chain tracked via _callChain field in MCP params (stdio, not HTTP)
- [v04-03-03] Recursion detection placed between budget and scope checks in handleToolsCall
- [v04-05-01] Consumer-defined interfaces for all insight rule data sources (BudgetQuerier, SLOQuerier, etc.)
- [v04-05-01] Rules return empty slice when data source unavailable (graceful degradation, not error)
- [v04-05-01] Insights always persisted; notification preferences only control alert delivery
- [v04-05-01] Option pattern for engine configuration (WithRules, WithInterval)
- [v04-04-01] Kind/Filter/Store naming to avoid anomaly.AnomalyType stutter per revive linter
- [v04-04-01] Separate PromQuerier in anomaly package with QueryInstant/QueryStats (different from attribution PromQuerier)
- [v04-04-01] Separate GraphQuerier with GetUpstream for root cause traversal (narrower than ontology.GraphReader)
- [v04-04-01] z-score thresholds: 2/3/4/5 sigma for low/medium/high/critical severity
- [v04-04-01] Max 10 hop traversal depth with visited set for cycle detection
- [v04-04-02] AlertChannel interface with Send+Type methods for extensible channel types
- [v04-04-02] Concurrent fanout via errgroup; individual channel failures logged but non-blocking
- [v04-04-02] 15-minute dedup window keyed on anomalyID+channelType to prevent alert fatigue
- [v04-04-02] EmailSender as consumer-defined interface for testability (production: Resend API)
- [v04-04-02] SLO error budget fraction calculated per metric type
- [v04-04-02] SLOStore as consumer-defined interface for Postgres persistence

## Last Session
- **Stopped at:** Completed v04-04-02-PLAN.md
- **Timestamp:** 2026-03-22T11:46:00Z

## Blockers
None
