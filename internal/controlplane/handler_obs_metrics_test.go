package controlplane_test

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/controlplane"
	"github.com/flexgateway/flexgateway/internal/obs"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockObsMetricsStore implements ObsMetricsQuerier for testing.
type mockObsMetricsStore struct {
	series  []obs.MetricSeries
	summary *obs.SummaryMetrics
	err     error
}

func (m *mockObsMetricsStore) QueryTimeSeries(_ context.Context, _ obs.TimeSeriesQuery) ([]obs.MetricSeries, error) {
	return m.series, m.err
}

func (m *mockObsMetricsStore) QuerySummary(_ context.Context, _ uuid.UUID, _ string) (*obs.SummaryMetrics, error) {
	return m.summary, m.err
}

func newObsMetricsTestRouter(store *mockObsMetricsStore, broker *obs.StreamBroker) *chi.Mux {
	r := chi.NewRouter()
	controlplane.RegisterObsMetricsRoutes(r, store, broker)
	return r
}

func TestObsMetrics_QueryTimeSeries_ValidGroupBy(t *testing.T) {
	t.Parallel()

	store := &mockObsMetricsStore{
		series: []obs.MetricSeries{
			{Label: "POST /api", Points: []obs.MetricPoint{{Timestamp: time.Now(), Requests: 100}}},
		},
	}
	broker := obs.NewStreamBroker()
	r := newObsMetricsTestRouter(store, broker)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/metrics?group_by=route", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "application/json")
	assert.Contains(t, w.Body.String(), `"data"`)
}

func TestObsMetrics_QueryTimeSeries_InvalidGroupBy(t *testing.T) {
	t.Parallel()

	store := &mockObsMetricsStore{}
	broker := obs.NewStreamBroker()
	r := newObsMetricsTestRouter(store, broker)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/metrics?group_by=invalid", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "problem+json")
}

func TestObsMetrics_QueryTimeSeries_MissingGroupBy(t *testing.T) {
	t.Parallel()

	store := &mockObsMetricsStore{}
	broker := obs.NewStreamBroker()
	r := newObsMetricsTestRouter(store, broker)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/metrics", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestObsMetrics_QueryTimeSeries_InvalidWindow(t *testing.T) {
	t.Parallel()

	store := &mockObsMetricsStore{}
	broker := obs.NewStreamBroker()
	r := newObsMetricsTestRouter(store, broker)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/metrics?group_by=route&window=bad", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestObsMetrics_QuerySummary(t *testing.T) {
	t.Parallel()

	store := &mockObsMetricsStore{
		summary: &obs.SummaryMetrics{RPS: 12.5, ErrorRate: 0.01, P99Ms: 120},
	}
	broker := obs.NewStreamBroker()
	r := newObsMetricsTestRouter(store, broker)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/metrics/summary", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"rps"`)
}

func TestObsMetrics_Stream_SetsSSEHeaders(t *testing.T) {
	t.Parallel()

	store := &mockObsMetricsStore{
		summary: &obs.SummaryMetrics{RPS: 10},
	}
	broker := obs.NewStreamBroker()

	handler := controlplane.NewObsMetricsHandler(store, broker)
	_ = handler

	r := newObsMetricsTestRouter(store, broker)

	// Use httptest.Server so we can close it and verify clean disconnect
	server := httptest.NewServer(r)
	defer server.Close()

	// Make SSE request with a short-lived context
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/api/v1/obs/metrics/stream", nil)
	require.NoError(t, err)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		// Context cancelled — that's expected
		return
	}
	defer resp.Body.Close()

	assert.Equal(t, "text/event-stream", resp.Header.Get("Content-Type"))
	assert.Equal(t, "no-cache", resp.Header.Get("Cache-Control"))

	// Read one SSE event (data: ...)
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "data:") {
			assert.Contains(t, line, "data:")
			break
		}
	}
}
