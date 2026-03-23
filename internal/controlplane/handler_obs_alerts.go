package controlplane

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/obs"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// AlertRuleStore abstracts alert rule persistence for handler testing.
type AlertRuleStore interface {
	CreateRule(ctx context.Context, rule obs.AlertRule) (*obs.AlertRule, error)
	ListRulesWithState(ctx context.Context, orgID uuid.UUID) ([]obs.AlertRuleWithState, error)
	GetRuleWithState(ctx context.Context, id uuid.UUID) (*obs.AlertRuleWithState, error)
	UpdateRule(ctx context.Context, id uuid.UUID, updates obs.AlertRuleUpdate) (*obs.AlertRule, error)
	DeleteRule(ctx context.Context, id uuid.UUID) error
}

// ObsAlertsHandler handles CRUD for alert rules.
type ObsAlertsHandler struct {
	store AlertRuleStore
}

// NewObsAlertsHandler creates an ObsAlertsHandler.
func NewObsAlertsHandler(store AlertRuleStore) *ObsAlertsHandler {
	return &ObsAlertsHandler{store: store}
}

// RegisterObsAlertsRoutes mounts alert rule endpoints on the router.
func RegisterObsAlertsRoutes(r chi.Router, store AlertRuleStore) {
	h := NewObsAlertsHandler(store)
	r.Route("/api/v1/obs/alerts", func(r chi.Router) {
		r.Post("/", h.create)
		r.Get("/", h.list)
		r.Get("/{id}", h.get)
		r.Patch("/{id}", h.update)
		r.Delete("/{id}", h.delete)
	})
}

var validAlertMetrics = map[string]bool{
	"rps":            true,
	"error_rate":     true,
	"p50_latency_ms": true,
	"p95_latency_ms": true,
	"p99_latency_ms": true,
	"llm_cost_usd":   true,
}

var validAlertConditions = map[string]bool{
	"gt": true, "lt": true, "gte": true, "lte": true,
}

var validAlertSeverities = map[string]bool{
	"info": true, "warning": true, "critical": true,
}

// createAlertRuleRequest is the request body for POST /api/v1/obs/alerts.
type createAlertRuleRequest struct {
	Name                string  `json:"name"`
	Metric              string  `json:"metric"`
	Condition           string  `json:"condition"`
	Threshold           float64 `json:"threshold"`
	WindowSeconds       int     `json:"window_seconds"`
	Severity            string  `json:"severity"`
	NotificationChannel string  `json:"notification_channel"`
}

// patchAlertRuleRequest is the request body for PATCH /api/v1/obs/alerts/{id}.
type patchAlertRuleRequest struct {
	Name                *string  `json:"name,omitempty"`
	Threshold           *float64 `json:"threshold,omitempty"`
	Enabled             *bool    `json:"enabled,omitempty"`
	NotificationChannel *string  `json:"notification_channel,omitempty"`
}

func (h *ObsAlertsHandler) create(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 64*1024))
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-body", "failed to read request body")
		return
	}

	var req createAlertRuleRequest
	if err := json.Unmarshal(body, &req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-json", "request body is not valid JSON")
		return
	}

	// Validate
	if req.Name == "" {
		WriteProblem(w, http.StatusBadRequest, "invalid-param", "name is required")
		return
	}
	if len(req.Name) > 100 {
		WriteProblem(w, http.StatusBadRequest, "invalid-param", "name must be 100 characters or fewer")
		return
	}
	if !validAlertMetrics[req.Metric] {
		WriteProblem(w, http.StatusBadRequest, "invalid-param", "metric must be one of: rps, error_rate, p50_latency_ms, p95_latency_ms, p99_latency_ms, llm_cost_usd")
		return
	}
	if !validAlertConditions[req.Condition] {
		WriteProblem(w, http.StatusBadRequest, "invalid-param", "condition must be one of: gt, lt, gte, lte")
		return
	}
	if req.Threshold <= 0 {
		WriteProblem(w, http.StatusBadRequest, "invalid-param", "threshold must be positive")
		return
	}
	if req.WindowSeconds <= 0 {
		req.WindowSeconds = 300
	}
	if req.Severity == "" {
		req.Severity = "warning"
	}
	if !validAlertSeverities[req.Severity] {
		WriteProblem(w, http.StatusBadRequest, "invalid-param", "severity must be one of: info, warning, critical")
		return
	}
	if req.NotificationChannel == "" {
		req.NotificationChannel = "in_app"
	}

	rule := obs.AlertRule{
		ID:                  uuid.New(),
		OrgID:               orgIDFromRequest(r),
		Name:                req.Name,
		Metric:              req.Metric,
		Condition:           req.Condition,
		Threshold:           req.Threshold,
		WindowSeconds:       req.WindowSeconds,
		Severity:            req.Severity,
		Enabled:             true,
		NotificationChannel: req.NotificationChannel,
	}

	created, err := h.store.CreateRule(r.Context(), rule)
	if err != nil {
		if errors.Is(err, domain.ErrAlreadyExists) {
			WriteProblem(w, http.StatusConflict, "conflict", "alert rule with this name already exists")
			return
		}
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to create alert rule")
		return
	}

	w.Header().Set("Location", "/api/v1/obs/alerts/"+created.ID.String())
	WriteJSON(w, http.StatusCreated, created)
}

func (h *ObsAlertsHandler) list(w http.ResponseWriter, r *http.Request) {
	orgID := orgIDFromRequest(r)
	rules, err := h.store.ListRulesWithState(r.Context(), orgID)
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to list alert rules")
		return
	}
	if rules == nil {
		rules = []obs.AlertRuleWithState{}
	}
	WriteJSON(w, http.StatusOK, map[string]any{"data": rules})
}

func (h *ObsAlertsHandler) get(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-param", "id must be a valid UUID")
		return
	}

	rule, err := h.store.GetRuleWithState(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			WriteProblem(w, http.StatusNotFound, "not-found", "alert rule not found")
			return
		}
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to get alert rule")
		return
	}
	WriteJSON(w, http.StatusOK, rule)
}

func (h *ObsAlertsHandler) update(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-param", "id must be a valid UUID")
		return
	}

	body, err := io.ReadAll(io.LimitReader(r.Body, 64*1024))
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-body", "failed to read request body")
		return
	}

	var req patchAlertRuleRequest
	if err := json.Unmarshal(body, &req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-json", "request body is not valid JSON")
		return
	}

	updates := obs.AlertRuleUpdate{
		Name:                req.Name,
		Threshold:           req.Threshold,
		Enabled:             req.Enabled,
		NotificationChannel: req.NotificationChannel,
	}

	updated, err := h.store.UpdateRule(r.Context(), id, updates)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			WriteProblem(w, http.StatusNotFound, "not-found", "alert rule not found")
			return
		}
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to update alert rule")
		return
	}
	WriteJSON(w, http.StatusOK, updated)
}

func (h *ObsAlertsHandler) delete(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-param", "id must be a valid UUID")
		return
	}

	if err := h.store.DeleteRule(r.Context(), id); err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			WriteProblem(w, http.StatusNotFound, "not-found", "alert rule not found")
			return
		}
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to delete alert rule")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
