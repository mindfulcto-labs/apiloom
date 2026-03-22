package controlplane

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/identity"
)

// ErrSSONotConfigured is returned when no SSO configuration exists for an org.
var ErrSSONotConfigured = errors.New("SSO not configured")

const maxSSOConfigBody = 16 * 1024

// SSOConfigStore persists per-org SSO configuration.
type SSOConfigStore interface {
	GetSSOConfig(orgID uuid.UUID) (*identity.SSOConfig, error)
	UpsertSSOConfig(orgID uuid.UUID, cfg identity.SSOConfig) error
	DeleteSSOConfig(orgID uuid.UUID) error
}

// SSOHandler handles SSO configuration CRUD and login/callback flows.
type SSOHandler struct {
	store SSOConfigStore
}

// NewSSOHandler creates an SSOHandler with the given store.
func NewSSOHandler(store SSOConfigStore) *SSOHandler {
	return &SSOHandler{store: store}
}

// Routes mounts SSO endpoints on the given router.
func (h *SSOHandler) Routes(r chi.Router) {
	r.Get("/config", h.HandleGetConfig)
	r.Put("/config", h.HandleUpsertConfig)
	r.Delete("/config", h.HandleDeleteConfig)
	r.Get("/login", h.HandleLogin)
	r.Post("/callback", h.HandleCallback)
}

// SSOConfigResponse is the API response for SSO config (secrets redacted).
type SSOConfigResponse struct {
	Provider string          `json:"provider"`
	OIDC     *OIDCConfigView `json:"oidc_config,omitempty"`
	SAML     *SAMLConfigView `json:"saml_config,omitempty"`
}

// OIDCConfigView redacts client_secret.
type OIDCConfigView struct {
	IssuerURL   string `json:"issuer_url"`
	ClientID    string `json:"client_id"`
	RedirectURL string `json:"redirect_url"`
}

// SAMLConfigView shows SAML config without secrets.
type SAMLConfigView struct {
	IDPMetadataURL string `json:"idp_metadata_url"`
	SPEntityID     string `json:"sp_entity_id"`
	ACSURL         string `json:"acs_url"`
}

// SSOConfigRequest is the API request body for upserting SSO config.
type SSOConfigRequest struct {
	Provider   string               `json:"provider"`
	OIDCConfig *identity.OIDCConfig `json:"oidc_config,omitempty"`
	SAMLConfig *identity.SAMLConfig `json:"saml_config,omitempty"`
}

// HandleGetConfig returns the org's SSO configuration with secrets redacted.
func (h *SSOHandler) HandleGetConfig(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		http.Error(w, `{"error":"organization context required"}`, http.StatusBadRequest)
		return
	}

	cfg, err := h.store.GetSSOConfig(orgID)
	if err != nil {
		http.Error(w, `{"error":"SSO not configured"}`, http.StatusNotFound)
		return
	}

	resp := toConfigView(cfg)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// HandleUpsertConfig creates or updates the org's SSO configuration.
