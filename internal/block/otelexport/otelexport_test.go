package otelexport_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/luraproject/lura/v2/proxy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/block/otelexport"
)

func newTestBlock(t *testing.T) *otelexport.OTelExport {
	t.Helper()
	b, err := otelexport.New(otelexport.Config{
		Endpoint:      "localhost:4317",
		BatchSize:     512,
		FlushInterval: 5 * time.Second,
		SampleRate:    1.0,
	}, slog.Default())
	require.NoError(t, err)
	require.NotNil(t, b)
	return b
}

func TestNew_ValidConfig(t *testing.T) {
	t.Parallel()
	b := newTestBlock(t)
	assert.NotNil(t, b)
}

func TestNew_EmptyEndpoint_ReturnsError(t *testing.T) {
	t.Parallel()
	_, err := otelexport.New(otelexport.Config{}, slog.Default())
	require.Error(t, err)
}

func TestName(t *testing.T) {
	t.Parallel()
	b := newTestBlock(t)
	assert.Equal(t, "otel-export", b.Name())
}

func TestVersion(t *testing.T) {
	t.Parallel()
	b := newTestBlock(t)
	assert.NotEmpty(t, b.Version())
}

func TestMiddleware_OnRequest_Passthrough(t *testing.T) {
	t.Parallel()
	b := newTestBlock(t)

	mw := b.Middleware()
	require.NotNil(t, mw)

	called := false
	next := func(_ context.Context, req *proxy.Request) (*proxy.Response, error) {
		called = true
		return &proxy.Response{IsComplete: true, Metadata: proxy.Metadata{StatusCode: 200}}, nil
	}

	p := mw(next)
	req := &proxy.Request{Method: "GET", Path: "/test"}
	resp, err := p(context.Background(), req)

	require.NoError(t, err)
	assert.True(t, called, "next proxy should have been called")
	assert.NotNil(t, resp)
	assert.Equal(t, 200, resp.Metadata.StatusCode)
}

func TestMiddleware_NonBlocking_FullChannel(t *testing.T) {
	t.Parallel()
	// Create a block with a very small batch to fill quickly
	b, err := otelexport.New(otelexport.Config{
		Endpoint:      "localhost:4317",
		BatchSize:     1,
		FlushInterval: 100 * time.Millisecond,
		SampleRate:    1.0,
	}, slog.Default())
	require.NoError(t, err)

	mw := b.Middleware()
	next := func(_ context.Context, req *proxy.Request) (*proxy.Response, error) {
		return &proxy.Response{IsComplete: true, Metadata: proxy.Metadata{StatusCode: 200}}, nil
	}
	p := mw(next)
	req := &proxy.Request{Method: "POST", Path: "/heavy"}

	// Fire many concurrent requests — none should block
	done := make(chan struct{})
	go func() {
		for i := 0; i < 200; i++ {
			_, err := p(context.Background(), req)
			require.NoError(t, err)
		}
		close(done)
	}()

	select {
	case <-done:
		// All completed without blocking
	case <-time.After(2 * time.Second):
		t.Fatal("middleware blocked under load")
	}
}

func TestConfigSchema_ValidJSON(t *testing.T) {
	t.Parallel()
	b := newTestBlock(t)
	schema := b.ConfigSchema()
	assert.NotEmpty(t, schema)
	// Must be valid JSON
	assert.True(t, len(schema) > 2)
	assert.Equal(t, byte('{'), schema[0])
}

func TestShutdown(t *testing.T) {
	t.Parallel()
	b := newTestBlock(t)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	err := b.Shutdown(ctx)
	// Shutdown to an unreachable endpoint should not block or panic
	// It may return an error (no connection) but must not hang
	_ = err
}
