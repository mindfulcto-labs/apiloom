package marketplace

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// PayoutStatus represents the lifecycle of a payout.
type PayoutStatus string

const (
	PayoutStatusPending   PayoutStatus = "pending"
	PayoutStatusCompleted PayoutStatus = "completed"
	PayoutStatusFailed    PayoutStatus = "failed"
)

// Payout records a payment to a partner via Stripe Connect.
type Payout struct {
	ID               uuid.UUID    `json:"id"`
	PartnerID        uuid.UUID    `json:"partner_id"`
	Amount           int64        `json:"amount"`
	StripeTransferID string       `json:"stripe_transfer_id"`
	Status           PayoutStatus `json:"status"`
	CreatedAt        time.Time    `json:"created_at"`
}

// StripeTransferClient abstracts Stripe Connect transfer creation.
type StripeTransferClient interface {
	CreateTransfer(ctx context.Context, amount int64, destination string, description string) (string, error)
}

// PayoutStore provides persistence for payout and Stripe Connect data.
type PayoutStore interface {
	GetStripeConnectAccount(ctx context.Context, partnerID uuid.UUID) (string, error)
	SaveStripeConnectAccount(ctx context.Context, partnerID uuid.UUID, accountID string) error
	SavePayout(ctx context.Context, p *Payout) error
}

// PayoutService manages partner payouts via Stripe Connect.
type PayoutService struct {
	stripe StripeTransferClient
	store  PayoutStore
}

// NewPayoutService creates a PayoutService with the given dependencies.
func NewPayoutService(stripe StripeTransferClient, store PayoutStore) *PayoutService {
	return &PayoutService{stripe: stripe, store: store}
}

// CreatePayout initiates a Stripe Connect transfer to the partner.
func (s *PayoutService) CreatePayout(ctx context.Context, partnerID uuid.UUID, amount int64) (*Payout, error) {
	if amount <= 0 {
		return nil, fmt.Errorf("creating payout: %w: amount must be positive", ErrValidation)
	}

	acctID, err := s.store.GetStripeConnectAccount(ctx, partnerID)
	if err != nil {
		return nil, fmt.Errorf("creating payout: %w", err)
	}
	if acctID == "" {
		return nil, fmt.Errorf("creating payout: %w: partner has no Stripe Connect account", ErrValidation)
	}

	payout := &Payout{
		ID:        uuid.New(),
		PartnerID: partnerID,
		Amount:    amount,
		Status:    PayoutStatusPending,
		CreatedAt: time.Now().UTC(),
	}

	transferID, err := s.stripe.CreateTransfer(ctx, amount, acctID, fmt.Sprintf("Partner payout %s", partnerID))
	if err != nil {
		payout.Status = PayoutStatusFailed
		_ = s.store.SavePayout(ctx, payout)
		return payout, nil
	}

	payout.StripeTransferID = transferID
	payout.Status = PayoutStatusCompleted

	if err := s.store.SavePayout(ctx, payout); err != nil {
		return nil, fmt.Errorf("creating payout: saving: %w", err)
	}

	return payout, nil
}

// ConnectPartner links a partner to their Stripe Connect account.
func (s *PayoutService) ConnectPartner(ctx context.Context, partnerID uuid.UUID, stripeAccountID string) error {
	if stripeAccountID == "" {
		return fmt.Errorf("connecting partner: %w: stripe account ID is required", ErrValidation)
	}
	return s.store.SaveStripeConnectAccount(ctx, partnerID, stripeAccountID)
}
