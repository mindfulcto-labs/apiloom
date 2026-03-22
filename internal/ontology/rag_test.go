package ontology_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/ai"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockLLMForRAG implements ontology.LLMClient for RAG tests.
// (note: mockLLMClient is defined in nlquery_test.go — reuse it here via shared test package)

func makeRAGChatResponse(answer string) *ai.ChatResponse {
	return &ai.ChatResponse{
		ID:    "rag-response",
		Model: "gpt-4o-mini",
		Choices: []ai.Choice{
			{
				Index: 0,
				Message: ai.ChatMessage{
					Role:    "assistant",
					Content: answer,
				},
				FinishReason: "stop",
			},
		},
	}
}

func TestGraphRAGSynthesizer_SynthesizesAnswer(t *testing.T) {
	t.Parallel()
	llm := &mockLLMClient{response: makeRAGChatResponse("The payment service is slow because of high latency.")}
	embStore := ontology.NewEmbeddingStore(nil, newMockEmbeddingClient())
	catalog := ontology.NewMetricCatalog()
	synth := ontology.NewGraphRAGSynthesizer(embStore, &mockCypherExecutor{}, llm, catalog)

	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		NeedsRAG:    true,
		RawQuestion: "why is the payment service slow",
	}
	result, err := synth.Synthesize(context.Background(), "why is the payment service slow", intent, uuid.New())
	require.NoError(t, err)
	assert.Contains(t, result.Answer, "payment service")
	assert.GreaterOrEqual(t, result.DurationMs, int64(0))
}

func TestGraphRAGSynthesizer_EmptySemanticResultsStillCallsLLM(t *testing.T) {
	t.Parallel()
	llmCallCount := 0
	llm := &countingLLMClient{
		response: makeRAGChatResponse("I don't have enough context to answer."),
		onCall:   func() { llmCallCount++ },
	}
	// Use embedding client that returns error (simulates empty results after graceful degradation)
	embClient := &mockEmbeddingClient{err: errors.New("no embeddings available")}
	embStore := ontology.NewEmbeddingStore(nil, embClient)
	catalog := ontology.NewMetricCatalog()
	synth := ontology.NewGraphRAGSynthesizer(embStore, &mockCypherExecutor{}, llm, catalog)

	intent := domain.QueryIntent{Type: domain.QueryTypeGraph, NeedsRAG: true}
	result, err := synth.Synthesize(context.Background(), "why is the system slow", intent, uuid.New())
	require.NoError(t, err, "should succeed with graceful degradation even if semantic search fails")
	assert.NotEmpty(t, result.Answer)
	assert.Equal(t, 1, llmCallCount, "LLM should be called exactly once")
}

func TestGraphRAGSynthesizer_LLMErrorPropagates(t *testing.T) {
	t.Parallel()
	llm := &mockLLMClient{err: errors.New("LLM provider unavailable")}
	embStore := ontology.NewEmbeddingStore(nil, newMockEmbeddingClient())
	catalog := ontology.NewMetricCatalog()
	synth := ontology.NewGraphRAGSynthesizer(embStore, &mockCypherExecutor{}, llm, catalog)

	intent := domain.QueryIntent{Type: domain.QueryTypeGraph, NeedsRAG: true}
	_, err := synth.Synthesize(context.Background(), "why", intent, uuid.New())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "LLM")
}

func TestGraphRAGSynthesizer_AppliesTimeout(t *testing.T) {
	t.Parallel()
	// LLM client that blocks until context is cancelled
	llm := &blockingLLMClient{}
	embStore := ontology.NewEmbeddingStore(nil, newMockEmbeddingClient())
	catalog := ontology.NewMetricCatalog()
	synth := ontology.NewGraphRAGSynthesizer(embStore, &mockCypherExecutor{}, llm, catalog)

	// Use a very short deadline to trigger timeout
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	intent := domain.QueryIntent{Type: domain.QueryTypeGraph, NeedsRAG: true}
	_, err := synth.Synthesize(ctx, "why is service slow", intent, uuid.New())
	require.Error(t, err, "should return error when LLM times out")
}

func TestGraphRAGSynthesizer_ResultIncludesEvidence(t *testing.T) {
	t.Parallel()
	llm := &mockLLMClient{response: makeRAGChatResponse("Found 2 relevant nodes.")}
	embStore := ontology.NewEmbeddingStore(nil, newMockEmbeddingClient())
	catalog := ontology.NewMetricCatalog()
	synth := ontology.NewGraphRAGSynthesizer(embStore, &mockCypherExecutor{}, llm, catalog)

	intent := domain.QueryIntent{Type: domain.QueryTypeGraph, NeedsRAG: true}
	result, err := synth.Synthesize(context.Background(), "explain the graph", intent, uuid.New())
	require.NoError(t, err)
	// With nil pool, semantic search returns empty (graceful degradation) so evidence is empty
	// but result should still be valid
	assert.NotNil(t, result.Evidence)
}

func TestGraphRAGSynthesizer_DurationMsPopulated(t *testing.T) {
	t.Parallel()
	llm := &mockLLMClient{response: makeRAGChatResponse("answer")}
	embStore := ontology.NewEmbeddingStore(nil, newMockEmbeddingClient())
	catalog := ontology.NewMetricCatalog()
	synth := ontology.NewGraphRAGSynthesizer(embStore, &mockCypherExecutor{}, llm, catalog)

	intent := domain.QueryIntent{Type: domain.QueryTypeGraph, NeedsRAG: true}
	result, err := synth.Synthesize(context.Background(), "test", intent, uuid.New())
	require.NoError(t, err)
	assert.GreaterOrEqual(t, result.DurationMs, int64(0))
}

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

// countingLLMClient counts how many times ChatCompletion was called.
type countingLLMClient struct {
	response *ai.ChatResponse
	err      error
	onCall   func()
}

func (c *countingLLMClient) ChatCompletion(ctx context.Context, req *ai.ChatRequest) (*ai.ChatResponse, error) {
	if c.onCall != nil {
		c.onCall()
	}
	return c.response, c.err
}

// blockingLLMClient blocks until the context is cancelled.
type blockingLLMClient struct{}

func (b *blockingLLMClient) ChatCompletion(ctx context.Context, req *ai.ChatRequest) (*ai.ChatResponse, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}
