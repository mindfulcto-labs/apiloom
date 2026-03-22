package tracecollector

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/flexgateway/flexgateway/internal/domain"
)

const (
	defaultBatchSize     = 500
	defaultFlushInterval = 100 * time.Millisecond
)

var (
	writeErrors = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "flexgw_trace_write_errors_total",
		Help: "Number of errors writing request traces to Postgres.",
	})
	writtenTotal = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "flexgw_traces_written_total",
		Help: "Total request traces successfully written.",
	})
)

func init() {
	prometheus.MustRegister(writeErrors, writtenTotal)
}

// flushFunc is the type for the flush callback used in testing and production.
type flushFunc func(traces []domain.RequestTrace) error

// TraceWriter drains a channel of RequestTrace records and bulk-inserts them
// into the request_traces table using pgx COPY protocol.
type TraceWriter struct {
	pool          *pgxpool.Pool
	ch            <-chan domain.RequestTrace
	batchSize     int
	flushInterval time.Duration
	logger        *slog.Logger
	flushFn       flushFunc // nil means use pgx CopyFrom
}

// WriterOption configures TraceWriter.
type WriterOption func(*TraceWriter)

// WithBatchSize sets the maximum rows per flush.
func WithBatchSize(n int) WriterOption {
	return func(w *TraceWriter) { w.batchSize = n }
}

// WithFlushInterval sets the maximum time between flushes.
func WithFlushInterval(d time.Duration) WriterOption {
	return func(w *TraceWriter) { w.flushInterval = d }
}

// WithWriterLogger sets the logger.
func WithWriterLogger(l *slog.Logger) WriterOption {
	return func(w *TraceWriter) { w.logger = l }
}

// WithFlushFunc sets a custom flush function used instead of pgx CopyFrom.
// Intended for unit testing without a database.
func WithFlushFunc(fn func(traces []domain.RequestTrace) error) WriterOption {
	return func(w *TraceWriter) { w.flushFn = fn }
}

// NewTraceWriter creates a TraceWriter that reads from ch and writes to pool.
// When pool is nil, a flushFn must be provided via WithFlushFunc.
func NewTraceWriter(pool *pgxpool.Pool, ch <-chan domain.RequestTrace, opts ...WriterOption) *TraceWriter {
	w := &TraceWriter{
		pool:          pool,
		ch:            ch,
		batchSize:     defaultBatchSize,
		flushInterval: defaultFlushInterval,
		logger:        slog.Default(),
	}
	for _, o := range opts {
		o(w)
	}
	return w
}

// Run is the main flush loop. Blocks until ctx is cancelled.
// On shutdown, flushes any remaining buffered traces before returning nil.
func (w *TraceWriter) Run(ctx context.Context) error {
	ticker := time.NewTicker(w.flushInterval)
	defer ticker.Stop()

	buf := make([]domain.RequestTrace, 0, w.batchSize)

	flush := func() {
		if len(buf) == 0 {
			return
		}
		if err := w.doFlush(ctx, buf); err != nil {
			w.logger.Error("trace-writer: flush failed", "error", err, "count", len(buf))
			writeErrors.Inc()
		} else {
			writtenTotal.Add(float64(len(buf)))
		}
		buf = buf[:0]
	}

	for {
		select {
		case <-ctx.Done():
			// Drain remaining channel entries before exit.
			for {
				select {
				case t := <-w.ch:
					buf = append(buf, t)
					if len(buf) >= w.batchSize {
						flush()
					}
				default:
					flush()
					return nil
				}
			}

		case t := <-w.ch:
			buf = append(buf, t)
			if len(buf) >= w.batchSize {
				flush()
			}

		case <-ticker.C:
			flush()
		}
	}
}

// doFlush calls the flush function or pgx CopyFrom.
func (w *TraceWriter) doFlush(ctx context.Context, traces []domain.RequestTrace) error {
	if w.flushFn != nil {
		return w.flushFn(traces)
	}
	return w.write(ctx, traces)
}

// write bulk-inserts traces using pgx CopyFrom (COPY protocol).
func (w *TraceWriter) write(ctx context.Context, traces []domain.RequestTrace) error {
	if w.pool == nil {
		return fmt.Errorf("trace-writer: no pool configured")
	}

	writeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows := pgx.CopyFromSlice(len(traces), func(i int) ([]any, error) {
		t := traces[i]
		return []any{
			t.OrgID,
			t.ConsumerID, // *uuid.UUID, nil becomes NULL
			t.RouteID,
			t.BackendID, // *uuid.UUID, nil becomes NULL
			t.Method,
			t.Path,
			t.Status,
			t.LatencyMs,
			t.TracedAt,
		}, nil
	})

	_, err := w.pool.CopyFrom(
		writeCtx,
		pgx.Identifier{"request_traces"},
		[]string{"org_id", "consumer_id", "route_id", "backend_id", "method", "path", "status", "latency_ms", "traced_at"},
		rows,
	)
	if err != nil {
		return fmt.Errorf("trace-writer: copy from: %w", err)
	}
	return nil
}
