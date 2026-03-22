# Apiloom

## What This Is

Apiloom is an ontology-powered API intelligence platform ecosystem that covers the entire API lifecycle — design, test, deploy, manage, monitor, govern, deprecate, and monetize. It serves three ecosystems (internal teams, external client developers, partners/ISVs) through a single intelligent platform powered by a Palantir-style knowledge graph. The gateway is the kernel, the ontology is the nervous system, intelligence flows through every operation.

## Core Value

The ONE platform that *understands* your API ecosystem — not just routes traffic. After 6 months, Apiloom knows more about your infrastructure than your team does. Every API request builds intelligence. The ontology is the product. The composable ecosystem is the moat.

## Current Milestone: v0.7.0 — The Intelligent API Operating System

**Goal:** Build the brain of the platform — ontology engine, intelligence layer, AI/agentic gateway, autonomous operations, and zero-trust security foundation.

**Target features:**
- Palantir-style ontology engine (Apache AGE, auto-populating from config + traffic)
- Graph RAG intelligence (NL queries, impact analysis, root cause analysis, cost attribution)
- AI/Agentic gateway (MCP gateway, A2A mediation, agent identity, behavioral governance)
- Autonomous operations (self-healing, progressive autonomy, golden paths, guardrails)
- Zero-trust security (WASM sandbox, DLP/PII scanning, credential vaulting, ephemeral execution)
- Natural language interface (Cmd+K, chat panel, MCP server with 15 tools)

### Success Criteria
- Ontology auto-populates from config (1s) and traffic (1-min windows)
- 3-hop graph traversal < 100ms at 50K nodes
- "Why is X slow?" returns accurate root cause in < 2 seconds
- MCP gateway handles auth, rate limit, budget for agent tool calls
- Low-risk self-healing actions execute without human intervention in < 60 seconds
- WASM sandbox prevents plugin access to host memory/filesystem

## Requirements

### Validated

- ✓ HTTP reverse proxy (Lura), Postgres config, hot-reload, health, Helm — v0.1.0
- ✓ Auth (JWT, API key, mTLS, CORS, size limits) — v0.1.0
- ✓ Rate limiting (local + distributed), circuit breaker, retry, timeout — v0.1.0
- ✓ AI Gateway (LLM proxy, 3 providers, SSE, token budgets, cost tracking) — v0.1.0
- ✓ Observability (OTel, Prometheus, slog) — v0.1.0
- ✓ Control Plane REST API (CRUD, OpenAPI spec, cursor pagination) — v0.1.0
- ✓ Plugin System (Go SDK, gRPC, lifecycle) — v0.1.0
- ✓ Multi-tenancy (org_id, RLS, teams, roles) — v0.2.0
- ✓ Design system (shadcn/ui, dark-first) — v0.2.0
- ✓ Internal portal (CRUD, traffic, logs, audit) — v0.2.0
- ✓ Security hardening (CSP, CSRF, XSS) — v0.6.0
- ✓ Apiloom rebrand, 3-portal login — v0.6.0

### Active

See `.planning/REQUIREMENTS.md` for v0.7.0 scoped requirements.

### Out of Scope (v0.7.0)

- Full API lifecycle (design → deprecate) — v0.8.0
- API/plugin marketplace with revenue sharing — v0.8.0
- Billing/monetization engine (OpenMeter + Stripe) — v0.8.0
- SDK generation pipeline — v0.8.0
- Multi-cluster federation — v0.8.0
- Terraform provider — v0.8.0
- Edge deployment (WASM at CDN PoPs) — v0.8.0
- Full compliance engine (SOC 2 audit, GDPR workflows) — v0.8.0

## Context

- PRDs: PRD-v0.7.0.md (intelligence), PRD-v0.8.0.md (ecosystem)
- Research: 16 documents in research/ + synthesis in RESEARCH-SYNTHESIS-v0.7-v0.8.md
- Codebase: 10 production blocks, 25 migrations, 19 tables, 3 binaries
- Apache AGE extensions installed but not yet used (scaffolded in migration 017/018)
- pgvector not yet installed
- Stub endpoints exist for logs, traffic, notifications, insights (need real implementations)
- Key gap: no actual ontology, no graph queries, no NL interface, no agent governance

## Constraints

- **Go stack**: Gateway, control plane, CLI, plugin SDK — all Go. Exception: Next.js portal.
- **CGO_ENABLED=0**: No C dependencies in production data plane builds.
- **Apache 2.0**: Core gateway is open source. Platform intelligence is commercial.
- **TDD mandatory**: Failing test first, implement, refactor. No exceptions.
- **Block interface**: Everything beyond core routing is a Block. Max 5 methods on core interface.
- **PostgreSQL only**: No separate graph DB, no Redis, no Mongo. AGE + pgvector extensions on Postgres.
- **Admin-time intelligence**: Graph RAG and NL queries never touch the data plane hot path.

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Apache AGE for ontology | Graph queries in same Postgres, no separate DB | — Pending |
| pgvector for semantic search | Vector similarity in same Postgres | — Pending |
| WASM for plugin sandbox | Strong isolation, language-agnostic, near-native perf | — Pending |
| Presidio for DLP/PII | MIT license, 20+ PII categories, 12 languages | — Pending |
| SPIFFE for workload identity | Industry standard, short-lived certs, federation | — Pending |
| Progressive autonomy | Risk-stratified: low=auto, medium=notify, high=approve | — Pending |
| Palantir ontology model | Objects + Links + Actions = operational substrate | — Pending |

## Milestones

### v0.1.0 — Gateway Core (COMPLETE)
### v0.2.0 — Unified Control Plane (COMPLETE)
### v0.3.0 — Client Portal & Billing (COMPLETE)
### v0.4.0 — Intelligence & Agents (COMPLETE)
### v0.5.0 — Ecosystem & Compliance (COMPLETE)
### v0.6.0 — Production-Ready Platform (COMPLETE)

### v0.7.0 — The Intelligent API Operating System (CURRENT)
- Ontology engine, Graph RAG, AI/agentic gateway, autonomous ops, zero-trust security

### v0.8.0 — The Complete API Lifecycle Ecosystem (PLANNED)
- Full lifecycle, client portal, partner marketplace, SDK gen, federation, compliance

## Tech Stack
- **Gateway:** Go 1.25+, Lura framework, PostgreSQL
- **Portal:** Next.js 15, shadcn/ui, Radix, Tailwind
- **Identity:** Zitadel (Apache 2.0)
- **Authorization:** OpenFGA (Apache 2.0, CNCF)
- **Metering:** OpenMeter (Apache 2.0)
- **API Docs:** Scalar (MIT)
- **Platform Docs:** Fumadocs (MIT)
- **Graph:** Apache AGE (PostgreSQL extension)
- **Vectors:** pgvector (PostgreSQL extension)
- **PII/DLP:** Presidio (MIT)
- **Plugin Sandbox:** Wasmtime (WASM runtime)
- **Workload Identity:** SPIFFE/SPIRE (future-ready)

---
*Last updated: 2026-03-22 after milestone v0.7.0 definition*
