package controlplane

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/flexgateway/flexgateway/internal/compliance"
)

// ComplianceEngineReader abstracts engine.GetReadiness and engine.Evaluate for handler tests.
type ComplianceEngineReader interface {
	GetReadiness(ctx context.Context) (map[compliance.Framework]float64, error)
	Evaluate(ctx context.Context, fw compliance.Framework) (compliance.ComplianceReport, error)
}

// ErasureRunner abstracts the cascade erasure service for handler tests.
type ErasureRunner interface {
	Erase(ctx context.Context, consumerID string) (compliance.CascadeErasureReport, error)
}

// EvidenceReader abstracts the evidence store for handler tests.
type EvidenceReader interface {
	GetEvidence(ctx context.Context, fw compliance.Framework, limit int) ([]compliance.EngineControlResult, error)
}

// complianceEngineHandler serves the 4 compliance engine REST endpoints.
type complianceEngineHandler struct {
	engine   ComplianceEngineReader
	erasure  ErasureRunner
	evidence EvidenceReader
}

// RegisterComplianceEngineRoutes mounts the 4 compliance engine endpoints on the router.
//
//	GET  /compliance/frameworks
//	GET  /compliance/frameworks/{framework}/evidence
//	GET  /compliance/frameworks/{framework}/report
//	POST /compliance/erasure
func RegisterComplianceEngineRoutes(r chi.Router, engine ComplianceEngineReader, erasure ErasureRunner, evidence EvidenceReader) {
	h := &complianceEngineHandler{
		engine:   engine,
		erasure:  erasure,
		evidence: evidence,
	}
	r.Get("/compliance/frameworks", h.handleFrameworks)
	r.Get("/compliance/frameworks/{framework}/evidence", h.handleEvidence)
	r.Get("/compliance/frameworks/{framework}/report", h.handleReport)
	r.Post("/compliance/erasure", h.handleErasure)
}

// handleFrameworks serves GET /compliance/frameworks.
// Returns {"soc2": 0.87, "gdpr": 0.72, ...} from the live compliance engine.
func (h *complianceEngineHandler) handleFrameworks(w http.ResponseWriter, r *http.Request) {
	scores, err := h.engine.GetReadiness(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "engine-error", "failed to read compliance scores")
		return
	}
	if scores == nil {
		scores = map[compliance.Framework]float64{}
	}
	// Serialize as map[string]float64 for JSON key compatibility.
	out := make(map[string]float64, len(scores))
	for fw, score := range scores {
		out[string(fw)] = score
	}
	WriteJSON(w, http.StatusOK, out)
}

// handleEvidence serves GET /compliance/frameworks/{framework}/evidence.
// Returns the last 10 EngineControlResults for the given framework, sorted by evaluated_at DESC.
func (h *complianceEngineHandler) handleEvidence(w http.ResponseWriter, r *http.Request) {
	fwParam := chi.URLParam(r, "framework")
	fw := compliance.Framework(fwParam)
	if !isKnownFramework(fw) {
		WriteProblem(w, http.StatusNotFound, "unknown-framework", fmt.Sprintf("unknown framework: %s", fwParam))
		return
	}

	results, err := h.evidence.GetEvidence(r.Context(), fw, 10)
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "evidence-error", "failed to read evidence")
		return
	}
	if results == nil {
		results = []compliance.EngineControlResult{}
	}
	WriteJSON(w, http.StatusOK, results)
}

// handleReport serves GET /compliance/frameworks/{framework}/report.
// Returns a full ComplianceReport as a downloadable JSON attachment.
func (h *complianceEngineHandler) handleReport(w http.ResponseWriter, r *http.Request) {
	fwParam := chi.URLParam(r, "framework")
	fw := compliance.Framework(fwParam)
	if !isKnownFramework(fw) {
		WriteProblem(w, http.StatusNotFound, "unknown-framework", fmt.Sprintf("unknown framework: %s", fwParam))
		return
	}

	report, err := h.engine.Evaluate(r.Context(), fw)
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "engine-error", "failed to evaluate framework")
		return
	}

	filename := fmt.Sprintf("compliance-%s-%s.json", fwParam, time.Now().UTC().Format("2006-01-02"))
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(report)
}

// erasureRequest is the JSON payload for POST /compliance/erasure.
type erasureRequest struct {
	ConsumerID string `json:"consumer_id"`
}

// handleErasure serves POST /compliance/erasure.
// Accepts {"consumer_id": "..."} and returns the CascadeErasureReport.
func (h *complianceEngineHandler) handleErasure(w http.ResponseWriter, r *http.Request) {
	var req erasureRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-body", "request body must be valid JSON with consumer_id")
		return
	}
	if req.ConsumerID == "" {
		WriteProblem(w, http.StatusBadRequest, "missing-consumer-id", "consumer_id is required")
		return
	}

	report, err := h.erasure.Erase(r.Context(), req.ConsumerID)
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "erasure-error", "erasure failed: "+err.Error())
		return
	}
	WriteJSON(w, http.StatusOK, report)
}

// isKnownFramework returns true if fw is one of the 5 supported compliance frameworks.
func isKnownFramework(fw compliance.Framework) bool {
	switch fw {
	case compliance.SOC2, compliance.GDPR, compliance.HIPAA, compliance.PCIDSS, compliance.EUAIAct:
		return true
	}
	return false
}
