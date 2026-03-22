package exfiltration

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"sync"

	"github.com/luraproject/lura/v2/proxy"

	"github.com/flexgateway/flexgateway/internal/security"
)

// bufPool reuses byte slices in the scanning hot path (per performance.md).
var bufPool = sync.Pool{
	New: func() any { return make([]byte, 0, 4096) },
}

// ExfiltrationBlock scans outbound response bodies for secrets and PII.
// Implements the Lura proxy.Middleware pattern (see internal/block/security/block.go).
type ExfiltrationBlock struct {
	cfg           ExfiltrationConfig
	secretScanner *security.SecretScanner
	piiScanner    *security.Scanner
	logger        *slog.Logger
}

// NewExfiltrationBlock validates the config and creates an ExfiltrationBlock.
// Returns ErrInvalidConfig if Action is missing or unknown.
func NewExfiltrationBlock(cfg ExfiltrationConfig, logger *slog.Logger) (*ExfiltrationBlock, error) {
	cfg.applyDefaults()
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &ExfiltrationBlock{
		cfg:           cfg,
		secretScanner: security.NewSecretScanner(),
		piiScanner:    security.NewScanner(),
		logger:        logger,
	}, nil
}

// Name returns the block identifier.
func (b *ExfiltrationBlock) Name() string { return "exfiltration" }

// Version returns the block version.
func (b *ExfiltrationBlock) Version() string { return "1.0.0" }

// MaxBodyBytes exposes the configured max body size for testing.
func (b *ExfiltrationBlock) MaxBodyBytes() int64 { return b.cfg.MaxBodyBytes }

// ConfigSchema returns a minimal JSON schema for the block's config.
func (b *ExfiltrationBlock) ConfigSchema() json.RawMessage {
	schema := map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"action":         map[string]string{"type": "string", "enum": "log,block,redact"},
			"max_body_bytes": map[string]string{"type": "integer"},
		},
		"required": []string{"action"},
	}
	raw, _ := json.Marshal(schema)
	return raw
}

// Middleware returns the Lura proxy middleware that scans response bodies.
func (b *ExfiltrationBlock) Middleware() proxy.Middleware {
	return func(next ...proxy.Proxy) proxy.Proxy {
		var nextProxy proxy.Proxy
		if len(next) > 0 {
			nextProxy = next[0]
		} else {
			nextProxy = proxy.NoopProxy
		}

		return func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
			resp, err := nextProxy(ctx, req)
			if err != nil {
				return nil, err
			}

			return b.scanResponse(ctx, resp), nil
		}
	}
}

// scanResponse inspects the response body for secrets and PII.
// Returns the (possibly modified) response based on the configured action.
func (b *ExfiltrationBlock) scanResponse(ctx context.Context, resp *proxy.Response) *proxy.Response {
	if resp == nil {
		return nil
	}

	// Check content type — skip binary/non-text content.
	contentType := ""
	if ct, ok := resp.Metadata.Headers["Content-Type"]; ok && len(ct) > 0 {
		contentType = ct[0]
	}
	if b.shouldSkipContentType(contentType) {
		return resp
	}

	// Extract body for scanning.
	body, respUpdated := b.extractBody(ctx, resp)
	resp = respUpdated

	if len(body) == 0 {
		return resp
	}

	// Check body size limit.
	if int64(len(body)) > b.cfg.MaxBodyBytes {
		b.logger.WarnContext(ctx, "exfiltration block: body exceeds max size, skipping scan",
			slog.Int64("body_bytes", int64(len(body))),
			slog.Int64("max_bytes", b.cfg.MaxBodyBytes),
		)
		// Restore the body if we read from Io.
		b.restoreBody(resp, body)
		return resp
	}

	// Run secret scanner.
	secretFindings := b.secretScanner.Scan(string(body))

	// Run PII scanner — in redact mode, use the masked output.
	maskedBody, piiDetections := b.piiScanner.MaskPII(body, security.Redact)

	hasFindings := len(secretFindings) > 0 || len(piiDetections) > 0
	if !hasFindings {
		b.restoreBody(resp, body)
		return resp
	}

	// Set detection header.
	if resp.Metadata.Headers == nil {
		resp.Metadata.Headers = make(map[string][]string)
	}
	resp.Metadata.Headers["X-Apiloom-Exfiltration-Detected"] = []string{"true"}

	// Log findings without exposing actual values (per security.md).
	for _, f := range secretFindings {
		b.logger.WarnContext(ctx, "exfiltration: secret detected in response",
			slog.String("type", f.Type),
			slog.String("redacted", f.Redacted),
		)
	}
	for _, d := range piiDetections {
		b.logger.WarnContext(ctx, "exfiltration: PII detected in response",
			slog.String("type", d.Type),
		)
	}

	switch b.cfg.Action {
	case ActionLog:
		// Log only — pass response through unchanged.
		b.restoreBody(resp, body)
		return resp

	case ActionBlock:
		// Block — replace response with 502 error. Never forward original content.
		resp.Metadata.StatusCode = 502
		resp.Data = map[string]interface{}{
			"error": "response blocked: exfiltration detected",
		}
		resp.Io = nil
		return resp

	case ActionRedact:
		// Redact — apply PII masking, then redact secrets.
		// maskedBody already has PII redacted by piiScanner.
		redacted := b.redactSecrets(maskedBody, secretFindings)
		// Rebuild resp.Data from redacted body.
		resp.Data = map[string]interface{}{
			"body": string(redacted),
		}
		resp.Io = nil
		return resp

	default:
		// Unknown action: fail-closed — block.
		resp.Metadata.StatusCode = 502
		resp.Data = map[string]interface{}{
			"error": fmt.Sprintf("response blocked: unknown exfiltration action %q", b.cfg.Action),
		}
		resp.Io = nil
		return resp
	}
}

