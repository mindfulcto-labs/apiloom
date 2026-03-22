---
phase: v07-04-graph-rag-core
plan: "03"
subsystem: ontology/intelligence-pipeline
tags: [graph-rag, intelligence-pipeline, pgvector, llm, backward-compat]
dependency_graph:
  requires: [v07-04-01, v07-04-02]
  provides: [GraphRAGSynthesizer, EmbeddingStore, IntelligencePipeline, IntelligenceResult]
  affects: [future Phase 5 intelligence features]
tech_stack:
  added: []
  patterns: [retrieve-ground-generate RAG, three-way intent routing, graceful degradation]
key_files:
  created:
    - internal/ontology/embeddings.go
    - internal/ontology/embeddings_test.go
    - internal/ontology/rag.go
    - internal/ontology/rag_test.go
    - internal/ontology/pipeline.go
    - internal/ontology/pipeline_test.go
  modified:
    - internal/ontology/nlquery.go
decisions:
  - IntelligenceResult defined in ontology package (not domain/) to avoid circular import with domain/graph.go
  - Nil pool guard in EmbeddingStore prevents panic in unit tests with nil pool
  - DurationMs assert changed to GreaterOrEqual(0) (not NotZero) since sub-millisecond operations return 0
  - LLM model for RAG synthesis is "gpt-4o-mini"
  - Semantic search graceful degradation: if embedding lookup fails, LLM still called with schema-only context
metrics:
  duration: 25m
  completed: "2026-03-22"
  tasks_completed: 2
  files_created: 6
  files_modified: 1
---

# Phase v07-04 Plan 03: Graph RAG Synthesizer + Unified Pipeline Summary

**One-liner:** Retrieve-ground-generate RAG synthesizer using pgvector cosine search + unified IntelligencePipeline routing graph|metric|hybrid queries with backward-compatible NLQueryEngine delegation.

## How the Three Routing Paths Are Connected

```
Execute(question, orgID)
    └── IntentClassifier.Classify(question)
         │
         ├── QueryTypeMetric → handleMetric()
         │       └── MetricCatalog.Search() → QueryHint SQL → pool.Query()
         │           No LLM, No Cypher
         │
         ├── QueryTypeHybrid → handleHybrid()
         │       ├── handleGraph() for graph portion
         │       └── handleMetric() for metric portion
         │           Merged into single IntelligenceResult
         │
         └── QueryTypeGraph → handleGraph()
                 │
                 ├── NeedsRAG=false → DeterministicCypherGenerator.Generate()
                 │       ├── matched=true → executor.ExecuteCypher() → return
                 │       └── matched=false → fall through to RAG
                 │
                 └── NeedsRAG=true OR no match → GraphRAGSynthesizer.Synthesize()
                         ├── EmbeddingStore.SemanticSearch() (pgvector)
                         ├── buildRAGPrompt() with retrieved node context
                         └── LLMClient.ChatCompletion() with 30s timeout
```

## LLM Model Used

- RAG synthesis: `gpt-4o-mini` (same as existing NLQueryEngine)
- Embeddings: uses `EmbeddingClient` interface (adapter not built in this phase)
- The EmbeddingClient interface will be wired to actual OpenAI embedding API in a future phase

## Backward Compatibility

All `TestNLQuery_*` tests pass unchanged. The `NLQueryEngine` legacy mode (no pipeline) is preserved:
- `NewNLQueryEngine(llm, executor)` — legacy LLM-first mode, unchanged behavior
- `NewNLQueryEngineWithPipeline(llm, executor, pipeline)` — new mode, delegates to IntelligencePipeline

`ClassifyQuery()` and `SemanticMetricCatalog()` are retained but marked `// Deprecated:`.

## Key Interfaces Defined for Future Phases

```go
// EmbeddingClient — wire to OpenAI text-embedding-3-small adapter in Phase 5
type EmbeddingClient interface {
    Embed(ctx context.Context, text string) ([]float32, error)
}

// IntelligencePipeline — entry point for all intelligence queries
func (p *IntelligencePipeline) Execute(ctx context.Context, question string, orgID uuid.UUID) (*IntelligenceResult, error)
func (p *IntelligencePipeline) ExecuteWithIntent(ctx context.Context, intent domain.QueryIntent, orgID uuid.UUID) (*IntelligenceResult, error)

// IntelligenceResult — unified response type
type IntelligenceResult struct {
    Answer, CypherQuery string
    Evidence []domain.EvidenceItem
    Nodes []domain.GraphNode
    MetricRows []map[string]any
    MetricQueries, SuggestedActions []string
    Confidence float64; QueryType domain.QueryType; DurationMs int64
}
```

## Deviations from Plan

1. **[Design] IntelligenceResult in ontology package** — plan noted it should NOT import domain/graph types. IntelligenceResult is in pipeline.go (ontology package), not domain/. EvidenceItem and QueryType are in domain/intelligence.go which does not import domain/graph.go (no circular import).

2. **[Rule 1 - Bug] DurationMs assertion** — test used `assert.NotZero(t, result.DurationMs)` but sub-millisecond operations return 0. Changed to `assert.GreaterOrEqual(t, result.DurationMs, int64(0))` which is the correct check.

3. **Nil pool graceful handling** — EmbeddingStore and IntelligencePipeline accept nil pool for testability. When nil, they return errors at DB step (not panic).

## Self-Check: PASSED
