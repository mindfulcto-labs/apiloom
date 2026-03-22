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

	"github.com/flexgateway/flexgateway/internal/billing"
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

// --- Mock usage querier and alert checker ---

type mockUsageQuerier struct {
	usage int64
	daily []billing.DailyUsage
}

func (m *mockUsageQuerier) CurrentPeriodUsage(_ context.Context, _ uuid.UUID, _ time.Time) (int64, error) {
	return m.usage, nil
}

func (m *mockUsageQuerier) DailyBreakdown(_ context.Context, _ uuid.UUID, _ int) ([]billing.DailyUsage, error) {
	return m.daily, nil
}

type mockAlertChecker struct {
	alerts []domain.BudgetAlert
}

func (m *mockAlertChecker) Check(_ context.Context, _ uuid.UUID) ([]domain.BudgetAlert, error) {
	return m.alerts, nil
}

func (m *mockAlertChecker) GetAlerts(_ context.Context, _ uuid.UUID) ([]domain.BudgetAlert, error) {
	return m.alerts, nil
}

func TestBillingUsage_NoSubscription(t *testing.T) {
	t.Parallel()
	handler, _, _ := newTestBillingHandler()
	handler.SetUsageQuerier(&mockUsageQuerier{})

	orgID := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/billing/usage", nil)
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	rec := httptest.NewRecorder()

	handler.HandleGetUsage(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestBillingUsage_WithSubscription(t *testing.T) {
	t.Parallel()
	handler, store, _ := newTestBillingHandler()

	now := time.Now().UTC()
	orgID := uuid.New()
	planID := store.plans[1].ID // Pro plan

	store.subs = map[uuid.UUID]*domain.Subscription{
		orgID: {
			ID:                 uuid.New(),
			OrganizationID:     orgID,
			PlanID:             planID,
			Status:             "active",
			CurrentPeriodStart: now.AddDate(0, 0, -15),
			CurrentPeriodEnd:   now.AddDate(0, 0, 15),
		},
	}

	daily := []billing.DailyUsage{
		{Date: now.AddDate(0, 0, -1), Requests: 100, Errors: 5},
	}
	handler.SetUsageQuerier(&mockUsageQuerier{usage: 300000, daily: daily})

	req := httptest.NewRequest(http.MethodGet, "/api/v1/billing/usage", nil)
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	rec := httptest.NewRecorder()

	handler.HandleGetUsage(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp billing.UsageResponse
	err := json.Unmarshal(rec.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Equal(t, int64(300000), resp.CurrentUsage)
	assert.Equal(t, int64(500000), resp.PlanLimit)
	assert.Len(t, resp.DailyBreakdown, 1)
	require.NotNil(t, resp.Forecast)
	assert.True(t, resp.Forecast.DailyRate > 0)
}

func TestBillingAlerts_NoSubscription(t *testing.T) {
	t.Parallel()
	handler, _, _ := newTestBillingHandler()
	handler.SetAlertChecker(&mockAlertChecker{})

	orgID := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/billing/alerts", nil)
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	rec := httptest.NewRecorder()

	handler.HandleGetAlerts(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestBillingAlerts_WithAlerts(t *testing.T) {
	t.Parallel()
	handler, _, _ := newTestBillingHandler()

	now := time.Now().UTC()
	alerts := []domain.BudgetAlert{
		{ID: uuid.New(), Threshold: 80, NotifiedAt: &now, PeriodStart: now.AddDate(0, 0, -15)},
		{ID: uuid.New(), Threshold: 90, NotifiedAt: &now, PeriodStart: now.AddDate(0, 0, -15)},
	}
	handler.SetAlertChecker(&mockAlertChecker{alerts: alerts})

	orgID := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/billing/alerts", nil)
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	rec := httptest.NewRecorder()

	handler.HandleGetAlerts(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var resp []billing.AlertResponse
	err := json.Unmarshal(rec.Body.Bytes(), &resp)
	require.NoError(t, err)
	assert.Len(t, resp, 2)
	assert.Equal(t, 80, resp[0].Threshold)
	assert.Equal(t, 90, resp[1].Threshold)
}

func TestBillingUsage_NoQuerier(t *testing.T) {
	t.Parallel()
	handler, _, _ := newTestBillingHandler()
	// Do NOT set usage querier — should return 503.

	orgID := uuid.New()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/billing/usage", nil)
	req = req.WithContext(config.ContextWithOrg(req.Context(), orgID))
	rec := httptest.NewRecorder()

	handler.HandleGetUsage(rec, req)

	assert.Equal(t, http.StatusServiceUnavailable, rec.Code)
}
