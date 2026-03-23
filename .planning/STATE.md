---
gsd_state_version: 1.0
milestone: v0.1
milestone_name: milestone
status: completed
stopped_at: Completed v07-14-08-PLAN.md (phase v07-14-platform-ops complete - all 8 plans executed)
last_updated: "2026-03-23T10:00:00.000Z"
last_activity: "2026-03-23 — v07-14-platform-ops complete (CI/CD, auto-migrate/health/backup, docs site, Helm HPA+Ingress, OTel export block, webhook block, Slack/PagerDuty blocks, OTel config UI, GitHub integration, signup page)"
progress:
  total_phases: 24
  completed_phases: 9
  total_plans: 49
  completed_plans: 48
  percent: 98
---

# Project State — Apiloom

## Current Milestone
v0.7.0 — The Intelligent API Operating System

## Current Phase
Phase: v07-14-platform-ops (completed)
Status: Completed — all 8 plans executed
Last activity: 2026-03-23 — v07-14-platform-ops complete (CI/CD hardening, auto-migrate/health/backup, docs site, Helm HPA+Ingress+seed, OTel export block, webhook block, Slack+PagerDuty blocks, OTel config UI + self-monitoring, GitHub webhook + signup page)

## Project Reference

See: .planning/PROJECT.md (updated 2026-03-22)

**Core value:** The ONE platform that understands your API ecosystem — ontology-powered intelligence
**Current focus:** Phase v07-14 complete. v0.7.0 milestone complete.

## Current Position

Phase: v07-14-platform-ops (completed, 8/8 plans)
Status: Phase complete

Progress: [█████████░] 98% (48/49 plans complete)

## Performance Metrics

**Velocity:**
- v0.6.0 total plans completed: 19
- v0.6.0 phases completed: 10
- v0.7.0 plans completed: 6 (v07-10-autonomous-ops)

| Phase | Plan | Duration | Tasks | Files |
|-------|------|----------|-------|-------|
| v07-10 | 01 | 8 min | 2 | 11 |
| v07-10 | 02 | 12 min | 3 | 6 |
| v07-10 | 03 | 10 min | 3 | 4 |
| v07-10 | 04 | 12 min | 3 | 6 |
| v07-10 | 05 | 10 min | 2 | 2 |
| v07-10 | 06 | 20 min | 2 | 9 |
| v07-13 | 01 | 15 min | 2 | 8 |
| v07-13 | 02 | 15 min | 2 | 6 |
| v07-13 | 03 | 12 min | 2 | 5 |
| v07-13 | 04 | 20 min | 2 | 4 |
| v07-13 | 05 | 20 min | 2 | 5 |
| v07-13 | 06 | 25 min | 2 | 8 |
| v07-13 | 07 | 20 min | 2 | 3 |
| v07-13 | 08 | 20 min | 2 | 5 |
| v07-13 | 09 | 30 min | 2 | 14 |
| v07-14 | 01 | 15 min | 2 | 4 |
| v07-14 | 02 | 15 min | 2 | 6 |
| v07-14 | 03 | 20 min | 2 | 5 |
| v07-14 | 04 | 20 min | 3 | 7 |
| v07-14 | 05 | 25 min | 2 | 8 |
| v07-14 | 06 | 20 min | 2 | 7 |
| v07-14 | 07 | 20 min | 2 | 7 |
| v07-14 | 08 | 25 min | 2 | 7 |

*Updated after each plan completion*

## Accumulated Context

### Decisions

