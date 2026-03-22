package controlplane

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	stripe "github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/webhook"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
)

// mockPlanStoreInterface implements BillingPlanStore for testing.
type mockPlanStoreInterface struct {
	plans []domain.SubscriptionPlan
	subs  map[uuid.UUID]*domain.Subscription
}

func (m *mockPlanStoreInterface) ListPlans(_ context.Context) ([]domain.SubscriptionPlan, error) {
	return m.plans, nil
}

func (m *mockPlanStoreInterface) GetPlan(_ context.Context, id uuid.UUID) (*domain.SubscriptionPlan, error) {
	for _, p := range m.plans {
		if p.ID == id {
			return &p, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockPlanStoreInterface) GetPlanBySlug(_ context.Context, slug string) (*domain.SubscriptionPlan, error) {
	for _, p := range m.plans {
		if p.Slug == slug {
			return &p, nil
		}
	}
	return nil, domain.ErrNotFound
}

func (m *mockPlanStoreInterface) GetOrgSubscription(_ context.Context, orgID uuid.UUID) (*domain.Subscription, error) {
	if m.subs == nil {
		return nil, nil
	}
	return m.subs[orgID], nil
}

func (m *mockPlanStoreInterface) UpsertSubscription(_ context.Context, sub *domain.Subscription) error {
	if m.subs == nil {
		m.subs = make(map[uuid.UUID]*domain.Subscription)
	}
	m.subs[sub.OrganizationID] = sub
	return nil
}

func (m *mockPlanStoreInterface) UpdateSubscriptionStatus(_ context.Context, _, _ string) error {
	return nil
}

// mockStripeClientInterface implements BillingStripeClient for testing.
type mockStripeClientInterface struct {
	checkoutURL string
	portalURL   string
}

func (m *mockStripeClientInterface) CreateCheckoutSession(_ context.Context, _ uuid.UUID, _, _, _ string) (string, error) {
	return m.checkoutURL, nil
}

func (m *mockStripeClientInterface) ConstructWebhookEvent(payload []byte, sigHeader string) (stripe.Event, error) {
	// Always reject unless valid signature.
	return webhook.ConstructEventWithOptions(payload, sigHeader, "whsec_test", webhook.ConstructEventOptions{
		IgnoreAPIVersionMismatch: true,
	})
}

func (m *mockStripeClientInterface) CreatePortalSession(_ context.Context, _, _ string) (string, error) {
	return m.portalURL, nil
}

func (m *mockStripeClientInterface) HandleCheckoutCompleted(event stripe.Event) (uuid.UUID, string, string, error) {
	return uuid.New(), "cus_test", "sub_test", nil
}

func (m *mockStripeClientInterface) HandleSubscriptionUpdated(event stripe.Event) (string, string, error) {
	return "sub_test", "active", nil
}

func newTestBillingHandler() (*BillingHandler, *mockPlanStoreInterface, *mockStripeClientInterface) {
	proID := uuid.New()
	communityID := uuid.New()
	plans := []domain.SubscriptionPlan{
		{
			ID:           communityID,
			Name:         "Community",
			Slug:         "community",
			Tier:         domain.PlanCommunity,
			PriceMonthly: 0,
			RequestLimit: 10000,
			RateLimitRPS: 10,
			IsActive:     true,
		},
		{
			ID:           proID,
			Name:         "Pro",
			Slug:         "pro",
			Tier:         domain.PlanPro,
			PriceMonthly: 9900,
			RequestLimit: 500000,
			RateLimitRPS: 100,
			IsActive:     true,
		},
	}
	store := &mockPlanStoreInterface{plans: plans}
	stripeClient := &mockStripeClientInterface{
		checkoutURL: "https://checkout.stripe.com/test",
		portalURL:   "https://billing.stripe.com/test",
	}
	handler := NewBillingHandler(store, stripeClient)
	return handler, store, stripeClient
}

func TestBillingGetPlans(t *testing.T) {
	t.Parallel()
	handler, _, _ := newTestBillingHandler()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/billing/plans", nil)
	rec := httptest.NewRecorder()

	handler.HandleListPlans(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp []map[string]interface{}
	err := json.Unmarshal(rec.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Len(t, resp, 2)
}

func TestBillingSubscribeCommunity(t *testing.T) {
	t.Parallel()
	handler, store, _ := newTestBillingHandler()

	orgID := uuid.New()
	body := `{"plan_slug":"community","success_url":"https://ok","cancel_url":"https://cancel"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/billing/subscribe", bytes.NewBufferString(body))
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	rec := httptest.NewRecorder()

	handler.HandleSubscribe(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(rec.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "active", resp["status"])

	// Verify subscription was created.
	sub := store.subs[orgID]
	require.NotNil(t, sub)
	assert.Equal(t, "active", sub.Status)
}

func TestBillingSubscribePro(t *testing.T) {
	t.Parallel()
	handler, _, _ := newTestBillingHandler()

	orgID := uuid.New()
	body := `{"plan_slug":"pro","success_url":"https://ok","cancel_url":"https://cancel"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/billing/subscribe", bytes.NewBufferString(body))
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	rec := httptest.NewRecorder()

	handler.HandleSubscribe(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(rec.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "https://checkout.stripe.com/test", resp["checkout_url"])
}

func TestBillingWebhookInvalidSignature(t *testing.T) {
	t.Parallel()
	handler, _, _ := newTestBillingHandler()

	body := `{"type":"checkout.session.completed"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/billing/webhooks/stripe", bytes.NewBufferString(body))
	req.Header.Set("Stripe-Signature", "invalid")
	rec := httptest.NewRecorder()

	handler.HandleStripeWebhook(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestBillingGetSubscription_NotFound(t *testing.T) {
	t.Parallel()
	handler, _, _ := newTestBillingHandler()

	orgID := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/billing/subscription", nil)
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	rec := httptest.NewRecorder()

	handler.HandleGetSubscription(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestBillingSubscribeEnterprise(t *testing.T) {
	t.Parallel()
	handler, _, _ := newTestBillingHandler()

	orgID := uuid.New()
	body := `{"plan_slug":"enterprise","success_url":"https://ok","cancel_url":"https://cancel"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/billing/subscribe", bytes.NewBufferString(body))
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	rec := httptest.NewRecorder()

	handler.HandleSubscribe(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
}

func TestBillingGetPortal_NoSubscription(t *testing.T) {
	t.Parallel()
	handler, _, _ := newTestBillingHandler()

	orgID := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/billing/portal", nil)
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	rec := httptest.NewRecorder()

	handler.HandleGetPortal(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestBillingGetPortal_WithSubscription(t *testing.T) {
	t.Parallel()
	handler, store, _ := newTestBillingHandler()

	orgID := uuid.New()
	store.subs = map[uuid.UUID]*domain.Subscription{
		orgID: {
			ID:               uuid.New(),
			OrganizationID:   orgID,
			PlanID:           uuid.New(),
			StripeCustomerID: "cus_test",
			Status:           "active",
			CurrentPeriodStart: time.Now(),
			CurrentPeriodEnd:   time.Now().Add(30 * 24 * time.Hour),
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/billing/portal", nil)
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	rec := httptest.NewRecorder()

	handler.HandleGetPortal(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp map[string]interface{}
	err := json.Unmarshal(rec.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, "https://billing.stripe.com/test", resp["portal_url"])
}
