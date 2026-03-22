// Package security implements the security block for the gateway data plane.
// It wires OWASP API Security checks, DLP PII masking, and secret scanning
// into the Lura proxy pipeline.
package security

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/luraproject/lura/v2/proxy"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/flexgateway/flexgateway/internal/domain"
	sec "github.com/flexgateway/flexgateway/internal/security"
)

// Config holds the security block configuration.
type Config struct {
	OWASPEnabled      bool
	DLPEnabled        bool
	SecretScanEnabled bool
	DLPStrategy       string // "redact", "hash", "partial-mask"
	OWASPRules        OWASPRuleConfig
	Logger            *slog.Logger
}

// OWASPRuleConfig maps to individual OWASP check toggles.
type OWASPRuleConfig struct {
	InjectionEnabled      bool
	MassAssignmentEnabled bool
	AllowedFields         []string
	ExcessiveDataEnabled  bool
	MaxResponseBytes      int64
	BrokenAuthEnabled     bool
	RequiredAuthHeaders   []string
	SSRFEnabled           bool
}

// Block implements the gateway Block interface for security scanning.
type Block struct {
	cfg           Config
	owaspChecker  *sec.Checker
	dlpScanner    *sec.Scanner
	secretScanner *sec.SecretScanner
	detections    *prometheus.CounterVec
	logger        *slog.Logger
}

// New creates a security Block and registers Prometheus metrics.
func New(cfg Config, reg prometheus.Registerer) (*Block, error) {
	logger := cfg.Logger
	if logger == nil {
		logger = slog.Default()
	}

	detections := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "flexgw_security_detections_total",
			Help: "Total security detections by type and rule.",
		},
		[]string{"type", "rule"},
	)
	if err := reg.Register(detections); err != nil {
		// If already registered, try to reuse.
		are, ok := err.(prometheus.AlreadyRegisteredError)
		if ok {
			detections = are.ExistingCollector.(*prometheus.CounterVec)
		} else {
			return nil, fmt.Errorf("registering security metrics: %w", err)
		}
	}

	return &Block{
		cfg:           cfg,
		owaspChecker:  sec.NewChecker(),
		dlpScanner:    sec.NewScanner(),
		secretScanner: sec.NewSecretScanner(),
		detections:    detections,
		logger:        logger,
	}, nil
}

// Name returns the block identifier.
func (b *Block) Name() string {
	return "security"
}

// Middleware returns the Lura proxy middleware that applies security checks.
func (b *Block) Middleware() proxy.Middleware {
	return func(next ...proxy.Proxy) proxy.Proxy {
		if len(next) == 0 {
			return func(_ context.Context, _ *proxy.Request) (*proxy.Response, error) {
				return nil, domain.NewProblemError(
					http.StatusInternalServerError, "no_next_proxy", "internal error",
				)
			}
		}
		nextProxy := next[0]

		return func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
			// Phase 1: Request-side checks.
			if err := b.checkRequest(req); err != nil {
				return nil, err
			}

			// Forward to upstream.
			resp, err := nextProxy(ctx, req)
			if err != nil {
				return nil, err
			}

			// Phase 2: Response-side checks.
			b.checkResponse(resp)

			return resp, nil
		}
	}
}

// checkRequest runs OWASP checks, DLP, and secret scanning on the request.
func (b *Block) checkRequest(req *proxy.Request) error {
	if b.cfg.OWASPEnabled {
		if err := b.runOWASPChecks(req); err != nil {
			return err
		}
	}

	if b.cfg.DLPEnabled && req.Body != nil {
		b.maskRequestBody(req)
	}

	if b.cfg.SecretScanEnabled && req.Body != nil {
		b.scanRequestBody(req)
	}

	return nil
}

// runOWASPChecks executes OWASP checks and blocks on critical findings.
func (b *Block) runOWASPChecks(req *proxy.Request) error {
	// Build an http.Request for the OWASP checker.
	httpReq, err := toHTTPRequest(req)
	if err != nil {
		// Fail closed.
		return domain.NewProblemError(
			http.StatusForbidden, "security_check_failed", "security check failed",
		)
	}

	cfg := sec.CheckConfig{
		InjectionEnabled:      b.cfg.OWASPRules.InjectionEnabled,
		MassAssignmentEnabled: b.cfg.OWASPRules.MassAssignmentEnabled,
		AllowedFields:         b.cfg.OWASPRules.AllowedFields,
		ExcessiveDataEnabled:  b.cfg.OWASPRules.ExcessiveDataEnabled,
		MaxResponseBytes:      b.cfg.OWASPRules.MaxResponseBytes,
		BrokenAuthEnabled:     b.cfg.OWASPRules.BrokenAuthEnabled,
		RequiredAuthHeaders:   b.cfg.OWASPRules.RequiredAuthHeaders,
		SSRFEnabled:           b.cfg.OWASPRules.SSRFEnabled,
	}

	findings := b.owaspChecker.Check(httpReq, cfg)
	for _, f := range findings {
		b.detections.WithLabelValues("owasp", f.Rule).Inc()
		b.logger.Warn("OWASP finding",
			slog.String("rule", f.Rule),
			slog.String("severity", f.Severity),
			slog.String("action", f.Action),
		)
		if f.Action == "block" {
			return domain.NewProblemError(
				http.StatusForbidden, "security_violation",
				fmt.Sprintf("security violation: %s", f.Rule),
			)
		}
	}

	return nil
}

