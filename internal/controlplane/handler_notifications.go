package controlplane

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/insights"
	"github.com/flexgateway/flexgateway/internal/notification"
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

// RegisterRealNotificationRoutes mounts real Postgres-backed notification endpoints.
// Replaces the stub /notifications route group. Preferences endpoints are handled separately
// by RegisterNotificationRoutes.
func RegisterRealNotificationRoutes(r chi.Router, store *notification.Store) {
	r.Route("/notifications", func(r chi.Router) {
		r.Get("/", listNotifications(store))
		r.Get("/unread-count", unreadCount(store))
		r.Post("/{id}/read", markRead(store))
	})
}

// listNotifications handles GET /notifications.
func listNotifications(store *notification.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		orgID, err := config.OrgFromContext(ctx)
		if err != nil {
			WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "organization context required"})
			return
		}

		// If store is nil (e.g., no DB in test), return empty.
		if store == nil {
			WriteJSON(w, http.StatusOK, map[string]any{"data": []any{}, "has_more": false})
			return
		}

		q := r.URL.Query()
		filter := notification.NotificationFilter{
			OrgID:  orgID,
			Cursor: q.Get("cursor"),
		}
		if t := q.Get("type"); t != "" {
			filter.Type = t
		}
		if isReadStr := q.Get("is_read"); isReadStr != "" {
			b := isReadStr == "true"
			filter.IsRead = &b
		}
		if limitStr := q.Get("limit"); limitStr != "" {
			var limit int
			if scanErr := json.Unmarshal([]byte(limitStr), &limit); scanErr == nil && limit > 0 {
				filter.Limit = limit
			}
		}

		notifications, nextCursor, err := store.List(ctx, filter)
		if err != nil {
			WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to list notifications"})
			return
		}

		if notifications == nil {
			notifications = []notification.Notification{}
		}

		WriteJSON(w, http.StatusOK, map[string]any{
			"data":        notifications,
			"next_cursor": nextCursor,
			"has_more":    nextCursor != "",
		})
	}
}

// unreadCount handles GET /notifications/unread-count.
func unreadCount(store *notification.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		orgID, err := config.OrgFromContext(ctx)
		if err != nil {
			WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "organization context required"})
			return
		}

		if store == nil {
			WriteJSON(w, http.StatusOK, map[string]int{"count": 0})
			return
		}

		count, err := store.UnreadCount(ctx, orgID)
		if err != nil {
			WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to count unread notifications"})
			return
		}

		WriteJSON(w, http.StatusOK, map[string]int{"count": count})
	}
}

// markRead handles POST /notifications/{id}/read.
func markRead(store *notification.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		orgID, err := config.OrgFromContext(ctx)
		if err != nil {
			WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "organization context required"})
			return
		}

		idStr := chi.URLParam(r, "id")
		id, err := uuid.Parse(idStr)
		if err != nil {
			WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid notification ID"})
			return
		}

		if store == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if err := store.MarkRead(ctx, id, orgID); err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				WriteJSON(w, http.StatusNotFound, map[string]string{"error": "notification not found"})
				return
			}
			WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to mark notification as read"})
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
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
