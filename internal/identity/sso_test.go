package identity

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSSOManager_Authenticate(t *testing.T) {
	srv, _ := testOIDCServer(t)
	_, cert := testSAMLCert(t)
	samlSrv := testSAMLMetadataServer(t, cert)

	orgID := uuid.New()
	samlOrgID := uuid.New()
	unknownOrgID := uuid.New()

	configs := map[uuid.UUID]SSOConfig{
		orgID: {
			Provider: ProviderOIDC,
			OIDCConfig: &OIDCConfig{
				IssuerURL:    srv.URL,
				ClientID:     "test-client",
				ClientSecret: "test-secret",
				RedirectURL:  "http://localhost/callback",
			},
		},
		samlOrgID: {
			Provider: ProviderSAML,
			SAMLConfig: &SAMLConfig{
				IDPMetadataURL: samlSrv.URL + "/metadata",
				SPEntityID:     "https://sp.example.com",
				ACSURL:         "https://sp.example.com/acs",
			},
		},
	}

	mgr, err := NewSSOManager(configs)
	require.NoError(t, err)

	ctx := context.Background()

	t.Run("OIDC org returns auth URL", func(t *testing.T) {
		authURL, err := mgr.Authenticate(ctx, orgID, "state-1", "nonce-1")
		require.NoError(t, err)
		assert.Contains(t, authURL, "/authorize")
		assert.Contains(t, authURL, "client_id=test-client")
	})

	t.Run("SAML org returns auth URL", func(t *testing.T) {
		authURL, err := mgr.Authenticate(ctx, samlOrgID, "relay-state", "")
		require.NoError(t, err)
		assert.Contains(t, authURL, "SAMLRequest=")
	})

	t.Run("unknown org returns error", func(t *testing.T) {
		_, err := mgr.Authenticate(ctx, unknownOrgID, "state", "nonce")
		assert.Error(t, err)
	})
}

func TestSSOManager_HandleCallback_OIDC(t *testing.T) {
	srv, key := testOIDCServer(t)

	orgID := uuid.New()
	configs := map[uuid.UUID]SSOConfig{
		orgID: {
			Provider: ProviderOIDC,
			OIDCConfig: &OIDCConfig{
				IssuerURL:    srv.URL,
				ClientID:     "test-client",
				ClientSecret: "test-secret",
				RedirectURL:  "http://localhost/callback",
			},
		},
	}

	mgr, err := NewSSOManager(configs)
	require.NoError(t, err)

	ctx := context.Background()

	t.Run("valid OIDC id_token in params yields user info", func(t *testing.T) {
		token := signTestToken(t, key, map[string]interface{}{
			"iss":    srv.URL,
			"aud":    []string{"test-client"},
			"sub":    "user-789",
			"exp":    testTimeFromNow(t, 3600),
			"iat":    testTimeFromNow(t, 0),
			"nonce":  "cb-nonce",
			"email":  "sso@example.com",
			"name":   "SSO User",
			"groups": []string{"eng"},
		})

		params := map[string]string{
			"id_token": string(token),
			"nonce":    "cb-nonce",
		}

		info, err := mgr.HandleCallback(ctx, orgID, params)
		require.NoError(t, err)
		assert.Equal(t, "user-789", info.Subject)
		assert.Equal(t, "sso@example.com", info.Email)
		assert.Equal(t, orgID, info.OrgID)
	})
}

func TestUserInfo_Fields(t *testing.T) {
	orgID := uuid.New()
	info := UserInfo{
		Subject: "sub-1",
		Email:   "a@b.com",
		Name:    "Alice",
		Groups:  []string{"admin"},
		OrgID:   orgID,
	}

	assert.Equal(t, "sub-1", info.Subject)
	assert.Equal(t, "a@b.com", info.Email)
	assert.Equal(t, "Alice", info.Name)
	assert.Equal(t, []string{"admin"}, info.Groups)
	assert.Equal(t, orgID, info.OrgID)
}

// testTimeFromNow returns a Unix timestamp offset from now in seconds.
func testTimeFromNow(t *testing.T, offsetSec int64) int64 {
	t.Helper()
	return timeNowUTC().Unix() + offsetSec
}
