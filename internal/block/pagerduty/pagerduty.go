// Package pagerduty implements a gateway Block that creates PagerDuty incidents
// via the Events API v2 when route error rates exceed configured thresholds.
//
// # Dedup Key
//
// Dedup key format: "apiloom-{sha256(route+alertType)[:8]}"
// PagerDuty deduplicates multiple triggers with the same key within the
// incident lifecycle (i.e., the same on-call engineer is not paged twice).
//
// # Severity Mapping
//
//	Apiloom critical → PagerDuty critical
//	Apiloom high     → PagerDuty error
//	Apiloom medium   → PagerDuty warning
//	Apiloom low      → PagerDuty info
package pagerduty

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/luraproject/lura/v2/proxy"
)

// PDSeverity maps an Apiloom Severity to a PagerDuty severity string.
// Exported for test assertions.
func PDSeverity(s Severity) string {
	switch s {
	case SeverityCritical:
		return "critical"
	case SeverityHigh:
		return "error"
	case SeverityMedium:
		return "warning"
	default:
		return "info"
	}
}

// DedupKey returns a stable, deterministic incident dedup key for a given route
// and alert type. Exported for test assertions.
func DedupKey(route, alertType string) string {
	h := sha256.Sum256([]byte(route + alertType))
	return fmt.Sprintf("apiloom-%x", h[:8])
}

type routeState struct {
	mu          sync.Mutex
	errorCount  int
	totalCount  int
	windowStart time.Time
	lastAlertAt time.Time
}

// PagerDuty block creates PagerDuty incidents on threshold violations.
type PagerDuty struct {
	cfg      Config
	endpoint string // overridable for tests
	states   sync.Map
	client   *http.Client
	logger   *slog.Logger
	cooldown time.Duration
}

// New constructs a PagerDuty block.
func New(cfg Config, logger *slog.Logger) (*PagerDuty, error) {
	if cfg.RoutingKey == "" {
		return nil, fmt.Errorf("pagerduty: routing_key is required")
	}
	if cfg.Source == "" {
		cfg.Source = "apiloom-gateway"
	}
	if cfg.DefaultSeverity == "" {
		cfg.DefaultSeverity = SeverityHigh
	}
	cooldown := 15 * time.Minute
	if cfg.CooldownMinutes > 0 {
		cooldown = time.Duration(cfg.CooldownMinutes) * time.Minute
	}
	return &PagerDuty{
		cfg:      cfg,
		endpoint: pdEndpoint,
		client:   &http.Client{Timeout: 15 * time.Second},
		logger:   logger,
		cooldown: cooldown,
	}, nil
}

// SetEndpoint overrides the PagerDuty API endpoint. Use only in tests.
func (p *PagerDuty) SetEndpoint(url string) {
	p.endpoint = url
}

// Middleware returns a Lura proxy.Middleware that evaluates error rate thresholds
// and creates PagerDuty incidents asynchronously. Never blocks the hot path.
func (p *PagerDuty) Middleware() proxy.Middleware {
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

			if resp != nil && p.cfg.ErrorRateThreshold > 0 {
				p.evaluate(ctx, req.Path, resp.Metadata.StatusCode)
			}

			return resp, err
		}
	}
}

// evaluate updates window counters and creates incidents when thresholds fire.
func (p *PagerDuty) evaluate(ctx context.Context, route string, status int) {
	v, _ := p.states.LoadOrStore(route, &routeState{windowStart: time.Now()})
	s := v.(*routeState)

	s.mu.Lock()
	s.totalCount++
	if status >= 500 {
		s.errorCount++
	}
	if time.Since(s.windowStart) > 60*time.Second {
		s.errorCount = 0
		s.totalCount = 0
		s.windowStart = time.Now()
	}

	var shouldAlert bool
	if s.totalCount >= 10 {
		rate := float64(s.errorCount) / float64(s.totalCount) * 100
		if rate >= p.cfg.ErrorRateThreshold && time.Since(s.lastAlertAt) >= p.cooldown {
			shouldAlert = true
			s.lastAlertAt = time.Now()
		}
	}
	s.mu.Unlock()

	if shouldAlert {
		go p.createIncident(ctx, route, "error_rate")
	}
}

// createIncident sends a PagerDuty trigger event.
func (p *PagerDuty) createIncident(ctx context.Context, route, alertType string) {
	payload := map[string]interface{}{
		"routing_key":  p.cfg.RoutingKey,
		"event_action": "trigger",
		"dedup_key":    DedupKey(route, alertType),
		"payload": map[string]interface{}{
			"summary":   fmt.Sprintf("[Apiloom] High error rate on %s", route),
			"source":    p.cfg.Source,
			"severity":  PDSeverity(p.cfg.DefaultSeverity),
			"component": p.cfg.Component,
			"custom_details": map[string]string{
				"route":      route,
				"alert_type": alertType,
				"platform":   "apiloom",
			},
		},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		p.logger.Error("pagerduty: marshal failed", "error", err)
		return
	}

	reqCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, p.endpoint, bytes.NewReader(body))
	if err != nil {
		p.logger.Error("pagerduty: build request failed", "error", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		p.logger.Error("pagerduty: incident creation failed", "error", err)
		return
	}
	io.Copy(io.Discard, resp.Body) //nolint:errcheck
	resp.Body.Close()

	if resp.StatusCode != http.StatusAccepted {
		p.logger.Warn("pagerduty: non-202 response", "status", resp.StatusCode)
		return
	}
	p.logger.Info("pagerduty: incident created", "route", route, "dedup_key", DedupKey(route, alertType))
}

// CreateIncidentForTest calls createIncident synchronously for test assertions.
// Must only be called in tests.
func (p *PagerDuty) CreateIncidentForTest(ctx context.Context, route, alertType string) {
	p.createIncident(ctx, route, alertType)
}

// Name returns the block name.
func (p *PagerDuty) Name() string { return blockName }

// Version returns the block version.
func (p *PagerDuty) Version() string { return blockVersion }

// ConfigSchema returns a JSON schema for this block's config.
func (p *PagerDuty) ConfigSchema() json.RawMessage {
	schema := []byte(`{
		"$schema": "http://json-schema.org/draft-07/schema#",
		"type": "object",
		"required": ["routing_key"],
		"properties": {
			"routing_key":          {"type": "string"},
			"default_severity":     {"type": "string", "enum": ["critical","high","medium","low"]},
			"source":               {"type": "string"},
			"component":            {"type": "string"},
			"error_rate_threshold": {"type": "number", "minimum": 0, "maximum": 100},
			"cooldown_minutes":     {"type": "integer", "minimum": 0}
		}
	}`)
	return json.RawMessage(schema)
}

// Shutdown is a no-op.
func (p *PagerDuty) Shutdown(_ context.Context) error { return nil }
