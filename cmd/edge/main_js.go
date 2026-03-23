//go:build js && wasm

// Package main provides the WASM entry point for Apiloom edge blocks.
// Compile with: GOARCH=wasm GOOS=js CGO_ENABLED=0 go build -o apiloom-edge.wasm ./cmd/edge/
//
// Exports two global JS functions for Cloudflare Workers:
//   - apiloom_validate_jwt(tokenStr, jwksJSON, issuer, audience) -> {allowed, reason}
//   - apiloom_check_ratelimit(key, limitPerMin, windowJSON) -> {allowed, remaining, updated_window}
package main

import (
	"syscall/js"

	"github.com/flexgateway/flexgateway/internal/block/edgeauth"
	"github.com/flexgateway/flexgateway/internal/block/edgeratelimit"
)

func main() {
	js.Global().Set("apiloom_validate_jwt", js.FuncOf(validateJWT))
	js.Global().Set("apiloom_check_ratelimit", js.FuncOf(checkRateLimit))
	// Block forever — WASM module stays alive for the lifetime of the Worker.
	select {}
}

// validateJWT is the JS-exported wrapper for edgeauth.ValidateJWT.
// Args: tokenStr (string), jwksJSON (string), issuer (string), audience (string)
// Returns: {allowed: bool, reason: string}
func validateJWT(_ js.Value, args []js.Value) any {
	if len(args) != 4 {
		return map[string]any{"allowed": false, "reason": "invalid args: expected 4"}
	}
	tokenStr := args[0].String()
	jwksJSON := []byte(args[1].String())
	issuer := args[2].String()
	audience := args[3].String()

	allowed, reason := edgeauth.ValidateJWT(tokenStr, jwksJSON, issuer, audience)
	return map[string]any{"allowed": allowed, "reason": reason}
}

// checkRateLimit is the JS-exported wrapper for edgeratelimit.Check.
// Args: key (string), limitPerMin (int), windowJSON (string)
// Returns: {allowed: bool, remaining: int, updated_window: string}
func checkRateLimit(_ js.Value, args []js.Value) any {
	if len(args) != 3 {
		return map[string]any{"allowed": false, "remaining": 0, "updated_window": "{}"}
	}
	key := args[0].String()
	limitPerMin := args[1].Int()
	windowJSON := []byte(args[2].String())

	allowed, remaining, updatedWindow := edgeratelimit.Check(key, limitPerMin, windowJSON)
	return map[string]any{
		"allowed":        allowed,
		"remaining":      remaining,
		"updated_window": string(updatedWindow),
	}
}
