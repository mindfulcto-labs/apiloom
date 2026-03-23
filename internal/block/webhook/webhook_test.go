package webhook_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/luraproject/lura/v2/proxy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/block/webhook"
)

func TestNew_EmptyURL_ReturnsError(t *testing.T) {
	t.Parallel()
	_, err := webhook.New(webhook.Config{}, slog.Default())
	require.Error(t, err)
}

func TestNew_ValidConfig(t *testing.T) {
	t.Parallel()
	b, err := webhook.New(webhook.Config{URL: "http://example.com/hook"}, slog.Default())
	require.NoError(t, err)
	require.NotNil(t, b)
}

func TestName(t *testing.T) {
	t.Parallel()
	b, _ := webhook.New(webhook.Config{URL: "http://example.com/hook"}, slog.Default())
	assert.Equal(t, "webhook", b.Name())
}

func TestMiddleware_OnRequest_Passthrough(t *testing.T) {
	t.Parallel()
	b, err := webhook.New(webhook.Config{URL: "http://example.com/hook"}, slog.Default())
	require.NoError(t, err)

	mw := b.Middleware()
	called := false
	next := func(_ context.Context, req *proxy.Request) (*proxy.Response, error) {
		called = true
		return &proxy.Response{IsComplete: true, Metadata: proxy.Metadata{StatusCode: 200}}, nil
	}
	p := mw(next)

	req := &proxy.Request{Method: "GET", Path: "/api/test"}
	resp, err := p(context.Background(), req)
	require.NoError(t, err)
	assert.True(t, called)
	assert.NotNil(t, resp)
}

func TestDelivery_PostsToConfiguredURL(t *testing.T) {
	t.Parallel()
	received := make(chan []byte, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var buf [4096]byte
		n, _ := r.Body.Read(buf[:])
		received <- buf[:n]
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	b, err := webhook.New(webhook.Config{URL: srv.URL, TimeoutSeconds: 5}, slog.Default())
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b.Start(ctx)

	mw := b.Middleware()
	next := func(_ context.Context, req *proxy.Request) (*proxy.Response, error) {
		return &proxy.Response{IsComplete: true, Metadata: proxy.Metadata{StatusCode: 201}}, nil
	}
	p := mw(next)

	req := &proxy.Request{Method: "POST", Path: "/api/orders"}
	_, err = p(context.Background(), req)
	require.NoError(t, err)

	select {
	case body := <-received:
		var payload map[string]interface{}
		err = json.Unmarshal(body, &payload)
		require.NoError(t, err)
		assert.Equal(t, "/api/orders", payload["route"])
	case <-time.After(3 * time.Second):
		t.Fatal("webhook delivery timed out")
	}
}

func TestDelivery_HMACSignature(t *testing.T) {
	t.Parallel()
	const secret = "test-webhook-secret-abc123"
	received := make(chan struct {
		body []byte
		sig  string
	}, 1)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var buf [4096]byte
		n, _ := r.Body.Read(buf[:])
		received <- struct {
			body []byte
			sig  string
		}{body: buf[:n], sig: r.Header.Get("X-Apiloom-Signature")}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	b, err := webhook.New(webhook.Config{URL: srv.URL, Secret: secret}, slog.Default())
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b.Start(ctx)

	mw := b.Middleware()
	next := func(_ context.Context, req *proxy.Request) (*proxy.Response, error) {
		return &proxy.Response{IsComplete: true, Metadata: proxy.Metadata{StatusCode: 200}}, nil
	}
	p := mw(next)
	_, _ = p(context.Background(), &proxy.Request{Method: "GET", Path: "/signed"})

	select {
	case got := <-received:
		// Verify HMAC-SHA256
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write(got.body)
		expected := hex.EncodeToString(mac.Sum(nil))
		assert.Equal(t, expected, got.sig, "HMAC signature should be verifiable by receiver")
	case <-time.After(3 * time.Second):
		t.Fatal("webhook delivery timed out")
	}
}

func TestDelivery_RetryOn5xx(t *testing.T) {
	t.Parallel()
	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	b, err := webhook.New(webhook.Config{
		URL:            srv.URL,
		TimeoutSeconds: 5,
	}, slog.Default())
	require.NoError(t, err)

	// Test deliverWithRetry directly to avoid waiting for background worker timing
	b.DeliverWithRetryForTest(context.Background(), srv.URL, []byte(`{"type":"test"}`), "")

	assert.Equal(t, 3, attempts, "should have retried until success on 3rd attempt")
}

func TestDelivery_NoRetryOn4xx(t *testing.T) {
	t.Parallel()
	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	b, err := webhook.New(webhook.Config{
		URL:            srv.URL,
		TimeoutSeconds: 5,
	}, slog.Default())
	require.NoError(t, err)

	b.DeliverWithRetryForTest(context.Background(), srv.URL, []byte(`{"type":"test"}`), "")

	assert.Equal(t, 1, attempts, "should not retry on 4xx")
}

func TestMiddleware_NonBlocking_FullChannel(t *testing.T) {
	t.Parallel()
	// No Start() called — channel will fill up; must not block
	b, err := webhook.New(webhook.Config{URL: "http://127.0.0.1:19999"}, slog.Default())
	require.NoError(t, err)

	mw := b.Middleware()
	next := func(_ context.Context, req *proxy.Request) (*proxy.Response, error) {
		return &proxy.Response{IsComplete: true, Metadata: proxy.Metadata{StatusCode: 200}}, nil
	}
	p := mw(next)

	done := make(chan struct{})
	go func() {
		for i := 0; i < 5000; i++ {
			_, err := p(context.Background(), &proxy.Request{Method: "POST", Path: "/load"})
			require.NoError(t, err)
		}
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("middleware blocked with full channel")
	}
}
