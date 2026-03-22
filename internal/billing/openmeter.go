package billing

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// MeterSink sends usage events to a metering backend.
type MeterSink interface {
	IngestEvents(ctx context.Context, events []*domain.UsageEvent) error
}

// CloudEvent represents a CloudEvents 1.0 structured event.
type CloudEvent struct {
	SpecVersion string                 `json:"specversion"`
	ID          string                 `json:"id"`
	Source      string                 `json:"source"`
	Type        string                 `json:"type"`
	Subject     string                 `json:"subject"`
	Time        time.Time              `json:"time"`
	Data        map[string]interface{} `json:"data"`
}

// OpenMeterClient sends usage events to OpenMeter via CloudEvents HTTP POST.
type OpenMeterClient struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// NewOpenMeterClient creates an OpenMeterClient targeting the given base URL.
func NewOpenMeterClient(baseURL, apiKey string) *OpenMeterClient {
	return &OpenMeterClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// retryBackoffs defines the wait durations between retry attempts.
var retryBackoffs = []time.Duration{100 * time.Millisecond, 500 * time.Millisecond, 2 * time.Second}

// toCloudEvent converts a domain UsageEvent to a CloudEvents 1.0 event.
func toCloudEvent(event *domain.UsageEvent) CloudEvent {
	consumerID := ""
	if event.ConsumerID != nil {
		consumerID = event.ConsumerID.String()
	}

	return CloudEvent{
		SpecVersion: "1.0",
		ID:          event.ID.String(),
		Source:      "flexgateway",
		Type:        "api.request",
		Subject:     event.OrganizationID.String(),
		Time:        event.CreatedAt,
		Data: map[string]interface{}{
			"api_id":      event.APIID,
			"method":      event.Method,
			"status_code": event.StatusCode,
			"latency_ms":  event.LatencyMs,
			"tokens_used": event.TokensUsed,
			"bytes_in":    event.BytesIn,
			"bytes_out":   event.BytesOut,
			"consumer_id": consumerID,
		},
	}
}

// IngestEvents sends a batch of usage events to OpenMeter as CloudEvents.
// It retries on 5xx and timeout errors up to 3 times with exponential backoff.
// Returns immediately on 4xx errors (no retry — indicates bad data).
func (c *OpenMeterClient) IngestEvents(ctx context.Context, events []*domain.UsageEvent) error {
	if len(events) == 0 {
		return nil
	}

	cloudEvents := make([]CloudEvent, 0, len(events))
	for _, e := range events {
		cloudEvents = append(cloudEvents, toCloudEvent(e))
	}

	body, err := json.Marshal(cloudEvents)
	if err != nil {
		return fmt.Errorf("marshaling cloud events: %w", err)
	}

	var lastErr error
	maxAttempts := 1 + len(retryBackoffs) // initial + retries

	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return fmt.Errorf("ingesting events: %w", ctx.Err())
			case <-time.After(retryBackoffs[attempt-1]):
			}
		}

		reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodPost,
			c.baseURL+"/api/v1/events", bytes.NewReader(body))
		if err != nil {
			cancel()
			return fmt.Errorf("creating ingest request: %w", err)
		}

		req.Header.Set("Content-Type", "application/cloudevents-batch+json")
		if c.apiKey != "" {
			req.Header.Set("Authorization", "Bearer "+c.apiKey)
		}

		resp, err := c.httpClient.Do(req)
		cancel()
		if err != nil {
			lastErr = fmt.Errorf("sending events to openmeter: %w", err)
			continue // retry on network errors
		}
		// Drain body to enable connection reuse per concurrency.md.
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return nil
		}

		lastErr = fmt.Errorf("openmeter returned status %d", resp.StatusCode)

		// 4xx errors are not retryable (bad data).
		if resp.StatusCode >= 400 && resp.StatusCode < 500 {
			return lastErr
		}

		// 5xx errors: retry.
	}

	return fmt.Errorf("ingesting events after %d attempts: %w", maxAttempts, lastErr)
}

// NoopMeterSink is a no-op MeterSink for testing or when metering is disabled.
type NoopMeterSink struct{}

// IngestEvents does nothing and returns nil.
func (n *NoopMeterSink) IngestEvents(_ context.Context, _ []*domain.UsageEvent) error {
	return nil
}
