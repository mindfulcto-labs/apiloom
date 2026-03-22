---
phase: v07-04-graph-rag-core
plan: "02"
subsystem: ontology/cypher-gen
tags: [cypher-generator, pgvector, migration, graph-store]
dependency_graph:
  requires: [v07-04-01]
  provides: [DeterministicCypherGenerator, CypherExecutor interface, pgvector migration 032]
  affects: [v07-04-03]
tech_stack:
  added: [github.com/pgvector/pgvector-go v0.3.0]
  patterns: [pattern-matching Cypher generation, Cypher injection sanitization, read-only enforcement]
key_files:
  created:
    - internal/ontology/cypher_gen.go
    - internal/ontology/cypher_gen_test.go
    - internal/config/migrations/032_pgvector_embeddings.up.sql
    - internal/config/migrations/032_pgvector_embeddings.down.sql
  modified:
    - internal/ontology/store.go
    - internal/ontology/age_store.go
    - internal/ontology/nlquery.go
    - internal/ontology/api_graph_test.go
    - go.mod
    - go.sum
decisions:
  - Migration numbered 032 (not 026 as planned) — 031 was the latest existing migration
  - ExecuteCypher was ALREADY on AGEStore (existing implementation) — updated to add validateReadOnly safety check
  - CypherExecutor interface moved from nlquery.go to store.go (proper consumer-package location)
  - mockGraphStore in api_graph_test.go needed ExecuteCypher stub added (Rule 1 auto-fix)
metrics:
  duration: 20m
  completed: "2026-03-22"
  tasks_completed: 2
  files_created: 4
  files_modified: 5
---

# Phase v07-04 Plan 02: Deterministic Cypher Generator + pgvector Summary

**One-liner:** 15-pattern deterministic Cypher generator with Cypher injection prevention, CypherExecutor in GraphStore interface, and pgvector IVFFlat index migration 032.

## 15 Patterns Registered in DeterministicCypherGenerator

| # | Pattern Name | Trigger Keywords | Sample Question |
|---|---|---|---|
| 1 | consumers_depend_on | consumer + depend/subscrib/use + entity | "which consumers depend on user-service" |
| 2 | consumer_uses_services | service/api + use/consum + entity | "what APIs does acme-corp use" |
| 3 | count_nodes | how many / count / number of | "how many routes are there" |
| 4 | what_depends_on | depends on / downstream of + entity | "what depends on payment-api" |
| 5 | dependency_graph_for | dependency graph / dependencies of + entity | "show me the dependency graph for payment-api" |
| 6 | who_owns | who owns / which team owns + entity | "who owns checkout service" |
| 7 | blocks_apply_to | block/middleware + apply/on/for + entity | "what blocks apply to payment-route" |
| 8 | routes_to | route to / backend + entity | "what routes does payment-route route to" |
| 9 | list_all | list all / show all / find all | "list all routes" |
| 10 | policies_apply_to | polic + apply/govern/for + entity | "what policies apply to checkout-api" |
| 11 | agents_consume | agent + consum/use + entity | "what agents consume payment-tool" |
| 12 | path_between | path between / connected + 2 entities | "what is the path between A and B" |
| 13 | list_agents | agent + show/list/all | "show me all agents" |
| 14 | routes_in_org | route + in the / environment / organization | "what routes are in the organization" |
| 15 | budget_utilization | near their budget / budget utilization / budget consumer | "which consumers are near their budget" |

## Key Design Decisions

**Migration 032 (not 026):** Migration 031 was the highest existing. The plan assumed 026, but that was incorrect — matched existing STATE.md note about migration numbering.

**ExecuteCypher already existed:** AGEStore already had an ExecuteCypher method with a different implementation. Updated it to add `validateReadOnly()` safety check as a defense-in-depth measure.

**CypherExecutor moved:** Was in nlquery.go, moved to store.go where GraphStore interface is defined. Removed duplicate from nlquery.go to avoid redeclaration.

**mockGraphStore fix (Rule 1 - Bug):** api_graph_test.go mockGraphStore didn't implement ExecuteCypher after adding it to GraphStore interface. Added a no-op stub.

## pgvector Migration (032)

Creates:
- `vector` extension (IF NOT EXISTS)
- `ontology_embeddings` table: entity_id, entity_type, org_id, embedding(1536), text_content, model_name
- `uq_ontology_embeddings_entity` unique index on (entity_id, org_id)
- `idx_ontology_embeddings_org` B-tree index on org_id
- `idx_ontology_embeddings_type` B-tree index on entity_type
- `idx_ontology_embeddings_vector` IVFFlat ANN index (lists=100) for cosine similarity

## Deviations from Plan

1. **[Rule 1 - Bug] Fixed mockGraphStore missing ExecuteCypher** — api_graph_test.go wouldn't compile after GraphStore interface extension. Added no-op stub.
2. **Migration number 032 not 026** — pre-existing decision noted in STATE.md.

## Self-Check: PASSED
