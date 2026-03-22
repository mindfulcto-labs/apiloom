# Research Synthesis: Apiloom v0.7 & v0.8
**Date:** March 22, 2026
**Purpose:** Consolidated findings from 16 research streams to inform PRD development

---

## The Market Reality

### By the Numbers
- API management market: $8.9B (2024) → $25-30B (2030), 25-30% CAGR
- AI gateway market: ~$500M-1B (2024) → $3-5B (2028)
- 78% of enterprises don't know how many APIs they have
- 74% report >20% of their APIs are unmanaged
- 94% of engineers dissatisfied with self-service tools
- 75% of developers lose 6-15 hours/week to tool sprawl
- 55% of teams have inconsistent/outdated documentation
- 93% face API collaboration blockers
- 79% of enterprises have AI agent blind spots
- 47% of APIs skip authentication entirely
- 40%+ of agentic AI projects will be canceled by 2027 (Gartner)

### The Pain Hierarchy

**Tier 1 — Existential pain (drives switching decisions):**
1. Pricing hell (Kong $34.25/M requests, Apigee $100K+/yr, MuleSoft $80-250K/yr)
2. OSS bait-and-switch (Kong removed free Docker images, paywalled security)
3. AI/agent governance void (no platform governs agents as first-class citizens)
4. Vendor lock-in (GCP for Apigee, AWS for API Gateway, Salesforce for MuleSoft)

**Tier 2 — Daily friction (drives frustration):**
5. Complexity (Kong needs Postgres+Lua, Tyk needs Redis+MongoDB, Apigee needs 10 VMs)
6. Documentation nightmare (always outdated, 55% of teams affected)
7. No lifecycle coverage (6-7 tools for design→deploy→monitor→deprecate)
8. Performance walls (Apigee P99 200ms, Tyk 4K rps, Azure APIM hours to provision)

**Tier 3 — Strategic gaps (drives architectural decisions):**
9. No intelligence (nobody answers "why is payments slow?")
10. No ontology (nobody models API relationships as a queryable graph)
11. No autonomous operations (alert-and-notify, not detect-and-fix)
12. No full lifecycle (design, test, deploy, monitor, deprecate all separate tools)

---

## The Three Ecosystem Gaps

### Internal Ecosystem (Platform Engineers, SREs, Developers)
- Backstage: 6-12 months setup, ~$150K/20 devs, ~10% adoption outside Spotify
- No automatic API discovery — manual YAML registration
- No runtime governance — design-time linting only
- No causal reasoning — dashboards show symptoms, not root causes
- Cognitive overload: 7.4 tools average, 6.7 hours/week lost

### Client Ecosystem (External Developers, API Consumers)
- Developer portals are documentation graveyards
- RapidAPI: 25% commission, terrible support, API quality inconsistent
- Sign-up to first API call takes hours/days, should take minutes
- No consumer-specific views (their usage, their errors, their limits)
- SDK generation produces non-idiomatic code nobody wants to use

### Partner Ecosystem (ISVs, System Integrators, Plugin Developers)
- No open plugin marketplace with fair revenue sharing
- Plugin security is unsolved (WASM isolation emerging but immature)
- Partner onboarding requires weeks of integration work
- No standardized plugin interface that works across gateways
- Revenue attribution for partners is manual and delayed

---

## The AI/Agentic Gateway Gap

### Simple LLM Proxy vs Agentic Gateway

| Capability | LLM Proxy (LiteLLM, Portkey) | API Gateway (Kong, Apigee) | What's Needed: Agentic Gateway |
|---|---|---|---|
| Multi-provider routing | Yes | No | Yes + ontology-aware |
| Token tracking | Yes | No | Yes + budget enforcement |
| Cost management | Basic | No | Pessimistic reservation + refund |
| Agent identity | No | No | First-class ontology citizen |
| Tool-call governance | No | No | Policy-enforced per agent |
| Recursive loop detection | No | No | Depth tracking + circuit break |
| A2A protocol | No | No | Native mediation |
| MCP gateway | No | No | Auth + rate limit + audit |
| Memory poisoning defense | No | No | Session isolation |
| Behavioral budgets | No | No | Token + cost + call limits |
| Prompt injection defense | Basic | No | Multi-layer detection |
| DLP/PII scanning | No | No | Pre-flight content inspection |
| Audit trail | Basic logs | Basic logs | Full agent decision chain |

