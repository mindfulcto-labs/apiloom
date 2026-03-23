package billing

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
)

// OpenMeterIngester sends metering events to OpenMeter.
// Defined in this package (consumer) per project conventions.
type OpenMeterIngester interface {
	Ingest(ctx context.Context, events []MeteringEvent) error
}

// OutboxWorkerConfig holds configuration for the OutboxWorker loop.
type OutboxWorkerConfig struct {
	// Interval between drain cycles. Default: 5s.
	Interval time.Duration
	// BatchSize is the max events per cycle. Defaults to OPENMETER_BATCH_SIZE env var, or 500.
	BatchSize int
	// RetryBackoffs defines wait durations between retry attempts (default: 1s,2s,4s,8s,16s).
	// Capped at 60s per attempt.
	RetryBackoffs []time.Duration
	// MaxRetryAttempts is the max ingest retry attempts before skipping the batch (DLQ). Default: 5.
	MaxRetryAttempts int
}

func (c OutboxWorkerConfig) withDefaults() OutboxWorkerConfig {
	if c.Interval == 0 {
		c.Interval = 5 * time.Second
	}
	if c.BatchSize == 0 {
		batchSize := 500
		if v := os.Getenv("OPENMETER_BATCH_SIZE"); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 {
				batchSize = n
			}
		}
		c.BatchSize = batchSize
	}
	if len(c.RetryBackoffs) == 0 {
		c.RetryBackoffs = []time.Duration{
			1 * time.Second,
			2 * time.Second,
			4 * time.Second,
			8 * time.Second,
			16 * time.Second,
		}
	}
	if c.MaxRetryAttempts == 0 {
		c.MaxRetryAttempts = 5
	}
	return c
}

// OutboxWorker reads pending metering events from the MeteringStore and forwards them
// to OpenMeter with at-least-once delivery guarantee via exponential backoff retry.
// Failed batches are retried up to MaxRetryAttempts times; beyond that the batch is
// logged and skipped (DLQ behaviour) to allow other events through.
type OutboxWorker struct {
	store  MeteringStore
	client OpenMeterIngester
	config OutboxWorkerConfig
	logger *slog.Logger
}

// NewOutboxWorker creates an OutboxWorker.
func NewOutboxWorker(store MeteringStore, client OpenMeterIngester, cfg OutboxWorkerConfig) *OutboxWorker {
	return &OutboxWorker{
		store:  store,
		client: client,
		config: cfg.withDefaults(),
		logger: slog.Default(),
	}
}

// RunLoop starts the drain loop. It blocks until ctx is cancelled, then returns nil.
// It uses errgroup per project concurrency rules (no bare goroutines).
func (w *OutboxWorker) RunLoop(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		return w.runLoop(ctx)
	})

	return g.Wait()
}

func (w *OutboxWorker) runLoop(ctx context.Context) error {
	ticker := time.NewTicker(w.config.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("outbox worker shutting down")
			return nil
		case <-ticker.C:
			if err := w.drainOnce(ctx); err != nil {
				w.logger.Warn("outbox worker drain cycle error", "error", err)
			}
		}
	}
}

// drainOnce reads one batch of pending events, ingests them with retry, and marks them sent.
func (w *OutboxWorker) drainOnce(ctx context.Context) error {
	events, err := w.store.Pending(ctx, w.config.BatchSize)
	if err != nil {
		return fmt.Errorf("reading pending metering events: %w", err)
	}
	if len(events) == 0 {
		return nil
	}

	if err := w.ingestWithRetry(ctx, events); err != nil {
		// DLQ: log error and skip batch to allow other events through.
		w.logger.Error("metering outbox: exceeded max retries, skipping batch",
			"batch_size", len(events),
			"error", err,
		)
		return nil
	}

	ids := make([]uuid.UUID, len(events))
	for i, e := range events {
		ids[i] = e.ID
	}

	if err := w.store.MarkSent(ctx, ids); err != nil {
		return fmt.Errorf("marking metering events sent: %w", err)
	}

	w.logger.Debug("metering outbox: forwarded events", "count", len(events))
	return nil
}

// ingestWithRetry calls Ingest with exponential backoff. Returns nil on success,
// or an error after MaxRetryAttempts failures.
func (w *OutboxWorker) ingestWithRetry(ctx context.Context, events []MeteringEvent) error {
	maxAttempts := w.config.MaxRetryAttempts
	backoffs := w.config.RetryBackoffs

	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if err := w.client.Ingest(ctx, events); err == nil {
			return nil
		} else {
			lastErr = err
		}

		if attempt < len(backoffs) {
			wait := backoffs[attempt]
			if wait > 60*time.Second {
				wait = 60 * time.Second
			}
			select {
			case <-ctx.Done():
				return fmt.Errorf("context cancelled during retry: %w", ctx.Err())
			case <-time.After(wait):
			}
		}
	}

	return fmt.Errorf("ingest failed after %d attempts: %w", maxAttempts, lastErr)
}
