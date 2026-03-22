package controlplane

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/anomaly"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockAnomalyQuerier implements AnomalyQuerier for handler testing.
type mockAnomalyQuerier struct {
	anomalies map[uuid.UUID]*anomaly.Anomaly
}

func newMockAnomalyQuerier() *mockAnomalyQuerier {
	return &mockAnomalyQuerier{
		anomalies: make(map[uuid.UUID]*anomaly.Anomaly),
	}
}

func (m *mockAnomalyQuerier) Get(_ context.Context, id uuid.UUID) (*anomaly.Anomaly, error) {
	a, ok := m.anomalies[id]
	if !ok {
		return nil, fmt.Errorf("anomaly %s: %w", id, domain.ErrNotFound)
	}
	return a, nil
}

func (m *mockAnomalyQuerier) List(_ context.Context, filter anomaly.Filter) ([]anomaly.Anomaly, error) {
	result := make([]anomaly.Anomaly, 0, len(m.anomalies))
	for _, a := range m.anomalies {
		if filter.Severity != nil && a.Severity != *filter.Severity {
			continue
		}
		if filter.Type != nil && a.Type != *filter.Type {
			continue
		}
		if filter.Status == "resolved" && a.ResolvedAt == nil {
			continue
		}
		if filter.Status == "active" && a.ResolvedAt != nil {
			continue
		}
		result = append(result, *a)
	}
	return result, nil
}

func (m *mockAnomalyQuerier) add(a *anomaly.Anomaly) {
	m.anomalies[a.ID] = a
}

func TestAnomalyHandler_List(t *testing.T) {
	store := newMockAnomalyQuerier()
	id1 := uuid.New()
	id2 := uuid.New()

	store.add(&anomaly.Anomaly{
		ID:         id1,
		Type:       anomaly.KindLatencySpike,
		Severity:   anomaly.SeverityHigh,
		NodeID:     "svc-1",
		NodeType:   "Service",
		NodeLabel:  "API Service",
		CurrentVal: 0.5,
		DetectedAt: time.Now(),
	})
	store.add(&anomaly.Anomaly{
		ID:         id2,
		Type:       anomaly.KindErrorRateJump,
		Severity:   anomaly.SeverityLow,
		NodeID:     "svc-2",
		NodeType:   "Service",
		NodeLabel:  "Auth Service",
		CurrentVal: 0.05,
		DetectedAt: time.Now(),
	})

	r := chi.NewRouter()
	RegisterAnomalyRoutes(r, store)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/anomalies", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var body map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))

	var data []anomaly.Anomaly
	require.NoError(t, json.Unmarshal(body["data"], &data))
	assert.Len(t, data, 2)
}

func TestAnomalyHandler_ListWithSeverityFilter(t *testing.T) {
	store := newMockAnomalyQuerier()
	store.add(&anomaly.Anomaly{
		ID:         uuid.New(),
		Type:       anomaly.KindLatencySpike,
		Severity:   anomaly.SeverityHigh,
		NodeID:     "svc-1",
		DetectedAt: time.Now(),
	})
	store.add(&anomaly.Anomaly{
		ID:         uuid.New(),
		Type:       anomaly.KindErrorRateJump,
		Severity:   anomaly.SeverityLow,
		NodeID:     "svc-2",
		DetectedAt: time.Now(),
	})

	r := chi.NewRouter()
	RegisterAnomalyRoutes(r, store)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/anomalies?severity=high", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var body map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))

	var data []anomaly.Anomaly
	require.NoError(t, json.Unmarshal(body["data"], &data))
	assert.Len(t, data, 1)
	assert.Equal(t, anomaly.SeverityHigh, data[0].Severity)
}

