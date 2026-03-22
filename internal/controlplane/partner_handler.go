package controlplane

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/marketplace"
)

// MarketplaceStore abstracts the marketplace Store for handler testing.
type MarketplaceStore interface {
	CreatePartner(ctx context.Context, p *marketplace.Partner) error
	GetPartner(ctx context.Context, id uuid.UUID) (*marketplace.Partner, error)
	ListPartners(ctx context.Context, f marketplace.PartnerFilter) ([]marketplace.Partner, error)
	UpdatePartnerStatus(ctx context.Context, id uuid.UUID, status marketplace.PartnerStatus) (*marketplace.Partner, error)

	CreateListing(ctx context.Context, l *marketplace.Listing) error
	GetListing(ctx context.Context, id uuid.UUID) (*marketplace.Listing, error)
	ListListings(ctx context.Context, f marketplace.ListingFilter) ([]marketplace.Listing, error)
	UpdateListing(ctx context.Context, id uuid.UUID, title, description, version, category string, pricing marketplace.PricingModel, price int64) (*marketplace.Listing, error)
	UpdateListingStatus(ctx context.Context, id uuid.UUID, status marketplace.ListingStatus) (*marketplace.Listing, error)
	SearchListings(ctx context.Context, query, category string, limit, offset int) ([]marketplace.Listing, error)
}

// PartnerHandler handles HTTP requests for partner and listing management.
type PartnerHandler struct {
	store MarketplaceStore
}

// NewPartnerHandler creates a PartnerHandler with the given marketplace store.
func NewPartnerHandler(store MarketplaceStore) *PartnerHandler {
	return &PartnerHandler{store: store}
}

// PartnerRoutes mounts partner management endpoints.
func (h *PartnerHandler) PartnerRoutes(r chi.Router) {
	r.Post("/", h.registerPartner)
	r.Get("/", h.listPartners)
	r.Get("/{id}", h.getPartner)
	r.Post("/{id}/approve", h.approvePartner)
	r.Post("/{id}/reject", h.rejectPartner)
}

// MarketplaceRoutes mounts listing management endpoints.
func (h *PartnerHandler) MarketplaceRoutes(r chi.Router) {
	r.Post("/listings", h.createListing)
	r.Get("/listings", h.listListings)
	r.Get("/listings/{id}", h.getListing)
	r.Put("/listings/{id}", h.updateListing)
	r.Post("/listings/{id}/submit", h.submitListing)
	r.Post("/listings/{id}/approve", h.approveListing)
	r.Post("/listings/{id}/publish", h.publishListing)
}

// --- Partner endpoints ---

// RegisterPartnerRequest is the DTO for partner registration.
type RegisterPartnerRequest struct {
	CompanyName  string `json:"company_name"`
	ContactEmail string `json:"contact_email"`
	Website      string `json:"website"`
	Description  string `json:"description,omitempty"`
}

func (h *PartnerHandler) registerPartner(w http.ResponseWriter, r *http.Request) {
	var req RegisterPartnerRequest
	if err := decodeBody(r, &req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	orgID, _ := config.OrgFromContext(r.Context())

	p, err := marketplace.RegisterPartner(orgID, req.CompanyName, req.ContactEmail, req.Website, req.Description)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	if err := h.store.CreatePartner(r.Context(), p); err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusCreated, p)
}

func (h *PartnerHandler) getPartner(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	p, err := h.store.GetPartner(r.Context(), id)
	if err != nil {
		pe := mapMarketplaceError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, p)
}

func (h *PartnerHandler) listPartners(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := marketplace.PartnerFilter{
		Limit: 20,
	}
	if s := q.Get("status"); s != "" {
		status := marketplace.PartnerStatus(s)
		f.Status = &status
	}

	partners, err := h.store.ListPartners(r.Context(), f)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	if partners == nil {
		partners = []marketplace.Partner{}
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"data": partners,
	})
}

func (h *PartnerHandler) approvePartner(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	p, err := h.store.UpdatePartnerStatus(r.Context(), id, marketplace.PartnerStatusApproved)
	if err != nil {
		pe := mapMarketplaceError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, p)
}

func (h *PartnerHandler) rejectPartner(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	p, err := h.store.UpdatePartnerStatus(r.Context(), id, marketplace.PartnerStatusRejected)
	if err != nil {
		pe := mapMarketplaceError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, p)
}

// --- Listing endpoints ---

// CreateListingRequest is the DTO for creating a listing.
type CreateListingRequest struct {
	Title        string                  `json:"title"`
	Description  string                  `json:"description"`
	Version      string                  `json:"version"`
	Category     string                  `json:"category"`
	PricingModel marketplace.PricingModel `json:"pricing_model"`
	Price        int64                   `json:"price"`
	Endpoints    json.RawMessage         `json:"endpoints,omitempty"`
	Metadata     json.RawMessage         `json:"metadata,omitempty"`
}

