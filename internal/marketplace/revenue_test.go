package marketplace

import (
	"context"
	"testing"

	"github.com/google/uuid"
)

func TestCalculateShare_UnderThreshold(t *testing.T) {
	t.Parallel()

	partnerID := uuid.New()
	calc := NewRevenueCalculator(&stubRevenueStore{
		lifetimeEarnings: 50_000_00, // $50K in cents
	})

	share, err := calc.CalculateShare(context.Background(), partnerID, 10_000_00) // $10K
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if share.PartnerShare != 10_000_00 {
		t.Errorf("partner share = %d, want %d", share.PartnerShare, 10_000_00)
	}
	if share.PlatformShare != 0 {
		t.Errorf("platform share = %d, want %d", share.PlatformShare, 0)
	}
	if share.TierApplied != "introductory" {
		t.Errorf("tier = %q, want %q", share.TierApplied, "introductory")
	}
}

func TestCalculateShare_OverThreshold(t *testing.T) {
	t.Parallel()

	partnerID := uuid.New()
	calc := NewRevenueCalculator(&stubRevenueStore{
		lifetimeEarnings: 200_000_00, // $200K — well over $100K threshold
	})

	share, err := calc.CalculateShare(context.Background(), partnerID, 10_000_00) // $10K
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// 85% of $10K = $8,500
	if share.PartnerShare != 8_500_00 {
		t.Errorf("partner share = %d, want %d", share.PartnerShare, 8_500_00)
	}
	// 15% of $10K = $1,500
	if share.PlatformShare != 1_500_00 {
		t.Errorf("platform share = %d, want %d", share.PlatformShare, 1_500_00)
	}
	if share.TierApplied != "standard" {
		t.Errorf("tier = %q, want %q", share.TierApplied, "standard")
	}
}

func TestCalculateShare_MixedTier(t *testing.T) {
	t.Parallel()

	partnerID := uuid.New()
	calc := NewRevenueCalculator(&stubRevenueStore{
		lifetimeEarnings: 90_000_00, // $90K — $10K under threshold
	})

	share, err := calc.CalculateShare(context.Background(), partnerID, 20_000_00) // $20K
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// First $10K at 100% (fills to $100K threshold) = $10,000 partner, $0 platform
	// Next $10K at 85/15 = $8,500 partner, $1,500 platform
	// Total: partner = $18,500, platform = $1,500
	if share.PartnerShare != 18_500_00 {
		t.Errorf("partner share = %d, want %d", share.PartnerShare, 18_500_00)
	}
	if share.PlatformShare != 1_500_00 {
		t.Errorf("platform share = %d, want %d", share.PlatformShare, 1_500_00)
	}
	if share.TierApplied != "mixed" {
		t.Errorf("tier = %q, want %q", share.TierApplied, "mixed")
	}
	if share.LifetimeEarnings != 90_000_00 {
		t.Errorf("lifetime = %d, want %d", share.LifetimeEarnings, 90_000_00)
	}
}

func TestCalculateShare_ExactlyAtThreshold(t *testing.T) {
	t.Parallel()

	partnerID := uuid.New()
	calc := NewRevenueCalculator(&stubRevenueStore{
		lifetimeEarnings: 100_000_00, // Exactly at $100K
	})

	share, err := calc.CalculateShare(context.Background(), partnerID, 5_000_00) // $5K
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// All at 85/15
	if share.PartnerShare != 4_250_00 {
		t.Errorf("partner share = %d, want %d", share.PartnerShare, 4_250_00)
	}
	if share.PlatformShare != 750_00 {
		t.Errorf("platform share = %d, want %d", share.PlatformShare, 750_00)
	}
	if share.TierApplied != "standard" {
		t.Errorf("tier = %q, want %q", share.TierApplied, "standard")
	}
}

func TestCalculateShare_ZeroAmount(t *testing.T) {
	t.Parallel()

	partnerID := uuid.New()
	calc := NewRevenueCalculator(&stubRevenueStore{lifetimeEarnings: 0})

	_, err := calc.CalculateShare(context.Background(), partnerID, 0)
	if err == nil {
		t.Fatal("expected error for zero amount")
	}
}

func TestCalculateShare_NegativeAmount(t *testing.T) {
	t.Parallel()

	partnerID := uuid.New()
	calc := NewRevenueCalculator(&stubRevenueStore{lifetimeEarnings: 0})

	_, err := calc.CalculateShare(context.Background(), partnerID, -100)
	if err == nil {
		t.Fatal("expected error for negative amount")
	}
}

// stubRevenueStore implements RevenueStore for testing.
type stubRevenueStore struct {
	lifetimeEarnings int64
}

func (s *stubRevenueStore) GetLifetimeEarnings(_ context.Context, _ uuid.UUID) (int64, error) {
	return s.lifetimeEarnings, nil
}
