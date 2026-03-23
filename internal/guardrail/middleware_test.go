package guardrail_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/guardrail"
)

// --- Fake Engine ---

type fakeEngine struct {
	violations []guardrail.Violation
	checkErr   error
}

func (f *fakeEngine) Check(_ context.Context, _ guardrail.RouteConfig) ([]guardrail.Violation, error) {
	return f.violations, f.checkErr
}

// --- Helpers ---

func newTestRequest(method string, body any) *http.Request {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, "/api/v1/routes", &buf)
	req.Header.Set("Content-Type", "application/json")
	// Inject org ID into context (mimicking OrgContextMiddleware)
	ctx := context.WithValue(req.Context(), orgCtxKey{}, uuid.New())
	return req.WithContext(ctx)
}

type orgCtxKey struct{}

// routeConfigFromBody always returns a minimal route config for testing.
func testRouteConfigFromBody(r *http.Request) (guardrail.RouteConfig, error) {
	var body struct {
		BlockNames []string `json:"block_names"`
		TimeoutMS  int      `json:"timeout_ms"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return guardrail.RouteConfig{}, err
	}
	return guardrail.RouteConfig{
		RouteID:    uuid.New(),
		OrgID:      uuid.New(),
		BlockNames: body.BlockNames,
		TimeoutMS:  body.TimeoutMS,
	}, nil
}

func testOrgIDFromCtx(_ *http.Request) uuid.UUID { return uuid.New() }

var okHandler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
})

// --- Tests ---

func TestMiddleware_CompliantPOST_PassesThrough(t *testing.T) {
	t.Parallel()
	engine := &fakeEngine{violations: nil}
	mw := guardrail.NewMiddleware(engine, testOrgIDFromCtx, testRouteConfigFromBody)

	req := newTestRequest(http.MethodPost, map[string]any{"block_names": []string{"auth-jwt"}})
	rr := httptest.NewRecorder()
	mw(okHandler).ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
}

func TestMiddleware_ViolatingPOST_Returns400(t *testing.T) {
	t.Parallel()
	engine := &fakeEngine{
		violations: []guardrail.Violation{
			{
				GuardrailName: "Require JWT auth",
				RuleType:      guardrail.RuleRequiredBlock,
				RuleValue:     "auth-jwt",
				Detail:        "required block auth-jwt is missing",
			},
		},
	}
	mw := guardrail.NewMiddleware(engine, testOrgIDFromCtx, testRouteConfigFromBody)

	req := newTestRequest(http.MethodPost, map[string]any{"block_names": []string{}})
	rr := httptest.NewRecorder()
	mw(okHandler).ServeHTTP(rr, req)

	require.Equal(t, http.StatusBadRequest, rr.Code)

	var resp map[string]any
	require.NoError(t, json.NewDecoder(rr.Body).Decode(&resp))
	assert.Equal(t, float64(400), resp["status"])
	assert.Contains(t, resp["title"], "Guardrail")
	violations, ok := resp["violations"].([]any)
	require.True(t, ok)
	assert.Len(t, violations, 1)
}

func TestMiddleware_GETRequest_Bypasses(t *testing.T) {
	t.Parallel()
	engine := &fakeEngine{
		violations: []guardrail.Violation{{GuardrailName: "would fire", RuleType: guardrail.RuleRequiredBlock}},
	}
	mw := guardrail.NewMiddleware(engine, testOrgIDFromCtx, testRouteConfigFromBody)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/routes", nil)
	rr := httptest.NewRecorder()
	mw(okHandler).ServeHTTP(rr, req)

	// GET bypasses guardrail check
	assert.Equal(t, http.StatusOK, rr.Code)
}

func TestMiddleware_EngineError_Returns500(t *testing.T) {
	t.Parallel()
	engine := &fakeEngine{checkErr: errors.New("db error")}
	mw := guardrail.NewMiddleware(engine, testOrgIDFromCtx, testRouteConfigFromBody)

	req := newTestRequest(http.MethodPost, map[string]any{"block_names": []string{}})
	rr := httptest.NewRecorder()
	mw(okHandler).ServeHTTP(rr, req)

	// Fail-closed: engine error → 500
	assert.Equal(t, http.StatusInternalServerError, rr.Code)
}
