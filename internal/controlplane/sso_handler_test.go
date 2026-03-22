package controlplane

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/identity"
)

// --- Mock SSO config store ---

type mockSSOConfigStore struct {
	configs   map[uuid.UUID]*identity.SSOConfig
	upsertFn func(orgID uuid.UUID, cfg identity.SSOConfig) error
	deleteFn func(orgID uuid.UUID) error
}

func newMockSSOStore() *mockSSOConfigStore {
	return &mockSSOConfigStore{
		configs: make(map[uuid.UUID]*identity.SSOConfig),
	}
}

func (m *mockSSOConfigStore) GetSSOConfig(orgID uuid.UUID) (*identity.SSOConfig, error) {
	cfg, ok := m.configs[orgID]
	if !ok {
		return nil, ErrSSONotConfigured
	}
	return cfg, nil
}

func (m *mockSSOConfigStore) UpsertSSOConfig(orgID uuid.UUID, cfg identity.SSOConfig) error {
	if m.upsertFn != nil {
		return m.upsertFn(orgID, cfg)
	}
	m.configs[orgID] = &cfg
	return nil
}

func (m *mockSSOConfigStore) DeleteSSOConfig(orgID uuid.UUID) error {
	if m.deleteFn != nil {
		return m.deleteFn(orgID)
	}
	delete(m.configs, orgID)
	return nil
}

// --- Test helpers ---

var testOrgID = uuid.MustParse("00000000-0000-0000-0000-000000000001")

func ssoRouter(store SSOConfigStore) *chi.Mux {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := config.ContextWithOrg(r.Context(), testOrgID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	h := NewSSOHandler(store)
	r.Route("/sso", h.Routes)
	return r
}

// --- Tests ---

func TestSSOHandler_GetConfig(t *testing.T) {
	t.Run("returns 404 when no config exists", func(t *testing.T) {
		store := newMockSSOStore()
		router := ssoRouter(store)

		req := httptest.NewRequest(http.MethodGet, "/sso/config", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("returns config with secrets redacted", func(t *testing.T) {
		store := newMockSSOStore()
		store.configs[testOrgID] = &identity.SSOConfig{
			Provider: identity.ProviderOIDC,
			OIDCConfig: &identity.OIDCConfig{
				IssuerURL:    "https://idp.example.com",
				ClientID:     "my-client",
				ClientSecret: "super-secret-value",
				RedirectURL:  "https://app.example.com/callback",
			},
		}
		router := ssoRouter(store)

		req := httptest.NewRequest(http.MethodGet, "/sso/config", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp SSOConfigResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "oidc", resp.Provider)
		assert.Equal(t, "https://idp.example.com", resp.OIDC.IssuerURL)
		assert.Equal(t, "my-client", resp.OIDC.ClientID)
		// Secret must not appear in response.
		assert.NotContains(t, w.Body.String(), "super-secret-value")
	})

	t.Run("returns SAML config without secrets", func(t *testing.T) {
		store := newMockSSOStore()
		store.configs[testOrgID] = &identity.SSOConfig{
			Provider: identity.ProviderSAML,
			SAMLConfig: &identity.SAMLConfig{
				IDPMetadataURL: "https://idp.example.com/metadata",
				SPEntityID:     "https://sp.example.com",
				ACSURL:         "https://sp.example.com/acs",
			},
		}
		router := ssoRouter(store)

		req := httptest.NewRequest(http.MethodGet, "/sso/config", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp SSOConfigResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "saml", resp.Provider)
		assert.Equal(t, "https://idp.example.com/metadata", resp.SAML.IDPMetadataURL)
	})
}

func TestSSOHandler_UpsertConfig(t *testing.T) {
	t.Run("rejects invalid provider type", func(t *testing.T) {
		store := newMockSSOStore()
		router := ssoRouter(store)

		body := `{"provider":"ldap"}`
		req := httptest.NewRequest(http.MethodPut, "/sso/config", bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "provider must be")
	})

	t.Run("rejects OIDC without oidc_config", func(t *testing.T) {
		store := newMockSSOStore()
		router := ssoRouter(store)

		body := `{"provider":"oidc"}`
		req := httptest.NewRequest(http.MethodPut, "/sso/config", bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "oidc_config is required")
	})

	t.Run("rejects SAML without saml_config", func(t *testing.T) {
		store := newMockSSOStore()
		router := ssoRouter(store)

		body := `{"provider":"saml"}`
		req := httptest.NewRequest(http.MethodPut, "/sso/config", bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "saml_config is required")
	})

	t.Run("rejects OIDC with invalid issuer URL", func(t *testing.T) {
		store := newMockSSOStore()
		router := ssoRouter(store)

		body := `{"provider":"oidc","oidc_config":{"issuer_url":"http://127.0.0.1:1","client_id":"c","client_secret":"s","redirect_url":"http://localhost/cb"}}`
		req := httptest.NewRequest(http.MethodPut, "/sso/config", bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "OIDC config validation failed")
	})

	t.Run("rejects invalid JSON", func(t *testing.T) {
		store := newMockSSOStore()
		router := ssoRouter(store)

		req := httptest.NewRequest(http.MethodPut, "/sso/config", bytes.NewBufferString("{invalid"))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestSSOHandler_DeleteConfig(t *testing.T) {
	t.Run("deletes existing config", func(t *testing.T) {
		store := newMockSSOStore()
		store.configs[testOrgID] = &identity.SSOConfig{Provider: identity.ProviderOIDC}
		router := ssoRouter(store)

		req := httptest.NewRequest(http.MethodDelete, "/sso/config", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)
		_, exists := store.configs[testOrgID]
		assert.False(t, exists)
	})
}

func TestSSOHandler_Login(t *testing.T) {
	t.Run("returns 404 when no SSO config", func(t *testing.T) {
		store := newMockSSOStore()
		router := ssoRouter(store)

		req := httptest.NewRequest(http.MethodGet, "/sso/login?state=s&nonce=n", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestSSOHandler_Callback(t *testing.T) {
	t.Run("returns 404 when no SSO config", func(t *testing.T) {
		store := newMockSSOStore()
		router := ssoRouter(store)

		body := `{"id_token":"abc","nonce":"n"}`
		req := httptest.NewRequest(http.MethodPost, "/sso/callback", bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("rejects invalid callback JSON", func(t *testing.T) {
		store := newMockSSOStore()
		store.configs[testOrgID] = &identity.SSOConfig{
			Provider: identity.ProviderOIDC,
			OIDCConfig: &identity.OIDCConfig{
				IssuerURL:    "https://idp.example.com",
				ClientID:     "c",
				ClientSecret: "s",
				RedirectURL:  "http://localhost/cb",
			},
		}
		router := ssoRouter(store)

		req := httptest.NewRequest(http.MethodPost, "/sso/callback", bytes.NewBufferString("{invalid"))
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		// Will fail at SSO manager init (invalid issuer) or JSON parse.
		// Either 400 or 500 is acceptable for this edge case.
		assert.True(t, w.Code >= 400)
	})
}
