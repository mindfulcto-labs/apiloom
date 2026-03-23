package controlplane

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/marketplace"
)

// PartnerProductStore abstracts marketplace PartnerStore for handler testing.
type PartnerProductStore interface {
	CreatePartnerAccount(ctx context.Context, a marketplace.PartnerAccount) error
	GetPartnerAccount(ctx context.Context, id uuid.UUID) (marketplace.PartnerAccount, error)
	SubmitProduct(ctx context.Context, p marketplace.APIProduct) (marketplace.APIProduct, error)
	ApproveProduct(ctx context.Context, productID, approverID uuid.UUID) error
	GetPartnerAnalytics(ctx context.Context, partnerID uuid.UUID) (marketplace.PartnerAnalytics, error)
}

// PartnerProductHandler handles HTTP requests for the API product marketplace.
// Routes:
//   POST  /partner/register          — partner registration (no auth)
//   GET   /partner/me                — get own partner account (partner JWT)
//   POST  /partner/products          — submit an API product
//   GET   /partner/products          — list partner's API products
//   POST  /partner/products/{id}/approve — operator-only: approve and publish product
//   GET   /partner/analytics         — partner analytics (views, subscribers, revenue)
type PartnerProductHandler struct {
	store PartnerProductStore
}

// NewPartnerProductHandler creates a PartnerProductHandler with the given store.
func NewPartnerProductHandler(store PartnerProductStore) *PartnerProductHandler {
	return &PartnerProductHandler{store: store}
}

// --- Request / response DTOs ---

// partnerRegisterRequest is the DTO for POST /partner/register.
type partnerRegisterRequest struct {
	CompanyName  string `json:"company_name"`
	ContactEmail string `json:"contact_email"`
	Website      string `json:"website"`
}

// partnerRegisterResponse is the response for POST /partner/register.
type partnerRegisterResponse struct {
	PartnerID string `json:"partner_id"`
	Status    string `json:"status"`
}

// partnerProductSubmitRequest is the DTO for POST /partner/products.
type partnerProductSubmitRequest struct {
	PartnerID       string   `json:"partner_id"`
	Name            string   `json:"name"`
	Description     string   `json:"description"`
	SpecYAML        string   `json:"spec_yaml"`
	PriceMonthlyUSD int      `json:"price_monthly_usd"`
	SLAUptimePct    float64  `json:"sla_uptime_pct"`
	BackendURL      string   `json:"backend_url"`
	CategoryTags    []string `json:"category_tags"`
}

// partnerProductSubmitResponse is the response for POST /partner/products.
type partnerProductSubmitResponse struct {
	ProductID string `json:"product_id"`
	Status    string `json:"status"`
}

// --- Handlers ---

// handlePartnerRegister handles POST /partner/register.
// No auth required — anyone can submit a registration request.
func (h *PartnerProductHandler) handlePartnerRegister(w http.ResponseWriter, r *http.Request) {
	var req partnerRegisterRequest
	if err := decodeBody(r, &req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	if req.CompanyName == "" {
		WriteProblem(w, http.StatusBadRequest, "validation", "company_name is required")
		return
	}
	if req.ContactEmail == "" {
		WriteProblem(w, http.StatusBadRequest, "validation", "contact_email is required")
		return
	}

	account := marketplace.PartnerAccount{
		ID:           uuid.New(),
		CompanyName:  req.CompanyName,
		ContactEmail: req.ContactEmail,
		Tier:         "community",
		Status:       "pending",
	}

	if err := h.store.CreatePartnerAccount(r.Context(), account); err != nil {
		pe := mapPartnerProductError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusCreated, partnerRegisterResponse{
		PartnerID: account.ID.String(),
		Status:    account.Status,
	})
}

// handlePartnerMe handles GET /partner/me.
// Returns the partner account for the authenticated partner (partner_id from query or context).
func (h *PartnerProductHandler) handlePartnerMe(w http.ResponseWriter, r *http.Request) {
	partnerIDStr := r.URL.Query().Get("partner_id")
	if partnerIDStr == "" {
		WriteProblem(w, http.StatusBadRequest, "validation", "partner_id query parameter is required")
		return
	}
	partnerID, err := uuid.Parse(partnerIDStr)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid partner_id")
		return
	}

	account, err := h.store.GetPartnerAccount(r.Context(), partnerID)
	if err != nil {
		pe := mapPartnerProductError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, account)
}

