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
)

// ---------------------------------------------------------------------------
// Mock implementations
// ---------------------------------------------------------------------------

type mockPortalTraceStore struct {
	summary *PortalUsageSummary
	err     error
}

func (m *mockPortalTraceStore) GetConsumerUsageSummary(ctx context.Context, consumerID uuid.UUID, since time.Time) (*PortalUsageSummary, error) {
	return m.summary, m.err
}

type mockPortalKeyStore struct {
	keys    []PortalAPIKey
	rotated *PortalAPIKey
	err     error
}

func (m *mockPortalKeyStore) ListConsumerKeys(ctx context.Context, consumerID uuid.UUID) ([]PortalAPIKey, error) {
	return m.keys, m.err
}

func (m *mockPortalKeyStore) RotateConsumerKey(ctx context.Context, consumerID uuid.UUID, keyID uuid.UUID) (*PortalAPIKey, error) {
	return m.rotated, m.err
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func newPortalConsumerContext(consumerID uuid.UUID, orgID uuid.UUID) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	ctx = PortalContextWithConsumer(ctx, PortalConsumer{ID: consumerID, OrgID: orgID})
	return ctx, cancel
}

func newTestPortalDashboardRouter(traceStore PortalTraceStore, keyStore PortalKeyStore, consumerID uuid.UUID, orgID uuid.UUID) http.Handler {
	h := NewPortalDashboardHandler(traceStore, keyStore)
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
// TestUsageReturnsRealData
// ---------------------------------------------------------------------------

func TestUsageReturnsRealData(t *testing.T) {
	consumerID := uuid.New()
	orgID := uuid.New()

	topRoutes := []PortalTopRoute{
		{Path: "/api/payments", Calls: 150, Errors: 3},
		{Path: "/api/users", Calls: 80, Errors: 0},
	}
	summary := &PortalUsageSummary{
		Period:         "7d",
		RequestsTotal:  230,
		ErrorCount:     3,
		ErrorRatePct:   1.3,
		P50Ms:          45.2,
		P95Ms:          120.5,
		TopRoutes:      topRoutes,
		APIKeyLastUsed: time.Now().Add(-1 * time.Hour),
	}

	traceStore := &mockPortalTraceStore{summary: summary}
	keyStore := &mockPortalKeyStore{}
	router := newTestPortalDashboardRouter(traceStore, keyStore, consumerID, orgID)

	req := httptest.NewRequest(http.MethodGet, "/consumers/me/usage", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var got PortalUsageSummary
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&got))
	assert.Equal(t, "7d", got.Period)
	assert.Equal(t, int64(230), got.RequestsTotal)
	assert.Greater(t, got.RequestsTotal, int64(0), "requests_total must be non-zero")
	assert.InDelta(t, 1.3, got.ErrorRatePct, 0.01)
	assert.Len(t, got.TopRoutes, 2)
}

// ---------------------------------------------------------------------------
// TestKeyRotate
// ---------------------------------------------------------------------------

func TestKeyRotate(t *testing.T) {
	consumerID := uuid.New()
	orgID := uuid.New()
	keyID := uuid.New()

	newKey := &PortalAPIKey{
		ID:        uuid.New(),
		Last4:     "abcd",
		CreatedAt: time.Now().UTC(),
		RateLimit: 1000,
	}

	keyStore := &mockPortalKeyStore{rotated: newKey}
	traceStore := &mockPortalTraceStore{}
	router := newTestPortalDashboardRouter(traceStore, keyStore, consumerID, orgID)

	body := bytes.NewBufferString(`{}`)
	req := httptest.NewRequest(http.MethodPost, "/consumers/me/keys/"+keyID.String()+"/rotate", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusOK, rec.Code)

	var got PortalAPIKey
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&got))
	assert.Equal(t, newKey.ID, got.ID)
	assert.Equal(t, "abcd", got.Last4)
}