// UpdateListingRequest is the DTO for updating a listing.
type UpdateListingRequest struct {
	Title        string                  `json:"title"`
	Description  string                  `json:"description"`
	Version      string                  `json:"version"`
	Category     string                  `json:"category"`
	PricingModel marketplace.PricingModel `json:"pricing_model"`
	Price        int64                   `json:"price"`
}

func (h *PartnerHandler) createListing(w http.ResponseWriter, r *http.Request) {
	var req CreateListingRequest
	if err := decodeBody(r, &req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	// Extract partner ID from query parameter (partner must be identified).
	partnerIDStr := r.URL.Query().Get("partner_id")
	if partnerIDStr == "" {
		WriteProblem(w, http.StatusBadRequest, "validation", "partner_id query parameter is required")
		return
	}
	partnerID, err := uuid.Parse(partnerIDStr)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", fmt.Sprintf("invalid partner_id: %v", err))
		return
	}

	// Verify partner exists and is active.
	partner, err := h.store.GetPartner(r.Context(), partnerID)
	if err != nil {
		pe := mapMarketplaceError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}
	if !partner.CanPublishListings() {
		WriteProblem(w, http.StatusForbidden, "forbidden", "partner must be active to create listings")
		return
	}

	l, err := marketplace.NewListing(partnerID, req.Title, req.Description, req.Version, req.Category, req.PricingModel, req.Price)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}
	l.Endpoints = req.Endpoints
	l.Metadata = req.Metadata

	if err := h.store.CreateListing(r.Context(), l); err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusCreated, l)
}

func (h *PartnerHandler) getListing(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	l, err := h.store.GetListing(r.Context(), id)
	if err != nil {
		pe := mapMarketplaceError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, l)
}

func (h *PartnerHandler) listListings(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()

	// Check if this is a search request.
	if searchQ := q.Get("q"); searchQ != "" {
		listings, err := h.store.SearchListings(r.Context(), searchQ, q.Get("category"), 20, 0)
		if err != nil {
			pe := ProblemFromError(err)
			WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
			return
		}
		if listings == nil {
			listings = []marketplace.Listing{}
		}
		WriteJSON(w, http.StatusOK, map[string]any{"data": listings})
		return
	}

	f := marketplace.ListingFilter{
		Category: q.Get("category"),
		Limit:    20,
	}
	if s := q.Get("status"); s != "" {
		status := marketplace.ListingStatus(s)
		f.Status = &status
	}
	if p := q.Get("pricing_model"); p != "" {
		pricing := marketplace.PricingModel(p)
		f.PricingModel = &pricing
	}

	listings, err := h.store.ListListings(r.Context(), f)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}
	if listings == nil {
		listings = []marketplace.Listing{}
	}

	WriteJSON(w, http.StatusOK, map[string]any{"data": listings})
}

func (h *PartnerHandler) updateListing(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	var req UpdateListingRequest
	if err := decodeBody(r, &req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	l, err := h.store.UpdateListing(r.Context(), id, req.Title, req.Description, req.Version, req.Category, req.PricingModel, req.Price)
	if err != nil {
		pe := mapMarketplaceError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, l)
}

func (h *PartnerHandler) submitListing(w http.ResponseWriter, r *http.Request) {
	h.transitionListing(w, r, marketplace.ListingStatusSubmitted)
}

func (h *PartnerHandler) approveListing(w http.ResponseWriter, r *http.Request) {
	h.transitionListing(w, r, marketplace.ListingStatusApproved)
}

func (h *PartnerHandler) publishListing(w http.ResponseWriter, r *http.Request) {
	h.transitionListing(w, r, marketplace.ListingStatusPublished)
}

func (h *PartnerHandler) transitionListing(w http.ResponseWriter, r *http.Request, target marketplace.ListingStatus) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	l, err := h.store.UpdateListingStatus(r.Context(), id, target)
	if err != nil {
		pe := mapMarketplaceError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, l)
}

// mapMarketplaceError converts marketplace domain errors to HTTP problem responses.
func mapMarketplaceError(err error) *domain.ProblemError {
	if err == nil {
		return nil
	}
	errStr := err.Error()
	switch {
	case strings.Contains(errStr, marketplace.ErrNotFound.Error()):
		return domain.NewProblemError(http.StatusNotFound, "not-found", errStr)
	case strings.Contains(errStr, marketplace.ErrInvalidTransition.Error()):
		return domain.NewProblemError(http.StatusConflict, "invalid-transition", errStr)
	case strings.Contains(errStr, marketplace.ErrValidation.Error()):
		return domain.NewProblemError(http.StatusBadRequest, "validation", errStr)
	case strings.Contains(errStr, marketplace.ErrPartnerNotActive.Error()):
		return domain.NewProblemError(http.StatusForbidden, "forbidden", errStr)
	default:
		return domain.NewProblemError(http.StatusInternalServerError, "internal", "internal server error")
	}
}