- Apache AGE for ontology (not separate Neo4j/Dgraph) — same Postgres, no new infra
- pgvector for semantic search — vector similarity in same Postgres
- WASM (Wasmtime Component Model) for plugin sandbox — strong isolation, language-agnostic
- Presidio for DLP/PII (MIT, 20+ categories, 12 languages)
- Progressive autonomy model: low=auto, medium=notify, high=approve
- Intelligence is admin-time only — never on data plane hot path
- GraphStore interface provides escape hatch for future dedicated graph DB
- [Phase v07-01-ontology-core]: Refresh errors non-fatal in MatViewRefresher: log and continue rather than stopping ticker loop — stale views better than no views
- [Phase v07-01-ontology-core]: REFRESH MATERIALIZED VIEW CONCURRENTLY for all 10 ontology views to allow concurrent reads during refresh
- [Phase v07-11]: AES-256-GCM envelope encryption for vault with HKDF-SHA256 per-org key derivation (no KMS in MVP)
- [Phase v07-11]: CredentialBroker pattern: gateway decrypts and injects credentials, agents never receive raw secret values
- [Phase v07-11]: Masking failure is non-blocking (fail-open): global DLP already applied; per-consumer masking is additive and its failure preserves API availability
- [Phase v07-11]: Synthetic values use reserved ranges: RFC 2606 email domain, NANP 555 phones, SSA 000 SSN prefix, Luhn-invalid credit cards
- [Phase v07-11-security-foundation]: Wazero v1.11.0 as WASM runtime (pure Go, CGO_ENABLED=0, context-based fuel metering)
- [Phase v07-11-security-foundation]: CapabilitySet fail-closed: private IPs and metadata endpoints always blocked regardless of declared hosts
- [Phase v07-11-security-foundation]: Synchronous audit append in MutationInterceptor (not goroutine) — ensures atomic audit+response and avoids race conditions
- [Phase v07-11-security-foundation]: MutationInterceptor MutationLogger interface for testability — ImmutableLogger and mock both satisfy it
- [Phase v07-11-security-foundation]: NewTestExporter exported to allow cross-package handler tests without testcontainers
- [Phase v07-11-security-foundation]: verifyResponse.entries_checked returns -1 for valid chains, brokenAt for broken chains
- [Phase v07-01-ontology-core]: testDSN captured in TestMain (not ConnString() method) — pgx.ConnConfig.ConnString() not available in pgx v5.8.0
- [Phase v07-02-01]: Migration numbered 027 (not 026 as planned) — 026 was already taken by materialized_views migration
- [Phase v07-02-01]: relationships table column named organization_id (not org_id) to match existing populator.go query
- [Phase v07-02-01]: ConsumerProfile.HourlyBuckets uses fixed-size [24]int Go array — avoids nil checks, maps to Postgres INT[]
- [Phase v07-02-02]: TraceWriter WithFlushFunc option added for unit testability without Postgres
- [Phase v07-02-04]: nil slice normalized to []string{} in FingerprintBody for empty JSON objects — ensures consistent comparison semantics
- [Phase v07-02-04]: FingerprintDetector interface defined in schemafp consumer package not ontology — follows Go interfaces-in-consumer-package rule
- [Phase v07-02-05]: Decay targets observation_count in relationships.metadata (not confidence directly) — TrafficPopulator recomputes confidence from decayed count, single source of truth
- [Phase v07-02-05]: Config-sourced edges excluded from decay via WHERE observation_count IS NOT NULL — config edges never have this metadata field
- [Phase v07-02-03]: requestTraceRow internal struct used in WindowAggregator (not domain.RequestTrace) to carry BIGSERIAL id for batch UPDATE
- [Phase v07-02-03]: relationships table uses organization_id column (not org_id) — matches TrafficPopulator query and migration 027
- [Phase v07-02-06]: TraceCollector and SchemaFingerprintBlock registered first in block chain so they capture all traffic regardless of auth/ratelimit rejection
- [Phase v07-02-06]: Worker intervals exposed via FLEXGW_AGGREGATOR_INTERVAL, FLEXGW_POPULATOR_INTERVAL, FLEXGW_DECAY_INTERVAL env vars for operational flexibility
- [Phase v07-12-01]: mTLS hot-reload uses GetClientCertificate callback (not static tls.Config) — zero-downtime cert rotation without restart
- [Phase v07-12-01]: SPIFFE URI SAN validation requires explicit spiffe:// scheme check before URI parsing — url.Parse accepts any scheme
- [Phase v07-12-02]: StubAuthorizer fail-closed: denies on empty UserID or nil OrgID — explicit deny-by-default posture
- [Phase v07-12-02]: PerRequestAuthzMiddleware only checks POST/PUT/PATCH/DELETE — GET/HEAD/OPTIONS are read-only and skip authz overhead
- [Phase v07-12-03]: ExfiltrationBlock uses Middleware() proxy.Middleware pattern (not OnRequest/OnResponse Block interface) — consistent with existing security and mtls blocks
- [Phase v07-12-03]: No block registry exists in codebase — Task 2 registry.Register() marked N/A deviation
- [Phase v07-12-04]: Per-org KEK derived randomly (not HKDF) — each org gets truly independent key material
- [Phase v07-12-04]: Nullable JSONB columns for encrypted blobs allow gradual migration of existing plaintext secrets
- [Phase v07-12-04]: Migration numbers 030/031 used (026/027 already taken by materialized views and masking migrations)
- [Phase v07-01-ontology-core]: AGE Cypher requires connection-level session setup — acquire conn, exec LOAD+SET, query on same conn
- [Phase v07-01-ontology-core]: AGE v1.5 ALL() predicate unsupported — confidence filtering moved to Go post-query
- [Phase v07-04-graph-rag-core]: RAG override check runs before metric classification — analytical questions with metric keywords route to Graph+RAG not metric SQL
- [Phase v07-04-graph-rag-core]: IntelligenceResult in ontology package (not domain/) to avoid circular import with domain/graph.go
- [Phase v07-05]: Migration 033/034 used instead of plan's 026/027 due to numbering conflicts with materialized views and traffic tables
- [Phase v07-05]: correlation.go created in Plan 02 (not 03) because handler_intelligence.go depended on intelligence.CorrelationResult
- [Phase v07-05]: Intelligence tab state stored in URL searchParams for shareable deep links
- [Phase v07-06]: Exported HandleMessage on MCP Server to allow HTTP handler to dispatch without code duplication
- [Phase v07-06]: NewMCPHTTPHandler creates new Server per request (stateless HTTP semantics)
- [Phase v07-06]: NLQueryBar updated to use shared NLQueryResponse type; sources[] used as node IDs for graph highlight
- [Phase v07-07]: execPool interface added to AgentAuditLogger for unit-testable RecordToolCall without pgxmock
- [Phase v07-07]: MCPRateLimiter interface defined in server.go (consumer package); concrete struct named RateLimiter in ratelimit.go
- [Phase v07-07]: Rate limit and recursion gates require agentSession != nil — non-agent sessions bypass per-agent enforcement
- [Phase v07-07]: DLP gate fires unconditionally (no agentSession required) — PII protection is unconditional
- [Phase v07-07]: MCPHTTPHandler uses factory closure per SSE connection — full session isolation
- [Phase v07-07]: MCP_ENABLED=false (default) — gateway starts without Presidio sidecar dependency
- [Phase v07-08-01]: AgentStore interface defined in a2a consumer package (not mcp package) — follows Go interfaces-in-consumer-package rule; avoids circular import
- [Phase v07-08-01]: Bcrypt hash in handler_test.go generated at MinCost with actual test key value — plan's hardcoded hash was for a different string
- [Phase v07-08-02]: Migration 035 used for pending_approvals (not 026 as planned) — 026-034 already taken by previous migrations
- [Phase v07-08-02]: AutonomyGate: low/medium→auto-execute, high→requires-approval (not blocked), critical→blocked — medium generates warning notification but does not block
- [Phase v07-08-03]: BehaviorProfiler uses errgroup for RunLoop goroutine lifecycle — bare go func prohibited per CLAUDE.md
- [Phase v07-08-04]: Button asChild not supported in Base UI (project uses Base UI not Radix/shadcn) — replaced with direct styled Link elements
- [Phase v07-08-04]: Textarea component not available in Base UI variant — replaced with native HTML textarea with matching Tailwind classes
- [Phase v07-08-04]: Behavioral profiles page fetches from ontology node properties as fallback — dedicated /api/v1/agents/{id}/behavioral-profile endpoint not yet implemented
- [Phase v07-09]: RouteProvider interface added to anomaly.Detector for per-route/consumer anomaly detection without breaking existing gateway-level detection
- [Phase v07-09]: Migration numbered 036 (not 026) for notifications table — sequential after all prior migrations
- [Phase v07-09]: Correlator confidence: 0.9 for lag<1min, 0.8 for 1-3min, 0.7 for 3-5min; nil returned for lag>=5min or no recent config versions
- [Phase v07-10]: Migrations 037-040 (not 026-029 as planned) — 026-036 already taken by prior phases
- [Phase v07-10]: executeSync is synchronous (not goroutine) in healing pipeline to guarantee 60s SLA determinism
- [Phase v07-10]: evaluateRule is a pure function in guardrail engine — testable without Engine struct instantiation
- [Phase v07-10]: ScanOnce uses map[[2]uuid.UUID] for O(1) delta computation in compliance checker
- [Phase v07-10]: nop stores initialized in NewServer when pool is nil — prevents nil pointer panics from Handler() routes
- [Phase v07-13]: validObsGroupBy/validObsWindows renamed (not validGroupBy) to avoid redeclaration with handler_attribution.go
- [Phase v07-13]: obs tables combined into single migration 041 (not 026-028 as planned) — sequential after all prior migrations
- [Phase v07-13]: obs-hooks.ts uses direct fetch() (not apiClient) — request() not exported from client.ts
- [Phase v07-13]: computeHealthScore exported at package level for unit-testable handler tests without pgxpool
- [Phase v07-13]: Dashboard /default route registered before /{id} in Go ServeMux — prevents routing ambiguity
- [Phase v07-13]: react-force-graph-2d used for service map (not @xyflow/react — not installed)
- [Phase v07-13]: Manual useState form validation in alerts UI (not react-hook-form+zod — Zod v4 API incompatibility)
- [Phase v07-13]: WIDGET_REGISTRY pattern maps WidgetType to {label, description, defaultConfig, Component} with dynamic imports
- [Phase v07-13]: useDeleteDashboard hook added separately from useSaveDashboard — clean DELETE semantics
- [Phase v07-14-07]: Settings page uses existing tab pattern (not new /settings/observability subdirectory) to match existing UX
- [Phase v07-14-07]: OTel config uses in-memory cache when pool is nil (test mode) so all tests pass without Postgres
- [Phase v07-14-07]: HTTPS-only enforcement: plain HTTP endpoints rejected with 400 (API keys in headers)
- [Phase v07-14-08]: GitHub webhook registered outside org-context group (like Stripe) — GitHub calls it directly with no user context
- [Phase v07-14-08]: oasdiff module path is github.com/oasdiff/oasdiff (not tufin/oasdiff — module renamed)
- [Phase v07-14-08]: configOverride + commentFn injection pattern for test isolation in github package without Postgres

### Pending Todos

None yet.

### Blockers/Concerns

- Apache AGE extensions installed (migrations 017/018) but not yet exercised — verify AGE is working before Phase 11 planning
- pgvector not yet installed — needed for Phase 14 (Graph RAG Core)
- Stub endpoints exist for logs, traffic, notifications, insights — Phase 23 (Observability) will replace them

## Session Continuity

Last session: 2026-03-23T10:00:00.000Z — Completed v07-14-platform-ops (all 8 plans: CI/CD, health/backup, docs, Helm, OTel export block, webhook block, Slack/PagerDuty, OTel config UI, GitHub integration, signup page)
Stopped at: Completed v07-14-08-PLAN.md (phase v07-14-platform-ops complete)
Resume file: None
