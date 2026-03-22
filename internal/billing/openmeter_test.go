package billing

import (
	"context"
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

	"github.com/flexgateway/flexgateway/internal/domain"
)

func TestOpenMeter_toCloudEvent(t *testing.T) {
	consumerID := uuid.New()
	event := &domain.UsageEvent{
		ID:             uuid.New(),
		OrganizationID: uuid.New(),
		ConsumerID:     &consumerID,
		APIID:          "api-123",
		Method:         "POST",
		Path:           "/v1/chat",
		StatusCode:     200,
		LatencyMs:      42,
		TokensUsed:     150,
		BytesIn:        1024,
		BytesOut:       2048,
		CreatedAt:      time.Date(2026, 3, 22, 10, 0, 0, 0, time.UTC),
	}

	ce := toCloudEvent(event)

	assert.Equal(t, "1.0", ce.SpecVersion)
	assert.Equal(t, event.ID.String(), ce.ID)
	assert.Equal(t, "flexgateway", ce.Source)
	assert.Equal(t, "api.request", ce.Type)
	assert.Equal(t, event.OrganizationID.String(), ce.Subject)
	assert.Equal(t, event.CreatedAt, ce.Time)

	assert.Equal(t, "api-123", ce.Data["api_id"])
	assert.Equal(t, "POST", ce.Data["method"])
	assert.Equal(t, 200, ce.Data["status_code"])
	assert.Equal(t, int64(42), ce.Data["latency_ms"])
	assert.Equal(t, int64(150), ce.Data["tokens_used"])
	assert.Equal(t, int64(1024), ce.Data["bytes_in"])
	assert.Equal(t, int64(2048), ce.Data["bytes_out"])
	assert.Equal(t, consumerID.String(), ce.Data["consumer_id"])

	// Verify JSON round-trip produces valid CloudEvents
	b, err := json.Marshal(ce)
	require.NoError(t, err)

	var parsed map[string]interface{}
	require.NoError(t, json.Unmarshal(b, &parsed))
	assert.Equal(t, "1.0", parsed["specversion"])
	assert.Equal(t, "api.request", parsed["type"])
}

func TestOpenMeter_toCloudEvent_NilConsumer(t *testing.T) {
	event := &domain.UsageEvent{
		ID:             uuid.New(),
		OrganizationID: uuid.New(),
		ConsumerID:     nil,
		APIID:          "api-456",
		Method:         "GET",
		CreatedAt:      time.Now(),
	}

	ce := toCloudEvent(event)
	assert.Equal(t, "", ce.Data["consumer_id"])
}

func TestOpenMeter_IngestEvents_Success(t *testing.T) {
	var receivedBody []byte
	var receivedContentType string
	var receivedAuth string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedContentType = r.Header.Get("Content-Type")
		receivedAuth = r.Header.Get("Authorization")
		body, _ := io.ReadAll(r.Body)
		receivedBody = body
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := NewOpenMeterClient(srv.URL, "test-api-key")
	events := []*domain.UsageEvent{
		{
			ID:             uuid.New(),
			OrganizationID: uuid.New(),
			APIID:          "api-1",
			Method:         "GET",
			StatusCode:     200,
			CreatedAt:      time.Now(),
		},
	}

	err := client.IngestEvents(context.Background(), events)
	require.NoError(t, err)

	assert.Equal(t, "application/cloudevents-batch+json", receivedContentType)
	assert.Equal(t, "Bearer test-api-key", receivedAuth)

	var parsed []CloudEvent
	require.NoError(t, json.Unmarshal(receivedBody, &parsed))
	assert.Len(t, parsed, 1)
	assert.Equal(t, "1.0", parsed[0].SpecVersion)
}

func TestOpenMeter_IngestEvents_NoAPIKey(t *testing.T) {
	var receivedAuth string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := NewOpenMeterClient(srv.URL, "")
	events := []*domain.UsageEvent{
		{
			ID:             uuid.New(),
			OrganizationID: uuid.New(),
			APIID:          "api-1",
			Method:         "GET",
			CreatedAt:      time.Now(),
		},
	}

	err := client.IngestEvents(context.Background(), events)
	require.NoError(t, err)
	assert.Empty(t, receivedAuth)
}

func TestOpenMeter_IngestEvents_Retries5xx(t *testing.T) {
	var attempts atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Drain request body
		io.Copy(io.Discard, r.Body)
		n := attempts.Add(1)
		if n <= 3 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := NewOpenMeterClient(srv.URL, "")
	events := []*domain.UsageEvent{
		{
			ID:             uuid.New(),
			OrganizationID: uuid.New(),
			APIID:          "api-1",
			Method:         "GET",
			CreatedAt:      time.Now(),
		},
	}

	// Should fail — only 3 retries allowed, but server fails 3 times
	// (initial + 3 retries = 4 attempts, server fails first 3)
	// Actually: initial attempt + 3 retries = 4 total. Server fails first 3, succeeds on 4th.
	err := client.IngestEvents(context.Background(), events)
	require.NoError(t, err)
	assert.Equal(t, int32(4), attempts.Load()) // 1 initial + 3 retries
}

func TestOpenMeter_IngestEvents_ExhaustsRetries(t *testing.T) {
	var attempts atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		attempts.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	client := NewOpenMeterClient(srv.URL, "")
	events := []*domain.UsageEvent{
		{
			ID:             uuid.New(),
			OrganizationID: uuid.New(),
			APIID:          "api-1",
			Method:         "GET",
			CreatedAt:      time.Now(),
		},
	}

	err := client.IngestEvents(context.Background(), events)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "500")
	assert.Equal(t, int32(4), attempts.Load()) // 1 initial + 3 retries
}

func TestOpenMeter_IngestEvents_NoRetryOn4xx(t *testing.T) {
	var attempts atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		attempts.Add(1)
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	client := NewOpenMeterClient(srv.URL, "")
	events := []*domain.UsageEvent{
		{
			ID:             uuid.New(),
			OrganizationID: uuid.New(),
			APIID:          "api-1",
			Method:         "GET",
			CreatedAt:      time.Now(),
		},
	}

	err := client.IngestEvents(context.Background(), events)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "400")
	assert.Equal(t, int32(1), attempts.Load()) // No retries on 4xx
}

func TestOpenMeter_IngestEvents_EmptySlice(t *testing.T) {
	client := NewOpenMeterClient("http://localhost:9999", "")
	err := client.IngestEvents(context.Background(), nil)
	require.NoError(t, err) // no-op for empty input
}
