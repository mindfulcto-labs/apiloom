package controlplane

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/remediation"
)

func newTestRemediationRouter() *chi.Mux {
	r := chi.NewRouter()
	RegisterRemediationRoutes(r, remediation.NewRegistry())
	return r
}

func TestRemediationHandler_ListAll(t *testing.T) {
	t.Parallel()
	router := newTestRemediationRouter()

	req := httptest.NewRequest(http.MethodGet, "/remediation/actions", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	var resp struct {
		Data    []remediation.Action `json:"data"`
		HasMore bool                 `json:"has_more"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Len(t, resp.Data, 5, "no filter should return all 5 actions")
	assert.False(t, resp.HasMore)
}

func TestRemediationHandler_FilterByRiskLow(t *testing.T) {
	t.Parallel()
	router := newTestRemediationRouter()

	req := httptest.NewRequest(http.MethodGet, "/remediation/actions?risk_level=low", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var resp struct {
		Data []remediation.Action `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Len(t, resp.Data, 3, "risk_level=low should return 3 actions")
	for _, a := range resp.Data {
		assert.Equal(t, remediation.RiskLow, a.RiskLevel)
	}
}

func TestRemediationHandler_FilterByTargetConsumer(t *testing.T) {
	t.Parallel()
	router := newTestRemediationRouter()

	req := httptest.NewRequest(http.MethodGet, "/remediation/actions?target_type=Consumer", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var resp struct {
		Data []remediation.Action `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	require.Len(t, resp.Data, 1)
	assert.Equal(t, "consumer_suspend", resp.Data[0].ID)
}

func TestRemediationHandler_FilterByRiskCritical_EmptyData(t *testing.T) {
	t.Parallel()
	router := newTestRemediationRouter()

	req := httptest.NewRequest(http.MethodGet, "/remediation/actions?risk_level=critical", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var resp struct {
		Data    []remediation.Action `json:"data"`
		HasMore bool                 `json:"has_more"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Empty(t, resp.Data, "no critical actions should return empty data, not 404")
	assert.False(t, resp.HasMore)
}

func TestRemediationHandler_FilterByTargetRoute(t *testing.T) {
	t.Parallel()
	router := newTestRemediationRouter()

	req := httptest.NewRequest(http.MethodGet, "/remediation/actions?target_type=Route", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var resp struct {
		Data []remediation.Action `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	assert.Len(t, resp.Data, 3)
}
