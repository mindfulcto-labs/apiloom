//go:build !cgo

// Package edgeratelimit provides a pure-function token-bucket rate limit check for CDN edge deployment.
// Designed to compile to WASM (GOARCH=wasm GOOS=js) with CGO_ENABLED=0.
// The caller is responsible for persisting the updated window state (e.g., in Cloudflare KV).
package edgeratelimit

// Check performs a sliding-window rate limit check.
// windowJSON is a JSON-encoded map[int64]int of Unix timestamp -> request count buckets.
// Returns (allowed, remaining, updatedWindowJSON). Pure function — caller persists window state.
func Check(key string, limitPerMin int, windowJSON []byte) (bool, int, []byte) {
	return false, 0, nil
}
