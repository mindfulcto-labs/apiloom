package controlplane

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

// SecurityStatusProvider reports the current state of security features.
// Implementations should perform lightweight checks (config reads, not full chain verification).
type SecurityStatusProvider interface {
	OWASPEnabled() bool
	DLPEnabled() bool
	SecretScanEnabled() bool
	AuditChainValid() bool
	LastAuditVerify() time.Time
}

// SecurityHandler serves security status endpoints.
type SecurityHandler struct {
	provider SecurityStatusProvider
}

// NewSecurityHandler creates a SecurityHandler backed by the given provider.
func NewSecurityHandler(provider SecurityStatusProvider) *SecurityHandler {
	return &SecurityHandler{provider: provider}
}

// Routes mounts security endpoints on the given router.
func (h *SecurityHandler) Routes(r chi.Router) {
	r.Route("/security", func(r chi.Router) {
		r.Get("/status", h.HandleStatus)
	})
}

// securityStatusResponse is the JSON response for the security status endpoint.
type securityStatusResponse struct {
	OWASPEnabled     bool   `json:"owasp_enabled"`
	DLPEnabled       bool   `json:"dlp_enabled"`
	SecretScanEnabled bool  `json:"secret_scan_enabled"`
	AuditChainValid  bool   `json:"audit_chain_valid"`
	LastAuditVerify  string `json:"last_audit_verify"`
}

// HandleStatus returns the current security feature status.
func (h *SecurityHandler) HandleStatus(w http.ResponseWriter, _ *http.Request) {
	resp := securityStatusResponse{
		OWASPEnabled:      h.provider.OWASPEnabled(),
		DLPEnabled:        h.provider.DLPEnabled(),
		SecretScanEnabled: h.provider.SecretScanEnabled(),
		AuditChainValid:   h.provider.AuditChainValid(),
		LastAuditVerify:   h.provider.LastAuditVerify().UTC().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, `{"error":"encoding response"}`, http.StatusInternalServerError)
	}
}

// staticSecurityProvider is a simple SecurityStatusProvider backed by fixed values.
// Used when no live security configuration is available (e.g., testing).
type staticSecurityProvider struct {
	owaspEnabled     bool
	dlpEnabled       bool
	secretScanEnabled bool
	auditChainValid  bool
	lastAuditVerify  time.Time
}

func (s *staticSecurityProvider) OWASPEnabled() bool       { return s.owaspEnabled }
func (s *staticSecurityProvider) DLPEnabled() bool         { return s.dlpEnabled }
func (s *staticSecurityProvider) SecretScanEnabled() bool  { return s.secretScanEnabled }
func (s *staticSecurityProvider) AuditChainValid() bool    { return s.auditChainValid }
func (s *staticSecurityProvider) LastAuditVerify() time.Time { return s.lastAuditVerify }
