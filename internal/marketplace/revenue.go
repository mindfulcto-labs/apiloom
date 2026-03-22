package marketplace

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Revenue sharing constants.
const (
	// IntroThresholdCents is $100,000 in cents — partners earn 100% below this.
	IntroThresholdCents int64 = 10_000_000

	// StandardPartnerRate is the partner share after introductory tier (85%).
	StandardPartnerRate = 85

	// StandardPlatformRate is the platform share after introductory tier (15%).
	StandardPlatformRate = 15
)

// RevenueStore provides lifetime earnings data for revenue calculations.
type RevenueStore interface {
	GetLifetimeEarnings(ctx context.Context, partnerID uuid.UUID) (int64, error)
}

// RevenueShare is the result of a revenue split calculation.
type RevenueShare struct {
	GrossAmount      int64  `json:"gross_amount"`
	PartnerShare     int64  `json:"partner_share"`
	PlatformShare    int64  `json:"platform_share"`
	LifetimeEarnings int64  `json:"lifetime_earnings"`
	TierApplied      string `json:"tier_applied"`
}

// RevenueSummary provides an overview of a partner's revenue.
type RevenueSummary struct {
	PartnerID          uuid.UUID `json:"partner_id"`
	LifetimeEarnings   int64     `json:"lifetime_earnings"`
	CurrentPeriod      int64     `json:"current_period"`
	ShareRate          int       `json:"share_rate"`
	TierStatus         string    `json:"tier_status"`
	ThresholdRemaining int64     `json:"threshold_remaining"`
}

// RevenueTransaction records a single revenue event.
type RevenueTransaction struct {
	ID            uuid.UUID `json:"id"`
	PartnerID     uuid.UUID `json:"partner_id"`
	GrossAmount   int64     `json:"gross_amount"`
	PartnerShare  int64     `json:"partner_share"`
	PlatformShare int64     `json:"platform_share"`
	TierApplied   string    `json:"tier_applied"`
	Description   string    `json:"description"`
	CreatedAt     time.Time `json:"created_at"`
}

// RevenueCalculator computes revenue shares using tiered pricing.
type RevenueCalculator struct {
	store RevenueStore
}

// NewRevenueCalculator creates a RevenueCalculator with the given store.
func NewRevenueCalculator(store RevenueStore) *RevenueCalculator {
	return &RevenueCalculator{store: store}
}

// CalculateShare computes the partner/platform split for a given gross amount.
// Tiered pricing: 100/0 for first $100K lifetime, then 85/15.
// Mixed calculation handles the boundary correctly.
func (c *RevenueCalculator) CalculateShare(ctx context.Context, partnerID uuid.UUID, grossAmount int64) (*RevenueShare, error) {
	if grossAmount <= 0 {
		return nil, fmt.Errorf("calculating share: %w: amount must be positive", ErrValidation)
	}

	lifetime, err := c.store.GetLifetimeEarnings(ctx, partnerID)
	if err != nil {
		return nil, fmt.Errorf("calculating share: %w", err)
	}

	share := &RevenueShare{
		GrossAmount:      grossAmount,
		LifetimeEarnings: lifetime,
	}

	remaining := IntroThresholdCents - lifetime
	if remaining < 0 {
		remaining = 0
	}

	switch {
	case remaining >= grossAmount:
		// Entirely under threshold: partner gets 100%.
		share.PartnerShare = grossAmount
		share.PlatformShare = 0
		share.TierApplied = "introductory"

	case remaining <= 0:
		// Entirely over threshold: 85/15 split.
		share.PartnerShare = grossAmount * StandardPartnerRate / 100
		share.PlatformShare = grossAmount - share.PartnerShare
		share.TierApplied = "standard"

	default:
		// Mixed: part at introductory, part at standard.
		introAmount := remaining
		standardAmount := grossAmount - remaining

		introPartner := introAmount // 100%
		standardPartner := standardAmount * StandardPartnerRate / 100
		standardPlatform := standardAmount - standardPartner

		share.PartnerShare = introPartner + standardPartner
		share.PlatformShare = standardPlatform
		share.TierApplied = "mixed"
	}

	return share, nil
}
