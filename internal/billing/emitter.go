package billing

import (
	"context"
	"log/slog"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// Emitter writes usage events for billing. Implementations must be safe for
// concurrent use and should not block the request path.
type Emitter interface {
	Emit(ctx context.Context, event domain.UsageEvent) error
}

// OutboxEmitter implements Emitter by writing to the Postgres outbox.
// Emit is fire-and-forget: errors are logged but never returned.
type OutboxEmitter struct {
	outbox *Outbox
	logger *slog.Logger
}

// NewOutboxEmitter creates an OutboxEmitter wrapping the given Outbox.
func NewOutboxEmitter(outbox *Outbox) *OutboxEmitter {
	return &OutboxEmitter{
		outbox: outbox,
		logger: slog.Default(),
	}
}

// Emit writes a usage event to the outbox. Errors are logged but not returned
// to avoid blocking the request path.
func (e *OutboxEmitter) Emit(ctx context.Context, event domain.UsageEvent) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := e.outbox.Insert(ctx, &event); err != nil {
		e.logger.Warn("failed to emit usage event",
			"error", err,
			"api_id", event.APIID,
			"method", event.Method,
		)
	}
	// Fire-and-forget: never return error to caller.
	return nil
}

// NoopEmitter is a no-op Emitter for testing or when billing is disabled.
type NoopEmitter struct{}

// Emit does nothing and returns nil.
func (n *NoopEmitter) Emit(_ context.Context, _ domain.UsageEvent) error {
	return nil
}
