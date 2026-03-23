package pagerduty_test

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/luraproject/lura/v2/proxy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/block/pagerduty"
)

func TestNew_EmptyRoutingKey_ReturnsError(t *testing.T) {
	t.Parallel()
	_, err := pagerduty.New(pagerduty.Config{}, slog.Default())
	require.Error(t, err)
}

func TestNew_ValidConfig(t *testing.T) {
	t.Parallel()
	b, err := pagerduty.New(pagerduty.Config{RoutingKey: "test-key-abc"}, slog.Default())
	require.NoError(t, err)
	assert.NotNil(t, b)
}

func TestName(t *testing.T) {
	t.Parallel()
	b, _ := pagerduty.New(pagerduty.Config{RoutingKey: "key"}, slog.Default())
	assert.Equal(t, "pagerduty", b.Name())
}

func TestSeverityMapping(t *testing.T) {
	t.Parallel()
	tests := []struct {
		severity pagerduty.Severity
		expected string
	}{
		{pagerduty.SeverityCritical, "critical"},
		{pagerduty.SeverityHigh, "error"},
		{pagerduty.SeverityMedium, "warning"},
		{pagerduty.SeverityLow, "info"},
	}
	for _, tt := range tests {
		t.Run(string(tt.severity), func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.expected, pagerduty.PDSeverity(tt.severity))
		})
	}
}

func TestDedupKey_Deterministic(t *testing.T) {
	t.Parallel()
	key1 := pagerduty.DedupKey("/api/payments", "error_rate")
	key2 := pagerduty.DedupKey("/api/payments", "error_rate")
	key3 := pagerduty.DedupKey("/api/users", "error_rate")

	assert.Equal(t, key1, key2, "same input should produce same dedup key")
	assert.NotEqual(t, key1, key3, "different routes should produce different keys")
	assert.Contains(t, key1, "apiloom-", "key should have apiloom- prefix")
}

func TestCreateIncident_PostsToConfiguredEndpoint(t *testing.T) {
	t.Parallel()
	received := make(chan map[string]interface{}, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload map[string]interface{}
		json.NewDecoder(r.Body).Decode(&payload)
		received <- payload
		w.WriteHeader(http.StatusAccepted) // PD returns 202
	}))
	defer srv.Close()

	b, err := pagerduty.New(pagerduty.Config{
		RoutingKey:         "test-routing-key-123",
		DefaultSeverity:    pagerduty.SeverityCritical,
		ErrorRateThreshold: 50.0,
		CooldownMinutes:    0, // Effectively no cooldown for test
	}, slog.Default())
	require.NoError(t, err)
	b.SetEndpoint(srv.URL) // Test override

	b.CreateIncidentForTest(context.Background(), "/api/payments", "error_rate")

	select {
	case payload := <-received:
		assert.Equal(t, "test-routing-key-123", payload["routing_key"])
		assert.Equal(t, "trigger", payload["event_action"])
		dedupKey, ok := payload["dedup_key"].(string)
		require.True(t, ok)
		assert.Contains(t, dedupKey, "apiloom-")

		inner, ok := payload["payload"].(map[string]interface{})
		require.True(t, ok)
		assert.Equal(t, "critical", inner["severity"])
	default:
		t.Fatal("no PagerDuty payload received")
	}
}

func TestMiddleware_Passthrough_DoesNotAffectResponse(t *testing.T) {
	t.Parallel()
	b, _ := pagerduty.New(pagerduty.Config{RoutingKey: "key"}, slog.Default())
	mw := b.Middleware()

	next := func(_ context.Context, _ *proxy.Request) (*proxy.Response, error) {
		return &proxy.Response{IsComplete: true, Metadata: proxy.Metadata{StatusCode: 200}}, nil
	}
	p := mw(next)

	resp, err := p(context.Background(), &proxy.Request{Method: "GET", Path: "/test"})
	require.NoError(t, err)
	assert.Equal(t, 200, resp.Metadata.StatusCode)
}
