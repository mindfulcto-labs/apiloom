# Phase 1: Full API Lifecycle Core — Context

**Phase ID:** v08-01-lifecycle-core
**Milestone:** Apiloom v0.8.0
**Date:** 2026-03-23
**Depends On:** v07-14-platform-ops (complete)

## Problem Statement

Today, managing an API from idea to production requires 6-7 disconnected tools: Stoplight for design,
Postman for mocking, a test harness for contracts, a CI plugin for breaking-change detection, and a
separate docs platform for living documentation. Each tool has its own data model. None shares context
with the others. The result: specs become lies within weeks, mocks drift silently, contract tests are
never written, and docs lag every deployment.

Apiloom v0.8.0 Phase 1 replaces all five tools by connecting every lifecycle stage through the ontology
that was built in v0.7.0. Design, mock, test, lint, and document — all driven from one spec, one traffic
observation pipeline, and one intelligence layer.

## What Already Exists (Do Not Redo)

| Asset | State | Location |
|-------|-------|----------|
| GitHub webhook handler | Receives `push` events, calls oasdiff | `internal/webhook/github/` |
| oasdiff integration | Breaking-change detection on spec push events | `internal/webhook/github/handler.go` |
| OpenAPI spec | REST API contract for control plane | `api/openapi/v1.yaml` |
| Schema fingerprint engine | SHA-256 structural fingerprints from traffic | `internal/block/schemafp/` |
| Intelligence layer | NL query, Graph RAG, proactive insights | `internal/intelligence/` |
| Ontology graph | AGE graph with Route/Consumer/Backend nodes | `internal/ontology/` |
| Traffic observation | TraceCollector block, WindowAggregator | `internal/block/tracecollector/` |
| Control plane API | REST API with chi router, all CRUD endpoints | `internal/controlplane/` |
| Fumadocs docs | 7 docs pages in Next.js portal | `web/content/docs/` |

## Gaps (What This Phase Must Close)

### LC-01: AI-Assisted Spec Generation
- No NL → OpenAPI spec generation endpoint
- No org-pattern validator (naming conventions, pagination, error shapes)
- No Spectral-rule derivation from existing API patterns
- AI design endpoint does not exist at `POST /api/v1/design/generate`

### LC-02: Spec-Synchronized Mock Server
- No mock server — when spec changes, nothing auto-generates mocks
- No stateful mock session (POST creates, GET returns, DELETE removes)
- `GET /api/v1/mocks` and `POST /api/v1/mocks` endpoints do not exist

### LC-03: Auto-Generated Contract Tests
- Schema fingerprint engine captures shapes but does not produce test assertions
- No contract test generator that produces Go test files from observed traffic
- `POST /api/v1/contract-tests/generate` does not exist

### LC-04: Breaking Change Detection (CI)
- oasdiff webhook handler exists but only fires on GitHub push
- No proactive CI status comment posting ("This change breaks 3 consumers")
- Consumer impact annotation on breaking changes not implemented
- `GET /api/v1/specs/{id}/breaking-changes` endpoint does not exist

### LC-05: Living Documentation Pipeline
- Fumadocs pages are hand-authored and stale
- No automatic doc generation from spec + traffic patterns
- No "last updated" freshness signal tied to deployments
- `POST /api/v1/docs/regenerate` and the doc generation pipeline do not exist

## Key Design Decisions

- **Mock server is embedded in the control plane** — not a separate service. Uses chi sub-router mounted at `/mock/{api-id}/`. Keeps infra simple.
- **Contract tests generate Go test files** — output to `internal/contracttests/{api-id}/` following project TDD patterns. Can also generate curl scripts for non-Go consumers.
- **Doc generation uses spec + traffic, not just spec** — the "traffic coverage" column shows which declared fields appear in real responses. Stale fields are flagged.
- **Consumer impact annotation** — breaking change detector queries ontology (`subscribes_to` edges) to annotate which consumers and daily call volumes are affected.
- **Org patterns are auto-derived** — scanner reads all existing OpenAPI specs, derives conventions (field naming, pagination style, error shape), stores as `OrgPattern` records in Postgres.

## Phase Requirements (IDs to Reference)

- LC-01: AI-assisted spec generation from natural language intent
- LC-02: Spec-synchronized mock server with stateful simulation
- LC-03: Auto-generated contract tests from observed traffic patterns
- LC-04: Breaking change detection with consumer impact annotation
- LC-05: Living documentation pipeline (spec + traffic → rendered docs)

## Success Criteria

1. `POST /api/v1/design/generate` accepts `{intent: string}` and returns a valid OpenAPI 3.0 spec matching org patterns within 10 seconds
2. Mock server auto-starts for any API with a spec: `GET /mock/{api-id}/endpoint` returns spec-conformant responses
3. Mock server is stateful: POST creates resource, GET returns it, DELETE removes it, across the session lifetime
4. Contract test generator produces a compilable `*_contract_test.go` file from observed traffic within 30 seconds
5. Breaking change detection annotates affected consumers (name, daily calls, migration guide) on every spec change
6. Living docs page reflects spec + traffic coverage within 1 deployment cycle
