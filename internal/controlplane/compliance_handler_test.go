package controlplane

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/compliance"
	"github.com/flexgateway/flexgateway/internal/config"
)

// mockComplianceEvaluator implements ComplianceEvaluator for testing.
type mockComplianceEvaluator struct {
	report    compliance.ControlReport
	err       error
	callCount int
}

func (m *mockComplianceEvaluator) Evaluate(_ context.Context) (compliance.ControlReport, error) {
	m.callCount++
	return m.report, m.err
}

func newTestComplianceRouter(h *ComplianceHandler) *chi.Mux {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			orgID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
			ctx := config.ContextWithOrg(r.Context(), orgID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	r.Route("/compliance", h.Routes)
	return r
}

func TestComplianceStatus(t *testing.T) {
	t.Parallel()

	now := time.Now()
	eval := &mockComplianceEvaluator{
		report: compliance.ControlReport{
			Results: []compliance.ControlResult{
				{
					ControlID: "CC6.1",
					Category:  "CC6",
					Name:      "Logical Access Controls",
					Status:    compliance.StatusPass,
					Evidence: []compliance.Evidence{
						{Timestamp: now, Source: "system-prober", Description: "Auth block enabled: true", Automated: true},
					},
				},
				{
					ControlID: "CC7.1",
					Category:  "CC7",
					Name:      "Infrastructure Monitoring",
					Status:    compliance.StatusFail,
					Evidence: []compliance.Evidence{
						{Timestamp: now, Source: "system-prober", Description: "OTel exporters configured: false", Automated: true},
					},
				},
			},
			ReadinessScore: 50,
			EvaluatedAt:    now,
		},
	}

	h := NewComplianceHandler(eval, 5*time.Minute)
	router := newTestComplianceRouter(h)

	t.Run("returns readiness score and controls", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/compliance/status", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)

		var resp statusResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)

		assert.Equal(t, 50, resp.ReadinessScore)
		assert.Len(t, resp.Controls, 2)
		assert.Equal(t, "CC6.1", resp.Controls[0].ID)
		assert.Equal(t, compliance.StatusPass, resp.Controls[0].Status)
		assert.Equal(t, "CC7.1", resp.Controls[1].ID)
		assert.Equal(t, compliance.StatusFail, resp.Controls[1].Status)
	})

	t.Run("caches results within TTL", func(t *testing.T) {
		eval.callCount = 0

		req1 := httptest.NewRequest(http.MethodGet, "/compliance/status", nil)
		w1 := httptest.NewRecorder()
		router.ServeHTTP(w1, req1)
		require.Equal(t, http.StatusOK, w1.Code)

		req2 := httptest.NewRequest(http.MethodGet, "/compliance/status", nil)
		w2 := httptest.NewRecorder()
		router.ServeHTTP(w2, req2)
		require.Equal(t, http.StatusOK, w2.Code)

		// First call in this test + the call from the previous subtest = evaluator was called,
		// but second call should use cache.
		assert.LessOrEqual(t, eval.callCount, 1, "expected cached result to be reused")
	})
}

func TestComplianceControlDetail(t *testing.T) {
	t.Parallel()

	now := time.Now()
	eval := &mockComplianceEvaluator{
		report: compliance.ControlReport{
			Results: []compliance.ControlResult{
				{
					ControlID: "CC6.1",
					Category:  "CC6",
					Name:      "Logical Access Controls",
					Status:    compliance.StatusPass,
					Evidence: []compliance.Evidence{
						{Timestamp: now, Source: "system-prober", Description: "Auth block enabled: true", Automated: true},
					},
				},
				{
					ControlID: "GDPR-RES",
					Category:  "GDPR",
					Name:      "Data Residency Routing",
					Status:    compliance.StatusFail,
					Evidence: []compliance.Evidence{
						{Timestamp: now, Source: "gdpr-prober", Description: "Residency routing: false", Automated: true},
					},
				},
			},
			ReadinessScore: 50,
			EvaluatedAt:    now,
		},
	}

	h := NewComplianceHandler(eval, 5*time.Minute)
	router := newTestComplianceRouter(h)

	t.Run("returns single control by ID", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/compliance/controls/CC6.1", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)

		var resp controlResponse
		err := json.Unmarshal(w.Body.Bytes(), &resp)
		require.NoError(t, err)

		assert.Equal(t, "CC6.1", resp.ID)
		assert.Equal(t, compliance.StatusPass, resp.Status)
		assert.Len(t, resp.Evidence, 1)
	})

	t.Run("returns 404 for unknown control", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/compliance/controls/UNKNOWN", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestComplianceEvaluate(t *testing.T) {
	t.Parallel()

	now := time.Now()
	eval := &mockComplianceEvaluator{
		report: compliance.ControlReport{
			Results: []compliance.ControlResult{
				{
					ControlID: "CC6.1",
					Category:  "CC6",
					Name:      "Logical Access Controls",
					Status:    compliance.StatusPass,
				},
			},
			ReadinessScore: 100,
			EvaluatedAt:    now,
		},
	}

	h := NewComplianceHandler(eval, 5*time.Minute)
	router := newTestComplianceRouter(h)

	t.Run("triggers fresh evaluation", func(t *testing.T) {
		eval.callCount = 0

		// First: get status (triggers evaluation and caches).
		req1 := httptest.NewRequest(http.MethodGet, "/compliance/status", nil)
		w1 := httptest.NewRecorder()
		router.ServeHTTP(w1, req1)
		require.Equal(t, http.StatusOK, w1.Code)
		assert.Equal(t, 1, eval.callCount)

		// POST evaluate: should bypass cache.
		req2 := httptest.NewRequest(http.MethodPost, "/compliance/evaluate", nil)
		w2 := httptest.NewRecorder()
		router.ServeHTTP(w2, req2)
		require.Equal(t, http.StatusOK, w2.Code)
		assert.Equal(t, 2, eval.callCount, "POST /evaluate should bypass cache")

		var resp statusResponse
		err := json.Unmarshal(w2.Body.Bytes(), &resp)
		require.NoError(t, err)
		assert.Equal(t, 100, resp.ReadinessScore)
	})
}

func TestComplianceStatusJSONMarshaling(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status compliance.ControlStatus
		want   string
	}{
		{"pass", compliance.StatusPass, `"pass"`},
		{"fail", compliance.StatusFail, `"fail"`},
		{"partial", compliance.StatusPartial, `"partial"`},
		{"not_applicable", compliance.StatusNotApplicable, `"not_applicable"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(tt.status)
			require.NoError(t, err)
			assert.Equal(t, tt.want, string(data))

			var got compliance.ControlStatus
			err = json.Unmarshal(data, &got)
			require.NoError(t, err)
			assert.Equal(t, tt.status, got)
		})
	}
}
