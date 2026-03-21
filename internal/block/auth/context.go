// Package auth provides authentication block implementations and consumer context helpers.
package auth

import (
	"context"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// ctxKeyConsumer is the unexported typed context key for consumer identity.
type ctxKeyConsumer struct{}

// ctxKeyAPIKey is the unexported typed context key for the authenticated API key.
type ctxKeyAPIKey struct{}

// SetConsumer attaches a consumer to the context for downstream handlers.
func SetConsumer(ctx context.Context, consumer *domain.Consumer) context.Context {
	return context.WithValue(ctx, ctxKeyConsumer{}, consumer)
}

// GetConsumer retrieves the consumer from the context. Returns nil if no
// consumer is present or if the value has the wrong type.
func GetConsumer(ctx context.Context) *domain.Consumer {
	v, ok := ctx.Value(ctxKeyConsumer{}).(*domain.Consumer)
	if !ok {
		return nil
	}
	return v
}

// SetAPIKey attaches an API key to the context for downstream handlers
// (e.g., rate limit override resolution).
func SetAPIKey(ctx context.Context, key *domain.APIKey) context.Context {
	return context.WithValue(ctx, ctxKeyAPIKey{}, key)
}

// GetAPIKey retrieves the authenticated API key from the context.
// Returns nil if no API key is present or if the value has the wrong type.
func GetAPIKey(ctx context.Context) *domain.APIKey {
	v, ok := ctx.Value(ctxKeyAPIKey{}).(*domain.APIKey)
	if !ok {
		return nil
	}
	return v
}
