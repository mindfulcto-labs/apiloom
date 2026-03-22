package controlplane

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/marketplace"
)

func TestRevenueHandler_GetRevenueSummary(t *testing.T) {
	t.Parallel()

	partnerID := uuid.New()
	h := NewRevenueHandler(&stubRevenueService{
		summary: &marketplace.RevenueSummary{
			PartnerID:        partnerID,
			LifetimeEarnings: 50_000_00,
			CurrentPeriod:    5_000_00,
			ShareRate:        100,
			TierStatus:       "introductory",
			ThresholdRemaining: 50_000_00,
		},
	})

	r := chi.NewRouter()
	r.Get("/api/v1/partners/{id}/revenue", h.getRevenueSummary)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/partners/"+partnerID.String()+"/revenue", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	var resp marketplace.RevenueSummary
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if resp.LifetimeEarnings != 50_000_00 {
		t.Errorf("lifetime earnings = %d, want %d", resp.LifetimeEarnings, 50_000_00)
	}
}

func TestRevenueHandler_ListTransactions(t *testing.T) {
	t.Parallel()

	partnerID := uuid.New()
	h := NewRevenueHandler(&stubRevenueService{
		transactions: []marketplace.RevenueTransaction{
			{PartnerID: partnerID, GrossAmount: 1000, PartnerShare: 1000},
		},
	})

	r := chi.NewRouter()
	r.Get("/api/v1/partners/{id}/revenue/transactions", h.listTransactions)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/partners/"+partnerID.String()+"/revenue/transactions", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	var resp struct {
		Data []marketplace.RevenueTransaction `json:"data"`
	}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if len(resp.Data) != 1 {
		t.Errorf("transactions count = %d, want 1", len(resp.Data))
	}
}

func TestRevenueHandler_ListPayouts(t *testing.T) {
	t.Parallel()

	partnerID := uuid.New()
	h := NewRevenueHandler(&stubRevenueService{
		payouts: []marketplace.Payout{
			{PartnerID: partnerID, Amount: 5000, Status: marketplace.PayoutStatusCompleted},
		},
	})

	r := chi.NewRouter()
	r.Get("/api/v1/partners/{id}/payouts", h.listPayouts)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/partners/"+partnerID.String()+"/payouts", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d; body: %s", w.Code, http.StatusOK, w.Body.String())
	}

	var resp struct {
		Data []marketplace.Payout `json:"data"`
	}
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if len(resp.Data) != 1 {
		t.Errorf("payouts count = %d, want 1", len(resp.Data))
	}
}

// stubRevenueService implements RevenueService for handler testing.
type stubRevenueService struct {
	summary      *marketplace.RevenueSummary
	transactions []marketplace.RevenueTransaction
	payouts      []marketplace.Payout
	payoutResult *marketplace.Payout
	err          error
}

func (s *stubRevenueService) GetRevenueSummary(_ context.Context, _ uuid.UUID) (*marketplace.RevenueSummary, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.summary, nil
}

func (s *stubRevenueService) ListTransactions(_ context.Context, _ uuid.UUID, _, _ int) ([]marketplace.RevenueTransaction, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.transactions, nil
}

func (s *stubRevenueService) CreatePayout(_ context.Context, _ uuid.UUID, _ int64) (*marketplace.Payout, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.payoutResult, nil
}

func (s *stubRevenueService) ListPayouts(_ context.Context, _ uuid.UUID, _, _ int) ([]marketplace.Payout, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.payouts, nil
}
