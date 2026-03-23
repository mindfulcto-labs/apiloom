package metering_test

import (
	"context"
	"net/url"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/luraproject/lura/v2/proxy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/billing"
	"github.com/flexgateway/flexgateway/internal/block/auth"
	"github.com/flexgateway/flexgateway/internal/block/metering"
	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
)

// mockMeteringStore is a test-only MeteringStore for the metering block.
type mockMeteringStore struct {
	mu       sync.Mutex
	appended []billing.MeteringEvent
	appendFn func(ctx context.Context, event billing.MeteringEvent) error
}

func (m *mockMeteringStore) Append(ctx context.Context, event billing.MeteringEvent) error {
	if m.appendFn != nil {
		return m.appendFn(ctx, event)
	}
	m.mu.Lock()
	m.appended = append(m.appended, event)
	m.mu.Unlock()
	return nil
}

func (m *mockMeteringStore) Pending(ctx context.Context, limit int) ([]billing.MeteringEvent, error) {
	return nil, nil
}

func (m *mockMeteringStore) MarkSent(ctx context.Context, ids []uuid.UUID) error {
	return nil
}

func (m *mockMeteringStore) getAppended() []billing.MeteringEvent {
	m.mu.Lock()
	defer m.mu.Unlock()
	result := make([]billing.MeteringEvent, len(m.appended))
	copy(result, m.appended)
	return result
}

// makeAIRequest builds a proxy.Request for an AI route.
func makeAIRequest(routeID uuid.UUID) *proxy.Request {
	u, _ := url.Parse("http://upstream/v1/chat/completions")
	return &proxy.Request{
		Method:  "POST",
		Path:    "/v1/chat/completions",
		URL:     u,
		Params:  map[string]string{"route_id": routeID.String()},
		Headers: map[string][]string{},
	}
}

// makeAIResponse builds a proxy.Response with AI token headers.
func makeAIResponse(tokensIn, tokensOut int, modelName string) *proxy.Response {
	return &proxy.Response{
		Data:       map[string]interface{}{},
		IsComplete: true,
		Metadata: proxy.Metadata{
			StatusCode: 200,
			Headers: map[string][]string{
				"X-Tokens-Input":  {strconv.Itoa(tokensIn)},
				"X-Tokens-Output": {strconv.Itoa(tokensOut)},
				"X-Model-Name":    {modelName},
			},
		},
	}
}

