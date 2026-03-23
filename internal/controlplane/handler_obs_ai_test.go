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

type mockAIMetricsSource struct {
	data *obs.AIObsData
	err  error
}

func (m *mockAIMetricsSource) GatherAIMetrics(_ context.Context, _ uuid.UUID, _ string) (*obs.AIObsData, error) {
	return m.data, m.err
}

// -- tests --------------------------------------------------------------

func TestObsAI_OK(t *testing.T) {
	t.Parallel()

	src := &mockAIMetricsSource{
		data: &obs.AIObsData{
			Providers: []obs.AIProviderMetrics{
				{
					Provider:      "openai",
					Model:         "gpt-4o",
					TokensIn:      1000,
					TokensOut:     500,
					CostUSD:       0.05,
					RequestCount:  10,
					AvgLatencyMs:  250,
					P99LatencyMs:  800,
				},
			},
			TotalCostUSD:       0.05,
			TotalTokens:        1500,
			BudgetUtilization:  map[string]float64{"consumer-1": 0.42},
		},
	}

	h := NewObsAIHandler(src)
	mux := http.NewServeMux()
	RegisterObsAIRoutes(mux, h)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/ai/metrics?window=24h", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp obs.AIObsData
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Len(t, resp.Providers, 1)
	assert.Equal(t, "openai", resp.Providers[0].Provider)
	assert.Equal(t, float64(0.05), resp.TotalCostUSD)
	assert.Equal(t, int64(1500), resp.TotalTokens)
	assert.NotNil(t, resp.BudgetUtilization)
}

func TestObsAI_EmptyBudgetUtilization(t *testing.T) {
	t.Parallel()

	src := &mockAIMetricsSource{
		data: &obs.AIObsData{
			Providers:         []obs.AIProviderMetrics{},
			TotalCostUSD:      0,
			TotalTokens:       0,
			BudgetUtilization: map[string]float64{},
		},
	}

	h := NewObsAIHandler(src)
	mux := http.NewServeMux()
	RegisterObsAIRoutes(mux, h)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/ai/metrics?window=1h", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp obs.AIObsData
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	// budget_utilization must never be null
	assert.NotNil(t, resp.BudgetUtilization)
}

func TestObsAI_InvalidWindow(t *testing.T) {
	t.Parallel()

	src := &mockAIMetricsSource{}
	h := NewObsAIHandler(src)
	mux := http.NewServeMux()
	RegisterObsAIRoutes(mux, h)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/ai/metrics?window=30d", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
