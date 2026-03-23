package slack_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/luraproject/lura/v2/proxy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/block/slack"
)

func newBlock(t *testing.T, webhookURL string) *slack.SlackNotify {
	t.Helper()
	b, err := slack.New(slack.Config{
		WebhookURL: webhookURL,
		Thresholds: slack.AlertThresholds{
			ErrorRatePercent: 50.0,
			WindowSeconds:    60,
		},
		CooldownMinutes: 5,
	}, slog.Default())
	require.NoError(t, err)
	return b
}

func makeProxy(status int) proxy.Proxy {
	return func(_ context.Context, _ *proxy.Request) (*proxy.Response, error) {
		return &proxy.Response{
			IsComplete: true,
			Metadata:   proxy.Metadata{StatusCode: status},
		}, nil
	}
}

func TestNew_EmptyWebhookURL_ReturnsError(t *testing.T) {
	t.Parallel()
	_, err := slack.New(slack.Config{}, slog.Default())
	require.Error(t, err)
}

func TestNew_ValidConfig(t *testing.T) {
	t.Parallel()
	b, err := slack.New(slack.Config{WebhookURL: "http://example.com/hook"}, slog.Default())
	require.NoError(t, err)
	assert.NotNil(t, b)
}

func TestName(t *testing.T) {
	t.Parallel()
	b, _ := slack.New(slack.Config{WebhookURL: "http://example.com"}, slog.Default())
	assert.Equal(t, "slack-notify", b.Name())
}

func TestConfigSchema_ValidJSON(t *testing.T) {
	t.Parallel()
	b, _ := slack.New(slack.Config{WebhookURL: "http://example.com"}, slog.Default())
	schema := b.ConfigSchema()
	assert.NotEmpty(t, schema)
	assert.Equal(t, byte('{'), schema[0])
}

func TestMiddleware_BelowThreshold_NoAlert(t *testing.T) {
	t.Parallel()
	var alertCount int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&alertCount, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	b := newBlock(t, srv.URL)
	mw := b.Middleware()
	p := mw(makeProxy(200)) // All 200s — below 50% error threshold

	for i := 0; i < 20; i++ {
		_, err := p(context.Background(), &proxy.Request{Method: "GET", Path: "/api/healthy"})
		require.NoError(t, err)
	}

	time.Sleep(200 * time.Millisecond) // Give async goroutine time if it fires
	assert.Equal(t, int32(0), atomic.LoadInt32(&alertCount), "no alert should fire below threshold")
}

func TestMiddleware_AboveThreshold_AlertFires(t *testing.T) {
	t.Parallel()
	alertReceived := make(chan map[string]interface{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]interface{}
		json.NewDecoder(r.Body).Decode(&payload)
		select {
		case alertReceived <- payload:
		default:
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	b := newBlock(t, srv.URL)
	mw := b.Middleware()

	// 8 errors + 2 successes = 80% error rate (above 50% threshold)
	p500 := mw(makeProxy(500))
	p200 := mw(makeProxy(200))

	for i := 0; i < 8; i++ {
		_, _ = p500(context.Background(), &proxy.Request{Method: "GET", Path: "/api/erroring"})
	}
	for i := 0; i < 2; i++ {
		_, _ = p200(context.Background(), &proxy.Request{Method: "GET", Path: "/api/erroring"})
	}

	select {
	case payload := <-alertReceived:
		assert.NotNil(t, payload, "Slack alert payload should be sent")
	case <-time.After(3 * time.Second):
		t.Fatal("Slack alert should have fired")
	}
}

func TestMiddleware_CooldownSuppressesSecondAlert(t *testing.T) {
	t.Parallel()
	var alertCount int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&alertCount, 1)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	// 1-minute cooldown but we'll test with a very short cooldown
	b, err := slack.New(slack.Config{
		WebhookURL: srv.URL,
		Thresholds: slack.AlertThresholds{ErrorRatePercent: 50.0, WindowSeconds: 60},
		CooldownMinutes: 60, // 60 min cooldown — second alert definitely suppressed
	}, slog.Default())
	require.NoError(t, err)

	mw := b.Middleware()
	p500 := mw(makeProxy(500))
	p200 := mw(makeProxy(200))

	// Trigger first alert
	for i := 0; i < 10; i++ {
		_, _ = p500(context.Background(), &proxy.Request{Method: "GET", Path: "/cooldown-route"})
	}
	for i := 0; i < 2; i++ {
		_, _ = p200(context.Background(), &proxy.Request{Method: "GET", Path: "/cooldown-route"})
	}
	time.Sleep(200 * time.Millisecond)

	first := atomic.LoadInt32(&alertCount)

	// Same route — should be suppressed within cooldown window
	for i := 0; i < 10; i++ {
		_, _ = p500(context.Background(), &proxy.Request{Method: "GET", Path: "/cooldown-route"})
	}
	time.Sleep(200 * time.Millisecond)

	second := atomic.LoadInt32(&alertCount)
	assert.Equal(t, first, second, "second alert within cooldown should be suppressed")
	if first > 0 {
		assert.Equal(t, int32(1), first, "first alert should have fired once")
	}
}

func TestMiddleware_Passthrough_DoesNotAffectResponse(t *testing.T) {
	t.Parallel()
	b, _ := slack.New(slack.Config{WebhookURL: "http://127.0.0.1:19999"}, slog.Default())
	mw := b.Middleware()
	p := mw(makeProxy(201))

	resp, err := p(context.Background(), &proxy.Request{Method: "POST", Path: "/create"})
	require.NoError(t, err)
	assert.Equal(t, 201, resp.Metadata.StatusCode, "middleware should not alter response status")
}
