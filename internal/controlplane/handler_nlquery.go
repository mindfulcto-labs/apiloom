package controlplane

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// NLQueryService abstracts the NL query engine for handler testing.
// Defined in consumer package per interfaces-in-consumer rule.
type NLQueryService interface {
	ExecuteNLQuery(ctx context.Context, question string, orgID uuid.UUID) (*ontology.NLQueryResult, error)
}

// NLQueryHandler provides HTTP handlers for natural language graph queries.
type NLQueryHandler struct {
	engine  NLQueryService
	limiter *rateLimiter
}

// RegisterNLQueryRoutes mounts the NL query endpoint on the given router.
func RegisterNLQueryRoutes(r chi.Router, engine NLQueryService) {
	h := &NLQueryHandler{
		engine:  engine,
		limiter: newRateLimiter(10, time.Minute),
	}
	r.Route("/api/v1/graph", func(r chi.Router) {
		r.Post("/query", h.handleNLQuery)
	})
}

// nlQueryRequest is the request body for NL queries.
type nlQueryRequest struct {
	Question string `json:"question"`
}

// nlQueryResponse is the response body for NL queries.
type nlQueryResponse struct {
	Answer     string           `json:"answer"`
	Cypher     string           `json:"cypher"`
	Nodes      []map[string]any `json:"nodes"`
	Confidence float64          `json:"confidence"`
	QueryType  string           `json:"query_type"`
}

func (h *NLQueryHandler) handleNLQuery(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "missing-org", "organization context required")
		return
	}

	// Rate limit check.
	if !h.limiter.allow(orgID) {
		WriteProblem(w, http.StatusTooManyRequests, "rate-limited",
			"NL query rate limit exceeded. Please wait before querying again.")
		return
	}

	var req nlQueryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-body", "request body must be valid JSON")
		return
	}

	if req.Question == "" {
		WriteProblem(w, http.StatusBadRequest, "empty-question", "question field is required")
		return
	}

	// Apply 10s timeout for query execution.
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	result, err := h.engine.ExecuteNLQuery(ctx, req.Question, orgID)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, pe.Type, pe.Detail)
		return
	}

	resp := nlQueryResponse{
		Answer:     result.Answer,
		Cypher:     result.CypherQuery,
		Nodes:      result.Nodes,
		Confidence: result.Confidence,
		QueryType:  string(result.QueryType),
	}

	WriteJSON(w, http.StatusOK, resp)
}

// ---------------------------------------------------------------------------
// Simple in-memory rate limiter (per org, sliding window)
// ---------------------------------------------------------------------------

type rateLimiter struct {
	mu       sync.Mutex
	limit    int
	window   time.Duration
	requests map[uuid.UUID][]time.Time
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{
		limit:    limit,
		window:   window,
		requests: make(map[uuid.UUID][]time.Time),
	}
}

func (rl *rateLimiter) allow(orgID uuid.UUID) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-rl.window)

	// Prune expired entries.
	times := rl.requests[orgID]
	valid := times[:0]
	for _, t := range times {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}

	if len(valid) >= rl.limit {
		rl.requests[orgID] = valid
		return false
	}

	rl.requests[orgID] = append(valid, now)
	return true
}