// extractBody extracts the response body from resp.Data or resp.Io.
// Returns (body bytes, updated resp).
// Uses sync.Pool for buffer reuse.
func (b *ExfiltrationBlock) extractBody(ctx context.Context, resp *proxy.Response) ([]byte, *proxy.Response) {
	// If Data map has a "body" key (string), use it.
	if resp.Data != nil {
		if bodyVal, ok := resp.Data["body"]; ok {
			if bodyStr, ok := bodyVal.(string); ok && bodyStr != "" {
				return []byte(bodyStr), resp
			}
		}
		// Marshal full Data map to JSON for scanning.
		if len(resp.Data) > 0 {
			raw, err := json.Marshal(resp.Data)
			if err == nil && len(raw) > 0 {
				return raw, resp
			}
		}
	}

	// Fall back to resp.Io (raw body reader).
	if resp.Io != nil {
		buf := bufPool.Get().([]byte)
		buf = buf[:0]
		defer bufPool.Put(buf) //nolint:staticcheck

		// Use LimitReader per security.md — never bare io.ReadAll.
		limited := io.LimitReader(resp.Io, b.cfg.MaxBodyBytes+1)
		data, err := io.ReadAll(limited)
		if err != nil {
			b.logger.WarnContext(ctx, "exfiltration block: error reading response body",
				slog.String("error", err.Error()),
			)
			resp.Io = nil
			return nil, resp
		}
		// Store read body for later restoration — Io is consumed.
		resp.Io = nil
		return data, resp
	}

	return nil, resp
}

// restoreBody puts the body back into resp.Data["body"] if it came from Data,
// or leaves resp as-is if it came from Io (already consumed, body stored as-is).
func (b *ExfiltrationBlock) restoreBody(resp *proxy.Response, body []byte) {
	if resp.Data != nil {
		if _, ok := resp.Data["body"]; ok {
			resp.Data["body"] = string(body)
			return
		}
		// Re-unmarshal JSON body back into Data map.
		if len(body) > 0 {
			var dataMap map[string]interface{}
			if err := json.Unmarshal(body, &dataMap); err == nil {
				resp.Data = dataMap
			}
		}
	}
	// If originally from Io, we set Io to nil during extraction; body data is lost
	// unless the caller reassigns. For ActionLog with Io bodies, reconstruct Data.
	if resp.Io == nil && resp.Data == nil && len(body) > 0 {
		resp.Data = map[string]interface{}{"body": string(body)}
	}
}

// shouldSkipContentType returns true if the content type should not be scanned.
func (b *ExfiltrationBlock) shouldSkipContentType(contentType string) bool {
	for _, prefix := range b.cfg.SkipContentTypes {
		if strings.HasPrefix(contentType, prefix) {
			return true
		}
	}
	return false
}

// redactSecrets replaces detected secret values in body with their redacted forms.
// The SecretFinding.Redacted is "XXXX***" (first 4 chars + ***).
// We use the redacted form to replace the original match.
func (b *ExfiltrationBlock) redactSecrets(body []byte, findings []security.SecretFinding) []byte {
	if len(findings) == 0 {
		return body
	}
	result := string(body)
	// Replace each finding's original text (identified by offset) with redacted form.
	// Since we only have offset and redacted (not the original), we substitute using
	// the known patterns. We use a simplified approach: scan the body for the finding type.
	// For AWS key: replace literal match (the scanner found it at Offset).
	// Use string scan to find and replace originals with redacted.
	for _, f := range findings {
		if f.Offset >= 0 && f.Offset < len(result) {
			// Find the original value ending at or after the offset.
			// Since we have the redacted (first 4 chars), find the full match.
			redactedLen := len(f.Redacted)
			if redactedLen > 3 {
				prefix := f.Redacted[:len(f.Redacted)-3] // Remove *** suffix
				if idx := strings.Index(result[f.Offset:], prefix); idx == 0 {
					// Found the prefix at the offset. Find the full word boundary.
					start := f.Offset
					end := start
					for end < len(result) && isWordChar(result[end]) {
						end++
					}
					if end > start {
						result = result[:start] + f.Redacted + result[end:]
					}
				}
			}
		}
	}
	return []byte(result)
}

// isWordChar returns true for alphanumeric and URL-safe base64 chars.
func isWordChar(c byte) bool {
	return (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') ||
		(c >= '0' && c <= '9') || c == '+' || c == '/' || c == '='
}
