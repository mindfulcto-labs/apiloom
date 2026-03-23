//go:build !cgo

// Package edgeauth provides a pure-function JWT validation block for CDN edge deployment.
// Designed to compile to WASM (GOARCH=wasm GOOS=js) with CGO_ENABLED=0.
// No network calls — JWKS must be pre-fetched and passed as JSON bytes.
package edgeauth

// ValidateJWT validates a JWT token against the provided JWKS JSON.
// Returns (allowed, reason). Pure function — no network calls.
// JWKS must be pre-fetched and passed as JSON bytes.
// Only RS256 and ES256 algorithms are accepted; alg:none is always rejected.
func ValidateJWT(tokenStr string, jwksJSON []byte, issuer, audience string) (bool, string) {
	return false, "not implemented"
}
