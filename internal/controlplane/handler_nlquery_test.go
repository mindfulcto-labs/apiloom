package controlplane_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/flexgateway/flexgateway/internal/controlplane"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockNLQueryService implements controlplane.NLQueryService for testing.
type mockNLQueryService struct {
	result *ontology.NLQueryResult
	err    error
}

func (m *mockNLQueryService) ExecuteNLQuery(_ context.Context, _ string, _ uuid.UUID) (*ontology.NLQueryResult, error) {
	return m.result, m.err
}

func newNLQueryRouter(svc controlplane.NLQueryService) *chi.Mux {
	r := chi.NewRouter()
	r.Use(controlplane.OrgContextMiddleware)
	controlplane.RegisterNLQueryRoutes(r, svc)
	return r
}

func TestNLQueryHandler_Success(t *testing.T) {
	consumerID := uuid.New()
	svc := &mockNLQueryService{
		result: &ontology.NLQueryResult{
			Answer:      "3 consumers depend on user-service",
			CypherQuery: "MATCH (c:Consumer)-[:depends_on]->(s:Service {name: 'user-service'}) RETURN c",
			Nodes: []map[string]any{
				{"id": consumerID.String(), "type": "Consumer", "name": "acme-corp"},
			},
			Confidence: 0.85,
			QueryType:  ontology.QueryTypeCypher,
		},
	}

	r := newNLQueryRouter(svc)
	body := `{"question": "which consumers depend on user-service"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/graph/query", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Organization-ID", uuid.New().String())
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "3 consumers depend on user-service", resp["answer"])
	assert.NotEmpty(t, resp["cypher"])
	assert.Equal(t, 0.85, resp["confidence"])
	assert.Equal(t, "cypher", resp["query_type"])
}

func TestNLQueryHandler_EmptyQuestion(t *testing.T) {
	svc := &mockNLQueryService{}
	r := newNLQueryRouter(svc)

	body := `{"question": ""}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/graph/query", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Organization-ID", uuid.New().String())
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestNLQueryHandler_MissingOrg(t *testing.T) {
	svc := &mockNLQueryService{}
	r := newNLQueryRouter(svc)

	body := `{"question": "test query"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/graph/query", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	// No X-Organization-ID header.
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestNLQueryHandler_InvalidJSON(t *testing.T) {
	svc := &mockNLQueryService{}
	r := newNLQueryRouter(svc)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/graph/query", bytes.NewBufferString("not json"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Organization-ID", uuid.New().String())
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestNLQueryHandler_ServiceError(t *testing.T) {
	svc := &mockNLQueryService{
		err: assert.AnError,
	}
	r := newNLQueryRouter(svc)

	body := `{"question": "what services exist"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/graph/query", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Organization-ID", uuid.New().String())
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestNLQueryHandler_RateLimit(t *testing.T) {
	svc := &mockNLQueryService{
		result: &ontology.NLQueryResult{
			Answer:      "result",
			CypherQuery: "MATCH (n) RETURN n",
			Nodes:       []map[string]any{},
			Confidence:  0.9,
			QueryType:   ontology.QueryTypeCypher,
		},
	}

	r := newNLQueryRouter(svc)
	orgID := uuid.New().String()

	// Send 11 requests (limit is 10 per minute).
	var lastStatus int
	for i := 0; i < 11; i++ {
		body := `{"question": "test"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/graph/query", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Organization-ID", orgID)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		lastStatus = w.Code
	}

	// The 11th request should be rate limited.
	assert.Equal(t, http.StatusTooManyRequests, lastStatus)
}
