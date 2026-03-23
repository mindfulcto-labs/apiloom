package controlplane

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var otelTestOrgID = "00000000-0000-0000-0000-000000000001"
var otelTestStartTime = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

func TestGetOtelConfig_ReturnsEmptyWhenNotSet(t *testing.T) {
	t.Parallel()
	srv := NewServer(nil, "test", otelTestStartTime)
	handler := srv.Handler()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/platform/otel-config", nil)
	req.Header.Set("X-Organization-ID", otelTestOrgID)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var body map[string]interface{}
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	// Empty config: endpoint should be absent or empty string
	if ep, ok := body["endpoint"]; ok {
		assert.Empty(t, ep)
	}
}

func TestPutOtelConfig_PlainHTTP_Returns400(t *testing.T) {
	t.Parallel()
	srv := NewServer(nil, "test", otelTestStartTime)
	handler := srv.Handler()

	body := map[string]interface{}{
		"enabled":  true,
		"endpoint": "http://insecure-endpoint.example.com:4317",
	}
	data, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/platform/otel-config", bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Organization-ID", otelTestOrgID)
	req.Header.Set("X-User-ID", "alice@apiloom.io")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code, "plain HTTP endpoint should return 400")
}

func TestPutOtelConfig_MissingEndpoint_Returns400(t *testing.T) {
	t.Parallel()
	srv := NewServer(nil, "test", otelTestStartTime)
	handler := srv.Handler()

	body := map[string]interface{}{
		"enabled": true,
		// endpoint missing
	}
	data, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/platform/otel-config", bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Organization-ID", otelTestOrgID)
	req.Header.Set("X-User-ID", "alice@apiloom.io")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code, "missing endpoint should return 400")
}

func TestGetSelfMonitoring_Returns200(t *testing.T) {
	t.Parallel()
	srv := NewServer(nil, "test", otelTestStartTime)
	handler := srv.Handler()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/platform/self-monitoring", nil)
	req.Header.Set("X-Organization-ID", otelTestOrgID)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var body map[string]interface{}
	require.NoError(t, json.NewDecoder(w.Body).Decode(&body))
	assert.Contains(t, body, "gateway_healthy")
	assert.Contains(t, body, "controlplane_healthy")
}
