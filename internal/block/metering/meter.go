// Package metering implements the MeteringBlock gateway block.
// MeteringBlock intercepts every proxied request and emits a metering event to the
// billing outbox for durable forwarding to OpenMeter.
//
// The block is non-blocking on the hot path: events are written to a buffered
// channel (default size 4096). A drain goroutine, managed by errgroup and started
// via Start(ctx), performs the actual INSERT into the metering_events table.
// If the channel is full, the event is dropped (increment dropped_events counter)
// — billing accuracy tradeoff vs latency.
package metering

import (
	"context"
	"log/slog"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/luraproject/lura/v2/proxy"
	"golang.org/x/sync/errgroup"

	"github.com/flexgateway/flexgateway/internal/billing"
	"github.com/flexgateway/flexgateway/internal/block/auth"
	"github.com/flexgateway/flexgateway/internal/config"
)

const (
	blockName    = "metering"
	blockVersion = "1.0.0"

	defaultChannelSize = 4096

	headerTokensIn  = "X-Tokens-Input"
	headerTokensOut = "X-Tokens-Output"
	headerModelName = "X-Model-Name"
)

// ModelPrice holds per-model token pricing.
type ModelPrice struct {
	InputPricePer1k  float64
	OutputPricePer1k float64
}

// ModelPricingMap maps model names to their pricing.
type ModelPricingMap map[string]ModelPrice

// Config configures the MeteringBlock.
type Config struct {
	// ChannelSize is the capacity of the internal event channel. Default: 4096.
	ChannelSize int
	// ModelPricing is the initial pricing map. Updated every 5 minutes from Postgres in production.
	// Provide a populated map for testing.
	ModelPricing ModelPricingMap
}

// MeteringBlock is a gateway Block that records a billing event for every
// proxied request. It wraps the proxy middleware and emits metering events
// to the MeteringStore outbox via a non-blocking buffered channel.
type MeteringBlock struct {
	store    billing.MeteringStore
	ch       chan billing.MeteringEvent
	pricing  atomic.Pointer[ModelPricingMap] // atomic swap for lock-free reads
	dropped  atomic.Int64
	logger   *slog.Logger
	config   Config
}

// NewMeteringBlock creates a MeteringBlock with the given store and configuration.
// store may be nil (block will still work but events are discarded).
func NewMeteringBlock(store billing.MeteringStore, cfg Config) *MeteringBlock {
	if cfg.ChannelSize <= 0 {
		cfg.ChannelSize = defaultChannelSize
	}

	b := &MeteringBlock{
		store:  store,
		ch:     make(chan billing.MeteringEvent, cfg.ChannelSize),
		logger: slog.Default(),
		config: cfg,
	}

	// Initialise atomic pricing pointer.
	pricing := cfg.ModelPricing
	if pricing == nil {
		pricing = ModelPricingMap{}
	}
	b.pricing.Store(&pricing)

	return b
}

// Name satisfies the gateway Block interface.
func (b *MeteringBlock) Name() string { return blockName }

// Version returns the block's semver string.
func (b *MeteringBlock) Version() string { return blockVersion }

// DroppedEvents returns the cumulative count of dropped events (channel full).
// Exported for benchmark and test assertions.
func (b *MeteringBlock) DroppedEvents() int64 { return b.dropped.Load() }

// Start launches the drain goroutine that reads from the internal channel and
// writes events to the MeteringStore. It blocks until ctx is cancelled.
// Uses errgroup per project concurrency rules.
func (b *MeteringBlock) Start(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		return b.drainLoop(ctx)
	})

	return g.Wait()
}

// drainLoop reads events from the buffered channel and writes them to the store.
func (b *MeteringBlock) drainLoop(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			b.logger.Info("metering block: drain loop shutting down")
			return nil
		case event, ok := <-b.ch:
			if !ok {
				return nil
			}
			if b.store == nil {
				continue
			}
			if err := b.store.Append(ctx, event); err != nil {
				b.logger.Warn("metering block: failed to append event",
					"error", err,
					"consumer_id", event.ConsumerID,
					"route_id", event.RouteID,
				)
			}
		}
	}
}

