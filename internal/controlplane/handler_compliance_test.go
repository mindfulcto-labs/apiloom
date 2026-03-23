package controlplane_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/compliance"
	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/controlplane"
	"github.com/flexgateway/flexgateway/internal/guardrail"
)

// Note: fakeGuardrailStore is defined in handler_guardrail_test.go (same package)

// --- Router helper ---

func newComplianceTestRouter(store *fakeGuardrailStore) *chi.Mux {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := config.ContextWithOrg(r.Context(), uuid.MustParse("11111111-1111-1111-1111-111111111111"))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	controlplane.RegisterComplianceRoutes(r, store)
	return r
}

// --- Tests ---

func TestHandleListComplianceViolations_200(t *testing.T) {
	t.Parallel()
	orgID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	store := &fakeGuardrailStore{
		violations: []guardrail.ViolationRecord{
			{
				ID:          uuid.New(),
				OrgID:       orgID,
				RouteID:     uuid.New(),
				GuardrailID: uuid.New(),
				Details:     guardrail.Violation{GuardrailName: "Require JWT", RuleType: guardrail.RuleRequiredBlock},
			},
		},
	}
	r := newComplianceTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/compliance/violations", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var resp map[string]any
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	data, ok := resp["data"].([]any)
	require.True(t, ok)
	assert.Len(t, data, 1)
}

// ---------------------------------------------------------------------------
// Engine compliance API tests (frameworks, evidence, report, erasure)
// ---------------------------------------------------------------------------

// fakeComplianceEngine implements controlplane.ComplianceEngineReader for tests.
type fakeComplianceEngine struct {
	scores map[compliance.Framework]float64
	report compliance.ComplianceReport
	scoreErr error
	reportErr error
}

func (f *fakeComplianceEngine) GetReadiness(ctx context.Context) (map[compliance.Framework]float64, error) {
	return f.scores, f.scoreErr
}

func (f *fakeComplianceEngine) Evaluate(ctx context.Context, fw compliance.Framework) (compliance.ComplianceReport, error) {
	return f.report, f.reportErr
}

// fakeErasureService implements controlplane.ErasureRunner for tests.
type fakeErasureService struct {
	report compliance.CascadeErasureReport
	err    error
}

func (f *fakeErasureService) Erase(ctx context.Context, consumerID string) (compliance.CascadeErasureReport, error) {
	return f.report, f.err
}

// fakeEvidenceStore implements controlplane.EvidenceReader for tests.
type fakeEvidenceStore struct {
	results []compliance.EngineControlResult
	err     error
}

func (f *fakeEvidenceStore) GetEvidence(ctx context.Context, fw compliance.Framework, limit int) ([]compliance.EngineControlResult, error) {
	return f.results, f.err
}

func newComplianceEngineTestRouter(engine *fakeComplianceEngine, erasure *fakeErasureService, evidence *fakeEvidenceStore) *chi.Mux {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := config.ContextWithOrg(r.Context(), uuid.MustParse("11111111-1111-1111-1111-111111111111"))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	controlplane.RegisterComplianceEngineRoutes(r, engine, erasure, evidence)
	return r
}

func TestHandleComplianceFrameworks_200(t *testing.T) {
	t.Parallel()

	engine := &fakeComplianceEngine{
		scores: map[compliance.Framework]float64{
			compliance.SOC2:    0.87,
			compliance.GDPR:    0.72,
			compliance.HIPAA:   0.55,
			compliance.PCIDSS:  0.91,
			compliance.EUAIAct: 0.60,
		},
	}
	r := newComplianceEngineTestRouter(engine, &fakeErasureService{}, &fakeEvidenceStore{})

	req := httptest.NewRequest(http.MethodGet, "/compliance/frameworks", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var scores map[string]float64
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&scores))
	assert.InDelta(t, 0.87, scores["soc2"], 0.001)
	assert.InDelta(t, 0.72, scores["gdpr"], 0.001)
}

func TestHandleComplianceEvidence_200(t *testing.T) {
	t.Parallel()

	evidence := &fakeEvidenceStore{
		results: []compliance.EngineControlResult{
			{
				ControlID:   "SOC2-CC6.1",
				Framework:   compliance.SOC2,
				Status:      compliance.EngineStatusPassing,
				Score:       1.0,
				EvaluatedAt: time.Now(),
			},
		},
	}
	r := newComplianceEngineTestRouter(&fakeComplianceEngine{}, &fakeErasureService{}, evidence)

	req := httptest.NewRequest(http.MethodGet, "/compliance/frameworks/soc2/evidence", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var results []map[string]any
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&results))
	assert.Len(t, results, 1)
}

func TestHandleComplianceReport_Download(t *testing.T) {
	t.Parallel()

	engine := &fakeComplianceEngine{
		report: compliance.ComplianceReport{
			Framework:      compliance.GDPR,
			ReadinessScore: 0.72,
			GeneratedAt:    time.Now(),
		},
	}
	r := newComplianceEngineTestRouter(engine, &fakeErasureService{}, &fakeEvidenceStore{})

	req := httptest.NewRequest(http.MethodGet, "/compliance/frameworks/gdpr/report", nil)
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	// Must set Content-Disposition for download.
	cd := rr.Header().Get("Content-Disposition")
	assert.True(t, strings.HasPrefix(cd, "attachment;"), "expected attachment Content-Disposition, got: %q", cd)
	// Must be valid JSON.
	var report map[string]any
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&report))
}

func TestHandleGDPRErasure_200(t *testing.T) {
	t.Parallel()

	erasureSvc := &fakeErasureService{
		report: compliance.CascadeErasureReport{
			ConsumerID:  "consumer-abc",
			TotalRows:   47,
			CompletedAt: time.Now(),
		},
	}
	r := newComplianceEngineTestRouter(&fakeComplianceEngine{}, erasureSvc, &fakeEvidenceStore{})

	body := bytes.NewBufferString(`{"consumer_id": "consumer-abc"}`)
	req := httptest.NewRequest(http.MethodPost, "/compliance/erasure", body)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	var report map[string]any
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&report))
	assert.Equal(t, "consumer-abc", report["consumer_id"])
}

func TestHandleGDPRErasure_400_MissingConsumerID(t *testing.T) {
	t.Parallel()

	r := newComplianceEngineTestRouter(&fakeComplianceEngine{}, &fakeErasureService{}, &fakeEvidenceStore{})

	body := bytes.NewBufferString(`{}`)
	req := httptest.NewRequest(http.MethodPost, "/compliance/erasure", body)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	r.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusBadRequest, rr.Code)
}
