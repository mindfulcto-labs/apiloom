package webhook

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebhookSignPayload(t *testing.T) {
	tests := []struct {
		name   string
		body   []byte
		secret string
	}{
		{
			name:   "basic signing",
			body:   []byte(`{"event":"route.created"}`),
			secret: "test-secret-key",
		},
		{
			name:   "empty body",
			body:   []byte{},
			secret: "another-secret",
		},
		{
			name:   "unicode payload",
			body:   []byte(`{"name":"route-\u00e9"}`),
			secret: "unicode-secret",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sig := SignPayload(tt.body, tt.secret)
			require.NotEmpty(t, sig, "signature must not be empty")

			// Verify signature is valid HMAC-SHA256 hex
			mac := hmac.New(sha256.New, []byte(tt.secret))
			mac.Write(tt.body)
			expected := hex.EncodeToString(mac.Sum(nil))

			assert.Equal(t, 1, subtle.ConstantTimeCompare([]byte(sig), []byte(expected)),
				"signature mismatch")
		})
	}
}

func TestWebhookDeliverSuccess(t *testing.T) {
	var receivedBody []byte
	var receivedSig string
	var receivedEvent string
	var receivedID string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedSig = r.Header.Get("X-Webhook-Signature")
		receivedEvent = r.Header.Get("X-Webhook-Event")
		receivedID = r.Header.Get("X-Webhook-ID")
		receivedBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	endpoint := WebhookEndpoint{
		ID:     uuid.New(),
		URL:    srv.URL,
		Secret: "delivery-secret",
		Active: true,
	}
	payload := WebhookPayload{
		Event:     EventRouteCreated,
		Timestamp: time.Now().UTC(),
		OrgID:     uuid.New(),
		Data:      json.RawMessage(`{"id":"test"}`),
	}

	d := NewDeliverer(nil)
	err := d.Deliver(context.Background(), endpoint, payload)
	require.NoError(t, err)

	// Verify body was received
	require.NotEmpty(t, receivedBody)

	// Verify HMAC signature
	mac := hmac.New(sha256.New, []byte(endpoint.Secret))
	mac.Write(receivedBody)
	expectedSig := hex.EncodeToString(mac.Sum(nil))
	assert.Equal(t, 1, subtle.ConstantTimeCompare([]byte(receivedSig), []byte(expectedSig)))

	// Verify headers present
	assert.Equal(t, EventRouteCreated, receivedEvent)
	assert.NotEmpty(t, receivedID)
}

func TestWebhookDeliverRetryOn5xx(t *testing.T) {
	var attempts atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		count := attempts.Add(1)
		if count < 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	endpoint := WebhookEndpoint{
		ID:     uuid.New(),
		URL:    srv.URL,
		Secret: "retry-secret",
		Active: true,
	}
	payload := WebhookPayload{
		Event:     EventRouteUpdated,
		Timestamp: time.Now().UTC(),
		OrgID:     uuid.New(),
		Data:      json.RawMessage(`{}`),
	}

	d := newTestDeliverer(nil)
	err := d.Deliver(context.Background(), endpoint, payload)
	require.NoError(t, err)
	assert.Equal(t, int32(3), attempts.Load(), "should have retried until success")
}

func TestWebhookDeliverNoRetryOn4xx(t *testing.T) {
	var attempts atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	endpoint := WebhookEndpoint{
		ID:     uuid.New(),
		URL:    srv.URL,
		Secret: "no-retry-secret",
		Active: true,
	}
	payload := WebhookPayload{
		Event:     EventRouteDeleted,
		Timestamp: time.Now().UTC(),
		OrgID:     uuid.New(),
		Data:      json.RawMessage(`{}`),
	}

	d := newTestDeliverer(nil)
	err := d.Deliver(context.Background(), endpoint, payload)
	require.Error(t, err)
	assert.Equal(t, int32(1), attempts.Load(), "should not retry on 4xx")
}

func TestWebhookDeliverMaxRetries(t *testing.T) {
	var attempts atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	endpoint := WebhookEndpoint{
		ID:     uuid.New(),
		URL:    srv.URL,
		Secret: "max-retry-secret",
		Active: true,
	}
	payload := WebhookPayload{
		Event:     EventRouteCreated,
		Timestamp: time.Now().UTC(),
		OrgID:     uuid.New(),
		Data:      json.RawMessage(`{}`),
	}

	d := newTestDeliverer(nil)
	err := d.Deliver(context.Background(), endpoint, payload)
	require.Error(t, err)
	assert.Equal(t, int32(3), attempts.Load(), "should stop after max attempts")
}

func TestWebhookDeliverContextCancellation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	endpoint := WebhookEndpoint{
		ID:     uuid.New(),
		URL:    srv.URL,
		Secret: "cancel-secret",
		Active: true,
	}
	payload := WebhookPayload{
		Event:     EventRouteCreated,
		Timestamp: time.Now().UTC(),
		OrgID:     uuid.New(),
		Data:      json.RawMessage(`{}`),
	}

	d := newTestDeliverer(nil)
	err := d.Deliver(ctx, endpoint, payload)
	require.Error(t, err)
}

// newTestDeliverer creates a deliverer with zero backoff for fast tests.
func newTestDeliverer(store *Store) *Deliverer {
	d := NewDeliverer(store)
	d.baseBackoff = 0 // No actual waiting in tests
	return d
}
