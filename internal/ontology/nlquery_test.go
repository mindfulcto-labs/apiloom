package ontology_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/flexgateway/flexgateway/internal/ai"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockLLMClient implements ontology.LLMClient for testing.
type mockLLMClient struct {
	response *ai.ChatResponse
	err      error
}

func (m *mockLLMClient) ChatCompletion(ctx context.Context, req *ai.ChatRequest) (*ai.ChatResponse, error) {
	return m.response, m.err
}

// mockCypherExecutor implements ontology.CypherExecutor for testing.
type mockCypherExecutor struct {
	rows []map[string]any
	err  error
}

func (m *mockCypherExecutor) ExecuteCypher(ctx context.Context, cypher string) ([]map[string]any, error) {
	return m.rows, m.err
}

func llmResponseWithCypher(cypher, answer string, confidence float64) *ai.ChatResponse {
	payload := map[string]any{
		"cypher":     cypher,
		"answer":     answer,
		"confidence": confidence,
	}
	b, _ := json.Marshal(payload)
	return &ai.ChatResponse{
		ID:    "test-id",
		Model: "test-model",
		Choices: []ai.Choice{
			{
				Index: 0,
				Message: ai.ChatMessage{
					Role:    "assistant",
					Content: string(b),
				},
				FinishReason: "stop",
			},
		},
	}
}

func TestNLQuery_ConsumersDependOnService(t *testing.T) {
	orgID := uuid.New()
	consumerID := uuid.New()

	llm := &mockLLMClient{
		response: llmResponseWithCypher(
			"MATCH (c:Consumer)-[:subscribes_to|depends_on*]->(s:Service {name: 'user-service'}) RETURN c",
			"1 consumer depends on user-service: acme-corp",
			0.85,
		),
	}
	executor := &mockCypherExecutor{
		rows: []map[string]any{
			{"id": consumerID.String(), "type": "Consumer", "name": "acme-corp"},
		},
	}

	engine := ontology.NewNLQueryEngine(llm, executor)
	result, err := engine.ExecuteNLQuery(context.Background(), "which consumers depend on user-service", orgID)
	require.NoError(t, err)
	assert.NotEmpty(t, result.Answer)
	assert.NotEmpty(t, result.CypherQuery)
	assert.Equal(t, 0.85, result.Confidence)
	assert.Len(t, result.Nodes, 1)
	assert.Equal(t, "acme-corp", result.Nodes[0]["name"])
}

func TestNLQuery_CountQuery(t *testing.T) {
	orgID := uuid.New()

	llm := &mockLLMClient{
		response: llmResponseWithCypher(
			"MATCH (r:Route) RETURN COUNT(r) as count",
			"There are 42 routes.",
			0.95,
		),
	}
	executor := &mockCypherExecutor{
		rows: []map[string]any{
			{"count": float64(42)},
		},
	}

	engine := ontology.NewNLQueryEngine(llm, executor)
	result, err := engine.ExecuteNLQuery(context.Background(), "how many routes are there", orgID)
	require.NoError(t, err)
	assert.Contains(t, result.Answer, "42")
	assert.Contains(t, result.CypherQuery, "COUNT")
}

func TestNLQuery_EmptyQuestion(t *testing.T) {
	engine := ontology.NewNLQueryEngine(&mockLLMClient{}, &mockCypherExecutor{})
	_, err := engine.ExecuteNLQuery(context.Background(), "", uuid.New())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "empty question")
}

func TestNLQuery_WhitespaceQuestion(t *testing.T) {
	engine := ontology.NewNLQueryEngine(&mockLLMClient{}, &mockCypherExecutor{})
	_, err := engine.ExecuteNLQuery(context.Background(), "   \t\n  ", uuid.New())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "empty question")
}