// Middleware returns a Lura proxy.Middleware that intercepts every response,
// extracts metering data, and emits a billing event to the internal channel.
// The emit is non-blocking; if the channel is full, the event is dropped.
func (b *MeteringBlock) Middleware() proxy.Middleware {
	return func(next ...proxy.Proxy) proxy.Proxy {
		var nextProxy proxy.Proxy
		if len(next) > 0 && next[0] != nil {
			nextProxy = next[0]
		} else {
			nextProxy = func(_ context.Context, _ *proxy.Request) (*proxy.Response, error) {
				return &proxy.Response{IsComplete: true}, nil
			}
		}

		return func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
			resp, err := nextProxy(ctx, req)
			b.emitEvent(ctx, req, resp)
			return resp, err
		}
	}
}

// emitEvent builds a MeteringEvent from the request/response and writes it to the
// internal channel without blocking. Dropped events increment the counter.
func (b *MeteringBlock) emitEvent(ctx context.Context, req *proxy.Request, resp *proxy.Response) {
	event := b.buildEvent(ctx, req, resp)

	select {
	case b.ch <- event:
		// Sent to drain goroutine.
	default:
		// Channel full: drop event, increment counter.
		b.dropped.Add(1)
		b.logger.Warn("metering block: channel full, event dropped",
			"consumer_id", event.ConsumerID,
			"route_id", event.RouteID,
		)
	}
}

// buildEvent extracts all metering fields from context, request, and response.
func (b *MeteringBlock) buildEvent(ctx context.Context, req *proxy.Request, resp *proxy.Response) billing.MeteringEvent {
	event := billing.MeteringEvent{
		ID:        uuid.New(),
		Method:    req.Method,
		CreatedAt: time.Now().UTC(),
	}

	// Extract consumer_id and org_id from context (set by auth block).
	// org_id comes from the consumer's organization, with config.OrgFromContext as fallback.
	if consumer := auth.GetConsumer(ctx); consumer != nil {
		event.ConsumerID = consumer.ID
		event.OrgID = consumer.OrganizationID
	} else if orgID, err := config.OrgFromContext(ctx); err == nil {
		event.OrgID = orgID
	}

	// Extract route_id from Lura params.
	if req.Params != nil {
		if rid, ok := req.Params["route_id"]; ok && rid != "" {
			if parsed, err := uuid.Parse(rid); err == nil {
				event.RouteID = parsed
			}
		}
	}

	// Extract status code and token headers from response.
	if resp != nil {
		event.StatusCode = resp.Metadata.StatusCode

		headers := resp.Metadata.Headers
		if headers != nil {
			event.TokensIn = parseHeaderInt64(headers, headerTokensIn)
			event.TokensOut = parseHeaderInt64(headers, headerTokensOut)
			if vals, ok := headers[headerModelName]; ok && len(vals) > 0 {
				event.ModelName = vals[0]
			}
		}
	}

	// Calculate cost from model pricing cache (lock-free read via atomic pointer).
	if event.ModelName != "" && (event.TokensIn > 0 || event.TokensOut > 0) {
		pricing := b.pricing.Load()
		if pricing != nil {
			if price, ok := (*pricing)[event.ModelName]; ok {
				event.CostUSD = (float64(event.TokensIn) / 1000.0 * price.InputPricePer1k) +
					(float64(event.TokensOut) / 1000.0 * price.OutputPricePer1k)
			}
		}
	}

	return event
}

// parseHeaderInt64 reads the first value of a header as int64. Returns 0 on missing/parse error.
func parseHeaderInt64(headers map[string][]string, key string) int64 {
	vals, ok := headers[key]
	if !ok || len(vals) == 0 || vals[0] == "" {
		return 0
	}
	n, err := strconv.ParseInt(vals[0], 10, 64)
	if err != nil {
		return 0
	}
	return n
}

// UpdateModelPricing atomically replaces the model pricing cache.
// Called by a background refresh goroutine; safe for concurrent use.
func (b *MeteringBlock) UpdateModelPricing(pricing ModelPricingMap) {
	p := pricing
	b.pricing.Store(&p)
}
