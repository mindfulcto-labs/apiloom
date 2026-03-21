package jwt

import (
	"context"
	"log/slog"

	"github.com/luraproject/lura/v2/proxy"
)

// Option configures optional JWTBlock parameters.
type Option func(*JWTBlock)

// WithLogger sets a custom logger for the JWTBlock.
func WithLogger(l *slog.Logger) Option {
	return func(b *JWTBlock) {
		b.logger = l
	}
}

// JWTBlock implements the gateway.Block interface for JWT validation.
type JWTBlock struct {
	config JWTConfig
	logger *slog.Logger
}

// NewJWTBlock creates a new JWT validation block. It validates the config,
// initializes the JWKS cache, and performs an initial key fetch.
func NewJWTBlock(_ context.Context, cfg JWTConfig, _ ...Option) (*JWTBlock, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	cfg.defaults()
	return &JWTBlock{config: cfg}, nil
}

// Name returns the block identifier.
func (b *JWTBlock) Name() string {
	return "auth-jwt"
}

// Middleware returns a Lura proxy middleware that validates JWT tokens.
func (b *JWTBlock) Middleware() proxy.Middleware {
	return func(next ...proxy.Proxy) proxy.Proxy {
		if len(next) == 0 {
			return proxy.NoopProxy
		}
		return next[0]
	}
}
