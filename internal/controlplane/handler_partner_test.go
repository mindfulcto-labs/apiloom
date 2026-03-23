package controlplane

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/marketplace"
)

// --- Mock PartnerProductStore ---

type mockPartnerProductStore struct {
	createPartnerAccountFn func(ctx context.Context, a marketplace.PartnerAccount) error
	getPartnerAccountFn    func(ctx context.Context, id uuid.UUID) (marketplace.PartnerAccount, error)
	submitProductFn        func(ctx context.Context, p marketplace.APIProduct) (marketplace.APIProduct, error)
	approveProductFn       func(ctx context.Context, productID, approverID uuid.UUID) error
	getPartnerAnalyticsFn  func(ctx context.Context, partnerID uuid.UUID) (marketplace.PartnerAnalytics, error)
}

func (m *mockPartnerProductStore) CreatePartnerAccount(ctx context.Context, a marketplace.PartnerAccount) error {
	if m.createPartnerAccountFn != nil {
		return m.createPartnerAccountFn(ctx, a)
	}
	return nil
}

func (m *mockPartnerProductStore) GetPartnerAccount(ctx context.Context, id uuid.UUID) (marketplace.PartnerAccount, error) {
	if m.getPartnerAccountFn != nil {
		return m.getPartnerAccountFn(ctx, id)
	}
	return marketplace.PartnerAccount{}, marketplace.ErrNotFound
}

func (m *mockPartnerProductStore) SubmitProduct(ctx context.Context, p marketplace.APIProduct) (marketplace.APIProduct, error) {
	if m.submitProductFn != nil {
		return m.submitProductFn(ctx, p)
	}
	p.ID = uuid.New()
	p.Status = marketplace.APIProductStatusPendingReview
	return p, nil
}

func (m *mockPartnerProductStore) ApproveProduct(ctx context.Context, productID, approverID uuid.UUID) error {
	if m.approveProductFn != nil {
		return m.approveProductFn(ctx, productID, approverID)
	}
	return nil
}

func (m *mockPartnerProductStore) GetPartnerAnalytics(ctx context.Context, partnerID uuid.UUID) (marketplace.PartnerAnalytics, error) {
	if m.getPartnerAnalyticsFn != nil {
		return m.getPartnerAnalyticsFn(ctx, partnerID)
	}
	return marketplace.PartnerAnalytics{PartnerID: partnerID}, nil
}

// --- Test router helper ---

func newPartnerProductTestRouter(store PartnerProductStore) *chi.Mux {
	h := NewPartnerProductHandler(store)
	r := chi.NewRouter()
	r.Post("/partner/register", h.handlePartnerRegister)
	r.Group(func(r chi.Router) {
		r.Get("/partner/me", h.handlePartnerMe)
		r.Post("/partner/products", h.handlePartnerProductSubmit)
		r.Get("/partner/products", h.handlePartnerProductList)
		r.Get("/partner/analytics", h.handlePartnerAnalytics)
	})
	r.Post("/partner/products/{id}/approve", h.handlePartnerProductApprove)
	return r
}

// --- TestPartnerRegister ---

func TestPartnerRegister(t *testing.T) {
	store := &mockPartnerProductStore{}
	router := newPartnerProductTestRouter(store)

	body := `{"company_name":"Acme Corp","contact_email":"partner@acme.com","website":"https://acme.com"}`
	req := httptest.NewRequest(http.MethodPost, "/partner/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code, "register must return 201")
	var resp map[string]any
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.NotEmpty(t, resp["partner_id"], "response must include partner_id")
	assert.Equal(t, "pending", resp["status"], "new partner must have status=pending")
}

func TestPartnerRegister_MissingCompanyName(t *testing.T) {
	store := &mockPartnerProductStore{}
	router := newPartnerProductTestRouter(store)

	body := `{"company_name":"","contact_email":"a@b.com","website":"https://x.com"}`
	req := httptest.NewRequest(http.MethodPost, "/partner/register", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// --- TestPartnerProductSubmit ---

func TestPartnerProductSubmit(t *testing.T) {
	partnerID := uuid.New()
	store := &mockPartnerProductStore{
		submitProductFn: func(_ context.Context, p marketplace.APIProduct) (marketplace.APIProduct, error) {
			p.ID = uuid.New()
			p.Status = marketplace.APIProductStatusPendingReview
			return p, nil
		},
	}
	router := newPartnerProductTestRouter(store)

	body, _ := json.Marshal(map[string]any{
		"partner_id":        partnerID.String(),
		"name":              "Weather API",
		"description":       "Real-time weather",
		"spec_yaml":         "openapi: 3.0.0",
		"price_monthly_usd": 999,
		"backend_url":       "https://api.acme.com/weather",
		"category_tags":     []string{"weather"},
	})
	req := httptest.NewRequest(http.MethodPost, "/partner/products", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code, "submit product must return 201")
	var resp map[string]any
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.NotEmpty(t, resp["product_id"], "response must include product_id")
	assert.Equal(t, string(marketplace.APIProductStatusPendingReview), resp["status"],
		"submitted product must have status=pending_review")
}

func TestPartnerProductSubmit_MissingName(t *testing.T) {
	store := &mockPartnerProductStore{}
	router := newPartnerProductTestRouter(store)

	body := `{"partner_id":"` + uuid.New().String() + `","name":"","backend_url":"https://api.com"}`
	req := httptest.NewRequest(http.MethodPost, "/partner/products", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// --- TestPartnerProductApprove ---

func TestPartnerProductApprove(t *testing.T) {
	productID := uuid.New()
	approved := false
	store := &mockPartnerProductStore{
		approveProductFn: func(_ context.Context, pid, _ uuid.UUID) error {
			if pid == productID {
				approved = true
			}
			return nil
		},
	}
	router := newPartnerProductTestRouter(store)

	req := httptest.NewRequest(http.MethodPost, "/partner/products/"+productID.String()+"/approve", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNoContent, w.Code, "approve must return 204")
	assert.True(t, approved, "ApproveProduct must be called with the correct product ID")
}

func TestPartnerProductApprove_NotFound(t *testing.T) {
	store := &mockPartnerProductStore{
		approveProductFn: func(_ context.Context, pid, _ uuid.UUID) error {
			return marketplace.ErrNotFound
		},
	}
	router := newPartnerProductTestRouter(store)

	req := httptest.NewRequest(http.MethodPost, "/partner/products/"+uuid.New().String()+"/approve", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

// --- Analytics ---

func TestPartnerAnalytics(t *testing.T) {
	partnerID := uuid.New()
	store := &mockPartnerProductStore{
		getPartnerAnalyticsFn: func(_ context.Context, pid uuid.UUID) (marketplace.PartnerAnalytics, error) {
			return marketplace.PartnerAnalytics{
				PartnerID:       partnerID,
				TotalViews:      42,
				SubscriberCount: 7,
				RevenueUSD:      1234.56,
			}, nil
		},
	}
	router := newPartnerProductTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/partner/analytics?partner_id="+partnerID.String(), nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp marketplace.PartnerAnalytics
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, 7, resp.SubscriberCount)
}
