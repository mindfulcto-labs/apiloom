package apikey

import (
	"github.com/luraproject/lura/v2/proxy"
)

// APIKeyBlock implements the Block interface for API key authentication.
type APIKeyBlock struct{}

// NewAPIKeyBlock creates a new API key authentication block.
func NewAPIKeyBlock(_ ConsumerStore, _ APIKeyConfig) (*APIKeyBlock, error) {
	return nil, nil
}

// Name returns the block identifier.
func (b *APIKeyBlock) Name() string {
	return ""
}

// Middleware returns the Lura proxy middleware for API key authentication.
func (b *APIKeyBlock) Middleware() proxy.Middleware {
	return nil
}

// Stop gracefully shuts down the block, draining pending last-used updates.
func (b *APIKeyBlock) Stop() error {
	return nil
}
