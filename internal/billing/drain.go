package billing

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// OutboxStore defines the outbox operations needed by DrainWorker.
// Defined here (consumer package) per project conventions.
type OutboxStore interface {
	BatchClaim(ctx context.Context, limit int) ([]*domain.UsageEvent, error)
	MarkSent(ctx context.Context, ids []uuid.UUID) error
	DeleteOlderThan(ctx context.Context, age time.Duration) (int64, error)
}

// DrainConfig holds configuration for the drain worker loop.
type DrainConfig struct {
	// Interval between drain cycles. Default: 5s.
	Interval time.Duration
	// BatchSize is the max events per drain cycle. Default: 500.
	BatchSize int
	// RetentionAge is how long sent events are kept before deletion. Default: 7 days.
	RetentionAge time.Duration
	// CleanupInterval is how often the cleanup loop runs. Default: 1 hour.
	CleanupInterval time.Duration
}

// drainConfigDefaults fills zero-value fields with sensible defaults.
func (c DrainConfig) withDefaults() DrainConfig {
	if c.Interval == 0 {
		c.Interval = 5 * time.Second
	}
	if c.BatchSize == 0 {
		c.BatchSize = 500
	}
	if c.RetentionAge == 0 {
		c.RetentionAge = 7 * 24 * time.Hour
	}
	if c.CleanupInterval == 0 {
		c.CleanupInterval = time.Hour
	}
	return c
}

// DrainWorker claims outbox events in batches and sends them to a MeterSink.
// It runs as a background loop using errgroup for goroutine tracking.
type DrainWorker struct {
	outbox OutboxStore
	sink   MeterSink
	config DrainConfig
	logger *slog.Logger
}

// NewDrainWorker creates a DrainWorker.
func NewDrainWorker(outbox OutboxStore, sink MeterSink, cfg DrainConfig, logger *slog.Logger) *DrainWorker {
	return &DrainWorker{
		outbox: outbox,
		sink:   sink,
		config: cfg.withDefaults(),
		logger: logger,
	}
}

// Run starts the drain and cleanup loops. It blocks until ctx is cancelled
// and returns nil on clean shutdown. Uses errgroup per concurrency.md.
func (w *DrainWorker) Run(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)

	// Drain loop: claim batch -> send to meter -> mark sent.
	g.Go(func() error {
		ticker := time.NewTicker(w.config.Interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				w.logger.Info("drain worker shutting down")
				return nil
			case <-ticker.C:
				n, err := w.drainOnce(ctx)
				if err != nil {
					w.logger.Warn("drain cycle failed",
						"error", err,
					)
					continue
				}
				if n > 0 {
					w.logger.Debug("drained events",
						"count", n,
					)
				}
			}
		}
	})

	// Cleanup loop: delete old sent events.
	g.Go(func() error {
		ticker := time.NewTicker(w.config.CleanupInterval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return nil
			case <-ticker.C:
				deleted, err := w.outbox.DeleteOlderThan(ctx, w.config.RetentionAge)
				if err != nil {
					w.logger.Warn("cleanup failed",
						"error", err,
					)
					continue
				}
				if deleted > 0 {
					w.logger.Info("cleaned up old events",
						"deleted", deleted,
					)
				}
			}
		}
	})

	return g.Wait()
}

// drainOnce performs a single drain cycle: claim -> ingest -> mark sent.
// Returns the number of events processed and any error.
func (w *DrainWorker) drainOnce(ctx context.Context) (int, error) {
	events, err := w.outbox.BatchClaim(ctx, w.config.BatchSize)
	if err != nil {
		return 0, fmt.Errorf("claiming outbox batch: %w", err)
	}
	if len(events) == 0 {
		return 0, nil
	}

	if err := w.sink.IngestEvents(ctx, events); err != nil {
		return 0, fmt.Errorf("ingesting events: %w", err)
	}

	ids := make([]uuid.UUID, len(events))
	for i, e := range events {
		ids[i] = e.ID
	}

	if err := w.outbox.MarkSent(ctx, ids); err != nil {
		return 0, fmt.Errorf("marking events sent: %w", err)
	}

	return len(events), nil
}
