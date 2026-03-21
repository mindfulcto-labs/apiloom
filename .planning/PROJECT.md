# FlexGateway

## Vision
Open-source API intelligence platform — the operating system for APIs and AI agents. Built in Go on the Lura framework with PostgreSQL.

## Milestone: v0.1.0 — MVP (90-Day, Solo Founder)

**Target:** June 18, 2026
**Goal:** Ship a production-ready API gateway with AI-native capabilities that a platform engineer can deploy via Helm in < 15 minutes and proxy their first request.

### Success Criteria
- 10,000 RPS sustained, p99 < 50ms
- 3+ LLM providers (OpenAI, Anthropic, Google) with token tracking
- Plugin SDK: stranger builds a plugin in < 30 minutes
- 5-10 early adopters giving active feedback
- 100+ GitHub stars
- Comprehensive docs site live

## Tech Stack
- **Language:** Go 1.24+
- **Gateway Core:** Lura framework (KrakenD CE fork, Apache 2.0)
- **Database:** PostgreSQL 16 (config store, rate limiting, analytics)
- **Config Propagation:** LISTEN/NOTIFY
- **Plugin System:** Go native (Phase 1) + gRPC external (Phase 1) + WASM (Phase 2)
- **K8s:** Kubebuilder + controller-runtime, Gateway API CRDs
- **CLI:** Cobra
- **Dashboard:** Next.js + Tailwind + shadcn/ui (Phase 2 scope)
- **Observability:** OpenTelemetry + Prometheus + Grafana
- **CI/CD:** GitHub Actions

## Architecture
Control Plane (REST+gRPC) -> Postgres -> LISTEN/NOTIFY -> Data Plane (Lura)
Everything beyond core routing is a Block implementing the Block interface.