### Key Stats
- 80% of orgs encountered risky AI agent behaviors
- 75% cite governance/security as primary AI deployment challenge
- Prompt injection in 73%+ of production AI deployments
- $82K stolen API key incident (Gemini, Feb 2026)
- $1.6M weekend from ungovened MCP agents
- 2,863 live Google API keys found exposed (Truffle Security)
- Denial of Wallet: 2,000-3,000x cost variance between cache hits and LLM calls
- 53% of MCP servers use static secrets (only 8.5% use OAuth)

---

## The Full API Lifecycle Gap

No platform covers all 10 stages intelligently:

| Stage | Best Current Tool | What's Broken | Apiloom Opportunity |
|---|---|---|---|
| Design | Stoplight, SwaggerHub | Design-implementation gap, no org memory | AI-assisted design from intent + org patterns |
| Mock | WireMock, Prism | Mock drift, no state, can't mock LLMs | Spec-synced, stateful, traffic-replay mocks |
| Test | Postman, Pact | 83% skip contract testing, can't test AI | Auto-generated tests from traffic + semantic assertions |
| Deploy | Kong, ArgoCD | No intelligent canary, breaking changes manual | Ontology-aware deployment with consumer impact |
| Document | ReadMe, Mintlify | 55% outdated, examples rot, no feedback loop | Living docs from running API + AI generation |
| Monitor | Datadog, Grafana | Checks uptime not correctness, no semantic monitoring | Semantic monitoring + causal reasoning |
| Deprecate | Nothing | No tooling exists at all | Traffic-aware graduated sunset pipeline |
| Monetize | Stripe, Zuplo | Metering disconnected from billing, AI metering unsolved | Unified metering-to-billing with AI token support |
| SDK Gen | Speakeasy, Fern | SDKs diverge, non-idiomatic, no runtime intelligence | Continuous auto-gen with telemetry |
| Govern | Spectral, 42Crunch | Design-time only, no runtime compliance | Automatic discovery + runtime enforcement |

---

## Infrastructure & Security Requirements

### Fully Abstracted Infrastructure
- Control plane / data plane separation (proven pattern)
- Stateless data plane for linear scaling (KrakenD proves 70K rps/node)
- Edge deployment via WASM or V8 isolates at CDN PoPs
- Multi-cloud, hybrid, on-prem, air-gapped support
- GitOps-native (ArgoCD/Flux for API config)

### Ephemeral Execution
- WASM for plugin marketplace (strong isolation, near-native perf)
- Firecracker microVMs for untrusted code
- V8 isolates for edge functions
- Per-operation containers, erased after execution

### Zero Trust
- SPIFFE/SPIRE for workload identity (replacing API keys)
- mTLS everywhere, per-request authorization
- Fail closed on verification failure
- Credential vaulting (agents never see raw secrets)

---

## The Palantir Mapping

| Palantir Concept | Apiloom Equivalent |
|---|---|
| Ontology Objects | APIs, Routes, Consumers, Agents, Models, Policies, Teams |
| Object Links | depends_on, subscribes_to, routes_to, applies_to, consumes |
| Actions | Deploy, Scale, RateLimit, Block, Deprecate, Migrate |
| Functions | Impact Analysis, Cost Attribution, Root Cause, Anomaly Detection |
| Interfaces | Block interface contracts (composable, swappable) |
| Object Explorer | API Explorer (browse with graph context) |
| Ontology Manager | Schema Editor (define custom node/edge types) |
| Object Views | Persona-specific dashboards (SRE, PM, Dev, Security) |
| AIP (AI Platform) | Graph RAG + NL queries + autonomous operations |
| Apollo (Operations) | Self-healing engine + progressive autonomy |

---

## Competitive Positioning

The landscape image (Postman) shows 100+ fragmented tools across:
- API Platform (client, design, testing, docs, monitoring)
- Governance (security, observability)
- Cloud/Gateways
- CI/CD, Source, APM, Specifications

**Apiloom replaces the entire inner box** — not by building 100 tools, but by building ONE intelligent platform where the ontology connects everything. The gateway is the kernel. The ontology is the nervous system. Intelligence flows through every lifecycle stage.

**Nobody else can do this because:**
1. Kong/Apigee: relational data models can't answer relationship queries
2. Backstage: catalog without operational control (observer, not actor)
3. LiteLLM/Portkey: AI proxy without API management maturity
4. Datadog/Dynatrace: infrastructure monitoring without API domain knowledge
5. RapidAPI: marketplace without intelligence or governance

**Apiloom's moat:** The data plane sees every request. The ontology models every relationship. Intelligence compounds over time. After 6 months, the platform knows more about your API ecosystem than your team does.
