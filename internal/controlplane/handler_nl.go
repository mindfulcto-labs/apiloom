package controlplane

import (
	"encoding/json"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// ---------------------------------------------------------------------------
// NL route registration
// ---------------------------------------------------------------------------

// RegisterNLRoutes mounts the NL interface endpoints onto the given router.
// Caller is responsible for wrapping with OrgContextMiddleware.
func RegisterNLRoutes(r chi.Router) {
	h := &nlHandler{
		limiter: newNLRateLimiter(20, time.Minute),
	}
	r.Route("/api/v1/nl", func(r chi.Router) {
		r.Post("/query", h.handleQuery)
		r.Post("/actions/execute", h.handleExecute)
		r.Get("/queries/history", h.handleHistory)
		r.Post("/queries/save", h.handleSave)
	})
}

// ---------------------------------------------------------------------------
// Handler struct
// ---------------------------------------------------------------------------

type nlHandler struct {
	limiter *nlRateLimiter
}

// ---------------------------------------------------------------------------
// POST /api/v1/nl/query
// ---------------------------------------------------------------------------

type nlNewQueryRequest struct {
	Question string            `json:"question"`
	Context  map[string]string `json:"context,omitempty"`
	TurnID   string            `json:"turn_id,omitempty"`
}

func (h *nlHandler) handleQuery(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "missing-org", "organization context required")
		return
	}

	if !h.limiter.allow(orgID) {
		w.Header().Set("Retry-After", "60")
		WriteProblem(w, http.StatusTooManyRequests, "rate-limited",
			"NL query rate limit exceeded (20 per minute). Please wait before querying again.")
		return
	}

	var req nlNewQueryRequest
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20)) // 1MB limit
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "read-error", "failed to read request body")
		return
	}
	if err := json.Unmarshal(body, &req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-body", "request body must be valid JSON")
		return
	}

	q := domain.NLQuery{
		Question: req.Question,
		Context:  req.Context,
		TurnID:   req.TurnID,
	}
	if err := q.Validate(); err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-question", err.Error())
		return
	}

	// Phase 6 stub: return a deterministic mock answer with one low-risk and one high-risk action.
	// Plan 01 note: stub intentionally includes both risk levels so frontend can test both preview flows.
	answer := domain.NLAnswer{
		Answer:    "Based on traffic analysis, the payments service shows elevated latency (avg 450ms vs baseline 120ms). The upstream payment-processor backend is responding slowly during peak hours. 3 routes are affected.",
		QueryType: domain.QueryTypeGraph,
		Confidence: 0.82,
		Sources:   []string{"route:payments-api", "backend:payment-processor", "route:checkout-flow"},
		TurnID:    uuid.New().String(),
		SuggestedActions: []domain.SuggestedAction{
			{
				ID:         uuid.New().String(),
				Label:      "Increase rate limit for payments-api to reduce queue depth",
				ActionType: domain.ActionTypeRateLimitUpdate,
				Payload:    json.RawMessage(`{"route_id":"payments-api","new_limit_rps":200,"current_limit_rps":100}`),
				UndoPayload: json.RawMessage(`{"route_id":"payments-api","new_limit_rps":100,"current_limit_rps":200}`),
				RiskLevel:  domain.RiskLevelLow,
			},
			{
				ID:         uuid.New().String(),
				Label:      "Deploy circuit breaker on payment-processor backend",
				ActionType: domain.ActionTypeConfigChange,
				Payload:    json.RawMessage(`{"backend_id":"payment-processor","circuit_breaker":{"enabled":true,"threshold":0.5,"timeout_ms":5000}}`),
				UndoPayload: json.RawMessage(`{"backend_id":"payment-processor","circuit_breaker":{"enabled":false}}`),
				RiskLevel:  domain.RiskLevelHigh,
			},
		},
	}

	WriteJSON(w, http.StatusOK, answer)
}

// ---------------------------------------------------------------------------
// POST /api/v1/nl/actions/execute
// ---------------------------------------------------------------------------

type nlActionExecuteRequest struct {
	ActionID string          `json:"action_id"`
	Payload  json.RawMessage `json:"payload,omitempty"`
}

type nlActionExecuteResponse struct {
	Status   string `json:"status"`
	ActionID string `json:"action_id"`
}

func (h *nlHandler) handleExecute(w http.ResponseWriter, r *http.Request) {
	_, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "missing-org", "organization context required")
		return
	}

	var req nlActionExecuteRequest
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "read-error", "failed to read request body")
		return
	}
	if err := json.Unmarshal(body, &req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-body", "request body must be valid JSON")
		return
	}

	if req.ActionID == "" {
		WriteProblem(w, http.StatusBadRequest, "missing-action-id", "action_id is required")
		return
	}

	if _, err := uuid.Parse(req.ActionID); err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-action-id", "action_id must be a valid UUID")
		return
	}

	// Phase 6 stub: log and return queued status.
	resp := nlActionExecuteResponse{
		Status:   "queued",
		ActionID: req.ActionID,
	}
	WriteJSON(w, http.StatusOK, resp)
}

// ---------------------------------------------------------------------------
// GET /api/v1/nl/queries/history
// ---------------------------------------------------------------------------

func (h *nlHandler) handleHistory(w http.ResponseWriter, r *http.Request) {
	_, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "missing-org", "organization context required")
		return
	}

	// Phase 6 stub: history is client-side (localStorage). Return empty array.
	WriteJSON(w, http.StatusOK, []domain.QueryHistoryEntry{})
}

// ---------------------------------------------------------------------------
// POST /api/v1/nl/queries/save
// ---------------------------------------------------------------------------

type nlSaveQueryRequest struct {
	Name     string `json:"name"`
	Question string `json:"question"`
}

func (h *nlHandler) handleSave(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "missing-org", "organization context required")
		return
	}

	var req nlSaveQueryRequest
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "read-error", "failed to read request body")
		return
	}
	if err := json.Unmarshal(body, &req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "invalid-body", "request body must be valid JSON")
		return
	}

	if len(req.Name) > 100 {
		WriteProblem(w, http.StatusBadRequest, "name-too-long", "name must not exceed 100 characters")
		return
	}
	if len(req.Question) > 2000 {
		WriteProblem(w, http.StatusBadRequest, "question-too-long", "question must not exceed 2000 characters")
		return
	}

	// Phase 6 stub: return a deterministic SavedQuery with a new UUID.
	saved := domain.SavedQuery{
		ID:        uuid.New().String(),
		UserID:    "user-placeholder",
		OrgID:     orgID.String(),
		Name:      req.Name,
		Question:  req.Question,
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	WriteJSON(w, http.StatusCreated, saved)
}

// ---------------------------------------------------------------------------
// In-memory rate limiter for NL queries (per org, sliding window)
// ---------------------------------------------------------------------------

type nlRateLimiter struct {
	mu       sync.Mutex
	limit    int
	window   time.Duration
	requests map[uuid.UUID][]time.Time
}

func newNLRateLimiter(limit int, window time.Duration) *nlRateLimiter {
	return &nlRateLimiter{
		limit:    limit,
		window:   window,
		requests: make(map[uuid.UUID][]time.Time),
	}
}

func (rl *nlRateLimiter) allow(orgID uuid.UUID) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-rl.window)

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
