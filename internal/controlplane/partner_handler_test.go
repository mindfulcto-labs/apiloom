package controlplane

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/marketplace"
)

// --- Mock marketplace store ---

type mockMarketplaceStore struct {
	createPartnerFn       func(ctx context.Context, p *marketplace.Partner) error
	getPartnerFn          func(ctx context.Context, id uuid.UUID) (*marketplace.Partner, error)
	listPartnersFn        func(ctx context.Context, f marketplace.PartnerFilter) ([]marketplace.Partner, error)
	updatePartnerStatusFn func(ctx context.Context, id uuid.UUID, status marketplace.PartnerStatus) (*marketplace.Partner, error)
	createListingFn       func(ctx context.Context, l *marketplace.Listing) error
	getListingFn          func(ctx context.Context, id uuid.UUID) (*marketplace.Listing, error)
	listListingsFn        func(ctx context.Context, f marketplace.ListingFilter) ([]marketplace.Listing, error)
	updateListingFn       func(ctx context.Context, id uuid.UUID, title, desc, version, category string, pricing marketplace.PricingModel, price int64) (*marketplace.Listing, error)
	updateListingStatusFn func(ctx context.Context, id uuid.UUID, status marketplace.ListingStatus) (*marketplace.Listing, error)
	searchListingsFn      func(ctx context.Context, query, category string, limit, offset int) ([]marketplace.Listing, error)
}

func (m *mockMarketplaceStore) CreatePartner(ctx context.Context, p *marketplace.Partner) error {
	if m.createPartnerFn != nil {
		return m.createPartnerFn(ctx, p)
	}
	return nil
}

func (m *mockMarketplaceStore) GetPartner(ctx context.Context, id uuid.UUID) (*marketplace.Partner, error) {
	if m.getPartnerFn != nil {
		return m.getPartnerFn(ctx, id)
	}
	return nil, fmt.Errorf("getting partner %s: %w", id, marketplace.ErrNotFound)
}

func (m *mockMarketplaceStore) ListPartners(ctx context.Context, f marketplace.PartnerFilter) ([]marketplace.Partner, error) {
	if m.listPartnersFn != nil {
		return m.listPartnersFn(ctx, f)
	}
	return nil, nil
}

func (m *mockMarketplaceStore) UpdatePartnerStatus(ctx context.Context, id uuid.UUID, status marketplace.PartnerStatus) (*marketplace.Partner, error) {
	if m.updatePartnerStatusFn != nil {
		return m.updatePartnerStatusFn(ctx, id, status)
	}
	return nil, fmt.Errorf("updating partner %s: %w", id, marketplace.ErrNotFound)
}

func (m *mockMarketplaceStore) CreateListing(ctx context.Context, l *marketplace.Listing) error {
	if m.createListingFn != nil {
		return m.createListingFn(ctx, l)
	}
	return nil
}

func (m *mockMarketplaceStore) GetListing(ctx context.Context, id uuid.UUID) (*marketplace.Listing, error) {
	if m.getListingFn != nil {
		return m.getListingFn(ctx, id)
	}
	return nil, fmt.Errorf("getting listing %s: %w", id, marketplace.ErrNotFound)
}

func (m *mockMarketplaceStore) ListListings(ctx context.Context, f marketplace.ListingFilter) ([]marketplace.Listing, error) {
	if m.listListingsFn != nil {
		return m.listListingsFn(ctx, f)
	}
	return nil, nil
}

func (m *mockMarketplaceStore) UpdateListing(ctx context.Context, id uuid.UUID, title, desc, version, category string, pricing marketplace.PricingModel, price int64) (*marketplace.Listing, error) {
	if m.updateListingFn != nil {
		return m.updateListingFn(ctx, id, title, desc, version, category, pricing, price)
	}
	return nil, fmt.Errorf("updating listing %s: %w", id, marketplace.ErrNotFound)
}

func (m *mockMarketplaceStore) UpdateListingStatus(ctx context.Context, id uuid.UUID, status marketplace.ListingStatus) (*marketplace.Listing, error) {
	if m.updateListingStatusFn != nil {
		return m.updateListingStatusFn(ctx, id, status)
	}
	return nil, fmt.Errorf("updating listing %s: %w", id, marketplace.ErrNotFound)
}