// It validates the config by attempting OIDC discovery or SAML metadata fetch.
func (h *SSOHandler) HandleUpsertConfig(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		http.Error(w, `{"error":"organization context required"}`, http.StatusBadRequest)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, maxSSOConfigBody))
	if err != nil {
		http.Error(w, `{"error":"failed to read request body"}`, http.StatusBadRequest)
		return
	}

	var req SSOConfigRequest
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, `{"error":"invalid JSON"}`, http.StatusBadRequest)
		return
	}

	// Validate provider type.
	providerType := identity.ProviderType(req.Provider)
	if providerType != identity.ProviderOIDC && providerType != identity.ProviderSAML {
		http.Error(w, `{"error":"provider must be \"oidc\" or \"saml\""}`, http.StatusBadRequest)
		return
	}

	ssoCfg := identity.SSOConfig{Provider: providerType}

	// Validate by attempting discovery/metadata fetch.
	switch providerType {
	case identity.ProviderOIDC:
		if req.OIDCConfig == nil {
			http.Error(w, `{"error":"oidc_config is required for OIDC provider"}`, http.StatusBadRequest)
			return
		}
		if _, err := identity.NewOIDCClient(*req.OIDCConfig); err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"OIDC config validation failed: %s"}`, err.Error()), http.StatusBadRequest)
			return
		}
		ssoCfg.OIDCConfig = req.OIDCConfig

	case identity.ProviderSAML:
		if req.SAMLConfig == nil {
			http.Error(w, `{"error":"saml_config is required for SAML provider"}`, http.StatusBadRequest)
			return
		}
		if _, err := identity.NewSAMLProvider(*req.SAMLConfig); err != nil {
			http.Error(w, fmt.Sprintf(`{"error":"SAML config validation failed: %s"}`, err.Error()), http.StatusBadRequest)
			return
		}
		ssoCfg.SAMLConfig = req.SAMLConfig
	}

	if err := h.store.UpsertSSOConfig(orgID, ssoCfg); err != nil {
		http.Error(w, `{"error":"failed to save SSO config"}`, http.StatusInternalServerError)
		return
	}

	resp := toConfigView(&ssoCfg)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

// HandleDeleteConfig removes the org's SSO configuration.
func (h *SSOHandler) HandleDeleteConfig(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		http.Error(w, `{"error":"organization context required"}`, http.StatusBadRequest)
		return
	}

	if err := h.store.DeleteSSOConfig(orgID); err != nil {
		http.Error(w, `{"error":"failed to delete SSO config"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// HandleLogin redirects to the configured IdP for the org.
func (h *SSOHandler) HandleLogin(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		http.Error(w, `{"error":"organization context required"}`, http.StatusBadRequest)
		return
	}

	cfg, err := h.store.GetSSOConfig(orgID)
	if err != nil {
		http.Error(w, `{"error":"SSO not configured for this organization"}`, http.StatusNotFound)
		return
	}

	// Build a single-org SSO manager for the redirect.
	configs := map[uuid.UUID]identity.SSOConfig{orgID: *cfg}
	mgr, err := identity.NewSSOManager(configs)
	if err != nil {
		http.Error(w, `{"error":"failed to initialize SSO provider"}`, http.StatusInternalServerError)
		return
	}

	state := r.URL.Query().Get("state")
	nonce := r.URL.Query().Get("nonce")

	authURL, err := mgr.Authenticate(r.Context(), orgID, state, nonce)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"SSO login failed: %s"}`, err.Error()), http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, authURL, http.StatusFound)
}

// HandleCallback processes the IdP callback and returns a session token.
func (h *SSOHandler) HandleCallback(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		http.Error(w, `{"error":"organization context required"}`, http.StatusBadRequest)
		return
	}

	cfg, err := h.store.GetSSOConfig(orgID)
	if err != nil {
		http.Error(w, `{"error":"SSO not configured for this organization"}`, http.StatusNotFound)
		return
	}

	configs := map[uuid.UUID]identity.SSOConfig{orgID: *cfg}
	mgr, err := identity.NewSSOManager(configs)
	if err != nil {
		http.Error(w, `{"error":"failed to initialize SSO provider"}`, http.StatusInternalServerError)
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, maxSSOConfigBody))
	if err != nil {
		http.Error(w, `{"error":"failed to read callback body"}`, http.StatusBadRequest)
		return
	}

	var params map[string]string
	if err := json.Unmarshal(body, &params); err != nil {
		http.Error(w, `{"error":"invalid callback JSON"}`, http.StatusBadRequest)
		return
	}

	info, err := mgr.HandleCallback(r.Context(), orgID, params)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"SSO callback failed: %s"}`, err.Error()), http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(info)
}

// toConfigView converts internal SSOConfig to API-safe view with secrets redacted.
func toConfigView(cfg *identity.SSOConfig) SSOConfigResponse {
	resp := SSOConfigResponse{Provider: string(cfg.Provider)}

	if cfg.OIDCConfig != nil {
		resp.OIDC = &OIDCConfigView{
			IssuerURL:   cfg.OIDCConfig.IssuerURL,
			ClientID:    cfg.OIDCConfig.ClientID,
			RedirectURL: cfg.OIDCConfig.RedirectURL,
		}
	}
	if cfg.SAMLConfig != nil {
		resp.SAML = &SAMLConfigView{
			IDPMetadataURL: cfg.SAMLConfig.IDPMetadataURL,
			SPEntityID:     cfg.SAMLConfig.SPEntityID,
			ACSURL:         cfg.SAMLConfig.ACSURL,
		}
	}

	return resp
}
