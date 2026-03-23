// Package webhook implements a gateway Block that delivers signed HTTP webhook events
// to a configured endpoint with retry and HMAC-SHA256 payload signing.
//
// # Signature Verification
//
// Receivers verify the X-Apiloom-Signature header:
//
//	mac := hmac.New(sha256.New, []byte(secret))
//	mac.Write(body)
//	expected := hex.EncodeToString(mac.Sum(nil))
//	ok := hmac.Equal([]byte(expected), []byte(r.Header.Get("X-Apiloom-Signature")))
//
// # Retry Policy
//
// On 5xx responses or network errors: retry up to 3 times with exponential backoff
// (1s, 2s, 4s). On 4xx: stop immediately (receiver rejected the payload).
// On 2xx: stop, delivery succeeded.
package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/luraproject/lura/v2/proxy"
	"github.com/prometheus/client_golang/prometheus"
)

var (
	deliveryAttemptsTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "apiloom_webhook_delivery_attempts_total",
		Help: "Webhook delivery attempts by outcome.",
	}, []string{"status"}) // status: success | retry | failed
)

func init() {
	prometheus.MustRegister(deliveryAttemptsTotal)
}

// deliveryEvent is the payload queued by the proxy middleware.
type deliveryEvent struct {
	ID        string    `json:"id"`
	Type      EventType `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	Route     string    `json:"route"`
	Method    string    `json:"method"`
	Status    int       `json:"status,omitempty"`
	LatencyMs float64   `json:"latency_ms,omitempty"`
}

// Webhook block delivers signed HTTP events to a configured endpoint.
type Webhook struct {
	cfg    Config
	ch     chan deliveryEvent
	client *http.Client
	logger *slog.Logger
}

// New constructs a Webhook block. Call Start(ctx) to begin the background worker.
func New(cfg Config, logger *slog.Logger) (*Webhook, error) {
	if cfg.URL == "" {
		return nil, fmt.Errorf("webhook: url is required")
	}
	if cfg.TimeoutSeconds == 0 {
		cfg.TimeoutSeconds = 10
	}
	w := &Webhook{
		cfg:    cfg,
		ch:     make(chan deliveryEvent, channelCap),
		client: &http.Client{Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second},
		logger: logger,
	}
	return w, nil
}

// Start launches the background delivery worker. Runs until ctx is cancelled.
func (w *Webhook) Start(ctx context.Context) {
	go w.worker(ctx)
}

func (w *Webhook) worker(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-w.ch:
			if !ok {
				return
			}
			body, err := json.Marshal(ev)
			if err != nil {
				w.logger.Error("webhook: marshal failed", "error", err)
				continue
			}
			var sig string
			if w.cfg.Secret != "" {
				sig = computeHMAC(body, w.cfg.Secret)
			}
			w.deliverWithRetry(ctx, w.cfg.URL, body, sig)
		}
	}
}

// deliverWithRetry sends body to url with HMAC sig header.
// Retries up to maxRetries times on 5xx or network error with exponential backoff.
func (w *Webhook) deliverWithRetry(ctx context.Context, url string, body []byte, sig string) {
	delay := baseDelay
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return
			case <-time.After(delay):
			}
			delay *= 2
		}

		reqCtx, cancel := context.WithTimeout(ctx, time.Duration(w.cfg.TimeoutSeconds)*time.Second)
		req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			cancel()
			w.logger.Error("webhook: build request failed", "error", err)
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Apiloom-Event", "response")
		if sig != "" {
			req.Header.Set("X-Apiloom-Signature", sig)
		}

		resp, doErr := w.client.Do(req)
		cancel()
		if doErr != nil {
			w.logger.Warn("webhook delivery error", "attempt", attempt+1, "error", doErr)
			deliveryAttemptsTotal.WithLabelValues("retry").Inc()
			continue
		}
		// Drain body for connection reuse.
		io.Copy(io.Discard, resp.Body) //nolint:errcheck
		resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			deliveryAttemptsTotal.WithLabelValues("success").Inc()
			return
		}
		if resp.StatusCode < 500 {
			// 4xx — receiver rejected payload; do not retry.
			w.logger.Warn("webhook rejected by receiver", "status", resp.StatusCode)
			deliveryAttemptsTotal.WithLabelValues("failed").Inc()
			return
		}
		// 5xx — retry.
		deliveryAttemptsTotal.WithLabelValues("retry").Inc()
	}

	deliveryAttemptsTotal.WithLabelValues("failed").Inc()
	w.logger.Error("webhook delivery exhausted retries", "url", url)
}

// DeliverWithRetryForTest exposes deliverWithRetry for test assertions.
// Must only be called in tests.
func (w *Webhook) DeliverWithRetryForTest(ctx context.Context, url string, body []byte, sig string) {
	w.deliverWithRetry(ctx, url, body, sig)
}

// Middleware returns a Lura proxy.Middleware that enqueues a delivery event
// after each proxied response. Never blocks the hot path.
func (w *Webhook) Middleware() proxy.Middleware {
	return func(next ...proxy.Proxy) proxy.Proxy {
		var n proxy.Proxy
		if len(next) > 0 && next[0] != nil {
			n = next[0]
		} else {
			n = func(_ context.Context, _ *proxy.Request) (*proxy.Response, error) {
				return &proxy.Response{IsComplete: true}, nil
			}
		}

		return func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
			start := time.Now()
			resp, err := n(ctx, req)
			latencyMs := float64(time.Since(start).Nanoseconds()) / 1e6

			status := 0
			if resp != nil {
				status = resp.Metadata.StatusCode
			}

			ev := deliveryEvent{
				ID:        newID(),
				Type:      EventResponse,
				Timestamp: time.Now(),
				Route:     req.Path,
				Method:    req.Method,
				Status:    status,
				LatencyMs: latencyMs,
			}

			select {
			case w.ch <- ev:
			default:
				w.logger.Warn("webhook channel full, dropping event", "route", req.Path)
			}

			return resp, err
		}
	}
}

// Name returns the block name.
func (w *Webhook) Name() string { return blockName }

// Version returns the block version.
func (w *Webhook) Version() string { return blockVersion }

// ConfigSchema returns a JSON schema for this block's config.
func (w *Webhook) ConfigSchema() json.RawMessage {
	schema := []byte(`{
		"$schema": "http://json-schema.org/draft-07/schema#",
		"type": "object",
		"required": ["url"],
		"properties": {
			"url":             {"type": "string", "format": "uri"},
			"secret":          {"type": "string"},
			"events":          {"type": "array", "items": {"type": "string"}},
			"timeout_seconds": {"type": "integer", "minimum": 1},
			"include_body":    {"type": "boolean"}
		}
	}`)
	return json.RawMessage(schema)
}

// Shutdown is a no-op — the worker drains on context cancellation.
func (w *Webhook) Shutdown(_ context.Context) error { return nil }

// Metrics returns prometheus collectors for this block.
func (w *Webhook) Metrics() []prometheus.Collector {
	return []prometheus.Collector{deliveryAttemptsTotal}
}

// computeHMAC returns the HMAC-SHA256 hex signature of body with secret.
func computeHMAC(body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hex.EncodeToString(mac.Sum(nil))
}

// newID generates a random 8-byte hex delivery ID.
func newID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "0000000000000000"
	}
	return hex.EncodeToString(b)
}
