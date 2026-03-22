# Phase 4: Graph RAG Core — Context

**Phase:** v07-04-graph-rag-core
**Milestone:** v0.7.0 — The Intelligent API Operating System
**Requirements:** INT-02, INT-03, INT-04, INT-11

---

## What We Are Building

The intelligence pipeline core: the layer that turns natural language questions into graph traversals, metric queries, and synthesized answers. This is the brain's query processing pathway — everything upstream (Phases 1-3) populates the graph; everything downstream (Phase 5+) uses higher-level features built on this pipeline.

---

## What Already Exists

### Existing `nlquery.go` (internal/ontology/nlquery.go)

The current implementation has important scaffolding but is **incomplete for the requirements**:

**What works:**
- `ClassifyQuery(question string) QueryType` — routes to `QueryTypeCypher` or `QueryTypeRAG` using regexp patterns
- `NLQueryEngine.ExecuteNLQuery()` — LLM-first pipeline (ALL queries go through LLM)
- `SemanticMetricCatalog()` — returns a hardcoded string blob injected into the LLM prompt
- Write-op safety: `validateReadOnly()` blocks CREATE/DELETE/SET/MERGE/REMOVE/DROP

**What is missing:**
1. `QueryTypeMetric` and `QueryTypeHybrid` — INT-02 requires three-way classification (`graph`, `metric`, `hybrid`), not two-way
2. **Deterministic Cypher generator** (INT-03) — the current engine routes EVERYTHING through LLM. We need a pattern-matching layer that generates Cypher directly for 80% of structured queries, bypassing LLM completely
3. **Graph RAG synthesizer** (INT-04) — for ambiguous/analytical queries, we need a proper RAG pipeline: retrieve graph context + metrics → ground LLM answer in that context. Current implementation just calls LLM with a static schema prompt, not live graph data
4. **Structured metric catalog** (INT-11) — `SemanticMetricCatalog()` returns a string. We need a typed Go struct (`MetricDefinition`) with name, description, unit, dimensions, aggregations, query patterns, and a registry with lookup

### Existing Graph Infrastructure (internal/ontology/)

- `AGEStore` — Apache AGE backend implementing `GraphStore` interface (GetNode, GetNeighbors, UpsertNode, UpsertEdge, ImpactAnalysis, DependencyGraph)
- `ExecuteCypher(ctx, cypher) ([]map[string]any, error)` — raw Cypher execution is NOT on the `GraphStore` interface yet; needed by deterministic generator
- `domain.GraphNode`, `domain.GraphEdge`, `domain.NodeType`, `domain.EdgeType` — fully typed
- `domain.ImpactResult`, `domain.DependencyResult` — traversal result types

### Existing AI Infrastructure (internal/ai/)

- `ChatRequest`, `ChatResponse`, `ChatMessage` — OpenAI-compatible types
- `LLMClient` interface defined in ontology package (consumer-defined per project rules)

### pgvector

**NOT installed.** Phase 4 requires pgvector for embedding-based semantic search used by the Graph RAG retriever. Must be set up via migration before the RAG pipeline can be built.

---

## Architecture Decision: Three-Stage Pipeline

```
NL Question
     │
     ▼
┌─────────────────────────────┐
│   Intent Classifier (INT-02) │  → QueryType: graph | metric | hybrid
│   (regexp + keyword rules)   │
└──────────────┬──────────────┘
               │
       ┌───────┴───────┐
       ▼               ▼
  graph / hybrid    metric
       │               │
       ▼               ▼
┌─────────────┐  ┌──────────────┐
│ Deterministic│  │ Metric Query │
│ Cypher Gen  │  │ Builder      │
│ (INT-03)    │  │ (INT-11)     │
│ Handles 80% │  │ (SQL + agg)  │
└──────┬──────┘  └──────┬───────┘
       │                │
       │ (fallback for ambiguous)
       ▼
┌─────────────────────────────┐
│   Graph RAG Synthesizer      │  ← Only for ambiguous/analytical (20%)
│   (INT-04)                   │
│   1. Retrieve: graph + metrics│
│   2. Ground: LLM prompt       │
│   3. Synthesize: answer       │
└──────────────┬──────────────┘
               │
               ▼
        IntelligenceResult
        {Answer, Evidence, CypherQuery,
         MetricQueries, Nodes, Confidence, SuggestedActions}
```

---

## Key Design Constraints

