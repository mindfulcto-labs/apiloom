package controlplane

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/insights"
)

// NotifPrefStoreInterface abstracts the notification preferences store for handler testing.
type NotifPrefStoreInterface interface {
	Get(ctx context.Context, orgID uuid.UUID) (*insights.NotificationPreferences, error)
	Save(ctx context.Context, orgID uuid.UUID, prefs *insights.NotificationPreferences) error
}

// NotificationHandler handles HTTP requests for notification preference operations.
type NotificationHandler struct {
	store NotifPrefStoreInterface
}

// NewNotificationHandler creates a NotificationHandler with the given store.
func NewNotificationHandler(store NotifPrefStoreInterface) *NotificationHandler {
	return &NotificationHandler{store: store}
}

// RegisterNotificationRoutes mounts notification preference endpoints onto the router.
func RegisterNotificationRoutes(r chi.Router, h *NotificationHandler) {
	r.Route("/notifications", func(r chi.Router) {
		r.Get("/preferences", h.getPreferences)
		r.Put("/preferences", h.updatePreferences)
	})
}

// getPreferences returns the current user's notification preferences.
func (h *NotificationHandler) getPreferences(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgID, err := config.OrgFromContext(ctx)
	if err != nil {
		http.Error(w, `{"error":"organization context required"}`, http.StatusBadRequest)
		return
	}

	prefs, err := h.store.Get(ctx, orgID)
	if err != nil {
		http.Error(w, `{"error":"failed to get notification preferences"}`, http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, prefs)
}

// updatePreferences updates the current user's notification preferences.
func (h *NotificationHandler) updatePreferences(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	orgID, err := config.OrgFromContext(ctx)
	if err != nil {
		http.Error(w, `{"error":"organization context required"}`, http.StatusBadRequest)
		return
	}

	var prefs insights.NotificationPreferences
	if err := json.NewDecoder(r.Body).Decode(&prefs); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	// Validate insight types
	validTypes := insights.ValidInsightTypes()
	for typeName := range prefs.InsightTypes {
		if !validTypes[typeName] {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid insight type: " + typeName})
			return
		}
	}

	if err := h.store.Save(ctx, orgID, &prefs); err != nil {
		http.Error(w, `{"error":"failed to save notification preferences"}`, http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, &prefs)
}