// TestMeteringAIRoute verifies that a response with token headers results in
// a metering event with a non-zero cost_usd calculation.
func TestMeteringAIRoute(t *testing.T) {
	t.Parallel()

	routeID := uuid.New()
	consumerID := uuid.New()
	orgID := uuid.New()

	// Model pricing: gpt-4o = $0.005/1k input, $0.015/1k output
	// tokens_in=100, tokens_out=200 -> cost = (100/1000 * 0.005) + (200/1000 * 0.015) = 0.0005 + 0.003 = 0.0035
	pricing := metering.ModelPricingMap{
		"gpt-4o": {InputPricePer1k: 0.005, OutputPricePer1k: 0.015},
	}

	store := &mockMeteringStore{}
	block := metering.NewMeteringBlock(store, metering.Config{
		ChannelSize:  64,
		ModelPricing: pricing,
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start drain goroutine
	done := make(chan error, 1)
	go func() { done <- block.Start(ctx) }()

	// Build request + context
	req := makeAIRequest(routeID)
	resp := makeAIResponse(100, 200, "gpt-4o")

	consumer := &domain.Consumer{ID: consumerID, OrganizationID: orgID}
	reqCtx := auth.SetConsumer(config.ContextWithOrg(context.Background(), orgID), consumer)

	mw := block.Middleware()
	_, err := mw(func(_ context.Context, _ *proxy.Request) (*proxy.Response, error) {
		return resp, nil
	})(reqCtx, req)
	require.NoError(t, err)

	// Wait for drain goroutine to process the channel event
	require.Eventually(t, func() bool {
		return len(store.getAppended()) > 0
	}, 2*time.Second, 10*time.Millisecond)

	appended := store.getAppended()
	require.Len(t, appended, 1)
	event := appended[0]
	assert.Equal(t, consumerID, event.ConsumerID)
	assert.Equal(t, orgID, event.OrgID)
	assert.Equal(t, routeID, event.RouteID)
	assert.Equal(t, "POST", event.Method)
	assert.Equal(t, int64(100), event.TokensIn)
	assert.Equal(t, int64(200), event.TokensOut)
	assert.Equal(t, "gpt-4o", event.ModelName)
	assert.InDelta(t, 0.0035, event.CostUSD, 0.0001)
	assert.Equal(t, 200, event.StatusCode)
}

// TestMeteringNonAIRoute verifies that a response without token headers results in
// a metering event with zero tokens and zero cost.
func TestMeteringNonAIRoute(t *testing.T) {
	t.Parallel()

	routeID := uuid.New()
	consumerID := uuid.New()
	orgID := uuid.New()

	store := &mockMeteringStore{}
	block := metering.NewMeteringBlock(store, metering.Config{
		ChannelSize:  64,
		ModelPricing: metering.ModelPricingMap{},
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- block.Start(ctx) }()

	req := makeAIRequest(routeID)
	// Response without token headers (plain REST API)
	resp := &proxy.Response{
		Data:       map[string]interface{}{},
		IsComplete: true,
		Metadata: proxy.Metadata{
			StatusCode: 200,
			Headers:    map[string][]string{},
		},
	}

	consumer := &domain.Consumer{ID: consumerID, OrganizationID: orgID}
	reqCtx := auth.SetConsumer(config.ContextWithOrg(context.Background(), orgID), consumer)

	mw := block.Middleware()
	_, err := mw(func(_ context.Context, _ *proxy.Request) (*proxy.Response, error) {
		return resp, nil
	})(reqCtx, req)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return len(store.getAppended()) > 0
	}, 2*time.Second, 10*time.Millisecond)

	appended := store.getAppended()
	require.Len(t, appended, 1)
	event := appended[0]
	assert.Equal(t, int64(0), event.TokensIn)
	assert.Equal(t, int64(0), event.TokensOut)
	assert.Equal(t, float64(0), event.CostUSD)
	assert.Equal(t, "", event.ModelName)
}

// TestMeteringChannelFull verifies that when the channel is full, the 101st event
// is dropped and the dropped_events counter increments to 1.
func TestMeteringChannelFull(t *testing.T) {
	t.Parallel()

	routeID := uuid.New()
	consumerID := uuid.New()
	orgID := uuid.New()

	// Use a channel of size 100 and a store that blocks
	var releasing atomic.Bool
	store := &mockMeteringStore{
		appendFn: func(ctx context.Context, event billing.MeteringEvent) error {
			// Block until released to keep channel full
			for !releasing.Load() {
				time.Sleep(1 * time.Millisecond)
			}
			return nil
		},
	}

	block := metering.NewMeteringBlock(store, metering.Config{
		ChannelSize:  100,
		ModelPricing: metering.ModelPricingMap{},
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- block.Start(ctx) }()

	consumer := &domain.Consumer{ID: consumerID, OrganizationID: orgID}
	reqCtx := auth.SetConsumer(config.ContextWithOrg(context.Background(), orgID), consumer)
	req := makeAIRequest(routeID)
	resp := &proxy.Response{
		Data:       map[string]interface{}{},
		IsComplete: true,
		Metadata:   proxy.Metadata{StatusCode: 200, Headers: map[string][]string{}},
	}

	mw := block.Middleware()
	nextProxy := mw(func(_ context.Context, _ *proxy.Request) (*proxy.Response, error) {
		return resp, nil
	})

	// Wait for the drain goroutine to start and block in appendFn.
	// Once it's blocking, the channel has capacity for ChannelSize more events.
	// Send ChannelSize + 2 total to guarantee at least one drop.
	const totalEvents = 102 // 100 (channel) + 1 (in drain) + 1 drop
	for i := 0; i < totalEvents; i++ {
		_, err := nextProxy(reqCtx, req)
		require.NoError(t, err)
	}

	// Verify at least one event was dropped
	assert.GreaterOrEqual(t, block.DroppedEvents(), int64(1))

	releasing.Store(true)
}

// TestMeteringBlock_NameVersion verifies the block's Name and Version.
func TestMeteringBlock_NameVersion(t *testing.T) {
	t.Parallel()

	block := metering.NewMeteringBlock(nil, metering.Config{})
	assert.Equal(t, "metering", block.Name())
	assert.Equal(t, "1.0.0", block.Version())
}

// BenchmarkMeteringOnResponse measures OnResponse overhead.
// Must be <2ms per operation with a populated model pricing cache.
func BenchmarkMeteringOnResponse(b *testing.B) {
	routeID := uuid.New()
	consumerID := uuid.New()
	orgID := uuid.New()

	pricing := metering.ModelPricingMap{
		"gpt-4o": {InputPricePer1k: 0.005, OutputPricePer1k: 0.015},
	}

	store := &mockMeteringStore{}
	block := metering.NewMeteringBlock(store, metering.Config{
		ChannelSize:  4096,
		ModelPricing: pricing,
	})

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go block.Start(ctx)

	consumer := &domain.Consumer{ID: consumerID, OrganizationID: orgID}
	reqCtx := auth.SetConsumer(config.ContextWithOrg(context.Background(), orgID), consumer)
	req := makeAIRequest(routeID)
	resp := makeAIResponse(100, 200, "gpt-4o")

	mw := block.Middleware()
	next := mw(func(_ context.Context, _ *proxy.Request) (*proxy.Response, error) {
		return resp, nil
	})

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		next(reqCtx, req)
	}
}