func (m *mockMarketplaceStore) SearchListings(ctx context.Context, query, category string, limit, offset int) ([]marketplace.Listing, error) {
	if m.searchListingsFn != nil {
		return m.searchListingsFn(ctx, query, category, limit, offset)
	}
	return nil, nil
}

// --- Test helpers ---

func newPartnerTestRouter(store MarketplaceStore) *chi.Mux {
	h := NewPartnerHandler(store)
	r := chi.NewRouter()
	r.Route("/partners", h.PartnerRoutes)
	r.Route("/marketplace", h.MarketplaceRoutes)
	return r
}

func makePartner(status marketplace.PartnerStatus) *marketplace.Partner {
	return &marketplace.Partner{
		ID:           uuid.New(),
		OrgID:        uuid.New(),
		CompanyName:  "Test Corp",
		ContactEmail: "test@example.com",
		Website:      "https://test.com",
		Status:       status,
		TierID:       marketplace.PartnerTierFree,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
}

func makeListing(partnerID uuid.UUID, status marketplace.ListingStatus) *marketplace.Listing {
	return &marketplace.Listing{
		ID:           uuid.New(),
		PartnerID:    partnerID,
		Title:        "Test API",
		Description:  "A test API listing",
		Version:      "1.0.0",
		Category:     "testing",
		PricingModel: marketplace.PricingFree,
		Status:       status,
		CreatedAt:    time.Now().UTC(),
		UpdatedAt:    time.Now().UTC(),
	}
}

// --- Partner handler tests ---

func TestPartnerHandler_RegisterPartner(t *testing.T) {
	store := &mockMarketplaceStore{}
	router := newPartnerTestRouter(store)

	body := `{"company_name":"Acme Corp","contact_email":"partner@acme.com","website":"https://acme.com","description":"API provider"}`
	req := httptest.NewRequest(http.MethodPost, "/partners/", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp marketplace.Partner
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, "Acme Corp", resp.CompanyName)
	assert.Equal(t, marketplace.PartnerStatusPending, resp.Status)
}

func TestPartnerHandler_RegisterPartner_ValidationError(t *testing.T) {
	store := &mockMarketplaceStore{}
	router := newPartnerTestRouter(store)

	body := `{"company_name":"","contact_email":"","website":""}`
	req := httptest.NewRequest(http.MethodPost, "/partners/", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestPartnerHandler_GetPartner(t *testing.T) {
	partner := makePartner(marketplace.PartnerStatusActive)
	store := &mockMarketplaceStore{
		getPartnerFn: func(_ context.Context, id uuid.UUID) (*marketplace.Partner, error) {
			if id == partner.ID {
				return partner, nil
			}
			return nil, fmt.Errorf("getting partner %s: %w", id, marketplace.ErrNotFound)
		},
	}
	router := newPartnerTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/partners/"+partner.ID.String(), nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp marketplace.Partner
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, partner.ID, resp.ID)
}

func TestPartnerHandler_GetPartner_NotFound(t *testing.T) {
	store := &mockMarketplaceStore{}
	router := newPartnerTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/partners/"+uuid.New().String(), nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestPartnerHandler_ListPartners(t *testing.T) {
	partners := []marketplace.Partner{*makePartner(marketplace.PartnerStatusActive)}
	store := &mockMarketplaceStore{
		listPartnersFn: func(_ context.Context, _ marketplace.PartnerFilter) ([]marketplace.Partner, error) {
			return partners, nil
		},
	}
	router := newPartnerTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/partners/", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]json.RawMessage
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Contains(t, string(resp["data"]), "Test Corp")
}

func TestPartnerHandler_ApprovePartner(t *testing.T) {
	partner := makePartner(marketplace.PartnerStatusPending)
	store := &mockMarketplaceStore{
		updatePartnerStatusFn: func(_ context.Context, id uuid.UUID, status marketplace.PartnerStatus) (*marketplace.Partner, error) {
			if id == partner.ID && status == marketplace.PartnerStatusApproved {
				partner.Status = marketplace.PartnerStatusApproved
				return partner, nil
			}
			return nil, fmt.Errorf("updating partner %s: %w", id, marketplace.ErrNotFound)
		},
	}
	router := newPartnerTestRouter(store)

	req := httptest.NewRequest(http.MethodPost, "/partners/"+partner.ID.String()+"/approve", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp marketplace.Partner
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, marketplace.PartnerStatusApproved, resp.Status)
}

func TestPartnerHandler_RejectPartner(t *testing.T) {
	partner := makePartner(marketplace.PartnerStatusPending)
	store := &mockMarketplaceStore{
		updatePartnerStatusFn: func(_ context.Context, id uuid.UUID, status marketplace.PartnerStatus) (*marketplace.Partner, error) {
			if id == partner.ID && status == marketplace.PartnerStatusRejected {
				partner.Status = marketplace.PartnerStatusRejected
				return partner, nil
			}
			return nil, fmt.Errorf("updating partner %s: %w", id, marketplace.ErrNotFound)
		},
	}
	router := newPartnerTestRouter(store)

	req := httptest.NewRequest(http.MethodPost, "/partners/"+partner.ID.String()+"/reject", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp marketplace.Partner
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, marketplace.PartnerStatusRejected, resp.Status)
}

// --- Marketplace listing handler tests ---

func TestMarketplaceHandler_CreateListing(t *testing.T) {
	partner := makePartner(marketplace.PartnerStatusActive)
	store := &mockMarketplaceStore{
		getPartnerFn: func(_ context.Context, id uuid.UUID) (*marketplace.Partner, error) {
			if id == partner.ID {
				return partner, nil
			}
			return nil, fmt.Errorf("getting partner %s: %w", id, marketplace.ErrNotFound)
		},
	}
	router := newPartnerTestRouter(store)

	body := `{"title":"Weather API","description":"Real-time weather data","version":"1.0.0","category":"weather","pricing_model":"free","price":0}`
	req := httptest.NewRequest(http.MethodPost, "/marketplace/listings?partner_id="+partner.ID.String(), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)
	var resp marketplace.Listing
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, "Weather API", resp.Title)
	assert.Equal(t, marketplace.ListingStatusDraft, resp.Status)
}

func TestMarketplaceHandler_CreateListing_PartnerNotActive(t *testing.T) {
	partner := makePartner(marketplace.PartnerStatusPending)
	store := &mockMarketplaceStore{
		getPartnerFn: func(_ context.Context, id uuid.UUID) (*marketplace.Partner, error) {
			if id == partner.ID {
				return partner, nil
			}
			return nil, fmt.Errorf("getting partner %s: %w", id, marketplace.ErrNotFound)
		},
	}
	router := newPartnerTestRouter(store)

	body := `{"title":"API","description":"desc","version":"1.0","category":"cat","pricing_model":"free","price":0}`
	req := httptest.NewRequest(http.MethodPost, "/marketplace/listings?partner_id="+partner.ID.String(), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestMarketplaceHandler_CreateListing_MissingPartnerID(t *testing.T) {
	store := &mockMarketplaceStore{}
	router := newPartnerTestRouter(store)

	body := `{"title":"API","description":"desc","version":"1.0","category":"cat","pricing_model":"free","price":0}`
	req := httptest.NewRequest(http.MethodPost, "/marketplace/listings", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestMarketplaceHandler_GetListing(t *testing.T) {
	partner := makePartner(marketplace.PartnerStatusActive)
	listing := makeListing(partner.ID, marketplace.ListingStatusPublished)
	store := &mockMarketplaceStore{
		getListingFn: func(_ context.Context, id uuid.UUID) (*marketplace.Listing, error) {
			if id == listing.ID {
				return listing, nil
			}
			return nil, fmt.Errorf("getting listing %s: %w", id, marketplace.ErrNotFound)
		},
	}
	router := newPartnerTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/marketplace/listings/"+listing.ID.String(), nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp marketplace.Listing
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, listing.ID, resp.ID)
}

func TestMarketplaceHandler_ListListings(t *testing.T) {
	listings := []marketplace.Listing{*makeListing(uuid.New(), marketplace.ListingStatusPublished)}
	store := &mockMarketplaceStore{
		listListingsFn: func(_ context.Context, _ marketplace.ListingFilter) ([]marketplace.Listing, error) {
			return listings, nil
		},
	}
	router := newPartnerTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/marketplace/listings", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp map[string]json.RawMessage
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Contains(t, string(resp["data"]), "Test API")
}

func TestMarketplaceHandler_SearchListings(t *testing.T) {
	listings := []marketplace.Listing{*makeListing(uuid.New(), marketplace.ListingStatusPublished)}
	store := &mockMarketplaceStore{
		searchListingsFn: func(_ context.Context, query, category string, limit, offset int) ([]marketplace.Listing, error) {
			assert.Equal(t, "weather", query)
			return listings, nil
		},
	}
	router := newPartnerTestRouter(store)

	req := httptest.NewRequest(http.MethodGet, "/marketplace/listings?q=weather", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestMarketplaceHandler_SubmitListing(t *testing.T) {
	listing := makeListing(uuid.New(), marketplace.ListingStatusDraft)
	store := &mockMarketplaceStore{
		updateListingStatusFn: func(_ context.Context, id uuid.UUID, status marketplace.ListingStatus) (*marketplace.Listing, error) {
			if id == listing.ID {
				listing.Status = status
				return listing, nil
			}
			return nil, fmt.Errorf("updating listing %s: %w", id, marketplace.ErrNotFound)
		},
	}
	router := newPartnerTestRouter(store)

	req := httptest.NewRequest(http.MethodPost, "/marketplace/listings/"+listing.ID.String()+"/submit", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp marketplace.Listing
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, marketplace.ListingStatusSubmitted, resp.Status)
}

func TestMarketplaceHandler_ApproveListing(t *testing.T) {
	listing := makeListing(uuid.New(), marketplace.ListingStatusSubmitted)
	store := &mockMarketplaceStore{
		updateListingStatusFn: func(_ context.Context, id uuid.UUID, status marketplace.ListingStatus) (*marketplace.Listing, error) {
			if id == listing.ID {
				listing.Status = status
				return listing, nil
			}
			return nil, fmt.Errorf("updating listing %s: %w", id, marketplace.ErrNotFound)
		},
	}
	router := newPartnerTestRouter(store)

	req := httptest.NewRequest(http.MethodPost, "/marketplace/listings/"+listing.ID.String()+"/approve", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp marketplace.Listing
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, marketplace.ListingStatusApproved, resp.Status)
}

func TestMarketplaceHandler_PublishListing(t *testing.T) {
	listing := makeListing(uuid.New(), marketplace.ListingStatusApproved)
	store := &mockMarketplaceStore{
		updateListingStatusFn: func(_ context.Context, id uuid.UUID, status marketplace.ListingStatus) (*marketplace.Listing, error) {
			if id == listing.ID {
				listing.Status = status
				return listing, nil
			}
			return nil, fmt.Errorf("updating listing %s: %w", id, marketplace.ErrNotFound)
		},
	}
	router := newPartnerTestRouter(store)

	req := httptest.NewRequest(http.MethodPost, "/marketplace/listings/"+listing.ID.String()+"/publish", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp marketplace.Listing
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, marketplace.ListingStatusPublished, resp.Status)
}

func TestMarketplaceHandler_UpdateListing(t *testing.T) {
	listing := makeListing(uuid.New(), marketplace.ListingStatusDraft)
	store := &mockMarketplaceStore{
		updateListingFn: func(_ context.Context, id uuid.UUID, title, desc, version, category string, pricing marketplace.PricingModel, price int64) (*marketplace.Listing, error) {
			if id == listing.ID {
				listing.Title = title
				listing.Description = desc
				return listing, nil
			}
			return nil, fmt.Errorf("updating listing %s: %w", id, marketplace.ErrNotFound)
		},
	}
	router := newPartnerTestRouter(store)

	body := `{"title":"Updated API","description":"Updated desc","version":"2.0.0","category":"weather","pricing_model":"free","price":0}`
	req := httptest.NewRequest(http.MethodPut, "/marketplace/listings/"+listing.ID.String(), bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	var resp marketplace.Listing
	require.NoError(t, json.NewDecoder(w.Body).Decode(&resp))
	assert.Equal(t, "Updated API", resp.Title)
}
