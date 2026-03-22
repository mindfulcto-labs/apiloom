package controlplane

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/insights"
)

// --- Mock notification preferences store ---

type mockNotifPrefStore struct {
	prefs map[uuid.UUID]*insights.NotificationPreferences
}

func (m *mockNotifPrefStore) Get(ctx context.Context, orgID uuid.UUID) (*insights.NotificationPreferences, error) {
	if p, ok := m.prefs[orgID]; ok {
		return p, nil
	}
	return &insights.NotificationPreferences{
		Channels: map[string]bool{
			"email":   true,
			"slack":   true,
			"webhook": true,
		},
		InsightTypes: map[string]bool{
			"budget_approaching": true,
			"slo_degrading":      true,
			"unused_route":       true,
			"cert_expiry":        true,
			"high_error_rate":    true,
		},
	}, nil
}

func (m *mockNotifPrefStore) Save(ctx context.Context, orgID uuid.UUID, prefs *insights.NotificationPreferences) error {
	if m.prefs == nil {
		m.prefs = make(map[uuid.UUID]*insights.NotificationPreferences)
	}
	m.prefs[orgID] = prefs
	return nil
}

// --- Tests ---

func TestNotificationHandler_GetPreferences(t *testing.T) {
	orgID := uuid.New()
	store := &mockNotifPrefStore{
		prefs: map[uuid.UUID]*insights.NotificationPreferences{
			orgID: {
				Channels: map[string]bool{"email": true, "slack": false},
				InsightTypes: map[string]bool{
					"budget_approaching": true,
					"unused_route":       false,
				},
			},
		},
	}

	handler := NewNotificationHandler(store)
	r := chi.NewRouter()
	RegisterNotificationRoutes(r, handler)

	req := httptest.NewRequest("GET", "/notifications/preferences", nil)
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()
	assert.Contains(t, body, `"email":true`)
	assert.Contains(t, body, `"slack":false`)
}

func TestNotificationHandler_GetPreferencesDefault(t *testing.T) {
	orgID := uuid.New()
	store := &mockNotifPrefStore{prefs: map[uuid.UUID]*insights.NotificationPreferences{}}

	handler := NewNotificationHandler(store)
	r := chi.NewRouter()
	RegisterNotificationRoutes(r, handler)

	req := httptest.NewRequest("GET", "/notifications/preferences", nil)
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	// Should return defaults with all types enabled
	body := w.Body.String()
	assert.Contains(t, body, `"budget_approaching":true`)
}

func TestNotificationHandler_UpdatePreferences(t *testing.T) {
	orgID := uuid.New()
	store := &mockNotifPrefStore{prefs: map[uuid.UUID]*insights.NotificationPreferences{}}

	handler := NewNotificationHandler(store)
	r := chi.NewRouter()
	RegisterNotificationRoutes(r, handler)

	prefs := insights.NotificationPreferences{
		Channels: map[string]bool{
			"email":   true,
			"slack":   false,
			"webhook": true,
		},
		InsightTypes: map[string]bool{
			"budget_approaching": true,
			"slo_degrading":      true,
			"unused_route":       false,
			"cert_expiry":        true,
			"high_error_rate":    true,
		},
		QuietHours: &insights.QuietHoursConfig{
			Start:    "22:00",
			End:      "08:00",
			Timezone: "America/New_York",
		},
	}

	body, err := json.Marshal(prefs)
	require.NoError(t, err)

	req := httptest.NewRequest("PUT", "/notifications/preferences", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// Verify saved
	saved := store.prefs[orgID]
	require.NotNil(t, saved)
	assert.False(t, saved.InsightTypes["unused_route"])
	assert.True(t, saved.InsightTypes["budget_approaching"])
	assert.Equal(t, "22:00", saved.QuietHours.Start)
}

func TestNotificationHandler_UpdatePreferencesInvalidType(t *testing.T) {
	orgID := uuid.New()
	store := &mockNotifPrefStore{prefs: map[uuid.UUID]*insights.NotificationPreferences{}}

	handler := NewNotificationHandler(store)
	r := chi.NewRouter()
	RegisterNotificationRoutes(r, handler)

	prefs := insights.NotificationPreferences{
		InsightTypes: map[string]bool{
			"invalid_type": true,
		},
	}

	body, err := json.Marshal(prefs)
	require.NoError(t, err)

	req := httptest.NewRequest("PUT", "/notifications/preferences", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "invalid insight type")
}

func TestNotificationHandler_UpdatePreferencesInvalidBody(t *testing.T) {
	orgID := uuid.New()
	store := &mockNotifPrefStore{prefs: map[uuid.UUID]*insights.NotificationPreferences{}}

	handler := NewNotificationHandler(store)
	r := chi.NewRouter()
	RegisterNotificationRoutes(r, handler)

	req := httptest.NewRequest("PUT", "/notifications/preferences", bytes.NewReader([]byte("not json")))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestNotificationHandler_MissingOrgContext(t *testing.T) {
	store := &mockNotifPrefStore{prefs: map[uuid.UUID]*insights.NotificationPreferences{}}
	handler := NewNotificationHandler(store)
	r := chi.NewRouter()
	RegisterNotificationRoutes(r, handler)

	tests := []struct {
		method string
		path   string
	}{
		{"GET", "/notifications/preferences"},
		{"PUT", "/notifications/preferences"},
	}

	for _, tt := range tests {
		t.Run(tt.method+" "+tt.path, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			assert.Equal(t, http.StatusBadRequest, w.Code)
		})
	}
}

func TestNotificationHandler_UpdateWithMuteRules(t *testing.T) {
	orgID := uuid.New()
	store := &mockNotifPrefStore{prefs: map[uuid.UUID]*insights.NotificationPreferences{}}

	handler := NewNotificationHandler(store)
	r := chi.NewRouter()
	RegisterNotificationRoutes(r, handler)

	prefsJSON := `{
		"channels": {"email": true},
		"insight_types": {"budget_approaching": true},
		"mute_rules": [
			{"type": "unused_route", "node_id": "route-123", "until": "2026-06-01T00:00:00Z"}
		]
	}`

	req := httptest.NewRequest("PUT", "/notifications/preferences", bytes.NewReader([]byte(prefsJSON)))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	w := httptest.NewRecorder()

	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	saved := store.prefs[orgID]
	require.NotNil(t, saved)
	require.Len(t, saved.MuteRules, 1)
	assert.Equal(t, "unused_route", saved.MuteRules[0].Type)
	assert.Equal(t, "route-123", saved.MuteRules[0].NodeID)
}
