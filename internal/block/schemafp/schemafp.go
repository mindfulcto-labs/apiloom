// Package schemafp implements the SchemaFingerprintBlock, which computes
// SHA-256 structural fingerprints of JSON request bodies and detects schema drift.
// It never blocks the hot path — body is tee-read then fully restored for the
// next proxy in the chain.
package schemafp

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/luraproject/lura/v2/proxy"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/ontology"
)

const (
	blockName    = "schema-fingerprint"
	maxBodyBytes = 1 << 20 // 1MB per security.md rule
)

// FingerprintDetector is the interface SchemaFingerprintBlock calls to persist
// fingerprints and detect structural drift. Implemented by
// ontology.SchemaFingerprintStore and test doubles.
type FingerprintDetector interface {
	UpsertAndDetect(ctx context.Context, orgID uuid.UUID, method, path, fingerprint string, keyPaths []string) (*ontology.DriftAlert, error)
}

// SchemaFingerprintBlock is a gateway.Block that intercepts JSON requests,
// computes structural SHA-256 fingerprints, and emits drift alerts when the
// JSON structure of an endpoint changes between requests.
type SchemaFingerprintBlock struct {
	detector FingerprintDetector
	logger   *slog.Logger
}

// Option configures SchemaFingerprintBlock.
type Option func(*SchemaFingerprintBlock)

// WithLogger sets the structured logger used for drift alerts and errors.
func WithLogger(l *slog.Logger) Option {
	return func(b *SchemaFingerprintBlock) { b.logger = l }
}

// New creates a SchemaFingerprintBlock backed by the given detector.
func New(detector FingerprintDetector, opts ...Option) *SchemaFingerprintBlock {
	b := &SchemaFingerprintBlock{
		detector: detector,
		logger:   slog.Default(),
	}
	for _, o := range opts {
		o(b)
	}
	return b
}

// Name satisfies gateway.Block.
func (b *SchemaFingerprintBlock) Name() string { return blockName }

// Middleware satisfies gateway.Block. It wraps the next proxy so that JSON
// request bodies are fingerprinted and then fully restored before forwarding.
func (b *SchemaFingerprintBlock) Middleware() proxy.Middleware {
	return func(next ...proxy.Proxy) proxy.Proxy {
		var n proxy.Proxy
		if len(next) > 0 {
			n = next[0]
		} else {
			n = proxy.NoopProxy
		}

		return func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
			b.processRequest(ctx, req)
			return n(ctx, req)
		}
	}
}

// processRequest reads, fingerprints, and restores the request body.
// All errors are logged and swallowed — fingerprint failures must never
// reject or delay the proxy request.
func (b *SchemaFingerprintBlock) processRequest(ctx context.Context, req *proxy.Request) {
	// Only process application/json bodies.
	ctVals := req.Headers["Content-Type"]
	var ct string
	if len(ctVals) > 0 {
		ct = ctVals[0]
	}
	if !strings.Contains(ct, "application/json") {
		return
	}

	// Org ID is required to key the fingerprint per tenant.
	orgID, err := config.OrgFromContext(ctx)
	if err != nil {
		return // no org context — skip silently
	}

	if req.Body == nil {
		return
	}

	// Read up to maxBodyBytes without consuming the body for the next proxy.
	// Use LimitReader to enforce the 1MB cap (security.md rule).
	var buf bytes.Buffer
	limited := io.LimitReader(req.Body, maxBodyBytes)
	if _, err := io.Copy(&buf, limited); err != nil {
		b.logger.WarnContext(ctx, "schema-fingerprint: body read failed",
			"method", req.Method, "path", req.Path, "error", err)
		return
	}

	// Restore body: pre-read bytes + remainder of the original stream (if > 1MB).
	// This ensures the next proxy always receives the full body.
	req.Body = io.NopCloser(io.MultiReader(bytes.NewReader(buf.Bytes()), req.Body))

	fp, paths, err := ontology.FingerprintBody(buf.Bytes())
	if err != nil {
		b.logger.WarnContext(ctx, "schema-fingerprint: fingerprint computation failed",
			"method", req.Method, "path", req.Path, "error", err)
		return
	}

	drift, err := b.detector.UpsertAndDetect(ctx, orgID, req.Method, req.Path, fp, paths)
	if err != nil {
		b.logger.WarnContext(ctx, "schema-fingerprint: upsert failed",
			"method", req.Method, "path", req.Path, "error", err)
		return
	}

	if drift != nil {
		b.logger.WarnContext(ctx, "schema-fingerprint: DRIFT DETECTED",
			"org_id", drift.OrgID,
			"method", drift.Method,
			"path", drift.Path,
			"old_fingerprint", drift.OldFingerprint,
			"new_fingerprint", drift.NewFingerprint,
			"detected_at", drift.DetectedAt.Format(time.RFC3339),
		)
	}
}
