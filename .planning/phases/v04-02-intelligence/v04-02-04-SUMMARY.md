---
phase: v04-02-intelligence
plan: 04
subsystem: ontology
tags: [nlp, cypher, graph-rag, llm, natural-language, rate-limiting]

requires:
  - phase: v04-02-intelligence-01
    provides: "GraphStore interface, AGEStore, graph schema (13 node types, 9 edge types)"
  - phase: v04-02-intelligence-03
    provides: "Attribution engine, PromQuerier, cost/latency analysis"
provides:
  - "NLQueryEngine for NL-to-Cypher translation via LLM"
  - "CypherExecutor interface for raw graph queries"
  - "Query classifier routing structured vs ambiguous questions"
  - "Semantic metric catalog for LLM context"
  - "POST /api/v1/graph/query REST endpoint with rate limiting"
  - "NLQueryBar frontend component for intelligence page"
affects: [v04-03-agents, v04-02-intelligence]

tech-stack:
  added: []
  patterns: [graph-rag, nl-to-cypher, query-classification, semantic-metric-catalog, per-org-rate-limiting]

key-files:
  created:
    - internal/ontology/nlquery.go
    - internal/ontology/nlquery_test.go
    - internal/controlplane/handler_nlquery.go
    - internal/controlplane/handler_nlquery_test.go
    - web/components/intelligence/nl-query-bar.tsx
  modified: []

key-decisions:
  - "LLMClient and CypherExecutor as consumer-defined interfaces (not coupling to provider.Provider)"
  - "Query classifier uses regex patterns: RAG for why/explain/summarize, Cypher for structured queries"
  - "Semantic metric catalog embedded in LLM system prompt for grounded responses"
  - "In-memory sliding window rate limiter (10 req/min per org) for NL queries"
  - "Write operation sanitization via regex matching (CREATE, DELETE, SET, MERGE, REMOVE, DROP, DETACH)"

patterns-established:
  - "Graph RAG: schema + few-shot examples + metric catalog injected as LLM system context"
  - "Query classification: regex-based routing between deterministic Cypher and LLM-grounded RAG"
  - "NL query safety: validate-then-execute pattern with write operation rejection"

requirements-completed: [INT-2.7]

duration: 5min
completed: 2026-03-22
---

# Phase v04-02 Plan 04: NL Query Summary

**NL-to-Cypher query engine with LLM translation, write-op sanitization, query classifier (Cypher vs RAG), semantic metric catalog, rate-limited REST endpoint, and frontend search bar**

## Performance

- **Duration:** 5 min
- **Started:** 2026-03-22T10:39:08Z
- **Completed:** 2026-03-22T10:44:37Z
- **Tasks:** 2
- **Files created:** 5

## Accomplishments
- NL-to-Cypher engine translates natural language to graph queries via LLM with few-shot prompting
- Write operation sanitization blocks CREATE/DELETE/SET/MERGE/REMOVE/DROP/DETACH in generated Cypher
- Query classifier routes 80% of questions to deterministic Cypher, 20% to Graph RAG
- Semantic metric catalog provides LLM context for cost, latency, throughput, budget, and error queries
- REST endpoint with per-org rate limiting (10/min) and 10s query timeout
- Frontend search bar with loading state, confidence badge, expandable Cypher view, and node highlighting

## Task Commits

Each task was committed atomically:

1. **Task 1: NL-to-Cypher query engine** - `fd41487` (test) + `c07401d` (feat) - TDD
2. **Task 2: NL query REST endpoint and frontend search bar** - `05c7569` (feat)

## Files Created/Modified
- `internal/ontology/nlquery.go` - NLQueryEngine, query classifier, metric catalog, write-op sanitization
- `internal/ontology/nlquery_test.go` - 14 test cases covering translation, validation, classification
- `internal/controlplane/handler_nlquery.go` - POST /api/v1/graph/query with rate limiting
- `internal/controlplane/handler_nlquery_test.go` - 6 handler tests (success, validation, rate limit)
- `web/components/intelligence/nl-query-bar.tsx` - Search bar component with results display

## Decisions Made
- Defined LLMClient and CypherExecutor as interfaces in the ontology package (consumer-defined) rather than coupling directly to provider.Provider. This keeps the NL engine testable and decoupled.
- Query classifier uses regex patterns rather than LLM-based classification. RAG patterns (why/explain/summarize) are checked first since they indicate analytical intent; remaining questions default to Cypher.
- Semantic metric catalog is a static string embedded in the LLM system prompt. This grounds the LLM in what data is actually available rather than hallucinating metric names.
- Rate limiter is in-memory sliding window (not Postgres-backed) since NL queries are admin-time only and don't need distributed coordination.

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- NL query engine ready for integration with actual LLM providers (via LLMClient interface)
- CypherExecutor needs an AGEStore adapter for production (wraps buildWrapSQL + query execution)
- Intelligence page can embed NLQueryBar above the dependency graph
- Query classifier ready for future enhancement with LLM-based classification for edge cases

---
*Phase: v04-02-intelligence*
*Completed: 2026-03-22*
