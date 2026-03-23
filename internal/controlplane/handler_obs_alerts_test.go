package controlplane_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/flexgateway/flexgateway/internal/controlplane"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/obs"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockAlertRuleStore implements AlertRuleStore for testing.
type mockAlertRuleStore struct {
	rules   map[uuid.UUID]*obs.AlertRuleWithState
	created []obs.AlertRule
	err     error
}

func newMockAlertRuleStore() *mockAlertRuleStore {
	return &mockAlertRuleStore{
		rules: make(map[uuid.UUID]*obs.AlertRuleWithState),
	}
}

func (m *mockAlertRuleStore) CreateRule(_ context.Context, rule obs.AlertRule) (*obs.AlertRule, error) {
	if m.err != nil {
		return nil, m.err
	}
	m.created = append(m.created, rule)
	ws := &obs.AlertRuleWithState{AlertRule: rule}
	m.rules[rule.ID] = ws
	return &rule, nil
}

func (m *mockAlertRuleStore) ListRulesWithState(_ context.Context, _ uuid.UUID) ([]obs.AlertRuleWithState, error) {
	if m.err != nil {
		return nil, m.err
	}
	var result []obs.AlertRuleWithState
	for _, r := range m.rules {
		result = append(result, *r)
	}
	return result, nil
}

func (m *mockAlertRuleStore) GetRuleWithState(_ context.Context, id uuid.UUID) (*obs.AlertRuleWithState, error) {
	if m.err != nil {
		return nil, m.err
	}
	r, ok := m.rules[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return r, nil
}

func (m *mockAlertRuleStore) UpdateRule(_ context.Context, id uuid.UUID, updates obs.AlertRuleUpdate) (*obs.AlertRule, error) {
	if m.err != nil {
		return nil, m.err
	}
	r, ok := m.rules[id]
	if !ok {
		return nil, domain.ErrNotFound
	}
	if updates.Enabled != nil {
		r.Enabled = *updates.Enabled
	}
	if updates.Threshold != nil {
		r.Threshold = *updates.Threshold
	}
	if updates.Name != nil {
		r.Name = *updates.Name
	}
	return &r.AlertRule, nil
}

func (m *mockAlertRuleStore) DeleteRule(_ context.Context, id uuid.UUID) error {
	if m.err != nil {
		return m.err
	}
	if _, ok := m.rules[id]; !ok {
		return domain.ErrNotFound
	}
	delete(m.rules, id)
	return nil
}

func newObsAlertsTestRouter(store *mockAlertRuleStore) *chi.Mux {
	r := chi.NewRouter()
	controlplane.RegisterObsAlertsRoutes(r, store)
	return r
}

func TestObsAlerts_Create_ValidRule(t *testing.T) {
	t.Parallel()
	store := newMockAlertRuleStore()
	r := newObsAlertsTestRouter(store)

	body := map[string]any{
		"name":      "High P99",
		"metric":    "p99_latency_ms",
		"condition": "gt",
		"threshold": 500.0,
		"window_seconds": 300,
		"severity":  "warning",
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/obs/alerts", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code)
	assert.NotEmpty(t, w.Header().Get("Location"))
	assert.Contains(t, w.Body.String(), "High P99")
}

func TestObsAlerts_Create_InvalidMetric(t *testing.T) {
	t.Parallel()
	store := newMockAlertRuleStore()
	r := newObsAlertsTestRouter(store)

	body := map[string]any{
		"name":      "Bad Metric Rule",
		"metric":    "nonexistent_metric",
		"condition": "gt",
		"threshold": 100.0,
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/obs/alerts", bytes.NewReader(b))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestObsAlerts_Create_InvalidCondition(t *testing.T) {
	t.Parallel()
	store := newMockAlertRuleStore()
	r := newObsAlertsTestRouter(store)

	body := map[string]any{
		"name":      "Bad Condition",
		"metric":    "rps",
		"condition": "badop",
		"threshold": 100.0,
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/obs/alerts", bytes.NewReader(b))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestObsAlerts_Create_NegativeThreshold(t *testing.T) {
	t.Parallel()
	store := newMockAlertRuleStore()
	r := newObsAlertsTestRouter(store)

	body := map[string]any{
		"name":      "Neg Threshold",
		"metric":    "rps",
		"condition": "gt",
		"threshold": -1.0,
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/obs/alerts", bytes.NewReader(b))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestObsAlerts_List_WithState(t *testing.T) {
	t.Parallel()
	store := newMockAlertRuleStore()
	id := uuid.New()
	store.rules[id] = &obs.AlertRuleWithState{
		AlertRule: obs.AlertRule{
			ID: id, Name: "Test Rule", Metric: "rps", Condition: "gt", Threshold: 100,
			Enabled: true, Severity: "warning",
		},
	}
	r := newObsAlertsTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/alerts", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "data")
}

func TestObsAlerts_Get_NotFound(t *testing.T) {
	t.Parallel()
	store := newMockAlertRuleStore()
	r := newObsAlertsTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/obs/alerts/"+uuid.New().String(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestObsAlerts_Patch_DisableRule(t *testing.T) {
	t.Parallel()
	store := newMockAlertRuleStore()
	id := uuid.New()
	enabled := true
	store.rules[id] = &obs.AlertRuleWithState{
		AlertRule: obs.AlertRule{
			ID: id, Name: "Test", Metric: "rps", Condition: "gt", Threshold: 100, Enabled: enabled,
		},
	}
	r := newObsAlertsTestRouter(store)

	falseVal := false
	body := map[string]any{"enabled": falseVal}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/obs/alerts/"+id.String(), bytes.NewReader(b))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.False(t, store.rules[id].Enabled)
}

func TestObsAlerts_Delete_ReturnsNoContent(t *testing.T) {
	t.Parallel()
	store := newMockAlertRuleStore()
	id := uuid.New()
	store.rules[id] = &obs.AlertRuleWithState{
		AlertRule: obs.AlertRule{ID: id, Name: "Delete Me"},
	}
	r := newObsAlertsTestRouter(store)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/obs/alerts/"+id.String(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Empty(t, store.rules)
}

func TestObsAlerts_Delete_NotFound(t *testing.T) {
	t.Parallel()
	store := newMockAlertRuleStore()
	r := newObsAlertsTestRouter(store)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/obs/alerts/"+uuid.New().String(), nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestObsAlerts_Create_EmptyName(t *testing.T) {
	t.Parallel()
	store := newMockAlertRuleStore()
	r := newObsAlertsTestRouter(store)

	body := map[string]any{
		"name":      "",
		"metric":    "rps",
		"condition": "gt",
		"threshold": 100.0,
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/obs/alerts", bytes.NewReader(b))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
