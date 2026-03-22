package controlplane_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/flexgateway/flexgateway/internal/controlplane"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockGraphQueryService implements controlplane.GraphQueryService for testing.
type mockGraphQueryService struct {
	depResult     *ontology.GraphResponse
	depErr        error
	impactResult  []ontology.ImpactItem
	impactErr     error
	driftResult   []ontology.DriftItem
	driftErr      error
	shadowResult  []ontology.ShadowAPI
	shadowErr     error
}

func (m *mockGraphQueryService) DependencyGraph(_ context.Context, _ uuid.UUID, _ int) (*ontology.GraphResponse, error) {
	return m.depResult, m.depErr
}

func (m *mockGraphQueryService) ImpactAnalysis(_ context.Context, _ uuid.UUID) ([]ontology.ImpactItem, error) {
	return m.impactResult, m.impactErr
}

func (m *mockGraphQueryService) DetectDrift(_ context.Context) ([]ontology.DriftItem, error) {
	return m.driftResult, m.driftErr
}

func (m *mockGraphQueryService) DiscoverShadowAPIs(_ context.Context) ([]ontology.ShadowAPI, error) {
	return m.shadowResult, m.shadowErr
}

func newTestRouter(svc controlplane.GraphQueryService) *chi.Mux {
	r := chi.NewRouter()
	r.Use(controlplane.OrgContextMiddleware)
	controlplane.RegisterGraphRoutes(r, svc)
	return r
}

func makeOrgHeader() string {
	return uuid.New().String()
}

func TestGraphHandler_Dependencies_Success(t *testing.T) {
	nodeID := uuid.New()
	svc := &mockGraphQueryService{
		depResult: &ontology.GraphResponse{
			Nodes: []ontology.GraphNodeResponse{
				{ID: nodeID, Type: "Service", Label: "user-service", Metadata: json.RawMessage(`{}`)},
			},
			Edges: []ontology.GraphEdgeResponse{},
		},
	}

	r := newTestRouter(svc)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/graph/dependencies/"+nodeID.String(), nil)
	req.Header.Set("X-Organization-ID", makeOrgHeader())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp ontology.GraphResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Len(t, resp.Nodes, 1)
}

func TestGraphHandler_Dependencies_DepthParam(t *testing.T) {
	svc := &mockGraphQueryService{
		depResult: &ontology.GraphResponse{
			Nodes: []ontology.GraphNodeResponse{},
			Edges: []ontology.GraphEdgeResponse{},
		},
	}

	r := newTestRouter(svc)
	nodeID := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/graph/dependencies/"+nodeID.String()+"?depth=2", nil)
	req.Header.Set("X-Organization-ID", makeOrgHeader())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestGraphHandler_Dependencies_InvalidNodeID(t *testing.T) {
	svc := &mockGraphQueryService{}
	r := newTestRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/graph/dependencies/not-a-uuid", nil)
	req.Header.Set("X-Organization-ID", makeOrgHeader())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGraphHandler_Dependencies_NotFound(t *testing.T) {
	svc := &mockGraphQueryService{
		depErr: domain.ErrNotFound,
	}

	r := newTestRouter(svc)
	nodeID := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/graph/dependencies/"+nodeID.String(), nil)
	req.Header.Set("X-Organization-ID", makeOrgHeader())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestGraphHandler_Impact_Success(t *testing.T) {
	nodeID := uuid.New()
	svc := &mockGraphQueryService{
		impactResult: []ontology.ImpactItem{
			{NodeID: uuid.New(), NodeType: "Service", Label: "downstream-svc", ImpactScore: 0.5, Depth: 1},
		},
	}

	r := newTestRouter(svc)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/graph/impact/"+nodeID.String(), nil)
	req.Header.Set("X-Organization-ID", makeOrgHeader())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp struct {
		Items []ontology.ImpactItem `json:"items"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Len(t, resp.Items, 1)
	assert.Equal(t, 0.5, resp.Items[0].ImpactScore)
}

func TestGraphHandler_Impact_NoDependents(t *testing.T) {
	svc := &mockGraphQueryService{
		impactResult: []ontology.ImpactItem{},
	}

	r := newTestRouter(svc)
	nodeID := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/graph/impact/"+nodeID.String(), nil)
	req.Header.Set("X-Organization-ID", makeOrgHeader())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp struct {
		Items []ontology.ImpactItem `json:"items"`
	}
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Empty(t, resp.Items)
}

func TestGraphHandler_NoOrgHeader(t *testing.T) {
	svc := &mockGraphQueryService{}
	r := newTestRouter(svc)

	nodeID := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/graph/dependencies/"+nodeID.String(), nil)
	// No X-Organization-ID header.
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
