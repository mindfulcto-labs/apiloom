package controlplane

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/webhook"
)

// mockWebhookStore implements WebhookStoreInterface for handler tests.
type mockWebhookStore struct {
	endpoints  []webhook.WebhookEndpoint
	deliveries []webhook.WebhookDelivery
	createErr  error
	getErr     error
	deleteErr  error
}

func (m *mockWebhookStore) CreateEndpoint(_ context.Context, ep *webhook.WebhookEndpoint) (*webhook.WebhookEndpoint, error) {
	if m.createErr != nil {
		return nil, m.createErr
	}
	ep.ID = uuid.New()
	ep.CreatedAt = time.Now().UTC()
	ep.UpdatedAt = time.Now().UTC()
	m.endpoints = append(m.endpoints, *ep)
	return ep, nil
}

func (m *mockWebhookStore) ListEndpoints(_ context.Context, _ uuid.UUID) ([]webhook.WebhookEndpoint, error) {
	return m.endpoints, nil
}

func (m *mockWebhookStore) GetEndpoint(_ context.Context, _ uuid.UUID, id uuid.UUID) (*webhook.WebhookEndpoint, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	for _, ep := range m.endpoints {
		if ep.ID == id {
			return &ep, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockWebhookStore) DeleteEndpoint(_ context.Context, _ uuid.UUID, id uuid.UUID) error {
	if m.deleteErr != nil {
		return m.deleteErr
	}
	for i, ep := range m.endpoints {
		if ep.ID == id {
			m.endpoints = append(m.endpoints[:i], m.endpoints[i+1:]...)
			return nil
		}
	}
	return domain.ErrNotFound
}

func (m *mockWebhookStore) ListDeliveries(_ context.Context, _ uuid.UUID, _ uuid.UUID, _, _ int) ([]webhook.WebhookDelivery, error) {
	return m.deliveries, nil
}

func newTestWebhookRouter(store WebhookStoreInterface) http.Handler {
	h := NewWebhookHandler(store)
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			orgID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
			ctx := config.ContextWithOrg(r.Context(), orgID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	r.Route("/webhooks", h.Routes)
	return r
}

func TestWebhookHandler_Create(t *testing.T) {
	store := &mockWebhookStore{}
	router := newTestWebhookRouter(store)

	body := `{"url":"https://example.com/webhook","events":["route.created","route.updated"],"description":"test webhook"}`
	req := httptest.NewRequest(http.MethodPost, "/webhooks", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code)

	var resp map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)

	// Secret should be present in creation response
	secret, ok := resp["secret"].(string)
	require.True(t, ok, "secret should be in creation response")
	assert.Contains(t, secret, "whsec_", "secret should have whsec_ prefix")

	// URL should be present
	assert.Equal(t, "https://example.com/webhook", resp["url"])
}

func TestWebhookHandler_Create_InvalidURL(t *testing.T) {
	store := &mockWebhookStore{}
	router := newTestWebhookRouter(store)

	body := `{"url":"not-a-url","events":[]}`
	req := httptest.NewRequest(http.MethodPost, "/webhooks", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestWebhookHandler_Create_UnknownEvent(t *testing.T) {
	store := &mockWebhookStore{}
	router := newTestWebhookRouter(store)

	body := `{"url":"https://example.com/webhook","events":["unknown.event"]}`
	req := httptest.NewRequest(http.MethodPost, "/webhooks", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestWebhookHandler_Create_SSRFBlocked(t *testing.T) {
	tests := []struct {
		name string
		url  string
	}{
		{"private 10.x", "https://10.0.0.1/webhook"},
		{"private 192.168.x", "https://192.168.1.1/webhook"},
		{"metadata endpoint", "https://169.254.169.254/latest/meta-data"},
		{"localhost", "https://localhost/webhook"},
		{"loopback", "https://127.0.0.1/webhook"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &mockWebhookStore{}
			router := newTestWebhookRouter(store)

			body := `{"url":"` + tt.url + `","events":[]}`
			req := httptest.NewRequest(http.MethodPost, "/webhooks", bytes.NewBufferString(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, http.StatusBadRequest, w.Code, "should block SSRF for %s", tt.url)
		})
	}
}

func TestWebhookHandler_List_SecretNotExposed(t *testing.T) {
	store := &mockWebhookStore{
		endpoints: []webhook.WebhookEndpoint{
			{
				ID:          uuid.New(),
				URL:         "https://example.com/webhook",
				Secret:      "super-secret-value",
				Events:      []string{"route.created"},
				Description: "test",
				Active:      true,
				CreatedAt:   time.Now().UTC(),
				UpdatedAt:   time.Now().UTC(),
			},
		},
	}
	router := newTestWebhookRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/webhooks", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	// Verify secret is NOT in the response body
	assert.NotContains(t, w.Body.String(), "super-secret-value",
		"secret must never appear in list response")
	assert.NotContains(t, w.Body.String(), `"secret"`,
		"secret field must not be present in list response")
}

func TestWebhookHandler_GetByID(t *testing.T) {
	epID := uuid.New()
	store := &mockWebhookStore{
		endpoints: []webhook.WebhookEndpoint{
			{
				ID:          epID,
				URL:         "https://example.com/webhook",
				Secret:      "hidden-secret",
				Events:      []string{"route.created"},
				Description: "test",
				Active:      true,
				CreatedAt:   time.Now().UTC(),
				UpdatedAt:   time.Now().UTC(),
			},
		},
	}
	router := newTestWebhookRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/webhooks/"+epID.String(), nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	assert.NotContains(t, w.Body.String(), "hidden-secret")
}

func TestWebhookHandler_GetByID_NotFound(t *testing.T) {
	store := &mockWebhookStore{}
	router := newTestWebhookRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/webhooks/"+uuid.New().String(), nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestWebhookHandler_Delete(t *testing.T) {
	epID := uuid.New()
	store := &mockWebhookStore{
		endpoints: []webhook.WebhookEndpoint{
			{ID: epID, CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC()},
		},
	}
	router := newTestWebhookRouter(store)

	req := httptest.NewRequest(http.MethodDelete, "/webhooks/"+epID.String(), nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code)
	assert.Empty(t, store.endpoints, "endpoint should be deleted")
}

func TestWebhookHandler_Delete_NotFound(t *testing.T) {
	store := &mockWebhookStore{}
	router := newTestWebhookRouter(store)

	req := httptest.NewRequest(http.MethodDelete, "/webhooks/"+uuid.New().String(), nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestWebhookHandler_ListDeliveries(t *testing.T) {
	epID := uuid.New()
	store := &mockWebhookStore{
		deliveries: []webhook.WebhookDelivery{
			{
				ID:         uuid.New(),
				EndpointID: epID,
				Event:      "route.created",
				Status:     "success",
				Attempts:   1,
				CreatedAt:  time.Now().UTC(),
			},
		},
	}
	router := newTestWebhookRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/webhooks/"+epID.String()+"/deliveries", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var resp map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &resp)
	require.NoError(t, err)
	data, ok := resp["data"].([]any)
	require.True(t, ok)
	assert.Len(t, data, 1)
}
