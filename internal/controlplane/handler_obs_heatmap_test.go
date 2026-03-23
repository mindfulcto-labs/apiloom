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

type mockHeatmapQuerier struct {
	data *obs.HeatmapData
	err  error
}

func (m *mockHeatmapQuerier) QueryHeatmap(_ context.Context, _ uuid.UUID, _ string) (*obs.HeatmapData, error) {
	return m.data, m.err
}

// -- tests --------------------------------------------------------------

func TestObsHeatmap_OK(t *testing.T) {
	t.Parallel()

	querier := &mockHeatmapQuerier{
		data: &obs.HeatmapData{
			Cells: []obs.HeatmapCell{
				{Time: "2026-01-01T00:00:00Z", Route: "GET /api/v1/users", P50Ms: 10, P95Ms: 50, P99Ms: 100, RequestCount: 42},
			},
			Routes:      []string{"GET /api/v1/users"},
			TimeBuckets: []string{"2026-01-01T00:00:00Z"},
		},
	}

	h := NewObsHeatmapHandler(querier)
	mux := http.NewServeMux()
	RegisterObsHeatmapRoutes(mux, h)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/metrics/heatmap?window=1h", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp obs.HeatmapData
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Len(t, resp.Cells, 1)
	assert.Equal(t, "GET /api/v1/users", resp.Cells[0].Route)
	assert.Len(t, resp.Routes, 1)
	assert.Len(t, resp.TimeBuckets, 1)
}

func TestObsHeatmap_Empty(t *testing.T) {
	t.Parallel()

	querier := &mockHeatmapQuerier{
		data: &obs.HeatmapData{
			Cells:       []obs.HeatmapCell{},
			Routes:      []string{},
			TimeBuckets: []string{},
		},
	}

	h := NewObsHeatmapHandler(querier)
	mux := http.NewServeMux()
	RegisterObsHeatmapRoutes(mux, h)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/metrics/heatmap?window=5m", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp obs.HeatmapData
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.NotNil(t, resp.Cells)
	assert.NotNil(t, resp.Routes)
	assert.NotNil(t, resp.TimeBuckets)
}

func TestObsHeatmap_InvalidWindow(t *testing.T) {
	t.Parallel()

	querier := &mockHeatmapQuerier{}
	h := NewObsHeatmapHandler(querier)
	mux := http.NewServeMux()
	RegisterObsHeatmapRoutes(mux, h)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/metrics/heatmap?window=invalid", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestObsHeatmap_MissingWindow_Defaults(t *testing.T) {
	t.Parallel()

	querier := &mockHeatmapQuerier{
		data: &obs.HeatmapData{
			Cells:       []obs.HeatmapCell{},
			Routes:      []string{},
			TimeBuckets: []string{},
		},
	}

	h := NewObsHeatmapHandler(querier)
	mux := http.NewServeMux()
	RegisterObsHeatmapRoutes(mux, h)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/metrics/heatmap", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	// default window is 1h — should succeed
	assert.Equal(t, http.StatusOK, w.Code)
}
