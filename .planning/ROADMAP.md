# Roadmap — Apiloom

## v0.1.0-v0.5.0 (COMPLETE)

## v0.6.0 — Production-Ready Platform (CURRENT)

### Phase 1: Frontend Foundation
**Goal:** SPA nav, wire ALL pages to real API, empty states, sandbox data seeding.
**Requirements:** [FF-01, FF-02, FF-03, FF-04, FF-05]
**Plans:** 4/4 plans complete

Plans:
- [ ] v06-01-01-PLAN.md — Wire all pages to real API, remove mock data, add empty states
- [ ] v06-01-02-PLAN.md — Data seeding script + SPA navigation audit

### Phase 2: Search & Filter
**Goal:** Searchable audit/request logs, Cmd+K, cursor pagination.
**Requirements:** [SF-01, SF-02, SF-03, SF-04]
**Plans:** 2 plans

Plans:
- [ ] v06-02-01-PLAN.md — Audit/request log search, filters, pagination, CSV export
- [ ] v06-02-02-PLAN.md — Cmd+K command palette with entity search

### Phase 3: NL Chat Interface
**Goal:** Apiloom Brain chat panel.
**Requirements:** [CH-01, CH-02, CH-03]
**Plans:** 1/1 plans complete

Plans:
- [x] v06-03-01-PLAN.md — Sliding chat panel with graph/query integration

### Phase 4: Notifications
**Goal:** Notification center, announcements.
**Requirements:** [NT-01, NT-02, NT-03, NT-04]
**Plans:** 1/1 plans complete

Plans:
- [x] v06-04-01-PLAN.md — Bell icon, notification dropdown, announcement banner

### Phase 5: Settings UI
**Goal:** JSON + form dual view.
**Requirements:** [ST-01, ST-02, ST-03]
**Plans:** 1/1 plans complete

Plans:
- [x] v06-05-01-PLAN.md — Settings pages with JSON/Form toggle

### Phase 6: Persona Entry Points
**Goal:** Role-based routing, sidebar polish, missing pages.
**Requirements:** [PERSONA-01, PERSONA-02, PERSONA-03]
**Plans:** 2 plans

Plans:
- [ ] v06-06-01-PLAN.md — Role-based entry routing + settings page
- [ ] v06-06-02-PLAN.md — Sidebar polish with section grouping

### Phase 7: Visual API Canvas
**Goal:** Drag-and-drop flow builder, live pulsing topology.
**Requirements:** [CANVAS-01, CANVAS-02]
**Plans:** 2 plans

Plans:
- [ ] v06-07-01-PLAN.md — API flow builder canvas (React Flow)
- [ ] v06-07-02-PLAN.md — Live topology with RPS-pulsing nodes

### Phase 8: Security Hardening
**Goal:** Military-grade: CSP, CSRF, XSS, rate limiting, prompt injection defense.
**Requirements:** [SEC-01, SEC-02, SEC-03, SEC-04, SEC-05]
**Plans:** 3/4 plans executed

Plans:
- [ ] v06-08-01-PLAN.md — Security headers, CSP, CSRF, sanitization
- [ ] v06-08-02-PLAN.md — Rate limiting, context menu, security provider

### Phase 9: Docs & Help + Rebrand
**Goal:** Complete rebrand to Apiloom, in-app help, onboarding tour.
**Requirements:** [REBRAND-01, HELP-01, HELP-02]
**Plans:** 2 plans

Plans:
- [ ] v06-09-01-PLAN.md — Rebrand FlexGateway to Apiloom everywhere
- [ ] v06-09-02-PLAN.md — Help system + onboarding tour

### Phase 10: Testing Pyramid
**Goal:** Playwright E2E for all pages, CRUD flows, security tests.
**Requirements:** [TEST-01, TEST-02, TEST-03, TEST-04]
**Plans:** 2 plans

Plans:
- [ ] v06-10-01-PLAN.md — Sidebar navigation + CRUD flow E2E tests
- [ ] v06-10-02-PLAN.md — Security + accessibility E2E tests

---

## v0.7.0 — The Intelligent API Operating System (120 days)

**Theme:** "The platform that understands your API ecosystem and takes action."
**PRD:** PRD-v0.7.0.md

### Phase 1: Ontology Core
**Goal:** Apache AGE knowledge graph with typed objects, links, auto-population from config.
**Requirements:** [ONT-01 through ONT-06]

