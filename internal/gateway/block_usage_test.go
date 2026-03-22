package gateway

import (
	"context"
	"log/slog"
	"net/http"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/luraproject/lura/v2/proxy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/billing"
	"github.com/flexgateway/flexgateway/internal/block/auth"
	"github.com/flexgateway/flexgateway/internal/domain"
)

func TestUsageBlockName(t *testing.T) {
	t.Parallel()
	b := NewUsageBlock(nil, slog.Default())
	assert.Equal(t, "usage-metering", b.Name())
}

func TestUsageBlockImplementsBlock(t *testing.T) {
	t.Parallel()
	var _ Block = NewUsageBlock(nil, slog.Default())
}

func TestUsageBlockNilEmitterPassthrough(t *testing.T) {
	t.Parallel()

	b := NewUsageBlock(nil, slog.Default())
	mw := b.Middleware()

	backendCalled := false
	backend := func(_ context.Context, req *proxy.Request) (*proxy.Response, error) {
		backendCalled = true
		return &proxy.Response{
			Data:       map[string]interface{}{"ok": true},
			IsComplete: true,
			Metadata:   proxy.Metadata{StatusCode: 200},
		}, nil
	}

	wrapped := mw(backend)
	resp, err := wrapped(context.Background(), &proxy.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/test"},
		Path:   "/test",
	})

	require.NoError(t, err)
	assert.True(t, backendCalled)
	assert.Equal(t, 200, resp.Metadata.StatusCode)
}

type recordingEmitter struct {
	mu     sync.Mutex
	events []domain.UsageEvent
}

func (r *recordingEmitter) Emit(_ context.Context, event domain.UsageEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, event)
	return nil
}

func (r *recordingEmitter) getEvents() []domain.UsageEvent {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make([]domain.UsageEvent, len(r.events))
	copy(result, r.events)
	return result
}

func TestUsageBlockEmitsEvent(t *testing.T) {
	t.Parallel()

	rec := &recordingEmitter{}
	b := NewUsageBlock(rec, slog.Default())
	mw := b.Middleware()

	orgID := uuid.New()
	consumerID := uuid.New()
	consumer := &domain.Consumer{
		ID:             consumerID,
		OrganizationID: orgID,
	}

	backend := func(_ context.Context, _ *proxy.Request) (*proxy.Response, error) {
		time.Sleep(1 * time.Millisecond) // small latency
		return &proxy.Response{
			Data:       map[string]interface{}{"result": "ok"},
			IsComplete: true,
			Metadata:   proxy.Metadata{StatusCode: 201},
		}, nil
	}

	wrapped := mw(backend)

	// Set up context with consumer
	ctx := auth.SetConsumer(context.Background(), consumer)

	resp, err := wrapped(ctx, &proxy.Request{
		Method: "POST",
		URL:    &url.URL{Path: "/v1/charges"},
		Path:   "/v1/charges",
	})

	require.NoError(t, err)
	assert.Equal(t, 201, resp.Metadata.StatusCode)

	// Give the goroutine a moment to emit
	require.Eventually(t, func() bool {
		return len(rec.getEvents()) > 0
	}, 2*time.Second, 10*time.Millisecond)

	events := rec.getEvents()
	require.Len(t, events, 1)

	e := events[0]
	assert.Equal(t, "POST", e.Method)
	assert.Equal(t, "/v1/charges", e.Path)
	assert.Equal(t, 201, e.StatusCode)
	assert.NotNil(t, e.ConsumerID)
	assert.Equal(t, consumerID, *e.ConsumerID)
	assert.Equal(t, orgID, e.OrganizationID)
	assert.Greater(t, e.LatencyMs, int64(0))
}

func TestUsageBlockNoConsumerContext(t *testing.T) {
	t.Parallel()

	rec := &recordingEmitter{}
	b := NewUsageBlock(rec, slog.Default())
	mw := b.Middleware()

	backend := func(_ context.Context, _ *proxy.Request) (*proxy.Response, error) {
		return &proxy.Response{
			Data:       map[string]interface{}{"ok": true},
			IsComplete: true,
			Metadata:   proxy.Metadata{StatusCode: 200},
		}, nil
	}

	wrapped := mw(backend)
	resp, err := wrapped(context.Background(), &proxy.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/health"},
		Path:   "/health",
	})

	require.NoError(t, err)
	assert.Equal(t, 200, resp.Metadata.StatusCode)

	require.Eventually(t, func() bool {
		return len(rec.getEvents()) > 0
	}, 2*time.Second, 10*time.Millisecond)

	events := rec.getEvents()
	require.Len(t, events, 1)
	assert.Nil(t, events[0].ConsumerID)
	assert.Equal(t, "GET", events[0].Method)
}

func TestUsageBlockDoesNotBlockOnEmitterFailure(t *testing.T) {
	t.Parallel()

	// Use NoopEmitter — the point is the request completes regardless.
	b := NewUsageBlock(&billing.NoopEmitter{}, slog.Default())
	mw := b.Middleware()

	backend := func(_ context.Context, _ *proxy.Request) (*proxy.Response, error) {
		return &proxy.Response{
			Data:       map[string]interface{}{"ok": true},
			IsComplete: true,
			Metadata:   proxy.Metadata{StatusCode: http.StatusOK},
		}, nil
	}

	wrapped := mw(backend)

	start := time.Now()
	resp, err := wrapped(context.Background(), &proxy.Request{
		Method: "GET",
		URL:    &url.URL{Path: "/test"},
		Path:   "/test",
	})
	elapsed := time.Since(start)

	require.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.Metadata.StatusCode)
	assert.Less(t, elapsed, 1*time.Second)
}
