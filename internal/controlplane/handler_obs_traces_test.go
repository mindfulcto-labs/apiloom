package controlplane_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/controlplane"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/obs"
	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockTraceQuerier implements TraceQuerier for handler testing.
type mockTraceQuerier struct {
	traces  map[string]*obs.Trace
	ctxMap  map[string]*obs.RequestContext
	err     error
}

func newMockTraceQuerier() *mockTraceQuerier {
	return &mockTraceQuerier{
		traces: make(map[string]*obs.Trace),
		ctxMap: make(map[string]*obs.RequestContext),
	}
}

func (m *mockTraceQuerier) GetTrace(_ context.Context, traceID string) (*obs.Trace, error) {
	if m.err != nil {
		return nil, m.err
	}
	t, ok := m.traces[traceID]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return t, nil
}

func (m *mockTraceQuerier) ListTraces(_ context.Context, f obs.TraceFilter) ([]obs.Trace, string, error) {
	if m.err != nil {
		return nil, "", m.err
	}
	var result []obs.Trace
	for _, t := range m.traces {
		if f.Status != "" && t.Status != f.Status {
			continue
		}
		result = append(result, *t)
	}
	return result, "", nil
}

func (m *mockTraceQuerier) GetRequestContext(_ context.Context, requestID string) (*obs.RequestContext, error) {
	if m.err != nil {
		return nil, m.err
	}
	rc, ok := m.ctxMap[requestID]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return rc, nil
}

func newObsTracesTestRouter(store *mockTraceQuerier) *chi.Mux {
	r := chi.NewRouter()
	controlplane.RegisterObsTracesRoutes(r, store)
	return r
}

func TestObsTraces_ListTraces_Empty(t *testing.T) {
	t.Parallel()
	store := newMockTraceQuerier()
	r := newObsTracesTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/traces", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), `"data"`)
	assert.Contains(t, w.Body.String(), `"has_more"`)
}

func TestObsTraces_ListTraces_WithData(t *testing.T) {
	t.Parallel()
	store := newMockTraceQuerier()
	store.traces["t1"] = &obs.Trace{TraceID: "t1", Status: "ok", StartTime: time.Now()}
	store.traces["t2"] = &obs.Trace{TraceID: "t2", Status: "error", StartTime: time.Now()}
	r := newObsTracesTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/traces", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestObsTraces_ListTraces_StatusFilter(t *testing.T) {
	t.Parallel()
	store := newMockTraceQuerier()
	store.traces["t1"] = &obs.Trace{TraceID: "t1", Status: "ok"}
	store.traces["t2"] = &obs.Trace{TraceID: "t2", Status: "error"}
	r := newObsTracesTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/traces?status=error", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "error")
}

func TestObsTraces_ListTraces_InvalidStatus(t *testing.T) {
	t.Parallel()
	store := newMockTraceQuerier()
	r := newObsTracesTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/traces?status=invalid", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestObsTraces_GetTrace_Found(t *testing.T) {
	t.Parallel()
	store := newMockTraceQuerier()
	store.traces["trace-abc"] = &obs.Trace{
		TraceID:    "trace-abc",
		RootName:   "GET /health",
		Status:     "ok",
		DurationMs: 10,
		StartTime:  time.Now(),
		Spans:      []*obs.Span{},
		Attributes: map[string]any{},
	}
	r := newObsTracesTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/traces/trace-abc", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "trace-abc")
}

func TestObsTraces_GetTrace_NotFound(t *testing.T) {
	t.Parallel()
	store := newMockTraceQuerier()
	r := newObsTracesTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/traces/nonexistent", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Contains(t, w.Header().Get("Content-Type"), "problem+json")
}

func TestObsTraces_GetRequestContext_Found(t *testing.T) {
	t.Parallel()
	store := newMockTraceQuerier()
	store.ctxMap["req-123"] = &obs.RequestContext{
		RequestID: "req-123",
		LogEntry: &obs.RequestLogSummary{
			ID: "log-1", Method: "GET", Path: "/api", Status: 200, LatencyMs: 15,
		},
	}
	r := newObsTracesTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/requests/req-123/context", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "req-123")
}

func TestObsTraces_GetRequestContext_NotFound(t *testing.T) {
	t.Parallel()
	store := newMockTraceQuerier()
	r := newObsTracesTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/requests/unknown/context", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestObsTraces_GetRequestContext_ReturnsCorrelatedData(t *testing.T) {
	t.Parallel()
	store := newMockTraceQuerier()
	now := time.Now()
	store.ctxMap["req-xyz"] = &obs.RequestContext{
		RequestID: "req-xyz",
		Trace: &obs.Trace{
			TraceID: "trace-xyz",
			Status:  "ok",
		},
		LogEntry: &obs.RequestLogSummary{
			ID:        "log-xyz",
			Timestamp: now,
			Method:    "POST",
			Path:      "/api/products",
			Status:    201,
			LatencyMs: 45,
		},
		Metrics: &obs.SummaryMetrics{
			RPS:       10.5,
			ErrorRate: 0.02,
		},
	}
	r := newObsTracesTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/requests/req-xyz/context", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, "trace-xyz")
	assert.Contains(t, body, "log-xyz")
	assert.Contains(t, body, "rps")
}