1. **Admin-time only** — this pipeline NEVER touches the data plane hot path. It serves the dashboard/Cmd+K/chat interfaces only.
2. **< 2 seconds** — deterministic path must be < 200ms; RAG path must be < 2s total (INT-12 from Phase 5, but we baseline here)
3. **Org-scoped** — every Cypher query MUST include `org_id` filter (security requirement; existing code enforces this pattern)
4. **TDD mandatory** — write failing test first. Every function. No exceptions.
5. **Read-only Cypher** — `validateReadOnly()` must be applied to all generated queries, including deterministic ones
6. **No CGO** — pgvector Go client (`pgvector-go`) uses pure Go; embedding generation uses the existing `internal/ai` LLM client
7. **Interface in consumer** — `LLMClient`, `MetricStore`, `VectorStore` interfaces defined in `internal/ontology` package (consumer), not in the provider packages

---

## What Phase 4 Does NOT Build

- Impact analysis, root cause analysis, cost attribution — those are Phase 5 features
- The Cmd+K UI or chat panel — those are Phase 6
- MCP server tools — Phase 6
- Proactive insight scheduling — Phase 5
- Statistical anomaly detection baselines — Phase 5

---

## Interfaces This Phase Exports (Consumed by Phase 5+)

```go
// IntentClassifier classifies NL questions for routing.
type IntentClassifier interface {
    Classify(question string) QueryIntent
}

// QueryIntent holds classification result with type and extracted entities.
type QueryIntent struct {
    Type        QueryType   // graph | metric | hybrid
    Entities    []string    // extracted entity names
    TimeRange   *TimeRange  // extracted time window if any
    Confidence  float64     // classification confidence
}

// DeterministicCypherGenerator generates Cypher for structured queries.
type DeterministicCypherGenerator interface {
    Generate(ctx context.Context, intent QueryIntent, orgID uuid.UUID) (string, bool, error)
    // Returns (cypher, matched bool, error). matched=false means fall through to RAG.
}

// GraphRAGSynthesizer synthesizes answers for ambiguous queries.
type GraphRAGSynthesizer interface {
    Synthesize(ctx context.Context, question string, intent QueryIntent, orgID uuid.UUID) (*IntelligenceResult, error)
}

// MetricCatalog provides structured access to the metric catalog.
type MetricCatalog interface {
    Lookup(name string) (*MetricDefinition, bool)
    Search(query string) []MetricDefinition
    All() []MetricDefinition
    BuildSQL(metric *MetricDefinition, dims map[string]string, agg string, tr *TimeRange) (string, []any, error)
}

// IntelligenceResult is the unified response for any intelligence query.
type IntelligenceResult struct {
    Answer           string            // Human-readable answer
    Evidence         []EvidenceItem    // Graph nodes / metric rows grounding the answer
    CypherQuery      string            // Generated Cypher (if applicable)
    MetricQueries    []string          // SQL queries executed (if applicable)
    Nodes            []domain.GraphNode// Graph results
    MetricRows       []map[string]any  // Metric query results
    Confidence       float64
    QueryType        QueryType
    DurationMs       int64
    SuggestedActions []string          // Phase 5+ will populate
}
```

---

## Patterns to Follow

- Table-driven tests for ALL pattern-matching logic (deterministic generator has many cases)
- `t.Parallel()` on all unit tests
- Integration tests: `//go:build integration` tag
- Error wrapping: `fmt.Errorf("classifying intent: %w", err)`
- Interfaces defined in consumer package (ontology), not in ai/ or metric store
- Functional options for complex constructors if >3 params
- Context timeouts on ALL LLM calls (use 30s for non-streaming, 120s for streaming per concurrency.md)
- No global state — pass dependencies via constructors

---

## Migration Strategy for pgvector

pgvector is not installed. We need:
1. A migration enabling the extension: `CREATE EXTENSION IF NOT EXISTS vector;`
2. A table for ontology object embeddings: `ontology_embeddings(entity_id, entity_type, org_id, embedding vector(1536), text_content, updated_at)`
3. An IVFFlat index for approximate nearest-neighbor search
4. The Go client: `github.com/pgvector/pgvector-go`

The embedding dimension (1536) matches OpenAI `text-embedding-3-small` and `text-embedding-ada-002`. This is the standard for the existing AI provider setup.

---

## Dependency on Prior Phases

Phase 4 depends on Phase 1 (Ontology Core) and Phase 3 (Ontology API). Specifically:
- `AGEStore` with `ExecuteCypher` capability (Phase 1)
- `GraphStore` interface (Phase 1)
- `domain.NodeType`, `domain.EdgeType` (Phase 1)
- `internal/ai.ChatRequest/ChatResponse` (v0.1.0)

The `ExecuteCypher` method needs to be added to the `GraphStore` interface (currently only on `AGEStore` directly). This is a non-breaking addition.

---

*Context written: 2026-03-22*
*Phase owner: v07-04-graph-rag-core*
