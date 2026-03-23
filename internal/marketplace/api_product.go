package marketplace

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// APIProductStatus represents the lifecycle status of an API product in the marketplace.
type APIProductStatus string

const (
	APIProductStatusPendingReview APIProductStatus = "pending_review"
	APIProductStatusApproved      APIProductStatus = "approved"
	APIProductStatusRejected      APIProductStatus = "rejected"
	APIProductStatusDeprecated    APIProductStatus = "deprecated"
)

// APIProduct represents a partner-submitted API product in the marketplace.
// When approved, a proxy route is auto-created in the gateway to forward
// consumer traffic to the partner's backend URL.
type APIProduct struct {
	ID              uuid.UUID        `json:"id"`
	PartnerID       uuid.UUID        `json:"partner_id"`
	Name            string           `json:"name"`
	Description     string           `json:"description"`
	SpecYAML        string           `json:"spec_yaml,omitempty"`
	PriceMonthlyUSD int              `json:"price_monthly_usd"`
	SLAUptimePct    float64          `json:"sla_uptime_pct"`
	CategoryTags    []string         `json:"category_tags,omitempty"`
	BackendURL      string           `json:"backend_url"`
	Status          APIProductStatus `json:"status"`
	PublishedAt     *time.Time       `json:"published_at,omitempty"`
	CreatedAt       time.Time        `json:"created_at"`
}

// ProxyRouteSpec describes the gateway route to create when a product is approved.
type ProxyRouteSpec struct {
	// PartnerProductID links the route back to this API product for billing attribution.
	PartnerProductID uuid.UUID
	// ProductName is used to construct the route name.
	ProductName string
	// BackendURL is the partner's upstream service URL.
	BackendURL string
}

// RouteCreator abstracts gateway route creation for testability.
type RouteCreator interface {
	CreateRoute(spec ProxyRouteSpec) error
}

// PartnerAnalytics aggregates partner-level metrics derived from subscriptions
// and metering events.
type PartnerAnalytics struct {
	PartnerID       uuid.UUID `json:"partner_id"`
	TotalViews      int       `json:"total_views"`
	SubscriberCount int       `json:"subscriber_count"`
	RevenueUSD      float64   `json:"revenue_usd"`
}

// PartnerAccount represents a marketplace partner (API provider).
// This is distinct from the existing Partner type: it uses the
// partner_accounts table and is designed for the API product workflow.
type PartnerAccount struct {
	ID              uuid.UUID `json:"id"`
	CompanyName     string    `json:"company_name"`
	ContactEmail    string    `json:"contact_email"`
	Tier            string    `json:"tier"`
	StripeConnectID string    `json:"stripe_connect_id,omitempty"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
}

// NewAPIProduct validates inputs and returns a new APIProduct with status=pending_review.
func NewAPIProduct(
	partnerID uuid.UUID,
	name, description, specYAML string,
	priceMonthlyUSD int,
	slaUptimePct float64,
	categoryTags []string,
	backendURL string,
) (*APIProduct, error) {
	if name == "" {
		return nil, fmt.Errorf("creating api product: %w: name is required", ErrValidation)
	}
	if backendURL == "" {
		return nil, fmt.Errorf("creating api product: %w: backend_url is required", ErrValidation)
	}
	if slaUptimePct <= 0 {
		slaUptimePct = 99.9
	}

	now := time.Now().UTC()
	return &APIProduct{
		ID:              uuid.New(),
		PartnerID:       partnerID,
		Name:            name,
		Description:     description,
		SpecYAML:        specYAML,
		PriceMonthlyUSD: priceMonthlyUSD,
		SLAUptimePct:    slaUptimePct,
		CategoryTags:    categoryTags,
		BackendURL:      backendURL,
		Status:          APIProductStatusPendingReview,
		CreatedAt:       now,
	}, nil
}

// Approve transitions the product to approved status, sets published_at to now,
// and invokes RouteCreator to create a proxy route for consumer traffic.
// The update is atomic at the domain level; the caller's PartnerStore wraps
// this in a transaction together with the DB update.
func (p *APIProduct) Approve(creator RouteCreator) error {
	if p.Status != APIProductStatusPendingReview {
		return fmt.Errorf("approving api product: %w: can only approve pending_review products (current: %s)",
			ErrInvalidTransition, p.Status)
	}

	now := time.Now().UTC()
	p.Status = APIProductStatusApproved
	p.PublishedAt = &now

	spec := ProxyRouteSpec{
		PartnerProductID: p.ID,
		ProductName:      p.Name,
		BackendURL:       p.BackendURL,
	}
	if err := creator.CreateRoute(spec); err != nil {
		return fmt.Errorf("creating proxy route for product %s: %w", p.ID, err)
	}
	return nil
}
