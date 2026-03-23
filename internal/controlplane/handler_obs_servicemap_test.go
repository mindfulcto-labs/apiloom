package controlplane

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/obs"
)

// -- mock ---------------------------------------------------------------

type mockServiceMapQuerier struct {
	data *obs.ServiceMapData
	err  error
}

func (m *mockServiceMapQuerier) BuildServiceMap(_ context.Context, _ uuid.UUID) (*obs.ServiceMapData, error) {
	return m.data, m.err
}

// -- tests --------------------------------------------------------------

func TestObsServiceMap_Empty(t *testing.T) {
	t.Parallel()

	querier := &mockServiceMapQuerier{
		data: &obs.ServiceMapData{
			Nodes: []obs.ServiceMapNode{},
			Edges: []obs.ServiceMapEdge{},
		},
	}

	h := NewObsServiceMapHandler(querier)
	mux := http.NewServeMux()
	RegisterObsServiceMapRoutes(mux, h)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/service-map", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp obs.ServiceMapData
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.NotNil(t, resp.Nodes)
	assert.NotNil(t, resp.Edges)
	assert.Len(t, resp.Nodes, 0)
	assert.Len(t, resp.Edges, 0)
}

func TestObsServiceMap_WithRoutes(t *testing.T) {
	t.Parallel()

	querier := &mockServiceMapQuerier{
		data: &obs.ServiceMapData{
			Nodes: []obs.ServiceMapNode{
				{ID: "route-1", Label: "GET /users", Type: "route", HealthScore: 100, RPS: 12.5, ErrorRate: 0},
				{ID: "consumer-1", Label: "mobile-app", Type: "consumer", HealthScore: 98, RPS: 8, ErrorRate: 0.02},
			},
			Edges: []obs.ServiceMapEdge{
				{Source: "consumer-1", Target: "route-1", ThroughputRPS: 8, AvgLatencyMs: 45, ErrorRate: 0.02},
			},
		},
	}

	h := NewObsServiceMapHandler(querier)
	mux := http.NewServeMux()
	RegisterObsServiceMapRoutes(mux, h)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/service-map", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp obs.ServiceMapData
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Len(t, resp.Nodes, 2)
	assert.Len(t, resp.Edges, 1)
	assert.Equal(t, "route-1", resp.Nodes[0].ID)
	assert.Equal(t, float64(100), resp.Nodes[0].HealthScore)
}

func TestObsServiceMap_HealthScoreComputation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		total       int64
		errors      int64
		wantHealth  float64
	}{
		{name: "perfect", total: 100, errors: 0, wantHealth: 100},
		{name: "half errors", total: 100, errors: 50, wantHealth: 50},
		{name: "all errors", total: 100, errors: 100, wantHealth: 0},
		{name: "zero total", total: 0, errors: 0, wantHealth: 100}, // no traffic = assume healthy
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := computeHealthScore(tt.total, tt.errors)
			assert.Equal(t, tt.wantHealth, got)
		})
	}
}
