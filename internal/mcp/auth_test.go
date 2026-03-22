package mcp

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuth_ValidKey(t *testing.T) {
	a := NewAuthenticator("test-key-12345")
	err := a.Validate("test-key-12345")
	require.NoError(t, err)
}

func TestAuth_InvalidKey(t *testing.T) {
	a := NewAuthenticator("test-key-12345")
	err := a.Validate("wrong-key")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrUnauthorized)
}

func TestAuth_EmptyConfigAllowsAll(t *testing.T) {
	a := NewAuthenticator("")
	err := a.Validate("any-key")
	require.NoError(t, err)

	err = a.Validate("")
	require.NoError(t, err)
}

func TestAuth_ConstantTimeComparison(t *testing.T) {
	// Verify different-length keys also fail (constant-time compare).
	a := NewAuthenticator("short")
	err := a.Validate("a-much-longer-key-value")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrUnauthorized)
}