// maskRequestBody runs DLP on the request body and replaces it with masked content.
func (b *Block) maskRequestBody(req *proxy.Request) {
	data, err := io.ReadAll(io.LimitReader(req.Body, 1<<20))
	if err != nil || len(data) == 0 {
		return
	}

	strategy := parseMaskStrategy(b.cfg.DLPStrategy)
	masked, detections := b.dlpScanner.MaskPII(data, strategy)

	for _, d := range detections {
		b.detections.WithLabelValues("dlp", d.Type).Inc()
		b.logger.Info("DLP detection in request",
			slog.String("type", d.Type),
			slog.Int("offset", d.Offset),
		)
	}

	req.Body = io.NopCloser(bytes.NewReader(masked))
}

// scanRequestBody runs secret scanning on the request body and redacts findings.
func (b *Block) scanRequestBody(req *proxy.Request) {
	data, err := io.ReadAll(io.LimitReader(req.Body, 1<<20))
	if err != nil || len(data) == 0 {
		return
	}

	findings := b.secretScanner.Scan(string(data))
	if len(findings) == 0 {
		req.Body = io.NopCloser(bytes.NewReader(data))
		return
	}

	result := string(data)
	for _, f := range findings {
		b.detections.WithLabelValues("secret", f.Type).Inc()
		b.logger.Warn("secret detected in request",
			slog.String("type", f.Type),
			slog.String("redacted", f.Redacted),
		)
		// Replace the secret in the body.
		if f.Offset >= 0 && f.Offset < len(result) {
			end := f.Offset + len(f.Redacted)
			if end > len(result) {
				end = len(result)
			}
			// Find the original secret by matching from offset.
			original := findOriginalSecret(result, f)
			if original != "" {
				result = strings.Replace(result, original, f.Redacted, 1)
			}
		}
	}

	req.Body = io.NopCloser(strings.NewReader(result))
}

// checkResponse runs DLP and secret scanning on the response.
func (b *Block) checkResponse(resp *proxy.Response) {
	if resp == nil || resp.Data == nil {
		return
	}

	data, err := json.Marshal(resp.Data)
	if err != nil {
		return
	}

	modified := false

	if b.cfg.DLPEnabled {
		strategy := parseMaskStrategy(b.cfg.DLPStrategy)
		masked, detections := b.dlpScanner.MaskPII(data, strategy)
		if len(detections) > 0 {
			data = masked
			modified = true
			for _, d := range detections {
				b.detections.WithLabelValues("dlp", d.Type).Inc()
				b.logger.Info("DLP detection in response",
					slog.String("type", d.Type),
					slog.Int("offset", d.Offset),
				)
			}
		}
	}

	if b.cfg.SecretScanEnabled {
		findings := b.secretScanner.Scan(string(data))
		if len(findings) > 0 {
			result := string(data)
			for _, f := range findings {
				b.detections.WithLabelValues("secret", f.Type).Inc()
				b.logger.Warn("secret detected in response",
					slog.String("type", f.Type),
					slog.String("redacted", f.Redacted),
				)
				original := findOriginalSecret(result, f)
				if original != "" {
					result = strings.Replace(result, original, f.Redacted, 1)
				}
			}
			data = []byte(result)
			modified = true
		}
	}

	if modified {
		var newData map[string]interface{}
		if err := json.Unmarshal(data, &newData); err == nil {
			resp.Data = newData
		}
	}
}

// toHTTPRequest converts a Lura proxy.Request to a standard http.Request
// for use with the OWASP checker.
func toHTTPRequest(req *proxy.Request) (*http.Request, error) {
	var body io.Reader
	if req.Body != nil {
		body = req.Body
	}

	u := "http://localhost" + req.Path
	if len(req.Query) > 0 {
		httpReq, _ := http.NewRequest(req.Method, u, body)
		if httpReq != nil {
			httpReq.URL.RawQuery = encodeQuery(req.Query)
			httpReq.Header = req.Headers
			return httpReq, nil
		}
	}

	httpReq, err := http.NewRequest(req.Method, u, body)
	if err != nil {
		return nil, err
	}
	httpReq.Header = req.Headers
	return httpReq, nil
}

// encodeQuery encodes query parameters preserving their original form.
func encodeQuery(q map[string][]string) string {
	var parts []string
	for k, vals := range q {
		for _, v := range vals {
			parts = append(parts, k+"="+v)
		}
	}
	return strings.Join(parts, "&")
}

// findOriginalSecret extracts the original secret string from the input
// using the finding offset and redacted prefix info.
func findOriginalSecret(input string, f sec.SecretFinding) string {
	if f.Offset < 0 || f.Offset >= len(input) {
		return ""
	}
	// The redacted format is "XXXX***" where XXXX is the prefix.
	// Find the end of the secret by looking for a non-secret character.
	rest := input[f.Offset:]
	end := strings.IndexAny(rest, " \t\n\r,;:\"'`{}[]()=")
	if end < 0 {
		end = len(rest)
	}
	return rest[:end]
}

// parseMaskStrategy converts a string config value to a MaskStrategy.
func parseMaskStrategy(s string) sec.MaskStrategy {
	switch strings.ToLower(s) {
	case "hash":
		return sec.Hash
	case "partial-mask", "partial_mask":
		return sec.PartialMask
	default:
		return sec.Redact
	}
}
