package controlplane

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/webhook"
)

// WebhookStoreInterface abstracts webhook.Store for testability.
type WebhookStoreInterface interface {
	CreateEndpoint(ctx context.Context, ep *webhook.WebhookEndpoint) (*webhook.WebhookEndpoint, error)
	ListEndpoints(ctx context.Context, orgID uuid.UUID) ([]webhook.WebhookEndpoint, error)
	GetEndpoint(ctx context.Context, orgID uuid.UUID, id uuid.UUID) (*webhook.WebhookEndpoint, error)
	DeleteEndpoint(ctx context.Context, orgID uuid.UUID, id uuid.UUID) error
	ListDeliveries(ctx context.Context, orgID uuid.UUID, endpointID uuid.UUID, limit, offset int) ([]webhook.WebhookDelivery, error)
}

// WebhookHandler handles HTTP requests for webhook endpoint management.
type WebhookHandler struct {
	store WebhookStoreInterface
}

// NewWebhookHandler creates a WebhookHandler with the given store.
func NewWebhookHandler(store WebhookStoreInterface) *WebhookHandler {
	return &WebhookHandler{store: store}
}

// Routes mounts webhook management endpoints onto the given chi router.
func (h *WebhookHandler) Routes(r chi.Router) {
	r.Post("/", h.create)
	r.Get("/", h.list)
	r.Get("/{id}", h.getByID)
	r.Delete("/{id}", h.remove)
	r.Get("/{id}/deliveries", h.listDeliveries)
}

// --- Request/Response types ---

// CreateWebhookRequest is the DTO for creating a webhook endpoint.
type CreateWebhookRequest struct {
	URL         string   `json:"url"`
	Events      []string `json:"events"`
	Description string   `json:"description"`
}

// Validate checks required fields and constraints.
func (r CreateWebhookRequest) Validate() error {
	if r.URL == "" {
		return fmt.Errorf("url is required")
	}
	u, err := url.Parse(r.URL)
	if err != nil {
		return fmt.Errorf("invalid url: %w", err)
	}
	if u.Scheme != "https" && u.Scheme != "http" {
		return fmt.Errorf("url must use http or https scheme")
	}
	if u.Host == "" {
		return fmt.Errorf("url must have a host")
	}
	// Validate events are known constants
	for _, event := range r.Events {
		if !webhook.KnownEvents[event] {
			return fmt.Errorf("unknown event type: %s", event)
		}
	}
	return nil
}

// WebhookEndpointResponse is the API response DTO for a webhook endpoint.
// Secret is never included.
type WebhookEndpointResponse struct {
	ID          uuid.UUID `json:"id"`
	URL         string    `json:"url"`
	Events      []string  `json:"events"`
	Description string    `json:"description"`
	Active      bool      `json:"active"`
	CreatedAt   string    `json:"created_at"`
	UpdatedAt   string    `json:"updated_at"`
}

func webhookEndpointResponse(ep webhook.WebhookEndpoint) WebhookEndpointResponse {
	return WebhookEndpointResponse{
		ID:          ep.ID,
		URL:         ep.URL,
		Events:      ep.Events,
		Description: ep.Description,
		Active:      ep.Active,
		CreatedAt:   ep.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		UpdatedAt:   ep.UpdatedAt.UTC().Format("2006-01-02T15:04:05Z"),
	}
}

// --- Handlers ---

func (h *WebhookHandler) create(w http.ResponseWriter, r *http.Request) {
	var req CreateWebhookRequest
	body := io.LimitReader(r.Body, maxBodyBytes+1)
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid request body")
		return
	}
	if err := req.Validate(); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	// Validate SSRF: block private IP ranges
	if err := validateWebhookURL(req.URL); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	// Generate signing secret using crypto/rand
	secret, err := generateWebhookSecret()
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to generate secret")
		return
	}

	ep := &webhook.WebhookEndpoint{
		URL:         req.URL,
		Secret:      secret,
		Events:      req.Events,
		Description: req.Description,
		Active:      true,
	}

	created, err := h.store.CreateEndpoint(r.Context(), ep)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	// Return the secret once on creation (never again)
	type createResponse struct {
		WebhookEndpointResponse
		Secret string `json:"secret"`
	}
	resp := createResponse{
		WebhookEndpointResponse: webhookEndpointResponse(*created),
		Secret:                  secret,
	}
	WriteJSON(w, http.StatusCreated, resp)
}

func (h *WebhookHandler) list(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "missing organization context")
		return
	}

	endpoints, err := h.store.ListEndpoints(r.Context(), orgID)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	// Strip secrets from response
	resp := make([]WebhookEndpointResponse, len(endpoints))
	for i, ep := range endpoints {
		resp[i] = webhookEndpointResponse(ep)
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"data": resp,
	})
}

func (h *WebhookHandler) getByID(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "missing organization context")
		return
	}

	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid webhook ID")
		return
	}

	ep, err := h.store.GetEndpoint(r.Context(), orgID, id)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, webhookEndpointResponse(*ep))
}

func (h *WebhookHandler) remove(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "missing organization context")
		return
	}

	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid webhook ID")
		return
	}

	if err := h.store.DeleteEndpoint(r.Context(), orgID, id); err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *WebhookHandler) listDeliveries(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "missing organization context")
		return
	}

	endpointID, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid webhook ID")
		return
	}

	limit := 20
	offset := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			offset = n
		}
	}

	deliveries, err := h.store.ListDeliveries(r.Context(), orgID, endpointID, limit, offset)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"data": deliveries,
	})
}

// --- Helpers ---

// generateWebhookSecret generates a 32-byte hex-encoded secret using crypto/rand.
func generateWebhookSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generating webhook secret: %w", err)
	}
	return "whsec_" + hex.EncodeToString(b), nil
}

// validateWebhookURL checks that the URL is not targeting private IP ranges (SSRF prevention).
func validateWebhookURL(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid url")
	}

	host := u.Hostname()

	// Block well-known metadata endpoints
	blockedHosts := []string{
		"169.254.169.254",
		"metadata.google.internal",
	}
	for _, blocked := range blockedHosts {
		if host == blocked {
			return fmt.Errorf("url targets blocked host: %s", host)
		}
	}

	// Block private IP ranges
	privateRanges := []string{
		"10.", "172.16.", "172.17.", "172.18.", "172.19.",
		"172.20.", "172.21.", "172.22.", "172.23.", "172.24.",
		"172.25.", "172.26.", "172.27.", "172.28.", "172.29.",
		"172.30.", "172.31.", "192.168.", "169.254.",
	}
	for _, prefix := range privateRanges {
		if strings.HasPrefix(host, prefix) {
			return fmt.Errorf("url targets private IP range")
		}
	}

	// Block localhost
	if host == "localhost" || host == "127.0.0.1" || host == "::1" || host == "0.0.0.0" {
		return fmt.Errorf("url targets localhost")
	}

	return nil
}
