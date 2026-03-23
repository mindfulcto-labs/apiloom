// Package slack implements a gateway Block that sends alert messages to Slack
// via Incoming Webhooks when route error rates exceed configured thresholds.
// Alert rate is limited per-route to prevent notification floods.
package slack

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/luraproject/lura/v2/proxy"
)

// routeWindow tracks per-route error rates and last alert time.
type routeWindow struct {
	mu          sync.Mutex
	errorCount  int
	totalCount  int
	lastAlertAt time.Time
	windowStart time.Time
}

// SlackNotify block sends Slack alerts on threshold violations.
type SlackNotify struct {
	cfg      Config
	windows  sync.Map // map[string]*routeWindow
	client   *http.Client
	logger   *slog.Logger
	cooldown time.Duration
}

// New constructs a SlackNotify block.
func New(cfg Config, logger *slog.Logger) (*SlackNotify, error) {
	if cfg.WebhookURL == "" {
		return nil, fmt.Errorf("slack-notify: webhook_url is required")
	}
	if cfg.Username == "" {
		cfg.Username = "Apiloom Gateway"
	}
	cooldown := defaultCooldown
	if cfg.CooldownMinutes > 0 {
		cooldown = time.Duration(cfg.CooldownMinutes) * time.Minute
	}
	return &SlackNotify{
		cfg:      cfg,
		client:   &http.Client{Timeout: 10 * time.Second},
		logger:   logger,
		cooldown: cooldown,
	}, nil
}

// Middleware returns a Lura proxy.Middleware that evaluates error rate thresholds
// and fires Slack alerts asynchronously. Never blocks the hot path.
func (s *SlackNotify) Middleware() proxy.Middleware {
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
			resp, err := n(ctx, req)

			if resp != nil && s.cfg.Thresholds.ErrorRatePercent > 0 {
				s.evaluate(ctx, req.Path, resp.Metadata.StatusCode)
			}

			return resp, err
		}
	}
}

// evaluate updates window counters and fires an alert if threshold is exceeded.
func (s *SlackNotify) evaluate(ctx context.Context, route string, status int) {
	v, _ := s.windows.LoadOrStore(route, &routeWindow{windowStart: time.Now()})
	w := v.(*routeWindow)

	w.mu.Lock()
	w.totalCount++
	if status >= 500 {
		w.errorCount++
	}

	windowSec := s.cfg.Thresholds.WindowSeconds
	if windowSec == 0 {
		windowSec = 60
	}
	if time.Since(w.windowStart) > time.Duration(windowSec)*time.Second {
		w.errorCount = 0
		w.totalCount = 0
		w.windowStart = time.Now()
	}

	var shouldAlert bool
	var errorRate float64
	if w.totalCount >= 10 {
		errorRate = float64(w.errorCount) / float64(w.totalCount) * 100
		if errorRate >= s.cfg.Thresholds.ErrorRatePercent && time.Since(w.lastAlertAt) >= s.cooldown {
			shouldAlert = true
			w.lastAlertAt = time.Now()
		}
	}
	w.mu.Unlock()

	if shouldAlert {
		go s.sendAlert(ctx, route, "error_rate", errorRate)
	}
}

func (s *SlackNotify) sendAlert(ctx context.Context, route, alertType string, value float64) {
	payload := map[string]interface{}{
		"username": s.cfg.Username,
		"attachments": []map[string]interface{}{
			{
				"color":    "#ff0000",
				"fallback": fmt.Sprintf("[Apiloom] Alert: %s on %s", alertType, route),
				"title":    fmt.Sprintf("[Apiloom] %s alert", alertType),
				"fields": []map[string]string{
					{"title": "Route", "value": route, "short": "true"},
					{"title": "Error Rate", "value": fmt.Sprintf("%.1f%%", value), "short": "true"},
					{"title": "Threshold", "value": fmt.Sprintf("%.1f%%", s.cfg.Thresholds.ErrorRatePercent), "short": "true"},
					{"title": "Time", "value": time.Now().Format(time.RFC3339), "short": "true"},
				},
				"footer": "Apiloom Gateway",
				"ts":     time.Now().Unix(),
			},
		},
	}
	if s.cfg.Channel != "" {
		payload["channel"] = s.cfg.Channel
	}

	body, err := json.Marshal(payload)
	if err != nil {
		s.logger.Error("slack-notify: marshal failed", "error", err)
		return
	}

	reqCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, s.cfg.WebhookURL, bytes.NewReader(body))
	if err != nil {
		s.logger.Error("slack-notify: build request failed", "error", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		s.logger.Error("slack-notify: delivery failed", "error", err)
		return
	}
	io.Copy(io.Discard, resp.Body) //nolint:errcheck
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		s.logger.Warn("slack-notify: non-200 response", "status", resp.StatusCode)
	}
}

// Name returns the block name.
func (s *SlackNotify) Name() string { return blockName }

// Version returns the block version.
func (s *SlackNotify) Version() string { return blockVersion }

// ConfigSchema returns a JSON schema for this block's config.
func (s *SlackNotify) ConfigSchema() json.RawMessage {
	schema := []byte(`{
		"$schema": "http://json-schema.org/draft-07/schema#",
		"type": "object",
		"required": ["webhook_url"],
		"properties": {
			"webhook_url":     {"type": "string", "format": "uri"},
			"channel":         {"type": "string"},
			"username":        {"type": "string"},
			"cooldown_minutes": {"type": "integer", "minimum": 0},
			"thresholds": {
				"type": "object",
				"properties": {
					"error_rate_percent": {"type": "number", "minimum": 0, "maximum": 100},
					"latency_p99_ms":    {"type": "integer", "minimum": 0},
					"window_seconds":    {"type": "integer", "minimum": 10}
				}
			}
		}
	}`)
	return json.RawMessage(schema)
}

// Shutdown is a no-op.
func (s *SlackNotify) Shutdown(_ context.Context) error { return nil }