func TestAnomalyHandler_ListWithTypeFilter(t *testing.T) {
	store := newMockAnomalyQuerier()
	store.add(&anomaly.Anomaly{
		ID:         uuid.New(),
		Type:       anomaly.KindLatencySpike,
		Severity:   anomaly.SeverityHigh,
		NodeID:     "svc-1",
		DetectedAt: time.Now(),
	})
	store.add(&anomaly.Anomaly{
		ID:         uuid.New(),
		Type:       anomaly.KindErrorRateJump,
		Severity:   anomaly.SeverityLow,
		NodeID:     "svc-2",
		DetectedAt: time.Now(),
	})

	r := chi.NewRouter()
	RegisterAnomalyRoutes(r, store)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/anomalies?type=error_rate_jump", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var body map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))

	var data []anomaly.Anomaly
	require.NoError(t, json.Unmarshal(body["data"], &data))
	assert.Len(t, data, 1)
	assert.Equal(t, anomaly.KindErrorRateJump, data[0].Type)
}

func TestAnomalyHandler_ListResolvedStatus(t *testing.T) {
	store := newMockAnomalyQuerier()
	resolved := time.Now()
	store.add(&anomaly.Anomaly{
		ID:         uuid.New(),
		Type:       anomaly.KindLatencySpike,
		Severity:   anomaly.SeverityHigh,
		NodeID:     "svc-1",
		DetectedAt: time.Now().Add(-time.Hour),
		ResolvedAt: &resolved,
	})
	store.add(&anomaly.Anomaly{
		ID:         uuid.New(),
		Type:       anomaly.KindErrorRateJump,
		Severity:   anomaly.SeverityLow,
		NodeID:     "svc-2",
		DetectedAt: time.Now(),
	})

	r := chi.NewRouter()
	RegisterAnomalyRoutes(r, store)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/anomalies?status=resolved", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var body map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))

	var data []anomaly.Anomaly
	require.NoError(t, json.Unmarshal(body["data"], &data))
	assert.Len(t, data, 1)
	assert.NotNil(t, data[0].ResolvedAt)
}

func TestAnomalyHandler_GetByID(t *testing.T) {
	store := newMockAnomalyQuerier()
	id := uuid.New()

	store.add(&anomaly.Anomaly{
		ID:         id,
		Type:       anomaly.KindLatencySpike,
		Severity:   anomaly.SeverityHigh,
		NodeID:     "svc-1",
		NodeType:   "Service",
		NodeLabel:  "API Service",
		CurrentVal: 0.5,
		BaselineVal: 0.1,
		Sigma:      4.5,
		DetectedAt: time.Now(),
		RootCause: &anomaly.RootCause{
			OriginNodeID:    "svc-3",
			OriginNodeType:  "Service",
			OriginNodeLabel: "Database Service",
			Chain: []anomaly.ChainHop{
				{NodeID: "svc-1", NodeType: "Service", Label: "API Service", Metric: "latency_spike", Value: 0.5},
				{NodeID: "svc-3", NodeType: "Service", Label: "Database Service", Metric: "latency_spike", Value: 0.4},
			},
			Explanation: "Root cause traced from API Service through 1 hops to Database Service",
		},
	})

	r := chi.NewRouter()
	RegisterAnomalyRoutes(r, store)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/anomalies/"+id.String(), nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var a anomaly.Anomaly
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &a))
	assert.Equal(t, id, a.ID)
	assert.NotNil(t, a.RootCause)
	assert.Equal(t, "svc-3", a.RootCause.OriginNodeID)
	assert.Len(t, a.RootCause.Chain, 2)
}

func TestAnomalyHandler_GetByID_NotFound(t *testing.T) {
	store := newMockAnomalyQuerier()

	r := chi.NewRouter()
	RegisterAnomalyRoutes(r, store)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/anomalies/"+uuid.New().String(), nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestAnomalyHandler_GetByID_InvalidUUID(t *testing.T) {
	store := newMockAnomalyQuerier()

	r := chi.NewRouter()
	RegisterAnomalyRoutes(r, store)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/anomalies/not-a-uuid", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}
