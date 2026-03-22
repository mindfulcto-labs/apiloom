package gateway

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/luraproject/lura/v2/proxy"

	"github.com/flexgateway/flexgateway/internal/billing"
	"github.com/flexgateway/flexgateway/internal/block/auth"
	"github.com/flexgateway/flexgateway/internal/domain"
)

// UsageBlock captures every proxied API call as a usage event for billing.
// It implements the Block interface and emits events after the response is
// received. Metering is fire-and-forget and never affects request latency
// or success.
type UsageBlock struct {
	emitter billing.Emitter
	logger  *slog.Logger
}

// NewUsageBlock creates a UsageBlock. If emitter is nil, the block acts
// as a passthrough (no metering).
func NewUsageBlock(emitter billing.Emitter, logger *slog.Logger) *UsageBlock {
	if logger == nil {
		logger = slog.Default()
	}
	return &UsageBlock{
		emitter: emitter,
		logger:  logger,
	}
}

// Name returns the block identifier.
func (b *UsageBlock) Name() string {
	return "usage-metering"
}

// Middleware returns a Lura-compatible proxy middleware that captures usage
// events after each proxied request completes.
func (b *UsageBlock) Middleware() proxy.Middleware {
	return func(next ...proxy.Proxy) proxy.Proxy {
		if len(next) == 0 {
			return proxy.NoopProxy
		}
		backend := next[0]

		return func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
			// If no emitter, pass through without metering.
			if b.emitter == nil {
				return backend(ctx, req)
			}

			start := time.Now()
			resp, err := backend(ctx, req)
			latency := time.Since(start)

			// Build usage event from request/response context.
			event := domain.UsageEvent{
				ID:        uuid.New(),
				Method:    req.Method,
				Path:      req.Path,
				LatencyMs: latency.Milliseconds(),
				CreatedAt: time.Now(),
			}

			if req.URL != nil {
				event.APIID = req.URL.Path
			}

			// Extract consumer from auth context if present.
			if consumer := auth.GetConsumer(ctx); consumer != nil {
				event.ConsumerID = &consumer.ID
				event.OrganizationID = consumer.OrganizationID
			}

			// Extract status code from response metadata.
			if resp != nil {
				event.StatusCode = resp.Metadata.StatusCode
			}

			// Fire-and-forget: emit in a tracked goroutine with detached context.
			go func() {
				emitCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				if emitErr := b.emitter.Emit(emitCtx, event); emitErr != nil {
					b.logger.Warn("usage event emit failed",
						"error", emitErr,
						"method", event.Method,
						"path", event.Path,
					)
				}
			}()

			return resp, err
		}
	}
}
