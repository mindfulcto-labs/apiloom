package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
)

const (
	maxAttempts     = 3
	defaultBackoff  = 1 * time.Second
	maxResponseBody = 1024 // 1KB per security rules
)

// Deliverer sends webhook payloads to registered endpoints with HMAC-SHA256
// signing and retry logic.
type Deliverer struct {
	client      *http.Client
	store       *Store
	baseBackoff time.Duration
}

// NewDeliverer creates a Deliverer with the given store and a 10s timeout HTTP client.
func NewDeliverer(store *Store) *Deliverer {
	return &Deliverer{
		client:      &http.Client{Timeout: 10 * time.Second},
		store:       store,
		baseBackoff: defaultBackoff,
	}
}

// Deliver sends a webhook payload to the given endpoint with HMAC-SHA256 signing.
// Retries up to 3 times on 5xx or timeout with exponential backoff (1s, 4s, 16s).
func (d *Deliverer) Deliver(ctx context.Context, endpoint WebhookEndpoint, payload WebhookPayload) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshaling webhook payload: %w", err)
	}

	signature := SignPayload(body, endpoint.Secret)
	deliveryID := uuid.New()

	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("webhook delivery cancelled: %w", err)
		}

		// Exponential backoff: baseBackoff * 4^attempt (0, 1s, 4s, 16s)
		if attempt > 0 && d.baseBackoff > 0 {
			backoff := d.baseBackoff
			for i := 0; i < attempt; i++ {
				backoff *= 4
			}
			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return fmt.Errorf("webhook delivery cancelled during backoff: %w", ctx.Err())
			}
		}

		statusCode, respBody, err := d.doRequest(ctx, endpoint.URL, body, signature, payload.Event, deliveryID.String())
		if err != nil {
			lastErr = fmt.Errorf("webhook request attempt %d: %w", attempt+1, err)
			continue
		}

		// 2xx: success
		if statusCode >= 200 && statusCode < 300 {
			d.recordAttempt(ctx, endpoint, payload, deliveryID, attempt+1, statusCode, respBody, "success")
			return nil
		}

		// 4xx: do not retry (client error, not transient)
		if statusCode >= 400 && statusCode < 500 {
			d.recordAttempt(ctx, endpoint, payload, deliveryID, attempt+1, statusCode, respBody, "failed")
			return fmt.Errorf("webhook delivery failed with %d (not retryable)", statusCode)
		}

		// 5xx: retry
		lastErr = fmt.Errorf("webhook delivery attempt %d returned %d", attempt+1, statusCode)
		d.recordAttempt(ctx, endpoint, payload, deliveryID, attempt+1, statusCode, respBody, "retrying")
	}

	d.recordAttempt(ctx, endpoint, payload, deliveryID, maxAttempts, 0, "", "failed")
	return fmt.Errorf("webhook delivery exhausted %d attempts: %w", maxAttempts, lastErr)
}

func (d *Deliverer) doRequest(ctx context.Context, url string, body []byte, signature, event, deliveryID string) (int, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, "", fmt.Errorf("creating webhook request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Webhook-Signature", signature)
	req.Header.Set("X-Webhook-Event", event)
	req.Header.Set("X-Webhook-ID", deliveryID)

	resp, err := d.client.Do(req)
	if err != nil {
		return 0, "", fmt.Errorf("executing webhook request: %w", err)
	}
	defer resp.Body.Close()

	// Read limited response body for logging (per security rules: io.LimitReader)
	respBytes, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBody))
	// Drain remaining body for connection reuse
	io.Copy(io.Discard, resp.Body) //nolint:errcheck

	return resp.StatusCode, string(respBytes), nil
}

func (d *Deliverer) recordAttempt(ctx context.Context, endpoint WebhookEndpoint, payload WebhookPayload, deliveryID uuid.UUID, attempts, statusCode int, respBody, status string) {
	if d.store == nil {
		return
	}

	now := time.Now().UTC()
	code := &statusCode
	if statusCode == 0 {
		code = nil
	}
	body := &respBody
	if respBody == "" {
		body = nil
	}

	payloadBytes, _ := json.Marshal(payload)

	delivery := &WebhookDelivery{
		ID:              deliveryID,
		EndpointID:      endpoint.ID,
		OrganizationID:  endpoint.OrganizationID,
		Event:           payload.Event,
		Payload:         payloadBytes,
		Status:          status,
		ResponseCode:    code,
		ResponseBody:    body,
		Attempts:        attempts,
		MaxAttempts:     maxAttempts,
		LastAttemptedAt: &now,
	}

	// Best-effort recording; delivery should not fail because of logging errors
	_, _ = d.store.RecordDelivery(ctx, delivery)
}

// SignPayload computes HMAC-SHA256 hex digest of body using the given secret.
func SignPayload(body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}
