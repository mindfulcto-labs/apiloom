package mcp

import (
	"crypto/subtle"
	"errors"
)

// ErrUnauthorized is returned when API key validation fails.
var ErrUnauthorized = errors.New("unauthorized: invalid API key")

// Authenticator validates MCP session API keys using constant-time comparison.
type Authenticator struct {
	apiKey string
}

// NewAuthenticator creates an authenticator. If apiKey is empty, all requests
// are allowed (dev mode).
func NewAuthenticator(apiKey string) *Authenticator {
	return &Authenticator{apiKey: apiKey}
}

// Validate checks the provided key against the configured key.
// Returns nil if valid, ErrUnauthorized if invalid.
// If no key is configured (dev mode), all keys are accepted.
func (a *Authenticator) Validate(providedKey string) error {
	if a.apiKey == "" {
		return nil // dev mode: no auth required
	}
	if subtle.ConstantTimeCompare([]byte(a.apiKey), []byte(providedKey)) != 1 {
		return ErrUnauthorized
	}
	return nil
}
