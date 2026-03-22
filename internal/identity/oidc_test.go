package identity

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testOIDCServer creates a fake OIDC IdP with .well-known, JWKS, and token endpoints.
func testOIDCServer(t *testing.T) (*httptest.Server, jwk.Key) {
	t.Helper()

	privKey, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	jwkKey, err := jwk.FromRaw(privKey)
	require.NoError(t, err)
	require.NoError(t, jwkKey.Set(jwk.KeyIDKey, "test-key-1"))
	require.NoError(t, jwkKey.Set(jwk.AlgorithmKey, jwa.RS256))

	pubKey, err := jwk.FromRaw(privKey.Public())
	require.NoError(t, err)
	require.NoError(t, pubKey.Set(jwk.KeyIDKey, "test-key-1"))
	require.NoError(t, pubKey.Set(jwk.AlgorithmKey, jwa.RS256))

	pubSet := jwk.NewSet()
	require.NoError(t, pubSet.AddKey(pubKey))

	mux := http.NewServeMux()
	var serverURL string

	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"issuer":                 serverURL,
			"authorization_endpoint": serverURL + "/authorize",
			"token_endpoint":         serverURL + "/token",
			"jwks_uri":               serverURL + "/jwks",
		})
	})

	mux.HandleFunc("/jwks", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(pubSet)
	})

	srv := httptest.NewServer(mux)
	serverURL = srv.URL
	t.Cleanup(srv.Close)

	return srv, jwkKey
}

// signTestToken creates a signed JWT for testing.
func signTestToken(t *testing.T, key jwk.Key, claims map[string]interface{}) []byte {
	t.Helper()

	builder := jwt.New()
	for k, v := range claims {
		require.NoError(t, builder.Set(k, v))
	}

	signed, err := jwt.Sign(builder, jwt.WithKey(jwa.RS256, key))
	require.NoError(t, err)
	return signed
}

func TestNewOIDCClient(t *testing.T) {
	srv, _ := testOIDCServer(t)

	tests := []struct {
		name    string
		cfg     OIDCConfig
		wantErr bool
	}{
		{
			name: "valid config discovers endpoints",
			cfg: OIDCConfig{
				IssuerURL:    srv.URL,
				ClientID:     "test-client",
				ClientSecret: "test-secret",
				RedirectURL:  "http://localhost/callback",
			},
			wantErr: false,
		},
		{
			name: "invalid issuer URL fails discovery",
			cfg: OIDCConfig{
				IssuerURL:    "http://127.0.0.1:1",
				ClientID:     "test-client",
				ClientSecret: "test-secret",
				RedirectURL:  "http://localhost/callback",
			},
			wantErr: true,
		},
		{
			name: "empty issuer URL fails",
			cfg: OIDCConfig{
				IssuerURL:    "",
				ClientID:     "test-client",
				ClientSecret: "test-secret",
				RedirectURL:  "http://localhost/callback",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewOIDCClient(tt.cfg)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, client)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, client)
			}
		})
	}
}

func TestOIDCClient_AuthURL(t *testing.T) {
	srv, _ := testOIDCServer(t)

	client, err := NewOIDCClient(OIDCConfig{
		IssuerURL:    srv.URL,
		ClientID:     "test-client",
		ClientSecret: "test-secret",
		RedirectURL:  "http://localhost/callback",
	})
	require.NoError(t, err)

	authURL := client.AuthURL("test-state", "test-nonce")
	assert.Contains(t, authURL, "/authorize")
	assert.Contains(t, authURL, "client_id=test-client")
	assert.Contains(t, authURL, "state=test-state")
	assert.Contains(t, authURL, "nonce=test-nonce")
	assert.Contains(t, authURL, "response_type=code")
	assert.Contains(t, authURL, "scope=openid")
}

func TestOIDCClient_ValidateIDToken(t *testing.T) {
	srv, key := testOIDCServer(t)

	client, err := NewOIDCClient(OIDCConfig{
		IssuerURL:    srv.URL,
		ClientID:     "test-client",
		ClientSecret: "test-secret",
		RedirectURL:  "http://localhost/callback",
	})
	require.NoError(t, err)

	ctx := context.Background()

	t.Run("valid token returns user info", func(t *testing.T) {
		token := signTestToken(t, key, map[string]interface{}{
			"iss":    srv.URL,
			"aud":    []string{"test-client"},
			"sub":    "user-123",
			"exp":    time.Now().Add(time.Hour).Unix(),
			"iat":    time.Now().Unix(),
			"nonce":  "test-nonce",
			"email":  "user@example.com",
			"name":   "Test User",
			"groups": []string{"admin", "dev"},
		})

		info, err := client.ValidateIDToken(ctx, string(token), "test-nonce")
		require.NoError(t, err)
		assert.Equal(t, "user-123", info.Subject)
		assert.Equal(t, "user@example.com", info.Email)
		assert.Equal(t, "Test User", info.Name)
		assert.Equal(t, []string{"admin", "dev"}, info.Groups)
	})

	t.Run("expired token rejected", func(t *testing.T) {
		token := signTestToken(t, key, map[string]interface{}{
			"iss":   srv.URL,
			"aud":   []string{"test-client"},
			"sub":   "user-123",
			"exp":   time.Now().Add(-time.Hour).Unix(),
			"iat":   time.Now().Add(-2 * time.Hour).Unix(),
			"nonce": "test-nonce",
		})

		_, err := client.ValidateIDToken(ctx, string(token), "test-nonce")
		assert.Error(t, err)
	})

	t.Run("wrong audience rejected", func(t *testing.T) {
		token := signTestToken(t, key, map[string]interface{}{
			"iss":   srv.URL,
			"aud":   []string{"wrong-client"},
			"sub":   "user-123",
			"exp":   time.Now().Add(time.Hour).Unix(),
			"iat":   time.Now().Unix(),
			"nonce": "test-nonce",
		})

		_, err := client.ValidateIDToken(ctx, string(token), "test-nonce")
		assert.Error(t, err)
	})

	t.Run("wrong nonce rejected", func(t *testing.T) {
		token := signTestToken(t, key, map[string]interface{}{
			"iss":   srv.URL,
			"aud":   []string{"test-client"},
			"sub":   "user-123",
			"exp":   time.Now().Add(time.Hour).Unix(),
			"iat":   time.Now().Unix(),
			"nonce": "wrong-nonce",
		})

		_, err := client.ValidateIDToken(ctx, string(token), "test-nonce")
		assert.Error(t, err)
	})

	t.Run("wrong issuer rejected", func(t *testing.T) {
		token := signTestToken(t, key, map[string]interface{}{
			"iss":   "https://evil.example.com",
			"aud":   []string{"test-client"},
			"sub":   "user-123",
			"exp":   time.Now().Add(time.Hour).Unix(),
			"iat":   time.Now().Unix(),
			"nonce": "test-nonce",
		})

		_, err := client.ValidateIDToken(ctx, string(token), "test-nonce")
		assert.Error(t, err)
	})
}
