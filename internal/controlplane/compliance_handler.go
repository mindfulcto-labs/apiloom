package controlplane

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/flexgateway/flexgateway/internal/compliance"
)

// ComplianceEvaluator abstracts the compliance evaluation call for testing.
type ComplianceEvaluator interface {
	Evaluate(ctx context.Context) (compliance.ControlReport, error)
}

// multiEvaluator merges SOC 2 and GDPR control sets into a single evaluation.
type multiEvaluator struct {
	sets []compliance.ControlSet
}

// newMultiEvaluator creates an evaluator that evaluates all provided control sets.
func newMultiEvaluator(sets ...compliance.ControlSet) *multiEvaluator {
	return &multiEvaluator{sets: sets}
}

// Evaluate runs all control sets, merges results, and recalculates the readiness score.
func (e *multiEvaluator) Evaluate(ctx context.Context) (compliance.ControlReport, error) {
	var allResults []compliance.ControlResult
	for _, set := range e.sets {
		report, err := compliance.EvaluateControls(ctx, set)
		if err != nil {
			return compliance.ControlReport{}, err
		}
		allResults = append(allResults, report.Results...)
	}

	// Recalculate aggregate readiness score.
	var passCount, applicableCount int
	for _, r := range allResults {
		if r.Status != compliance.StatusNotApplicable {
			applicableCount++
			if r.Status == compliance.StatusPass {
				passCount++
			}
		}
	}
	score := 0
	if applicableCount > 0 {
		score = (passCount * 100) / applicableCount
	}

	return compliance.ControlReport{
		Results:        allResults,
		ReadinessScore: score,
		EvaluatedAt:    time.Now(),
	}, nil
}

// cachedReport holds a cached compliance report with its expiry.
type cachedReport struct {
	report    compliance.ControlReport
	expiresAt time.Time
}

// ComplianceHandler serves compliance API endpoints with cached evaluation.
type ComplianceHandler struct {
	evaluator ComplianceEvaluator
	cacheTTL  time.Duration

	mu    sync.RWMutex
	cache *cachedReport
}

// NewComplianceHandler creates a ComplianceHandler with the given evaluator and TTL.
func NewComplianceHandler(evaluator ComplianceEvaluator, cacheTTL time.Duration) *ComplianceHandler {
	return &ComplianceHandler{
		evaluator: evaluator,
		cacheTTL:  cacheTTL,
	}
}

// Routes registers compliance endpoints on the given chi router.
func (h *ComplianceHandler) Routes(r chi.Router) {
	r.Get("/status", h.handleStatus)
	r.Get("/controls/{id}", h.handleControlDetail)
	r.Post("/evaluate", h.handleEvaluate)
}

// statusResponse is the JSON shape for GET /compliance/status.
type statusResponse struct {
	ReadinessScore int                        `json:"readiness_score"`
	Controls       []controlResponse          `json:"controls"`
	EvaluatedAt    time.Time                  `json:"evaluated_at"`
}

type controlResponse struct {
	ID       string                  `json:"id"`
	Category string                  `json:"category"`
	Name     string                  `json:"name"`
	Status   compliance.ControlStatus `json:"status"`
	Evidence []compliance.Evidence    `json:"evidence,omitempty"`
}

func toControlResponses(results []compliance.ControlResult) []controlResponse {
	out := make([]controlResponse, 0, len(results))
	for _, r := range results {
		out = append(out, controlResponse{
			ID:       r.ControlID,
			Category: r.Category,
			Name:     r.Name,
			Status:   r.Status,
			Evidence: r.Evidence,
		})
	}
	return out
}

// getCachedOrEvaluate returns a cached report if fresh, otherwise evaluates.
func (h *ComplianceHandler) getCachedOrEvaluate(ctx context.Context) (compliance.ControlReport, error) {
	h.mu.RLock()
	if h.cache != nil && time.Now().Before(h.cache.expiresAt) {
		report := h.cache.report
		h.mu.RUnlock()
		return report, nil
	}
	h.mu.RUnlock()

	return h.evaluateAndCache(ctx)
}

// evaluateAndCache runs a fresh evaluation and stores in cache.
func (h *ComplianceHandler) evaluateAndCache(ctx context.Context) (compliance.ControlReport, error) {
	report, err := h.evaluator.Evaluate(ctx)
	if err != nil {
		return compliance.ControlReport{}, err
	}

	h.mu.Lock()
	h.cache = &cachedReport{
		report:    report,
		expiresAt: time.Now().Add(h.cacheTTL),
	}
	h.mu.Unlock()

	return report, nil
}

// handleStatus returns the compliance status with readiness score and controls.
func (h *ComplianceHandler) handleStatus(w http.ResponseWriter, r *http.Request) {
	report, err := h.getCachedOrEvaluate(r.Context())
	if err != nil {
		http.Error(w, `{"error":"failed to evaluate compliance"}`, http.StatusInternalServerError)
		return
	}

	resp := statusResponse{
		ReadinessScore: report.ReadinessScore,
		Controls:       toControlResponses(report.Results),
		EvaluatedAt:    report.EvaluatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// handleControlDetail returns detail for a single control by ID.
func (h *ComplianceHandler) handleControlDetail(w http.ResponseWriter, r *http.Request) {
	controlID := chi.URLParam(r, "id")
	if controlID == "" {
		http.Error(w, `{"error":"control id required"}`, http.StatusBadRequest)
		return
	}

	report, err := h.getCachedOrEvaluate(r.Context())
	if err != nil {
		http.Error(w, `{"error":"failed to evaluate compliance"}`, http.StatusInternalServerError)
		return
	}

	for _, result := range report.Results {
		if result.ControlID == controlID {
			resp := controlResponse{
				ID:       result.ControlID,
				Category: result.Category,
				Name:     result.Name,
				Status:   result.Status,
				Evidence: result.Evidence,
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(resp)
			return
		}
	}

	http.Error(w, `{"error":"control not found"}`, http.StatusNotFound)
}

// handleEvaluate triggers a fresh evaluation, bypassing cache.
func (h *ComplianceHandler) handleEvaluate(w http.ResponseWriter, r *http.Request) {
	report, err := h.evaluateAndCache(r.Context())
	if err != nil {
		http.Error(w, `{"error":"failed to evaluate compliance"}`, http.StatusInternalServerError)
		return
	}

	resp := statusResponse{
		ReadinessScore: report.ReadinessScore,
		Controls:       toControlResponses(report.Results),
		EvaluatedAt:    report.EvaluatedAt,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}
