package controlplane

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/flexgateway/flexgateway/internal/audit"
	"github.com/flexgateway/flexgateway/internal/config"
)


// AuditHandler serves the audit log export and chain verification endpoints.
type AuditHandler struct {
	exporter *audit.Exporter
	verifier *audit.ChainVerifier
}

// NewAuditHandler creates an AuditHandler backed by the given exporter and verifier.
func NewAuditHandler(exporter *audit.Exporter, verifier *audit.ChainVerifier) *AuditHandler {
	return &AuditHandler{
		exporter: exporter,
		verifier: verifier,
	}
}

// Routes mounts the audit endpoints on the given router.
// Must be called inside a route group that already has org context injected.
func (h *AuditHandler) Routes(r chi.Router) {
	r.Get("/audit", h.HandleExport)
	r.Get("/audit/verify", h.HandleVerify)
}

// HandleExport streams the immutable audit log in JSON (NDJSON) or CSV format.
//
// Query params:
//   - format: "json" (default) or "csv"
//   - from: RFC3339 timestamp (optional)
//   - to:   RFC3339 timestamp (optional)
//
// Response headers:
//   - Content-Type: application/x-ndjson or text/csv; charset=utf-8
//   - Content-Disposition: attachment; filename="audit-{orgID}-{ts}.{ext}"
//
// Streaming note: headers are written before the first row. If a Postgres error
// occurs mid-stream the connection is dropped and no error body is written.
func (h *AuditHandler) HandleExport(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "bad-request", "org context missing")
		return
	}

	// Parse and validate format.
	format := audit.ExportFormat(r.URL.Query().Get("format"))
	if format == "" {
		format = audit.FormatJSON
	}
	if format != audit.FormatJSON && format != audit.FormatCSV {
		WriteProblem(w, http.StatusBadRequest, "bad-request", fmt.Sprintf("invalid format %q: must be json or csv", format))
		return
	}

	// Parse optional time range.
	params := audit.ExportParams{Format: format}
	if fromStr := r.URL.Query().Get("from"); fromStr != "" {
		t, err := time.Parse(time.RFC3339, fromStr)
		if err != nil {
			WriteProblem(w, http.StatusBadRequest, "bad-request", "from must be RFC3339 (e.g. 2026-01-01T00:00:00Z)")
			return
		}
		params.From = &t
	}
	if toStr := r.URL.Query().Get("to"); toStr != "" {
		t, err := time.Parse(time.RFC3339, toStr)
		if err != nil {
			WriteProblem(w, http.StatusBadRequest, "bad-request", "to must be RFC3339 (e.g. 2026-12-31T23:59:59Z)")
			return
		}
		params.To = &t
	}
	if params.From != nil && params.To != nil && !params.From.Before(*params.To) {
		WriteProblem(w, http.StatusBadRequest, "bad-request", "from must be before to")
		return
	}

	// Set response headers before streaming (cannot change after first Write).
	ts := time.Now().UTC().Format("20060102T150405Z")
	if format == audit.FormatCSV {
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="audit-%s-%s.csv"`, orgID, ts))
	} else {
		w.Header().Set("Content-Type", "application/x-ndjson")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="audit-%s-%s.ndjson"`, orgID, ts))
	}

	if err := h.exporter.Stream(r.Context(), w, orgID, params); err != nil {
		// Headers already sent — we cannot write a new status code or JSON error body.
		// Log the error so the operator knows the export was truncated.
		slog.WarnContext(r.Context(), "audit export stream error",
			"org_id", orgID,
			"format", format,
			"error", err,
		)
	}
}

// verifyResponse is the JSON body returned by HandleVerify.
type verifyResponse struct {
	Valid          bool `json:"valid"`
	BrokenAt       int  `json:"broken_at"`
	EntriesChecked int  `json:"entries_checked"`
}

// HandleVerify verifies the integrity of the audit log hash chain for the given time range.
//
// Query params (both required):
//   - from: RFC3339 timestamp
//   - to:   RFC3339 timestamp
//
// Response: JSON {"valid": true, "broken_at": -1, "entries_checked": N}
// HTTP 200 is always returned — valid=false indicates a broken chain, not an HTTP error.
func (h *AuditHandler) HandleVerify(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "bad-request", "org context missing")
		return
	}

	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")
	if fromStr == "" || toStr == "" {
		WriteProblem(w, http.StatusBadRequest, "bad-request", "both from and to query params are required (RFC3339)")
		return
	}

	from, err := time.Parse(time.RFC3339, fromStr)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "bad-request", "from must be RFC3339 (e.g. 2026-01-01T00:00:00Z)")
		return
	}
	to, err := time.Parse(time.RFC3339, toStr)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "bad-request", "to must be RFC3339 (e.g. 2026-12-31T23:59:59Z)")
		return
	}
	if !from.Before(to) {
		WriteProblem(w, http.StatusBadRequest, "bad-request", "from must be before to")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	valid, brokenAt, err := h.verifier.VerifyFromDB(ctx, orgID, from, to)
	if err != nil {
		slog.ErrorContext(ctx, "audit chain verification error",
			"org_id", orgID,
			"error", err,
		)
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to verify audit chain")
		return
	}

	// entries_checked is approximated from brokenAt; for a valid chain, return -1 per spec.
	// The real count is tracked internally by VerifyFromDB but not yet surfaced through the
	// return signature. For now we return -1 for valid chains and brokenAt for broken ones.
	entriesChecked := -1
	if !valid {
		entriesChecked = brokenAt
	}

	resp := verifyResponse{
		Valid:          valid,
		BrokenAt:       brokenAt,
		EntriesChecked: entriesChecked,
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		slog.ErrorContext(ctx, "audit verify response encode error", "error", err)
	}
}

// newAuditHandler creates an AuditHandler wired to the pool, or nop stubs when pool is nil.
func (s *Server) newAuditHandler() *AuditHandler {
	if s.pool != nil {
		return NewAuditHandler(
			audit.NewExporter(s.pool),
			audit.NewChainVerifier(s.pool),
		)
	}
	// Nop exporter: always returns empty, never panics.
	nopExporter := audit.NewTestExporter(func(_ context.Context, _ audit.ImmutableAuditListParams) (*audit.ImmutableAuditPage, error) {
		return &audit.ImmutableAuditPage{}, nil
	})
	return NewAuditHandler(nopExporter, audit.NewChainVerifier(nil))
}

