//go:build !cgo

package edgeauth_test

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"testing"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jwt"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/block/edgeauth"
)

// testKeyPair generates an RSA key pair and returns the JWKS JSON (public) and private key.
func testKeyPair(t *testing.T) (jwksJSON []byte, privateKey *rsa.PrivateKey) {
	t.Helper()
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	require.NoError(t, err)

	pubKey, err := jwk.FromRaw(&priv.PublicKey)
	require.NoError(t, err)
	require.NoError(t, pubKey.Set(jwk.KeyIDKey, "test-key-id"))
	require.NoError(t, pubKey.Set(jwk.AlgorithmKey, jwa.RS256))

	set := jwk.NewSet()
	require.NoError(t, set.AddKey(pubKey))

	raw, err := json.Marshal(set)
	require.NoError(t, err)
	return raw, priv
}

// signToken signs a JWT with the given private key and headers.
func signToken(t *testing.T, priv *rsa.PrivateKey, tok jwt.Token) string {
	t.Helper()
	privKey, err := jwk.FromRaw(priv)
	require.NoError(t, err)
	require.NoError(t, privKey.Set(jwk.KeyIDKey, "test-key-id"))

	signed, err := jwt.Sign(tok, jwt.WithKey(jwa.RS256, privKey))
	require.NoError(t, err)
	return string(signed)
}

func TestValidateJWT(t *testing.T) {
	t.Parallel()

	jwksJSON, priv := testKeyPair(t)
	const issuer = "https://example.com"
	const audience = "apiloom"

	validToken := func() jwt.Token {
		tok, err := jwt.NewBuilder().
			Issuer(issuer).
			Audience([]string{audience}).
			Expiration(time.Now().Add(1 * time.Hour)).
			IssuedAt(time.Now()).
			Build()
		require.NoError(t, err)
		return tok
	}

	tests := []struct {
		name          string
		tokenStr      string
		jwksJSON      []byte
		issuer        string
		audience      string
		wantAllowed   bool
		wantReasonSub string // substring match
	}{
		{
			name:        "valid RS256 token",
			tokenStr:    signToken(t, priv, validToken()),
			jwksJSON:    jwksJSON,
			issuer:      issuer,
			audience:    audience,
			wantAllowed: true,
		},
		{
			name: "expired token",
			tokenStr: func() string {
				tok, err := jwt.NewBuilder().
					Issuer(issuer).
					Audience([]string{audience}).
					Expiration(time.Now().Add(-1 * time.Hour)).
					IssuedAt(time.Now().Add(-2 * time.Hour)).
					Build()
				require.NoError(t, err)
				return signToken(t, priv, tok)
			}(),
			jwksJSON:      jwksJSON,
			issuer:        issuer,
			audience:      audience,
			wantAllowed:   false,
			wantReasonSub: "token expired",
		},
		{
			name:          "alg:none rejected",
			tokenStr:      "eyJhbGciOiJub25lIn0.eyJzdWIiOiJ0ZXN0In0.",
			jwksJSON:      jwksJSON,
			issuer:        issuer,
			audience:      audience,
			wantAllowed:   false,
			wantReasonSub: "alg:none rejected",
		},
		{
			name:          "wrong issuer",
			tokenStr:      signToken(t, priv, validToken()),
			jwksJSON:      jwksJSON,
			issuer:        "https://wrong-issuer.com",
			audience:      audience,
			wantAllowed:   false,
			wantReasonSub: "",
		},
		{
			name:          "wrong audience",
			tokenStr:      signToken(t, priv, validToken()),
			jwksJSON:      jwksJSON,
			issuer:        issuer,
			audience:      "wrong-audience",
			wantAllowed:   false,
			wantReasonSub: "",
		},
		{
			name:          "invalid JWKS JSON",
			tokenStr:      signToken(t, priv, validToken()),
			jwksJSON:      []byte("not-valid-json"),
			issuer:        issuer,
			audience:      audience,
			wantAllowed:   false,
			wantReasonSub: "",
		},
		{
			name:          "empty token",
			tokenStr:      "",
			jwksJSON:      jwksJSON,
			issuer:        issuer,
			audience:      audience,
			wantAllowed:   false,
			wantReasonSub: "",
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			allowed, reason := edgeauth.ValidateJWT(tc.tokenStr, tc.jwksJSON, tc.issuer, tc.audience)
			require.Equal(t, tc.wantAllowed, allowed, "allowed mismatch, reason=%q", reason)
			if tc.wantReasonSub != "" {
				require.Contains(t, reason, tc.wantReasonSub)
			}
			if tc.wantAllowed {
				require.Empty(t, reason)
			}
		})
	}
}
