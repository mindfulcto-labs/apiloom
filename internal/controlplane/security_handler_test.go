package controlplane

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/require"
)

func TestSecurityHandler_HandleStatus(t *testing.T) {
	fixedTime := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)

	tests := []struct {
		name     string
		provider SecurityStatusProvider
		wantBody securityStatusResponse
	}{
		{
			name: "all features enabled",
			provider: &staticSecurityProvider{
				owaspEnabled:      true,
				dlpEnabled:        true,
				secretScanEnabled: true,
				auditChainValid:   true,
				lastAuditVerify:   fixedTime,
			},
			wantBody: securityStatusResponse{
				OWASPEnabled:      true,
				DLPEnabled:        true,
				SecretScanEnabled: true,
				AuditChainValid:   true,
				LastAuditVerify:   "2026-01-15T10:30:00Z",
			},
		},
		{
			name: "all features disabled",
			provider: &staticSecurityProvider{
				owaspEnabled:      false,
				dlpEnabled:        false,
				secretScanEnabled: false,
				auditChainValid:   false,
				lastAuditVerify:   time.Time{},
			},
			wantBody: securityStatusResponse{
				OWASPEnabled:      false,
				DLPEnabled:        false,
				SecretScanEnabled: false,
				AuditChainValid:   false,
				LastAuditVerify:   "0001-01-01T00:00:00Z",
			},
		},
		{
			name: "partial features enabled",
			provider: &staticSecurityProvider{
				owaspEnabled:      true,
				dlpEnabled:        false,
				secretScanEnabled: true,
				auditChainValid:   true,
				lastAuditVerify:   fixedTime,
			},
			wantBody: securityStatusResponse{
				OWASPEnabled:      true,
				DLPEnabled:        false,
				SecretScanEnabled: true,
				AuditChainValid:   true,
				LastAuditVerify:   "2026-01-15T10:30:00Z",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewSecurityHandler(tt.provider)

			r := chi.NewRouter()
			handler.Routes(r)

			req := httptest.NewRequest(http.MethodGet, "/security/status", nil)
			rec := httptest.NewRecorder()

			r.ServeHTTP(rec, req)

			require.Equal(t, http.StatusOK, rec.Code)
			require.Equal(t, "application/json", rec.Header().Get("Content-Type"))

			var got securityStatusResponse
			err := json.NewDecoder(rec.Body).Decode(&got)
			require.NoError(t, err)
			require.Equal(t, tt.wantBody, got)
		})
	}
}

func TestSecurityHandler_RoutesRegistered(t *testing.T) {
	handler := NewSecurityHandler(&staticSecurityProvider{})

	r := chi.NewRouter()
	handler.Routes(r)

	req := httptest.NewRequest(http.MethodGet, "/security/status", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	// Should get 200, not 404/405.
	require.Equal(t, http.StatusOK, rec.Code)
}
