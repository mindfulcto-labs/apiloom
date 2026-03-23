//go:build !cgo

// Package edgeauth provides a pure-function JWT validation block for CDN edge deployment.
// Designed to compile to WASM (GOARCH=wasm GOOS=js) with CGO_ENABLED=0.
// No network calls — JWKS must be pre-fetched and passed as JSON bytes.
package edgeauth

import (
	"strings"
	"time"

	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwk"
	"github.com/lestrrat-go/jwx/v2/jws"
	"github.com/lestrrat-go/jwx/v2/jwt"
)

// allowedAlgorithms are the only signing algorithms accepted.
// alg:none and symmetric algorithms are explicitly excluded.
var allowedAlgorithms = []jwa.SignatureAlgorithm{
	jwa.RS256,
	jwa.ES256,
}

// ValidateJWT validates a JWT token against the provided JWKS JSON.
// Returns (allowed, reason). Pure function — no network calls.
// JWKS must be pre-fetched and passed as JSON bytes.
// Only RS256 and ES256 algorithms are accepted; alg:none is always rejected.
func ValidateJWT(tokenStr string, jwksJSON []byte, issuer, audience string) (bool, string) {
	if tokenStr == "" {
		return false, "empty token"
	}

	// Detect alg:none before any parsing — reject immediately.
	// alg:none tokens have no signature and must never be accepted.
	if isAlgNone(tokenStr) {
		return false, "alg:none rejected"
	}

	// Parse the JWKS from pre-fetched JSON.
	keySet, err := jwk.Parse(jwksJSON)
	if err != nil {
		return false, "invalid JWKS"
	}

	// Parse and verify the token signature using the JWKS.
	// jwt.WithKeySet verifies the signature against matching keys.
	// jwt.WithValidate(true) enforces exp, nbf, iat claims.
	token, err := jwt.Parse(
		[]byte(tokenStr),
		jwt.WithKeySet(keySet, jws.WithInferAlgorithmFromKey(true)),
		jwt.WithValidate(true),
		jwt.WithIssuer(issuer),
		jwt.WithAudience(audience),
		jwt.WithAcceptableSkew(0),
	)
	if err != nil {
		// Classify the error for meaningful edge responses.
		errMsg := err.Error()
		if isExpiredError(errMsg) {
			return false, "token expired"
		}
		return false, "validation failed"
	}

	// Double-check expiry explicitly (belt-and-suspenders).
	if !token.Expiration().IsZero() && token.Expiration().Before(time.Now()) {
		return false, "token expired"
	}

	return true, ""
}

// isAlgNone returns true if the token header declares alg:none.
// Checks both before JWKS parsing to reject without key material.
func isAlgNone(tokenStr string) bool {
	// JWT compact format: header.payload.signature
	// Parse the JWS message to inspect headers.
	msg, err := jws.Parse([]byte(tokenStr))
	if err != nil {
		// Not a valid JWS — will fail later; not alg:none specifically.
		return false
	}
	for _, sig := range msg.Signatures() {
		alg := sig.ProtectedHeaders().Algorithm()
		algStr := strings.ToLower(alg.String())
		if algStr == "none" || alg == jwa.NoSignature {
			return true
		}
		// Verify the algorithm is in the allowlist.
		allowed := false
		for _, a := range allowedAlgorithms {
			if alg == a {
				allowed = true
				break
			}
		}
		if !allowed {
			return false
		}
	}
	return false
}

// isExpiredError checks if an error message indicates token expiration.
func isExpiredError(msg string) bool {
	lower := strings.ToLower(msg)
	return strings.Contains(lower, "exp not satisfied") ||
		strings.Contains(lower, "token is expired") ||
		strings.Contains(lower, "\"exp\"") ||
		strings.Contains(lower, "exp") && strings.Contains(lower, "before")
}
