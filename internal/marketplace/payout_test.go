package marketplace

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"
)

func TestCreatePayout_Success(t *testing.T) {
	t.Parallel()

	partnerID := uuid.New()
	stripeAcct := "acct_test_123"
	svc := NewPayoutService(&stubPayoutStripe{transferID: "tr_abc123"}, &stubPayoutStore{
		stripeAccount: stripeAcct,
	})

	payout, err := svc.CreatePayout(context.Background(), partnerID, 5_000_00)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if payout.Amount != 5_000_00 {
		t.Errorf("amount = %d, want %d", payout.Amount, 5_000_00)
	}
	if payout.StripeTransferID != "tr_abc123" {
		t.Errorf("transfer ID = %q, want %q", payout.StripeTransferID, "tr_abc123")
	}
	if payout.Status != PayoutStatusCompleted {
		t.Errorf("status = %q, want %q", payout.Status, PayoutStatusCompleted)
	}
	if payout.PartnerID != partnerID {
		t.Errorf("partner ID mismatch")
	}
}

func TestCreatePayout_NoStripeAccount(t *testing.T) {
	t.Parallel()

	partnerID := uuid.New()
	svc := NewPayoutService(&stubPayoutStripe{}, &stubPayoutStore{
		stripeAccount: "",
	})

	_, err := svc.CreatePayout(context.Background(), partnerID, 5_000_00)
	if err == nil {
		t.Fatal("expected error for missing Stripe account")
	}
}

func TestCreatePayout_ZeroAmount(t *testing.T) {
	t.Parallel()

	partnerID := uuid.New()
	svc := NewPayoutService(&stubPayoutStripe{}, &stubPayoutStore{
		stripeAccount: "acct_test",
	})

	_, err := svc.CreatePayout(context.Background(), partnerID, 0)
	if err == nil {
		t.Fatal("expected error for zero amount")
	}
}

func TestCreatePayout_StripeFails(t *testing.T) {
	t.Parallel()

	partnerID := uuid.New()
	svc := NewPayoutService(&stubPayoutStripe{err: fmt.Errorf("stripe error")}, &stubPayoutStore{
		stripeAccount: "acct_test",
	})

	payout, err := svc.CreatePayout(context.Background(), partnerID, 5_000_00)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if payout.Status != PayoutStatusFailed {
		t.Errorf("status = %q, want %q", payout.Status, PayoutStatusFailed)
	}
}

func TestConnectPartner(t *testing.T) {
	t.Parallel()

	partnerID := uuid.New()
	store := &stubPayoutStore{}
	svc := NewPayoutService(&stubPayoutStripe{}, store)

	err := svc.ConnectPartner(context.Background(), partnerID, "acct_new_123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if store.savedAccount != "acct_new_123" {
		t.Errorf("saved account = %q, want %q", store.savedAccount, "acct_new_123")
	}
}

// stubPayoutStripe implements StripeTransferClient for testing.
type stubPayoutStripe struct {
	transferID string
	err        error
}

func (s *stubPayoutStripe) CreateTransfer(_ context.Context, amount int64, _ string, _ string) (string, error) {
	if s.err != nil {
		return "", s.err
	}
	return s.transferID, nil
}

// stubPayoutStore implements PayoutStore for testing.
type stubPayoutStore struct {
	stripeAccount string
	savedAccount  string
}

func (s *stubPayoutStore) GetStripeConnectAccount(_ context.Context, _ uuid.UUID) (string, error) {
	return s.stripeAccount, nil
}

func (s *stubPayoutStore) SaveStripeConnectAccount(_ context.Context, _ uuid.UUID, acctID string) error {
	s.savedAccount = acctID
	return nil
}

func (s *stubPayoutStore) SavePayout(_ context.Context, _ *Payout) error {
	return nil
}
