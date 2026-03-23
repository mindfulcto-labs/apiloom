package controlplane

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

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// ---------------------------------------------------------------------------
// Domain types
// ---------------------------------------------------------------------------

// PortalWebhookEndpoint is the consumer-portal view of a webhook endpoint.
type PortalWebhookEndpoint struct {
	ID        uuid.UUID `json:"id"`
	OrgID     uuid.UUID `json:"org_id"`
	URL       string    `json:"url"`
	Events    []string  `json:"events"`
	Secret    string    `json:"secret,omitempty"` // only returned on create
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

// WebhookTestResult is the response from the webhook test endpoint.
type WebhookTestResult struct {
	Delivered  bool   `json:"delivered"`
	StatusCode int    `json:"status_code"`
	ResponseMs int64  `json:"response_ms"`
	ErrorMsg   string `json:"error_msg,omitempty"`
}

// ---------------------------------------------------------------------------
// Interface
// ---------------------------------------------------------------------------

// PortalWebhookStore manages webhooks in the portal consumer context.
type PortalWebhookStore interface {
	CreatePortalWebhook(ctx context.Context, orgID uuid.UUID, url string, events []string, secret string) (*PortalWebhookEndpoint, error)
	ListPortalWebhooks(ctx context.Context, orgID uuid.UUID) ([]PortalWebhookEndpoint, error)
	GetPortalWebhook(ctx context.Context, orgID uuid.UUID, id uuid.UUID) (*PortalWebhookEndpoint, error)
	DeletePortalWebhook(ctx context.Context, orgID uuid.UUID, id uuid.UUID) error
}

// ---------------------------------------------------------------------------
// Handler
// ---------------------------------------------------------------------------

// PortalWebhooksHandler handles portal webhook management.
type PortalWebhooksHandler struct {
	store  PortalWebhookStore
	client *http.Client
}

// NewPortalWebhooksHandler creates a PortalWebhooksHandler with a 10-second HTTP client timeout.
func NewPortalWebhooksHandler(store PortalWebhookStore) *PortalWebhooksHandler {
	return &PortalWebhooksHandler{
		store:  store,
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

// Routes mounts portal webhook endpoints onto r.
func (h *PortalWebhooksHandler) Routes(r chi.Router) {
	r.Post("/webhooks", h.createWebhook)
	r.Get("/webhooks", h.listWebhooks)
	r.Delete("/webhooks/{id}", h.deleteWebhook)
	r.Post("/webhooks/{id}/test", h.testWebhook)
}

func (h *PortalWebhooksHandler) createWebhook(w http.ResponseWriter, r *http.Request) {
	consumer, ok := PortalConsumerFromContext(r.Context())
	if !ok {
		WriteProblem(w, http.StatusUnauthorized, "unauthorized", "portal consumer not authenticated")
		return
	}

	var req struct {
		URL    string   `json:"url"`
		Events []string `json:"events"`
	}
	body := io.LimitReader(r.Body, maxBodyBytes+1)
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid request body")
		return
	}
	if req.URL == "" {
		WriteProblem(w, http.StatusBadRequest, "validation", "url is required")
		return
	}
	if len(req.Events) == 0 {
		WriteProblem(w, http.StatusBadRequest, "validation", "at least one event is required")
		return
	}

	// Validate SSRF.
	if err := validateWebhookURL(req.URL); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	secret, err := generateWebhookSecret()
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to generate secret")
		return
	}

	ep, err := h.store.CreatePortalWebhook(r.Context(), consumer.OrgID, req.URL, req.Events, secret)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusCreated, ep)
}

func (h *PortalWebhooksHandler) listWebhooks(w http.ResponseWriter, r *http.Request) {
	consumer, ok := PortalConsumerFromContext(r.Context())
	if !ok {
		WriteProblem(w, http.StatusUnauthorized, "unauthorized", "portal consumer not authenticated")
		return
	}

	endpoints, err := h.store.ListPortalWebhooks(r.Context(), consumer.OrgID)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	// Strip secrets from list response.
	for i := range endpoints {
		endpoints[i].Secret = ""
	}

	WriteJSON(w, http.StatusOK, map[string]any{"data": endpoints})
}

func (h *PortalWebhooksHandler) deleteWebhook(w http.ResponseWriter, r *http.Request) {
	consumer, ok := PortalConsumerFromContext(r.Context())
	if !ok {
		WriteProblem(w, http.StatusUnauthorized, "unauthorized", "portal consumer not authenticated")
		return
	}

	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid webhook ID")
		return
	}

	if err := h.store.DeletePortalWebhook(r.Context(), consumer.OrgID, id); err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// testWebhook fires a `ping` event to the webhook URL and returns the delivery result.
func (h *PortalWebhooksHandler) testWebhook(w http.ResponseWriter, r *http.Request) {
	consumer, ok := PortalConsumerFromContext(r.Context())
	if !ok {
		WriteProblem(w, http.StatusUnauthorized, "unauthorized", "portal consumer not authenticated")
		return
	}

	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid webhook ID")
		return
	}

	ep, err := h.store.GetPortalWebhook(r.Context(), consumer.OrgID, id)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}
	if ep == nil {
		WriteProblem(w, http.StatusNotFound, "not-found", "webhook not found")
		return
	}

	result := h.firePingEvent(r.Context(), ep)
	WriteJSON(w, http.StatusOK, result)
}

// firePingEvent sends a ping event to the webhook URL and returns delivery metadata.
func (h *PortalWebhooksHandler) firePingEvent(ctx context.Context, ep *PortalWebhookEndpoint) WebhookTestResult {
	pingPayload, _ := json.Marshal(map[string]any{
		"type":      "ping",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"webhook":   map[string]string{"id": ep.ID.String(), "url": ep.URL},
	})

	sig := computeWebhookHMACSHA256(pingPayload, ep.Secret)

	outReq, err := http.NewRequestWithContext(ctx, http.MethodPost, ep.URL, bytes.NewReader(pingPayload))
	if err != nil {
		return WebhookTestResult{Delivered: false, ErrorMsg: fmt.Sprintf("creating request: %s", err)}
	}
	outReq.Header.Set("Content-Type", "application/json")
	outReq.Header.Set("X-Apiloom-Event", "ping")
	outReq.Header.Set("X-Apiloom-Signature", "sha256="+sig)
	outReq.Header.Set("X-Apiloom-Webhook-ID", ep.ID.String())

	start := time.Now()
	resp, err := h.client.Do(outReq)
	elapsedMs := time.Since(start).Milliseconds()

	if err != nil {
		return WebhookTestResult{Delivered: false, ResponseMs: elapsedMs, ErrorMsg: err.Error()}
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body) //nolint:errcheck

	delivered := resp.StatusCode >= 200 && resp.StatusCode < 300
	return WebhookTestResult{
		Delivered:  delivered,
		StatusCode: resp.StatusCode,
		ResponseMs: elapsedMs,
	}
}

// computeWebhookHMACSHA256 computes the HMAC-SHA256 signature for a webhook payload.
// Uses crypto/hmac + crypto/sha256 per security rules (NOT math/rand, NOT md5).
func computeWebhookHMACSHA256(payload []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload) //nolint:errcheck
	return hex.EncodeToString(mac.Sum(nil))
}
