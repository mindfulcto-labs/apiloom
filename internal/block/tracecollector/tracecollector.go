// Package tracecollector implements the TraceCollector gateway block, which
// captures request observations off the hot path for the ontology traffic pipeline.
package tracecollector

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/luraproject/lura/v2/proxy"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
)

const (
	blockName  = "trace-collector"
	channelCap = 10_000
)

// ctxConsumerKey is the context key for consumer IDs (matches auth block convention).
type ctxConsumerKey struct{}

var (
	traceDrops = prometheus.NewCounter(prometheus.CounterOpts{
		Name: "flexgw_trace_drops_total",
		Help: "Number of request traces dropped because the collection channel was full.",
	})
)

func init() {
	prometheus.MustRegister(traceDrops)
}

// TraceDropsCounter returns the prometheus counter for dropped traces.
// Exported for test assertions.
func TraceDropsCounter() prometheus.Counter {
	return traceDrops
}

// TraceCollector is a gateway Block that samples every proxied request and
// emits a domain.RequestTrace to a buffered channel. It never blocks the proxy.
type TraceCollector struct {
	ch     chan<- domain.RequestTrace
	logger *slog.Logger
}

// Option configures TraceCollector.
type Option func(*TraceCollector)

// WithLogger sets the logger.
func WithLogger(l *slog.Logger) Option {
	return func(tc *TraceCollector) { tc.logger = l }
}

// NewWithChannel creates a TraceCollector that sends to the provided channel.
// Used in tests where the channel is managed externally. No TraceWriter is created.
func NewWithChannel(ch chan<- domain.RequestTrace, opts ...Option) *TraceCollector {
	tc := &TraceCollector{
		ch:     ch,
		logger: slog.Default(),
	}
	for _, o := range opts {
		o(tc)
	}
	return tc
}

// NewChannel creates the buffered channel used to connect TraceCollector to TraceWriter.
// Callers should use this then pass the channel to both NewWithChannel and NewTraceWriter.
func NewChannel() chan domain.RequestTrace {
	return make(chan domain.RequestTrace, channelCap)
}

// Name satisfies gateway.Block.
func (tc *TraceCollector) Name() string { return blockName }

// Middleware satisfies gateway.Block. It wraps the next proxy, captures timing,
// and sends a RequestTrace to the channel without blocking.
func (tc *TraceCollector) Middleware() proxy.Middleware {
	return func(next ...proxy.Proxy) proxy.Proxy {
		var n proxy.Proxy
		if len(next) > 0 && next[0] != nil {
			n = next[0]
		} else {
			n = func(_ context.Context, _ *proxy.Request) (*proxy.Response, error) {
				return &proxy.Response{IsComplete: true}, nil
			}
		}

		return func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
			start := time.Now()

			resp, err := n(ctx, req)

			latencyMs := float64(time.Since(start).Nanoseconds()) / 1e6

			tc.emit(ctx, req, resp, latencyMs)

			return resp, err
		}
	}
}

// emit builds a RequestTrace and sends it to the channel without blocking.
func (tc *TraceCollector) emit(ctx context.Context, req *proxy.Request, resp *proxy.Response, latencyMs float64) {
	orgID, orgErr := config.OrgFromContext(ctx)
	if orgErr != nil {
		tc.logger.WarnContext(ctx, "trace-collector: no org in context, skipping trace")
		return
	}

	status := 0
	if resp != nil {
		status = resp.Metadata.StatusCode
	}

	trace := domain.RequestTrace{
		OrgID:     orgID,
		Method:    req.Method,
		Path:      req.Path,
		Status:    status,
		LatencyMs: latencyMs,
		TracedAt:  time.Now().UTC(),
	}

	// Extract optional consumer ID from context.
	if cid, ok := ctx.Value(ctxConsumerKey{}).(uuid.UUID); ok && cid != (uuid.UUID{}) {
		trace.ConsumerID = &cid
	}

	// Extract optional route ID from Lura params.
	if req.Params != nil {
		if rid, ok := req.Params["route_id"]; ok && rid != "" {
			if parsed, parseErr := uuid.Parse(rid); parseErr == nil {
				trace.RouteID = parsed
			}
		}
	}

	select {
	case tc.ch <- trace:
	default:
		traceDrops.Inc()
		tc.logger.WarnContext(ctx, "trace-collector: channel full, trace dropped")
	}
}

// ContextWithConsumer returns a context with the consumer ID set.
// This mirrors the key used by the auth block, allowing TraceCollector to
// read consumer identity without importing the auth package.
func ContextWithConsumer(ctx context.Context, consumerID uuid.UUID) context.Context {
	return context.WithValue(ctx, ctxConsumerKey{}, consumerID)
}
