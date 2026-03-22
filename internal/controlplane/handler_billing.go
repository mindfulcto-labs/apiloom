package controlplane

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	stripe "github.com/stripe/stripe-go/v82"

	"github.com/flexgateway/flexgateway/internal/billing"
	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
)

// maxWebhookBodyBytes limits the size of Stripe webhook payloads.
const maxWebhookBodyBytes = 65536

// BillingPlanStore defines the interface for plan and subscription persistence.
type BillingPlanStore interface {
	ListPlans(ctx context.Context) ([]domain.SubscriptionPlan, error)
	GetPlan(ctx context.Context, id uuid.UUID) (*domain.SubscriptionPlan, error)
	GetPlanBySlug(ctx context.Context, slug string) (*domain.SubscriptionPlan, error)
	GetOrgSubscription(ctx context.Context, orgID uuid.UUID) (*domain.Subscription, error)
	UpsertSubscription(ctx context.Context, sub *domain.Subscription) error
	UpdateSubscriptionStatus(ctx context.Context, stripeSubID, status string) error
}

// BillingStripeClient defines the interface for Stripe API interactions.
type BillingStripeClient interface {
	CreateCheckoutSession(ctx context.Context, orgID uuid.UUID, planSlug, successURL, cancelURL string) (string, error)
	ConstructWebhookEvent(payload []byte, sigHeader string) (stripe.Event, error)
	CreatePortalSession(ctx context.Context, customerID, returnURL string) (string, error)
	HandleCheckoutCompleted(event stripe.Event) (uuid.UUID, string, string, error)
	HandleSubscriptionUpdated(event stripe.Event) (string, string, error)
}

// BillingUsageQuerier defines the interface for usage data queries.
type BillingUsageQuerier interface {
	CurrentPeriodUsage(ctx context.Context, orgID uuid.UUID, periodStart time.Time) (int64, error)
	DailyBreakdown(ctx context.Context, orgID uuid.UUID, days int) ([]billing.DailyUsage, error)
}

// BillingAlertChecker defines the interface for budget alert operations.
type BillingAlertChecker interface {
	Check(ctx context.Context, orgID uuid.UUID) ([]domain.BudgetAlert, error)
	GetAlerts(ctx context.Context, orgID uuid.UUID) ([]domain.BudgetAlert, error)
}

// BillingHandler handles billing REST API endpoints.
type BillingHandler struct {
	planStore    BillingPlanStore
	stripeClient BillingStripeClient
	usageQuerier BillingUsageQuerier
	alertChecker BillingAlertChecker
}

// NewBillingHandler creates a BillingHandler with the given dependencies.
func NewBillingHandler(planStore BillingPlanStore, stripeClient BillingStripeClient) *BillingHandler {
	return &BillingHandler{
		planStore:    planStore,
		stripeClient: stripeClient,
	}
}

// SetUsageQuerier sets the usage querier dependency.
func (h *BillingHandler) SetUsageQuerier(q BillingUsageQuerier) {
	h.usageQuerier = q
}

// SetAlertChecker sets the alert checker dependency.
func (h *BillingHandler) SetAlertChecker(c BillingAlertChecker) {
	h.alertChecker = c
}

// Routes registers billing endpoints on the given chi router. The webhook
// endpoint is registered without org context middleware since Stripe calls it
// directly.
func (h *BillingHandler) Routes(r chi.Router) {
	r.Get("/plans", h.HandleListPlans)

	// Authenticated endpoints (require org context).
	r.Get("/subscription", h.HandleGetSubscription)
	r.Post("/subscribe", h.HandleSubscribe)
	r.Get("/portal", h.HandleGetPortal)
	r.Get("/usage", h.HandleGetUsage)
	r.Get("/alerts", h.HandleGetAlerts)
}

// WebhookRoutes registers the Stripe webhook endpoint. This MUST be mounted
// outside the org context middleware group.
func (h *BillingHandler) WebhookRoutes(r chi.Router) {
	r.Post("/billing/webhooks/stripe", h.HandleStripeWebhook)
}

// subscribeRequest is the JSON body for POST /subscribe.
type subscribeRequest struct {
	PlanSlug   string `json:"plan_slug"`
	SuccessURL string `json:"success_url"`
	CancelURL  string `json:"cancel_url"`
}

// planResponse represents a plan in the API response with price in dollars.
type planResponse struct {
	ID           uuid.UUID       `json:"id"`
	Name         string          `json:"name"`
	Slug         string          `json:"slug"`
	Tier         domain.PlanTier `json:"tier"`
	PriceMonthly float64         `json:"price_monthly"`
	RequestLimit int64           `json:"request_limit"`
	RateLimitRPS int             `json:"rate_limit_rps"`
	Features     json.RawMessage `json:"features,omitempty"`
}

