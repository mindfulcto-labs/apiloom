package controlplane

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// ---------------------------------------------------------------------------
// Portal consumer context
// ---------------------------------------------------------------------------

// portalConsumerKey is the unexported context key for the authenticated portal consumer.
type portalConsumerKey struct{}

// PortalConsumer holds the authenticated external consumer's identity.
type PortalConsumer struct {
	ID    uuid.UUID
	OrgID uuid.UUID
}

// PortalContextWithConsumer stores a PortalConsumer in the context.
func PortalContextWithConsumer(ctx context.Context, c PortalConsumer) context.Context {
	return context.WithValue(ctx, portalConsumerKey{}, c)
}

// PortalConsumerFromContext retrieves the PortalConsumer from the context.
// ok is false if not set.
func PortalConsumerFromContext(ctx context.Context) (PortalConsumer, bool) {
	c, ok := ctx.Value(portalConsumerKey{}).(PortalConsumer)
	return c, ok
}

// ---------------------------------------------------------------------------
// Domain types for portal dashboard
// ---------------------------------------------------------------------------

// PortalTopRoute is a route with its call count and error count.
type PortalTopRoute struct {
	Path   string `json:"path"`
	Calls  int64  `json:"calls"`
	Errors int64  `json:"errors"`
}

// PortalUsageSummary is the consumer-facing usage summary over a window.
type PortalUsageSummary struct {
	Period         string           `json:"period"`
	RequestsTotal  int64            `json:"requests_total"`
	ErrorCount     int64            `json:"error_count"`
	ErrorRatePct   float64          `json:"error_rate_pct"`
	P50Ms          float64          `json:"p50_ms"`
	P95Ms          float64          `json:"p95_ms"`
	TopRoutes      []PortalTopRoute `json:"top_routes"`
	APIKeyLastUsed time.Time        `json:"api_key_last_used"`
}

// PortalAPIKey is the consumer-facing view of an API key.
type PortalAPIKey struct {
	ID          uuid.UUID  `json:"id"`
	Last4       string     `json:"last4"`
	CreatedAt   time.Time  `json:"created_at"`
	LastUsedAt  *time.Time `json:"last_used_at,omitempty"`
	RateLimit   int        `json:"rate_limit"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	PlainKey    string     `json:"key,omitempty"` // only returned on rotate
}

// ---------------------------------------------------------------------------
// Interfaces
// ---------------------------------------------------------------------------

// PortalTraceStore queries request_traces for consumer usage metrics.
type PortalTraceStore interface {
	GetConsumerUsageSummary(ctx context.Context, consumerID uuid.UUID, since time.Time) (*PortalUsageSummary, error)
}

// PortalKeyStore manages API keys for portal consumers.
type PortalKeyStore interface {
	ListConsumerKeys(ctx context.Context, consumerID uuid.UUID) ([]PortalAPIKey, error)
	RotateConsumerKey(ctx context.Context, consumerID uuid.UUID, keyID uuid.UUID) (*PortalAPIKey, error)
}

// ---------------------------------------------------------------------------
// Handler
// ---------------------------------------------------------------------------

// PortalDashboardHandler handles consumer dashboard endpoints.
type PortalDashboardHandler struct {
	traces PortalTraceStore
	keys   PortalKeyStore
}

// NewPortalDashboardHandler creates a PortalDashboardHandler.
func NewPortalDashboardHandler(traces PortalTraceStore, keys PortalKeyStore) *PortalDashboardHandler {
	return &PortalDashboardHandler{traces: traces, keys: keys}
}

// Routes mounts the portal dashboard endpoints onto r.
// Callers must ensure the portal consumer context is set before these routes.
func (h *PortalDashboardHandler) Routes(r chi.Router) {
	r.Get("/consumers/me/usage", h.handleUsage)
	r.Get("/consumers/me/keys", h.handleListKeys)
	r.Post("/consumers/me/keys/{keyId}/rotate", h.handleRotateKey)
}

// handleUsage returns real usage data for the authenticated consumer (last 7 days).
func (h *PortalDashboardHandler) handleUsage(w http.ResponseWriter, r *http.Request) {
	consumer, ok := PortalConsumerFromContext(r.Context())
	if !ok {
		WriteProblem(w, http.StatusUnauthorized, "unauthorized", "portal consumer not authenticated")
		return
	}

	since := time.Now().UTC().Add(-7 * 24 * time.Hour)
	summary, err := h.traces.GetConsumerUsageSummary(r.Context(), consumer.ID, since)
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to fetch usage summary")
		return
	}

	WriteJSON(w, http.StatusOK, summary)
}

// handleListKeys returns the consumer's API keys (without revealing the full key).
func (h *PortalDashboardHandler) handleListKeys(w http.ResponseWriter, r *http.Request) {
	consumer, ok := PortalConsumerFromContext(r.Context())
	if !ok {
		WriteProblem(w, http.StatusUnauthorized, "unauthorized", "portal consumer not authenticated")
		return
	}

	keys, err := h.keys.ListConsumerKeys(r.Context(), consumer.ID)
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to list API keys")
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{"data": keys})
}

// handleRotateKey invalidates the old key and creates a replacement with the same settings.
// The new plain key is returned once in the response.
func (h *PortalDashboardHandler) handleRotateKey(w http.ResponseWriter, r *http.Request) {
	consumer, ok := PortalConsumerFromContext(r.Context())
	if !ok {
		WriteProblem(w, http.StatusUnauthorized, "unauthorized", "portal consumer not authenticated")
		return
	}

	// Drain body; rotation takes no request body.
	io.Copy(io.Discard, r.Body) //nolint:errcheck

	keyID, err := parseUUIDParam(r, "keyId")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid key ID")
		return
	}

	rotated, err := h.keys.RotateConsumerKey(r.Context(), consumer.ID, keyID)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, rotated)
}
