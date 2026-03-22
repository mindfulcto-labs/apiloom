package controlplane

import (
	"bytes"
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

// ---------------------------------------------------------------------------
// Mock SLO store
// ---------------------------------------------------------------------------

type mockSLOStore struct {
	slos map[uuid.UUID]*anomaly.SLODefinition
}

func newMockSLOStore() *mockSLOStore {
	return &mockSLOStore{slos: make(map[uuid.UUID]*anomaly.SLODefinition)}
}

func (m *mockSLOStore) SaveSLO(_ context.Context, slo *anomaly.SLODefinition) error {
	m.slos[slo.ID] = slo
	return nil
}

func (m *mockSLOStore) GetSLO(_ context.Context, id uuid.UUID) (*anomaly.SLODefinition, error) {
	s, ok := m.slos[id]
	if !ok {
		return nil, fmt.Errorf("SLO %s: %w", id, domain.ErrNotFound)
	}
	return s, nil
}

func (m *mockSLOStore) ListSLOs(_ context.Context, _ uuid.UUID) ([]anomaly.SLODefinition, error) {
	result := make([]anomaly.SLODefinition, 0, len(m.slos))
	for _, s := range m.slos {
		result = append(result, *s)
	}
	return result, nil
}

func (m *mockSLOStore) DeleteSLO(_ context.Context, id uuid.UUID) error {
	delete(m.slos, id)
	return nil
}

// ---------------------------------------------------------------------------
// Mock SLO evaluator
// ---------------------------------------------------------------------------

type mockSLOEvaluator struct {
	status *anomaly.SLOStatus
	err    error
}

func (m *mockSLOEvaluator) Evaluate(_ context.Context, slo anomaly.SLODefinition) (*anomaly.SLOStatus, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.status != nil {
		s := *m.status
		s.SLO = slo
		return &s, nil
	}
	return &anomaly.SLOStatus{
		SLO:                  slo,
		CurrentValue:         150.0,
		BurnRate:             0.5,
		ErrorBudgetTotal:     100,
		ErrorBudgetRemaining: 50,
		ErrorBudgetPercent:   50,
		Breached:             false,
		LastEvaluated:        time.Now().UTC(),
	}, nil
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestSLOHandler_Create(t *testing.T) {
	store := newMockSLOStore()
	evaluator := &mockSLOEvaluator{}
	r := chi.NewRouter()
	RegisterSLORoutes(r, store, evaluator)

	body := `{"name":"API P99 Latency","target_metric":"p99_latency_ms","target_value":200,"window":"30d","node_id":"api-gw","node_type":"Gateway"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/slos", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var slo anomaly.SLODefinition
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &slo))
	assert.Equal(t, "API P99 Latency", slo.Name)
	assert.Equal(t, "p99_latency_ms", slo.TargetMetric)
	assert.Equal(t, 200.0, slo.TargetValue)
	assert.Equal(t, "30d", slo.Window)
}

func TestSLOHandler_Create_Validation(t *testing.T) {
	store := newMockSLOStore()
	evaluator := &mockSLOEvaluator{}
	r := chi.NewRouter()
	RegisterSLORoutes(r, store, evaluator)

	body := `{"name":"","target_metric":"","window":""}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/slos", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestSLOHandler_List(t *testing.T) {
	store := newMockSLOStore()
	sloID := uuid.New()
	store.slos[sloID] = &anomaly.SLODefinition{
		ID:           sloID,
		Name:         "Error Rate",
		TargetMetric: "error_rate_percent",
		TargetValue:  1.0,
		Window:       "7d",
		NodeID:       "api-gw",
		NodeType:     "Gateway",
		CreatedAt:    time.Now().UTC(),
	}

	evaluator := &mockSLOEvaluator{}
	r := chi.NewRouter()
	RegisterSLORoutes(r, store, evaluator)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/slos", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Contains(t, string(resp["data"]), "Error Rate")
}

func TestSLOHandler_GetByID(t *testing.T) {
	store := newMockSLOStore()
	sloID := uuid.New()
	store.slos[sloID] = &anomaly.SLODefinition{
		ID:           sloID,
		Name:         "P99 Latency",
		TargetMetric: "p99_latency_ms",
		TargetValue:  200,
		Window:       "30d",
		NodeID:       "api-gw",
		NodeType:     "Gateway",
		CreatedAt:    time.Now().UTC(),
	}

	evaluator := &mockSLOEvaluator{}
	r := chi.NewRouter()
	RegisterSLORoutes(r, store, evaluator)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/slos/%s", sloID), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "P99 Latency")
	assert.Contains(t, w.Body.String(), "status")
}

func TestSLOHandler_GetByID_NotFound(t *testing.T) {
	store := newMockSLOStore()
	evaluator := &mockSLOEvaluator{}
	r := chi.NewRouter()
	RegisterSLORoutes(r, store, evaluator)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/slos/%s", uuid.New()), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestSLOHandler_GetByID_InvalidUUID(t *testing.T) {
	store := newMockSLOStore()
	evaluator := &mockSLOEvaluator{}
	r := chi.NewRouter()
	RegisterSLORoutes(r, store, evaluator)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/slos/not-a-uuid", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
