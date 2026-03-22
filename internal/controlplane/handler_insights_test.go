package controlplane

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/insights"
)

// --- Mock insight store ---

type mockInsightStore struct {
	listFn    func(ctx context.Context, orgID uuid.UUID, filter insights.InsightFilter) ([]insights.Insight, string, error)
	dismissFn func(ctx context.Context, id uuid.UUID) error
	summaryFn func(ctx context.Context, orgID uuid.UUID) (map[string]int, error)
}

func (m *mockInsightStore) List(ctx context.Context, orgID uuid.UUID, filter insights.InsightFilter) ([]insights.Insight, string, error) {
	if m.listFn != nil {
		return m.listFn(ctx, orgID, filter)
	}
	return []insights.Insight{}, "", nil
}

func (m *mockInsightStore) Dismiss(ctx context.Context, id uuid.UUID) error {
	if m.dismissFn != nil {
		return m.dismissFn(ctx, id)
	}
	return nil
}

func (m *mockInsightStore) Summary(ctx context.Context, orgID uuid.UUID) (map[string]int, error) {
	if m.summaryFn != nil {
		return m.summaryFn(ctx, orgID)
	}
	return map[string]int{}, nil
}

// --- Tests ---

func TestInsightHandler_List(t *testing.T) {
	orgID := uuid.New()
	insightID := uuid.New()

	store := &mockInsightStore{
		listFn: func(ctx context.Context, oid uuid.UUID, filter insights.InsightFilter) ([]insights.Insight, string, error) {
			assert.Equal(t, orgID, oid)
			assert.Equal(t, "active", filter.Status)
			return []insights.Insight{
				{
					ID:       insightID,
					OrgID:    orgID,
					Type:     "budget_approaching",
					Severity: "warning",
					Title:    "Agent foo approaching budget",
				},
			}, "", nil
		},
	}

	handler := NewInsightHandler(store)
	r := chi.NewRouter()
	RegisterInsightRoutes(r, handler)

	req := httptest.NewRequest("GET", "/insights?status=active", nil)
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "budget_approaching")
}

func TestInsightHandler_ListWithFilters(t *testing.T) {
	orgID := uuid.New()

	store := &mockInsightStore{
		listFn: func(ctx context.Context, oid uuid.UUID, filter insights.InsightFilter) ([]insights.Insight, string, error) {
			assert.Equal(t, "cert_expiry", filter.Type)
			assert.Equal(t, "critical", filter.Severity)
			assert.Equal(t, 5, filter.Limit)
			return []insights.Insight{}, "", nil
		},
	}

	handler := NewInsightHandler(store)
	r := chi.NewRouter()
	RegisterInsightRoutes(r, handler)

	req := httptest.NewRequest("GET", "/insights?type=cert_expiry&severity=critical&limit=5", nil)
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestInsightHandler_Summary(t *testing.T) {
	orgID := uuid.New()

	store := &mockInsightStore{
		summaryFn: func(ctx context.Context, oid uuid.UUID) (map[string]int, error) {
			return map[string]int{
				"info":     2,
				"warning":  3,
				"critical": 1,
			}, nil
		},
	}

	handler := NewInsightHandler(store)
	r := chi.NewRouter()
	RegisterInsightRoutes(r, handler)

	req := httptest.NewRequest("GET", "/insights/summary", nil)
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, `"total":6`)
	assert.Contains(t, body, `"critical":1`)
}

func TestInsightHandler_Dismiss(t *testing.T) {
	orgID := uuid.New()
	insightID := uuid.New()
	dismissed := false

	store := &mockInsightStore{
		dismissFn: func(ctx context.Context, id uuid.UUID) error {
			assert.Equal(t, insightID, id)
			dismissed = true
			return nil
		},
	}

	handler := NewInsightHandler(store)
	r := chi.NewRouter()
	RegisterInsightRoutes(r, handler)

	req := httptest.NewRequest("POST", "/insights/"+insightID.String()+"/dismiss", nil)
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.True(t, dismissed)
	assert.Contains(t, w.Body.String(), "dismissed")
}

func TestInsightHandler_DismissInvalidID(t *testing.T) {
	orgID := uuid.New()
	store := &mockInsightStore{}

	handler := NewInsightHandler(store)
	r := chi.NewRouter()
	RegisterInsightRoutes(r, handler)

	req := httptest.NewRequest("POST", "/insights/not-a-uuid/dismiss", nil)
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestInsightHandler_MissingOrgContext(t *testing.T) {
	store := &mockInsightStore{}
	handler := NewInsightHandler(store)
	r := chi.NewRouter()
	RegisterInsightRoutes(r, handler)

	tests := []struct {
		method string
		path   string
	}{
		{"GET", "/insights"},
		{"GET", "/insights/summary"},
		{"POST", "/insights/" + uuid.New().String() + "/dismiss"},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			assert.Equal(t, http.StatusBadRequest, w.Code)
		})
	}
}

// Verify the Insight type has all required fields for JSON serialization
func TestInsight_JSONFields(t *testing.T) {
	now := time.Now()
	ins := insights.Insight{
		ID:             uuid.New(),
		OrgID:          uuid.New(),
		Type:           "high_error_rate",
		Severity:       "critical",
		Title:          "Route has high error rate",
		Description:    "Error rate above 5%",
		Recommendation: "Check backends",
		ActionURL:      "/routes/abc",
		NodeID:         "abc",
		NodeType:       "route",
		CreatedAt:      now,
	}

	require.Equal(t, "high_error_rate", ins.Type)
	require.Equal(t, "critical", ins.Severity)
	require.Nil(t, ins.DismissedAt)
}