// HandleListPlans returns all active subscription plans. Public endpoint.
func (h *BillingHandler) HandleListPlans(w http.ResponseWriter, r *http.Request) {
	plans, err := h.planStore.ListPlans(r.Context())
	if err != nil {
		http.Error(w, `{"error":"failed to list plans"}`, http.StatusInternalServerError)
		return
	}

	resp := make([]planResponse, 0, len(plans))
	for _, p := range plans {
		resp = append(resp, planResponse{
			ID:           p.ID,
			Name:         p.Name,
			Slug:         p.Slug,
			Tier:         p.Tier,
			PriceMonthly: float64(p.PriceMonthly) / 100.0,
			RequestLimit: p.RequestLimit,
			RateLimitRPS: p.RateLimitRPS,
			Features:     p.Features,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// HandleGetSubscription returns the org's current subscription or 404.
func (h *BillingHandler) HandleGetSubscription(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		http.Error(w, `{"error":"organization context required"}`, http.StatusBadRequest)
		return
	}

	sub, err := h.planStore.GetOrgSubscription(r.Context(), orgID)
	if err != nil {
		http.Error(w, `{"error":"failed to get subscription"}`, http.StatusInternalServerError)
		return
	}
	if sub == nil {
		http.Error(w, `{"error":"no active subscription"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sub)
}

// HandleSubscribe initiates a subscription. For community plans it creates the
// subscription directly. For paid plans it returns a Stripe Checkout URL.
func (h *BillingHandler) HandleSubscribe(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		http.Error(w, `{"error":"organization context required"}`, http.StatusBadRequest)
		return
	}

	var req subscribeRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req); err != nil {
		http.Error(w, `{"error":"invalid request body"}`, http.StatusBadRequest)
		return
	}

	if req.PlanSlug == "" {
		http.Error(w, `{"error":"plan_slug is required"}`, http.StatusBadRequest)
		return
	}

	// Enterprise requires contacting sales.
	if req.PlanSlug == "enterprise" {
		http.Error(w, `{"error":"enterprise plan requires contacting sales"}`, http.StatusBadRequest)
		return
	}

	// Validate plan exists.
	plan, err := h.planStore.GetPlanBySlug(r.Context(), req.PlanSlug)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"plan %q not found"}`, req.PlanSlug), http.StatusBadRequest)
		return
	}

	// Community plan: create subscription directly without Stripe.
	if plan.Tier == domain.PlanCommunity {
		sub := &domain.Subscription{
			ID:                 uuid.New(),
			OrganizationID:     orgID,
			PlanID:             plan.ID,
			Status:             "active",
			CurrentPeriodStart: time.Now().UTC(),
			CurrentPeriodEnd:   time.Now().UTC().AddDate(0, 1, 0),
		}
		if err := h.planStore.UpsertSubscription(r.Context(), sub); err != nil {
			http.Error(w, `{"error":"failed to create subscription"}`, http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "active"})
		return
	}

	// Paid plan: create Stripe Checkout session.
	checkoutURL, err := h.stripeClient.CreateCheckoutSession(
		r.Context(), orgID, req.PlanSlug, req.SuccessURL, req.CancelURL,
	)
	if err != nil {
		log.Printf("ERROR creating checkout session: %v", err)
		http.Error(w, `{"error":"failed to create checkout session"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"checkout_url": checkoutURL})
}

// HandleStripeWebhook processes Stripe webhook events. This endpoint must NOT
// be behind org context middleware.
func (h *BillingHandler) HandleStripeWebhook(w http.ResponseWriter, r *http.Request) {
	payload, err := io.ReadAll(io.LimitReader(r.Body, maxWebhookBodyBytes))
	if err != nil {
		http.Error(w, `{"error":"failed to read body"}`, http.StatusBadRequest)
		return
	}

	sigHeader := r.Header.Get("Stripe-Signature")
	event, err := h.stripeClient.ConstructWebhookEvent(payload, sigHeader)
	if err != nil {
		http.Error(w, `{"error":"invalid webhook signature"}`, http.StatusBadRequest)
		return
	}

	// Process event types. Always return 200 per Stripe best practice.
	switch event.Type {
	case "checkout.session.completed":
		orgID, customerID, subID, err := h.stripeClient.HandleCheckoutCompleted(event)
		if err != nil {
			log.Printf("ERROR handling checkout.session.completed: %v", err)
			break
		}
		sub := &domain.Subscription{
			ID:                   uuid.New(),
			OrganizationID:       orgID,
			StripeSubscriptionID: subID,
			StripeCustomerID:     customerID,
			Status:               "active",
			CurrentPeriodStart:   time.Now().UTC(),
			CurrentPeriodEnd:     time.Now().UTC().AddDate(0, 1, 0),
		}
		if err := h.planStore.UpsertSubscription(r.Context(), sub); err != nil {
			log.Printf("ERROR upserting subscription: %v", err)
		}

	case "customer.subscription.updated":
		subID, status, err := h.stripeClient.HandleSubscriptionUpdated(event)
		if err != nil {
			log.Printf("ERROR handling subscription updated: %v", err)
			break
		}
		if err := h.planStore.UpdateSubscriptionStatus(r.Context(), subID, status); err != nil {
			log.Printf("ERROR updating subscription status: %v", err)
		}

	case "customer.subscription.deleted":
		subID, _, err := h.stripeClient.HandleSubscriptionUpdated(event)
		if err != nil {
			log.Printf("ERROR handling subscription deleted: %v", err)
			break
		}
		if err := h.planStore.UpdateSubscriptionStatus(r.Context(), subID, "canceled"); err != nil {
			log.Printf("ERROR canceling subscription: %v", err)
		}

	case "invoice.payment_failed":
		subID, _, err := h.stripeClient.HandleSubscriptionUpdated(event)
		if err != nil {
			log.Printf("ERROR handling payment failed: %v", err)
			break
		}
		if err := h.planStore.UpdateSubscriptionStatus(r.Context(), subID, "past_due"); err != nil {
			log.Printf("ERROR setting past_due: %v", err)
		}
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"received":true}`))
}

// HandleGetPortal returns a Stripe Customer Portal URL for the org's
// subscription.
func (h *BillingHandler) HandleGetPortal(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		http.Error(w, `{"error":"organization context required"}`, http.StatusBadRequest)
		return
	}

	sub, err := h.planStore.GetOrgSubscription(r.Context(), orgID)
	if err != nil {
		http.Error(w, `{"error":"failed to get subscription"}`, http.StatusInternalServerError)
		return
	}
	if sub == nil || sub.StripeCustomerID == "" {
		http.Error(w, `{"error":"no Stripe customer found"}`, http.StatusNotFound)
		return
	}

	portalURL, err := h.stripeClient.CreatePortalSession(
		r.Context(), sub.StripeCustomerID, r.Header.Get("Referer"),
	)
	if err != nil {
		log.Printf("ERROR creating portal session: %v", err)
		http.Error(w, `{"error":"failed to create portal session"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"portal_url": portalURL})
}

// HandleGetUsage returns current period usage, daily breakdown, and cost
// forecast for the organization.
func (h *BillingHandler) HandleGetUsage(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		http.Error(w, `{"error":"organization context required"}`, http.StatusBadRequest)
		return
	}

	if h.usageQuerier == nil {
		http.Error(w, `{"error":"usage service not configured"}`, http.StatusServiceUnavailable)
		return
	}

	sub, err := h.planStore.GetOrgSubscription(r.Context(), orgID)
	if err != nil {
		http.Error(w, `{"error":"failed to get subscription"}`, http.StatusInternalServerError)
		return
	}
	if sub == nil {
		http.Error(w, `{"error":"no active subscription"}`, http.StatusNotFound)
		return
	}

	plan, err := h.planStore.GetPlan(r.Context(), sub.PlanID)
	if err != nil {
		http.Error(w, `{"error":"failed to get plan"}`, http.StatusInternalServerError)
		return
	}

	usage, err := h.usageQuerier.CurrentPeriodUsage(r.Context(), orgID, sub.CurrentPeriodStart)
	if err != nil {
		log.Printf("ERROR querying usage: %v", err)
		http.Error(w, `{"error":"failed to query usage"}`, http.StatusInternalServerError)
		return
	}

	daily, err := h.usageQuerier.DailyBreakdown(r.Context(), orgID, 30)
	if err != nil {
		log.Printf("ERROR querying daily breakdown: %v", err)
		http.Error(w, `{"error":"failed to query daily breakdown"}`, http.StatusInternalServerError)
		return
	}

	forecast := billing.CostForecast(sub.CurrentPeriodStart, sub.CurrentPeriodEnd, usage, plan.RequestLimit)

	resp := billing.UsageResponse{
		CurrentUsage:   usage,
		PlanLimit:      plan.RequestLimit,
		DailyBreakdown: daily,
		Forecast:       forecast,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// HandleGetAlerts returns active budget alerts for the organization's current
// billing period.
func (h *BillingHandler) HandleGetAlerts(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		http.Error(w, `{"error":"organization context required"}`, http.StatusBadRequest)
		return
	}

	if h.alertChecker == nil {
		http.Error(w, `{"error":"alerts service not configured"}`, http.StatusServiceUnavailable)
		return
	}

	alerts, err := h.alertChecker.GetAlerts(r.Context(), orgID)
	if err != nil {
		log.Printf("ERROR querying alerts: %v", err)
		http.Error(w, `{"error":"failed to query alerts"}`, http.StatusInternalServerError)
		return
	}

	resp := billing.ToAlertResponses(alerts)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