### Phase 2: Traffic-Based Population
**Goal:** Auto-populate ontology from request traces, schema fingerprints, consumer profiles.
**Requirements:** [ONT-07 through ONT-12]

### Phase 3: Ontology API & Visualization
**Goal:** REST API for graph queries, interactive dependency visualization, object explorer.
**Requirements:** [ONT-13 through ONT-18]

### Phase 4: Graph RAG Core
**Goal:** NL query parser, deterministic Cypher generation, semantic metric catalog.
**Requirements:** [INT-01 through INT-06]

### Phase 5: Intelligence Features
**Goal:** Impact analysis, root cause analysis, cost attribution, anomaly detection, proactive insights.
**Requirements:** [INT-07 through INT-14]

### Phase 6: NL Interface
**Goal:** Cmd+K command palette, chat panel, MCP server (15 tools), suggested actions.
**Requirements:** [NL-01 through NL-08]

### Phase 7: Agent Identity & MCP Gateway
**Goal:** Agent as ontology citizen, MCP protocol handler, tool-call governance, DLP pre-flight.
**Requirements:** [AGT-01 through AGT-08]

### Phase 8: A2A & Behavioral Governance
**Goal:** A2A mediation, recursive loop detection, progressive autonomy, Denial of Wallet prevention.
**Requirements:** [AGT-09 through AGT-16]

### Phase 9: Self-Healing Core
**Goal:** Anomaly detection, config-metric correlation, remediation actions, progressive autonomy.
**Requirements:** [AO-01 through AO-06]

### Phase 10: Autonomous Operations
**Goal:** Self-healing pipeline, golden paths, guardrail enforcement, continuous compliance.
**Requirements:** [AO-07 through AO-12]

### Phase 11: Security Foundation
**Goal:** WASM sandbox, DLP/PII scanning, credential vaulting, data masking, immutable audit log.
**Requirements:** [SEC-01 through SEC-08]

### Phase 12: Zero Trust Infrastructure
**Goal:** SPIFFE identity, mTLS internal, per-request authz, ephemeral execution, exfiltration detection.
**Requirements:** [SEC-09 through SEC-14]

---

## v0.8.0 — The Complete API Lifecycle Ecosystem (150 days)

**Theme:** "Every stage of the API lifecycle, intelligent by default, across three ecosystems."
**PRD:** PRD-v0.8.0.md

### Phase 1: Full API Lifecycle Core
**Goal:** AI-assisted design, spec-synced mocks, auto-generated tests, breaking change detection, living docs.
**Requirements:** [LC-01 through LC-10]

### Phase 2: Deploy & Version Intelligence
**Goal:** Ontology-aware deployment, intelligent canary, GitOps (plan/apply/diff), graduated sunset.
**Requirements:** [LC-11 through LC-18]

### Phase 3: Monitoring & Deprecation
**Goal:** Semantic monitoring, SLO management, consumer health dashboards, sunset pipeline.
**Requirements:** [LC-19 through LC-26]

### Phase 4: Client Portal
**Goal:** API catalog, self-service onboarding (< 5 min), consumer dashboard, team RBAC, webhooks.
**Requirements:** [CP-01 through CP-10]

### Phase 5: Monetization Engine
**Goal:** OpenMeter + Stripe billing, flexible pricing, self-service checkout, revenue intelligence.
**Requirements:** [MON-01 through MON-08]

### Phase 6: Partner Hub & Marketplace
**Goal:** Partner registration, API marketplace, plugin marketplace (WASM), revenue sharing.
**Requirements:** [MKT-01 through MKT-10]

### Phase 7: SDK & Developer Experience
**Goal:** Continuous SDK generation (10+ languages), AI-assisted idiomatic code, registry publishing.
**Requirements:** [SDK-01 through SDK-06]

### Phase 8: Infrastructure & Federation
**Goal:** Multi-cluster federation, edge WASM, Terraform provider, air-gapped deployment, auto-scaling.
**Requirements:** [INF-01 through INF-08]

### Phase 9: Compliance & Governance
**Goal:** SOC 2/GDPR/HIPAA/PCI/EU AI Act, automatic API discovery, runtime governance, GDPR erasure.
**Requirements:** [GOV-01 through GOV-10]

### Phase 10: Agentic Commerce & Polish
**Goal:** Agent self-service, A2A commerce, cross-API governance intelligence, E2E tests.
**Requirements:** [AC-01 through AC-06]
