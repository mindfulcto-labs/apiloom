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

	"github.com/flexgateway/flexgateway/internal/webhook"
)

// ---------------------------------------------------------------------------
// Mock portal webhook store
// ---------------------------------------------------------------------------

type mockPortalWebhookStore struct {
	endpoints []PortalWebhookEndpoint
	created   *PortalWebhookEndpoint
	err       error
}

func (m *mockPortalWebhookStore) CreatePortalWebhook(ctx context.Context, orgID uuid.UUID, url string, events []string, secret string) (*PortalWebhookEndpoint, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.created != nil {
		return m.created, nil
	}
	return &PortalWebhookEndpoint{
		ID:        uuid.New(),
		OrgID:     orgID,
		URL:       url,
		Events:    events,
		Secret:    secret,
		Active:    true,
		CreatedAt: time.Now().UTC(),
	}, nil
}

func (m *mockPortalWebhookStore) ListPortalWebhooks(ctx context.Context, orgID uuid.UUID) ([]PortalWebhookEndpoint, error) {
	return m.endpoints, m.err
}

func (m *mockPortalWebhookStore) GetPortalWebhook(ctx context.Context, orgID uuid.UUID, id uuid.UUID) (*PortalWebhookEndpoint, error) {
	for i := range m.endpoints {
		if m.endpoints[i].ID == id {
			return &m.endpoints[i], nil
		}
	}
	return nil, nil
}

func (m *mockPortalWebhookStore) DeletePortalWebhook(ctx context.Context, orgID uuid.UUID, id uuid.UUID) error {
	return m.err
}

// ---------------------------------------------------------------------------
// Helper
// ---------------------------------------------------------------------------

func newTestPortalWebhooksRouter(store PortalWebhookStore, consumerID uuid.UUID, orgID uuid.UUID) http.Handler {
	h := NewPortalWebhooksHandler(store)
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := PortalContextWithConsumer(r.Context(), PortalConsumer{ID: consumerID, OrgID: orgID})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	h.Routes(r)
	return r
}

// ---------------------------------------------------------------------------
// TestWebhookTest
// ---------------------------------------------------------------------------

func TestWebhookTest(t *testing.T) {
	consumerID := uuid.New()
	orgID := uuid.New()
	webhookID := uuid.New()

	// Start a test HTTP server that will receive the ping event
	var receivedEvent string
	mockTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedEvent = r.Header.Get("X-Apiloom-Event")
		w.WriteHeader(http.StatusOK)
	}))
	defer mockTarget.Close()

	ep := PortalWebhookEndpoint{
		ID:        webhookID,
		OrgID:     orgID,
		URL:       mockTarget.URL,
		Events:    []string{webhook.EventRouteCreated},
		Secret:    "test-secret",
		Active:    true,
		CreatedAt: time.Now().UTC(),
	}

	store := &mockPortalWebhookStore{endpoints: []PortalWebhookEndpoint{ep}}
	router := newTestPortalWebhooksRouter(store, consumerID, orgID)

	req := httptest.NewRequest(http.MethodPost, "/webhooks/"+webhookID.String()+"/test", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	var result WebhookTestResult
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&result))
	assert.True(t, result.Delivered, "ping must be delivered to mock target")
	assert.Equal(t, http.StatusOK, result.StatusCode)
	assert.Greater(t, result.ResponseMs, int64(0))
	assert.Equal(t, "ping", receivedEvent)
}

// ---------------------------------------------------------------------------
// Additional: TestPortalWebhookCreate
// ---------------------------------------------------------------------------

func TestPortalWebhookCreate(t *testing.T) {
	consumerID := uuid.New()
	orgID := uuid.New()

	store := &mockPortalWebhookStore{}
	router := newTestPortalWebhooksRouter(store, consumerID, orgID)

	body, _ := json.Marshal(map[string]any{
		"url":    "https://example.com/webhook",
		"events": []string{webhook.EventRouteCreated},
	})
	req := httptest.NewRequest(http.MethodPost, "/webhooks", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	var got PortalWebhookEndpoint
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&got))
	assert.Equal(t, "https://example.com/webhook", got.URL)
	assert.NotEqual(t, uuid.Nil, got.ID)
}