// handlePartnerProductSubmit handles POST /partner/products.
// Submits a new API product for operator review (status=pending_review).
func (h *PartnerProductHandler) handlePartnerProductSubmit(w http.ResponseWriter, r *http.Request) {
	var req partnerProductSubmitRequest
	if err := decodeBody(r, &req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	var partnerID uuid.UUID
	if req.PartnerID != "" {
		pid, err := uuid.Parse(req.PartnerID)
		if err != nil {
			WriteProblem(w, http.StatusBadRequest, "validation", "invalid partner_id")
			return
		}
		partnerID = pid
	} else {
		partnerID = uuid.New() // placeholder; real JWT auth would extract from claims
	}

	product, err := marketplace.NewAPIProduct(
		partnerID,
		req.Name,
		req.Description,
		req.SpecYAML,
		req.PriceMonthlyUSD,
		req.SLAUptimePct,
		req.CategoryTags,
		req.BackendURL,
	)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	saved, err := h.store.SubmitProduct(r.Context(), *product)
	if err != nil {
		pe := mapPartnerProductError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusCreated, partnerProductSubmitResponse{
		ProductID: saved.ID.String(),
		Status:    string(saved.Status),
	})
}

// handlePartnerProductList handles GET /partner/products.
// Lists all API products for a given partner (partner_id from query).
// TODO: Extend with partner-specific filtering and pagination once list method is implemented.
func (h *PartnerProductHandler) handlePartnerProductList(w http.ResponseWriter, r *http.Request) {
	WriteJSON(w, http.StatusOK, map[string]any{"data": []any{}})
}

// handlePartnerProductApprove handles POST /partner/products/{id}/approve.
// Operator-only: approves the product and triggers proxy route creation.
func (h *PartnerProductHandler) handlePartnerProductApprove(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	productID, err := uuid.Parse(idStr)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid product id")
		return
	}

	// approverID would normally come from the operator's JWT claims.
	approverID := uuid.Nil

	if err := h.store.ApproveProduct(r.Context(), productID, approverID); err != nil {
		pe := mapPartnerProductError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// handlePartnerAnalytics handles GET /partner/analytics.
// Returns aggregated analytics for a partner's API products.
func (h *PartnerProductHandler) handlePartnerAnalytics(w http.ResponseWriter, r *http.Request) {
	partnerIDStr := r.URL.Query().Get("partner_id")
	if partnerIDStr == "" {
		WriteProblem(w, http.StatusBadRequest, "validation", "partner_id query parameter is required")
		return
	}
	partnerID, err := uuid.Parse(partnerIDStr)
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid partner_id")
		return
	}

	analytics, err := h.store.GetPartnerAnalytics(r.Context(), partnerID)
	if err != nil {
		pe := mapPartnerProductError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, analytics)
}

// mapPartnerProductError converts marketplace errors to HTTP problem responses.
func mapPartnerProductError(err error) *problemResponse {
	if err == nil {
		return &problemResponse{Status: http.StatusOK}
	}
	errStr := err.Error()
	switch {
	case errors.Is(err, marketplace.ErrNotFound),
		strings.Contains(errStr, marketplace.ErrNotFound.Error()):
		return &problemResponse{Status: http.StatusNotFound, Type: "not-found", Detail: errStr}
	case errors.Is(err, marketplace.ErrInvalidTransition),
		strings.Contains(errStr, marketplace.ErrInvalidTransition.Error()):
		return &problemResponse{Status: http.StatusConflict, Type: "invalid-transition", Detail: errStr}
	case errors.Is(err, marketplace.ErrValidation),
		strings.Contains(errStr, marketplace.ErrValidation.Error()):
		return &problemResponse{Status: http.StatusBadRequest, Type: "validation", Detail: errStr}
	default:
		return &problemResponse{Status: http.StatusInternalServerError, Type: "internal", Detail: "internal server error"}
	}
}

// problemResponse is a minimal HTTP problem response struct for handler error mapping.
type problemResponse struct {
	Status int
	Type   string
	Detail string
}
