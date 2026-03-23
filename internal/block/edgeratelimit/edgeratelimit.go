//go:build !cgo

// Package edgeratelimit provides a pure-function sliding-window rate limit check for CDN edge deployment.
// Designed to compile to WASM (GOARCH=wasm GOOS=js) with CGO_ENABLED=0.
// The caller is responsible for persisting the updated window state (e.g., in Cloudflare KV).
package edgeratelimit

import (
	"encoding/json"
	"time"
)

const windowSecs int64 = 60

// Check performs a sliding-window rate limit check.
// windowJSON is a JSON-encoded map[string]int of Unix timestamp string -> request count.
// Returns (allowed, remaining, updatedWindowJSON). Pure function — caller persists window state.
// The updated window has stale entries (> 60s ago) pruned and the current second incremented.
func Check(key string, limitPerMin int, windowJSON []byte) (bool, int, []byte) {
	now := time.Now().Unix()

	// Decode the incoming window state. Use int64 keys (as strings via JSON).
	// json.Unmarshal uses map[string]interface{} for JSON objects; we decode to int64 map.
	window := decodeWindow(windowJSON)

	// Prune entries older than 60 seconds.
	cutoff := now - windowSecs
	for ts := range window {
		if ts <= cutoff {
			delete(window, ts)
		}
	}

	// Count requests in the active window.
	total := 0
	for _, count := range window {
		total += count
	}

	if total >= limitPerMin {
		// Over limit — encode pruned window (don't add current request).
		updated := encodeWindow(window)
		return false, 0, updated
	}

	// Under limit — record the current request in this second's bucket.
	window[now]++
	total++

	remaining := limitPerMin - total
	if remaining < 0 {
		remaining = 0
	}

	updated := encodeWindow(window)
	return true, remaining, updated
}

// decodeWindow parses a JSON-encoded window map. Returns empty map on any error.
// JSON keys are strings (int64 timestamps as decimal strings).
func decodeWindow(data []byte) map[int64]int {
	out := make(map[int64]int)
	if len(data) == 0 {
		return out
	}

	// json.Unmarshal with map[string]int handles timestamp keys as strings.
	var raw map[string]int
	if err := json.Unmarshal(data, &raw); err != nil {
		return out
	}
	for k, v := range raw {
		var ts int64
		if _, err := parseInt64(k, &ts); err == nil {
			out[ts] = v
		}
	}
	return out
}

// encodeWindow serializes the window map to JSON with int64 keys as string keys.
func encodeWindow(window map[int64]int) []byte {
	// Convert int64 keys to strings for JSON encoding.
	raw := make(map[string]int, len(window))
	for k, v := range window {
		raw[int64ToStr(k)] = v
	}
	b, err := json.Marshal(raw)
	if err != nil {
		return []byte("{}")
	}
	return b
}

// parseInt64 parses a decimal string into an int64.
func parseInt64(s string, out *int64) (int, error) {
	var n int64
	neg := false
	i := 0
	if len(s) == 0 {
		return 0, errInvalidNum
	}
	if s[0] == '-' {
		neg = true
		i++
	}
	if i >= len(s) {
		return 0, errInvalidNum
	}
	for ; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return 0, errInvalidNum
		}
		n = n*10 + int64(c-'0')
	}
	if neg {
		n = -n
	}
	*out = n
	return len(s), nil
}

// int64ToStr converts an int64 to its decimal string representation.
func int64ToStr(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	buf := [20]byte{}
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// errInvalidNum is a sentinel error for parseInt64.
var errInvalidNum = &parseError{}

type parseError struct{}

func (*parseError) Error() string { return "invalid number" }
