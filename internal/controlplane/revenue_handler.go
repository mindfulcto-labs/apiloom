package controlplane

import (
	"context"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/marketplace"
)

// RevenueService abstracts revenue and payout operations for the handler.
type RevenueService interface {
	GetRevenueSummary(ctx context.Context, partnerID uuid.UUID) (*marketplace.RevenueSummary, error)
	ListTransactions(ctx context.Context, partnerID uuid.UUID, limit, offset int) ([]marketplace.RevenueTransaction, error)
	CreatePayout(ctx context.Context, partnerID uuid.UUID, amount int64) (*marketplace.Payout, error)
	ListPayouts(ctx context.Context, partnerID uuid.UUID, limit, offset int) ([]marketplace.Payout, error)
}

// RevenueHandler handles HTTP requests for partner revenue and payouts.
type RevenueHandler struct {
	svc RevenueService
}

// NewRevenueHandler creates a RevenueHandler with the given service.
func NewRevenueHandler(svc RevenueService) *RevenueHandler {
	return &RevenueHandler{svc: svc}
}

// RevenueRoutes mounts revenue and payout endpoints under a partner route.
func (h *RevenueHandler) RevenueRoutes(r chi.Router) {
	r.Get("/{id}/revenue", h.getRevenueSummary)
	r.Get("/{id}/revenue/transactions", h.listTransactions)
	r.Post("/{id}/payouts", h.createPayout)
	r.Get("/{id}/payouts", h.listPayouts)
}

func (h *RevenueHandler) getRevenueSummary(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	summary, err := h.svc.GetRevenueSummary(r.Context(), id)
	if err != nil {
		pe := mapMarketplaceError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, summary)
}

func (h *RevenueHandler) listTransactions(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	limit, offset := parsePagination(r)

	txns, err := h.svc.ListTransactions(r.Context(), id, limit, offset)
	if err != nil {
		pe := mapMarketplaceError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	if txns == nil {
		txns = []marketplace.RevenueTransaction{}
	}

	WriteJSON(w, http.StatusOK, map[string]any{"data": txns})
}

func (h *RevenueHandler) createPayout(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	var req struct {
		Amount int64 `json:"amount"`
	}
	if err := decodeBody(r, &req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	payout, err := h.svc.CreatePayout(r.Context(), id, req.Amount)
	if err != nil {
		pe := mapMarketplaceError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusCreated, payout)
}

func (h *RevenueHandler) listPayouts(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	limit, offset := parsePagination(r)

	payouts, err := h.svc.ListPayouts(r.Context(), id, limit, offset)
	if err != nil {
		pe := mapMarketplaceError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	if payouts == nil {
		payouts = []marketplace.Payout{}
	}

	WriteJSON(w, http.StatusOK, map[string]any{"data": payouts})
}

// parsePagination extracts limit and offset from query params with defaults.
func parsePagination(r *http.Request) (int, int) {
	q := r.URL.Query()
	limit := 20
	offset := 0

	if l := q.Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 100 {
			limit = v
		}
	}
	if o := q.Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}

	return limit, offset
}
