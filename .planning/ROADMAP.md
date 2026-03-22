# Roadmap — FlexGateway

## v0.1.0 — Gateway Core (COMPLETE)
## v0.2.0 — Unified Control Plane (COMPLETE)
## v0.3.0 — Client Portal & Billing (COMPLETE)

## v0.4.0 — Intelligence & Agents (CURRENT)

### Phase 1: Ontology Knowledge Graph
**Goal:** Apache AGE graph schema with auto-population from traffic observations and config changes, plus impact analysis and dependency graph queries via GraphStore interface.
**Requirements:** ONT-1.1 through ONT-1.6
**Plans:** 4/4 plans complete

Plans:
- [ ] v04-01-ontology-01-PLAN.md — Domain types, GraphStore interface, AGE migration
- [ ] v04-01-ontology-02-PLAN.md — AGEStore implementation with impact/dependency queries
- [ ] v04-01-ontology-03-PLAN.md — Traffic batch populator and config-change sync

### Phase 2: Intelligence Features
**Goal:** Graph visualization, impact panel, latency/cost attribution, drift detection, shadow API discovery, and natural language queries over the ontology.
**Requirements:** INT-2.1 through INT-2.7
**Plans:** 4/4 plans complete

Plans:
- [ ] v04-02-01-PLAN.md — Graph query API, drift detection, shadow API discovery
- [ ] v04-02-02-PLAN.md — Graph visualization frontend and impact analysis panel
- [ ] v04-02-03-PLAN.md — Latency and cost attribution engine
- [ ] v04-02-04-PLAN.md — Natural language query engine (Graph RAG)

### Phase 3: AI Agent Governance
**Goal:** Agent identity model with audit trail, MCP gateway governance with behavioral budgets, tool access scoping via OpenFGA, and recursive call detection.
**Requirements:** AGT-3.1 through AGT-3.6
**Plans:** 4/4 plans complete

Plans:
- [ ] v04-03-01-PLAN.md — Agent identity model, Postgres store, REST API, audit trail
- [ ] v04-03-02-PLAN.md — Agent-aware MCP auth and behavioral budget enforcement
- [ ] v04-03-03-PLAN.md — Tool access scoping (OpenFGA) and recursive call detection

### Phase 4: Anomaly Detection & Alerting
**Goal:** Statistical traffic anomaly detection with ontology-powered root cause analysis, multi-channel alert delivery, and SLO definition with burn rate tracking.
**Requirements:** ANO-4.1 through ANO-4.4
**Plans:** 5/5 plans complete

Plans:
- [ ] v04-04-01-PLAN.md — Anomaly detector and root cause analysis engine
- [ ] v04-04-02-PLAN.md — Alert channels (webhook/Slack/email), SLO tracking, anomaly dashboard

### Phase 5: Proactive Insights
**Goal:** Platform proactively surfaces budget warnings, SLO degradation, unused routes, certificate expiry, and high error rates with configurable notification preferences.
**Requirements:** PRO-5.1 through PRO-5.2
**Plans:** 1 plan

Plans:
- [ ] v04-05-01-PLAN.md — Insight engine with rules, notification preferences, dashboard cards
