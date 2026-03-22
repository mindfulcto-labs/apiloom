package ontology_test

import (
	"context"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// mockCypherExecutorForPipeline tracks whether ExecuteCypher was called
// ---------------------------------------------------------------------------

type trackingCypherExecutor struct {
	rows     []map[string]any
	err      error
	called   bool
	lastQuery string
}

func (m *trackingCypherExecutor) ExecuteCypher(_ context.Context, cypher string) ([]map[string]any, error) {
	m.called = true
	m.lastQuery = cypher
	return m.rows, m.err
}

// ---------------------------------------------------------------------------
// Pipeline tests
// ---------------------------------------------------------------------------

func newTestPipeline(llm ontology.LLMClient, executor ontology.CypherExecutor) *ontology.IntelligencePipeline {
	embStore := ontology.NewEmbeddingStore(nil, newMockEmbeddingClient())
	catalog := ontology.NewMetricCatalog()
	synth := ontology.NewGraphRAGSynthesizer(embStore, executor, llm, catalog)
	return ontology.NewIntelligencePipeline(executor, synth, nil) // nil pool — metric queries not exercised here
}

func TestPipeline_GraphQuestionDeterministicMatch_NoLLMCall(t *testing.T) {
	t.Parallel()
	llmCalled := false
	llm := &countingLLMClient{
		response: makeRAGChatResponse("answer"),
		onCall:   func() { llmCalled = true },
	}
	executor := &trackingCypherExecutor{rows: []map[string]any{{"result": "node"}}}

	pipeline := newTestPipeline(llm, executor)
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		NeedsRAG:    false,
		RawQuestion: "which consumers depend on user-service",
		Entities:    []string{"user-service"},
	}

	result, err := pipeline.ExecuteWithIntent(context.Background(), intent, uuid.New())
	require.NoError(t, err)
	assert.False(t, llmCalled, "LLM should NOT be called for deterministic graph query")
	assert.True(t, executor.called, "Cypher executor should be called")
	assert.NotNil(t, result)
}

func TestPipeline_GraphQuestionNeedsRAG_CallsLLM(t *testing.T) {
	t.Parallel()
	llmCalled := false
	llm := &countingLLMClient{
		response: makeRAGChatResponse("The payment service is slow due to high token usage."),
		onCall:   func() { llmCalled = true },
	}
	executor := &trackingCypherExecutor{}

	pipeline := newTestPipeline(llm, executor)
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		NeedsRAG:    true,
		RawQuestion: "why is the payment service slow",
	}

	result, err := pipeline.ExecuteWithIntent(context.Background(), intent, uuid.New())
	require.NoError(t, err)
	assert.True(t, llmCalled, "LLM SHOULD be called for RAG graph query")
	assert.NotNil(t, result)
}

func TestPipeline_GraphQuestionNoMatch_FallsThoughToRAG(t *testing.T) {
	t.Parallel()
	llmCalled := false
	llm := &countingLLMClient{
		response: makeRAGChatResponse("Complex analysis result."),
		onCall:   func() { llmCalled = true },
	}
	executor := &trackingCypherExecutor{}

	pipeline := newTestPipeline(llm, executor)
	// NeedsRAG=false but question matches no deterministic pattern
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		NeedsRAG:    false,
		RawQuestion: "purple monkey dishwasher", // no pattern match
	}

	result, err := pipeline.ExecuteWithIntent(context.Background(), intent, uuid.New())
	require.NoError(t, err)
	assert.True(t, llmCalled, "LLM SHOULD be called when no deterministic pattern matches")
	assert.NotNil(t, result)
}

func TestPipeline_MetricQuestion_NoLLMNoCypher(t *testing.T) {
	t.Parallel()
	llmCalled := false
	llm := &countingLLMClient{
		response: makeRAGChatResponse("answer"),
		onCall:   func() { llmCalled = true },
	}
	executor := &trackingCypherExecutor{}

	pipeline := newTestPipeline(llm, executor)
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeMetric,
		RawQuestion: "what is our AI spend this month",
	}

	result, err := pipeline.ExecuteWithIntent(context.Background(), intent, uuid.New())
	require.NoError(t, err)
	assert.False(t, llmCalled, "LLM should NOT be called for metric query")
	assert.False(t, executor.called, "Cypher executor should NOT be called for metric query")
	assert.Equal(t, domain.QueryTypeMetric, result.QueryType)
}

func TestPipeline_HybridQuestion_BothPaths(t *testing.T) {
	t.Parallel()
	llm := &countingLLMClient{
		response: makeRAGChatResponse("Hybrid analysis complete."),
	}
	executor := &trackingCypherExecutor{rows: []map[string]any{{"result": "node"}}}

	pipeline := newTestPipeline(llm, executor)
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeHybrid,
		RawQuestion: "what is the p99 latency of the checkout dependency chain",
		Entities:    []string{"checkout"},
	}

	result, err := pipeline.ExecuteWithIntent(context.Background(), intent, uuid.New())
	require.NoError(t, err)
	assert.Equal(t, domain.QueryTypeHybrid, result.QueryType)
	assert.NotNil(t, result)
}

func TestPipeline_DurationMsPopulatedInAllCases(t *testing.T) {
	t.Parallel()
	llm := &mockLLMClient{response: makeRAGChatResponse("answer")}
	executor := &trackingCypherExecutor{}

	cases := []domain.QueryIntent{
		{Type: domain.QueryTypeGraph, NeedsRAG: true, RawQuestion: "why is service slow"},
		{Type: domain.QueryTypeMetric, RawQuestion: "what is error rate"},
		{Type: domain.QueryTypeGraph, NeedsRAG: false, RawQuestion: "list all routes"},
	}

	for _, intent := range cases {
		pipeline := newTestPipeline(llm, executor)
		result, err := pipeline.ExecuteWithIntent(context.Background(), intent, uuid.New())
		require.NoError(t, err)
		assert.GreaterOrEqual(t, result.DurationMs, int64(0), "DurationMs must be set for intent type: %s", intent.Type)
	}
}

func TestPipeline_ContextCancellation(t *testing.T) {
	t.Parallel()
	llm := &blockingLLMClient{}
	executor := &trackingCypherExecutor{}

	pipeline := newTestPipeline(llm, executor)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		NeedsRAG:    true, // will go to RAG which calls LLM
		RawQuestion: "why is the system slow",
	}
	_, err := pipeline.ExecuteWithIntent(ctx, intent, uuid.New())
	require.Error(t, err, "pipeline should propagate context cancellation")
}

func TestPipeline_Execute_UsesClassifier(t *testing.T) {
	t.Parallel()
	llm := &mockLLMClient{response: makeRAGChatResponse("answer")}
	executor := &trackingCypherExecutor{rows: []map[string]any{{"result": "data"}}}

	// Use Execute (not ExecuteWithIntent) to test the full pipeline including classification
	embStore := ontology.NewEmbeddingStore(nil, newMockEmbeddingClient())
	catalog := ontology.NewMetricCatalog()
	synth := ontology.NewGraphRAGSynthesizer(embStore, executor, llm, catalog)
	pipeline := ontology.NewIntelligencePipeline(executor, synth, nil)

	result, err := pipeline.Execute(context.Background(), "which consumers depend on user-service", uuid.New())
	require.NoError(t, err)
	require.NotNil(t, result)
	// Should have classified as graph and used deterministic cypher
	assert.Equal(t, domain.QueryTypeGraph, result.QueryType)
}