func TestNLQuery_RejectsWriteOperations(t *testing.T) {
	orgID := uuid.New()

	tests := []struct {
		name   string
		cypher string
	}{
		{"CREATE", "CREATE (n:Service {name: 'hack'}) RETURN n"},
		{"DELETE", "MATCH (n:Service) DELETE n"},
		{"SET", "MATCH (n:Service) SET n.name = 'hack' RETURN n"},
		{"MERGE", "MERGE (n:Service {name: 'hack'}) RETURN n"},
		{"REMOVE", "MATCH (n:Service) REMOVE n.name RETURN n"},
		{"DROP", "DROP GRAPH flexgateway_ontology"},
		{"case insensitive CREATE", "match (n) create (m) return m"},
		{"DETACH DELETE", "MATCH (n) DETACH DELETE n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			llm := &mockLLMClient{
				response: llmResponseWithCypher(tt.cypher, "hacked", 0.9),
			}
			engine := ontology.NewNLQueryEngine(llm, &mockCypherExecutor{})
			_, err := engine.ExecuteNLQuery(context.Background(), "do something bad", orgID)
			require.Error(t, err)
			assert.Contains(t, err.Error(), "write operation")
		})
	}
}

func TestNLQuery_LLMError(t *testing.T) {
	orgID := uuid.New()

	llm := &mockLLMClient{
		err: errors.New("LLM provider unavailable"),
	}
	engine := ontology.NewNLQueryEngine(llm, &mockCypherExecutor{})
	_, err := engine.ExecuteNLQuery(context.Background(), "what services exist", orgID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "LLM")
}

func TestNLQuery_InvalidLLMResponse(t *testing.T) {
	orgID := uuid.New()

	llm := &mockLLMClient{
		response: &ai.ChatResponse{
			Choices: []ai.Choice{
				{
					Message: ai.ChatMessage{
						Role:    "assistant",
						Content: "this is not valid JSON",
					},
				},
			},
		},
	}
	engine := ontology.NewNLQueryEngine(llm, &mockCypherExecutor{})
	_, err := engine.ExecuteNLQuery(context.Background(), "what services exist", orgID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parsing LLM response")
}

func TestNLQuery_CypherExecutionError(t *testing.T) {
	orgID := uuid.New()

	llm := &mockLLMClient{
		response: llmResponseWithCypher(
			"MATCH (s:Service) RETURN s",
			"Services found",
			0.8,
		),
	}
	executor := &mockCypherExecutor{
		err: errors.New("cypher syntax error"),
	}

	engine := ontology.NewNLQueryEngine(llm, executor)
	_, err := engine.ExecuteNLQuery(context.Background(), "what services exist", orgID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "executing cypher")
}

func TestNLQuery_EmptyLLMChoices(t *testing.T) {
	orgID := uuid.New()

	llm := &mockLLMClient{
		response: &ai.ChatResponse{
			Choices: []ai.Choice{},
		},
	}
	engine := ontology.NewNLQueryEngine(llm, &mockCypherExecutor{})
	_, err := engine.ExecuteNLQuery(context.Background(), "what services exist", orgID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no response")
}

func TestNLQuery_MetricCatalog(t *testing.T) {
	// Verify the semantic metric catalog is populated for LLM context.
	catalog := ontology.SemanticMetricCatalog()
	require.NotEmpty(t, catalog)

	// Should contain key metric categories.
	assert.Contains(t, catalog, "cost")
	assert.Contains(t, catalog, "latency")
}

func TestNLQuery_QueryClassifier(t *testing.T) {
	tests := []struct {
		question string
		wantType ontology.QueryType
	}{
		{"which consumers depend on user-service", ontology.QueryTypeCypher},
		{"how many routes are there", ontology.QueryTypeCypher},
		{"show me the dependency graph for payment-api", ontology.QueryTypeCypher},
		{"what is the cost of running the payment chain", ontology.QueryTypeCypher},
		{"why is the payment service slow today", ontology.QueryTypeRAG},
		{"explain the architecture of our API ecosystem", ontology.QueryTypeRAG},
		{"what should we do about the latency spike", ontology.QueryTypeRAG},
		{"summarize the health of our platform", ontology.QueryTypeRAG},
	}

	for _, tt := range tests {
		t.Run(tt.question, func(t *testing.T) {
			got := ontology.ClassifyQuery(tt.question)
			assert.Equal(t, tt.wantType, got, "question: %s", tt.question)
		})
	}
}
