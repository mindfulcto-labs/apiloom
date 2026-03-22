package ontology_test

import (
	"context"
	"errors"
	"testing"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockEmbeddingClient implements ontology.EmbeddingClient for testing.
type mockEmbeddingClient struct {
	vec []float32
	err error
}

func (m *mockEmbeddingClient) Embed(_ context.Context, _ string) ([]float32, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.vec != nil {
		return m.vec, nil
	}
	// Default: return a 1536-dimension zero vector
	v := make([]float32, 1536)
	for i := range v {
		v[i] = 0.1
	}
	return v, nil
}

func newMockEmbeddingClient() *mockEmbeddingClient {
	return &mockEmbeddingClient{}
}

func TestEmbeddingStore_UpsertEmbeddingCallsLLM(t *testing.T) {
	t.Parallel()
	client := newMockEmbeddingClient()
	store := ontology.NewEmbeddingStore(nil, client) // nil pool — we test LLM call only

	entityID := uuid.New()
	orgID := uuid.New()

	// With nil pool, UpsertEmbedding should fail at the DB step (not LLM step)
	// This confirms the LLM was called (otherwise we'd get a different error)
	err := store.UpsertEmbedding(context.Background(), entityID, domain.NodeTypeRoute, orgID, "test route")
	// We expect an error because pool is nil, but NOT an embedding client error
	require.Error(t, err)
	assert.NotContains(t, err.Error(), "provider", "error should be from DB step, not from embedding client")
	assert.Contains(t, err.Error(), "database pool")
}

func TestEmbeddingStore_UpsertEmbeddingZeroLengthVectorReturnsError(t *testing.T) {
	t.Parallel()
	client := &mockEmbeddingClient{vec: []float32{}} // empty vector
	store := ontology.NewEmbeddingStore(nil, client)

	err := store.UpsertEmbedding(context.Background(), uuid.New(), domain.NodeTypeRoute, uuid.New(), "test")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "embedding")
}

func TestEmbeddingStore_UpsertEmbeddingLLMError(t *testing.T) {
	t.Parallel()
	client := &mockEmbeddingClient{err: errors.New("embedding provider unavailable")}
	store := ontology.NewEmbeddingStore(nil, client)

	err := store.UpsertEmbedding(context.Background(), uuid.New(), domain.NodeTypeRoute, uuid.New(), "test")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "embedding provider unavailable")
}

func TestEmbeddingStore_SemanticSearchEmptyOrgIDReturnsError(t *testing.T) {
	t.Parallel()
	client := newMockEmbeddingClient()
	store := ontology.NewEmbeddingStore(nil, client)

	_, err := store.SemanticSearch(context.Background(), "test query", uuid.Nil, 5)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "org")
}

func TestEmbeddingStore_SemanticSearchLLMError(t *testing.T) {
	t.Parallel()
	client := &mockEmbeddingClient{err: errors.New("rate limited")}
	store := ontology.NewEmbeddingStore(nil, client)

	_, err := store.SemanticSearch(context.Background(), "test query", uuid.New(), 5)
	require.Error(t, err)
}

func TestEmbeddingStore_GenerateEmbeddingCallsClientWithText(t *testing.T) {
	t.Parallel()
	var capturedText string
	client := &captureEmbeddingClient{
		capture: func(text string) { capturedText = text },
	}
	store := ontology.NewEmbeddingStore(nil, client)

	// UpsertEmbedding should call Embed with the text_content
	_ = store.UpsertEmbedding(context.Background(), uuid.New(), domain.NodeTypeRoute, uuid.New(), "payment route handler")
	assert.Equal(t, "payment route handler", capturedText)
}

// captureEmbeddingClient captures the text passed to Embed.
type captureEmbeddingClient struct {
	capture func(text string)
}

func (c *captureEmbeddingClient) Embed(_ context.Context, text string) ([]float32, error) {
	c.capture(text)
	v := make([]float32, 1536)
	return v, nil
}

func TestEmbeddingStore_NewEmbeddingStoreCreates(t *testing.T) {
	t.Parallel()
	client := newMockEmbeddingClient()
	store := ontology.NewEmbeddingStore(nil, client)
	require.NotNil(t, store)
}
