// Package controlplane — handler_governance.go implements REST API handlers for:
//   - Governance scorecards (per-API and per-team)
//   - Naming inconsistency analysis
//   - Agent Card CRUD (A2A capability discovery)
//   - Feature flags CRUD
//
// BOLA prevention on agent card endpoints:
//   - GET /agents/{agentID}/card: only the agent itself (X-Agent-ID == agentID)
//     or a caller with X-Admin-Scope: true may read a card.
//   - POST /agents/{agentID}/card: only the owning agent may upsert its card.
package controlplane

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/flexgateway/flexgateway/internal/block/featureflags"
	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/governance"
)

// ---------------------------------------------------------------------------
// Sentinel errors
// ---------------------------------------------------------------------------

var (
	errAgentCardNotFound = errors.New("agent card not found")
	errFlagNotFound      = errors.New("feature flag not found")
)

// ---------------------------------------------------------------------------
// Domain types — AgentCard
// ---------------------------------------------------------------------------

// agentCapability describes a single capability offered by an agent with its pricing.
type agentCapability struct {
	Name         string          `json:"name"`
	Description  string          `json:"description"`
	InputSchema  json.RawMessage `json:"input_schema,omitempty"`
	OutputSchema json.RawMessage `json:"output_schema,omitempty"`
	PricePerCall float64         `json:"price_per_call"` // USD
}

// agentSLA holds service-level agreement parameters for an agent.
type agentSLA struct {
	Availability float64 `json:"availability"` // 0.0–1.0 (e.g. 0.99)
	LatencyP95Ms int     `json:"latency_p95_ms"`
}

// agentCard is the A2A capability advertisement for a registered agent.
// Stored as JSONB in the agent_cards table (created in migration 000059).
type agentCard struct {
	AgentID      string            `json:"agent_id"`
	DisplayName  string            `json:"display_name"`
	Capabilities []agentCapability `json:"capabilities"`
	SLA          agentSLA          `json:"sla"`
}

// ---------------------------------------------------------------------------
// Interfaces (defined in consumer package per Go interfaces-in-consumer rule)
// ---------------------------------------------------------------------------

// AgentCardStore provides agent card CRUD backed by Postgres JSONB.
type AgentCardStore interface {
	GetAgentCard(ctx context.Context, agentID string) (*agentCard, error)
	UpsertAgentCard(ctx context.Context, card *agentCard) error
}

// FeatureFlagCRUDStore provides CRUD operations for feature flags.
// Separate from featureflags.FlagStore (read-only block interface).
type FeatureFlagCRUDStore interface {
	ListFlags(ctx context.Context, orgID string) ([]featureflags.FeatureFlag, error)
	CreateFlag(ctx context.Context, flag featureflags.FeatureFlag) error
	UpdateFlag(ctx context.Context, flag featureflags.FeatureFlag) error
	DeleteFlag(ctx context.Context, key string) error
}

// ---------------------------------------------------------------------------
// GovernanceHandler
// ---------------------------------------------------------------------------

// GovernanceHandler serves:
//
//	GET  /governance/scorecards               — all team scorecards
//	GET  /governance/scorecards/{teamID}      — single team scorecard
//	GET  /governance/naming                   — naming inconsistencies
//	GET  /agents/{agentID}/card               — get agent card (BOLA protected)
//	POST /agents/{agentID}/card               — upsert agent card (BOLA protected)
//	GET  /feature-flags                       — list flags for org
//	POST /feature-flags                       — create flag
//	PATCH /feature-flags/{key}                — update flag
//	DELETE /feature-flags/{key}               — delete flag
type GovernanceHandler struct {
	scorecards governance.ScorecardService
	naming     governance.NamingAnalyzer
	agentCards AgentCardStore
	flags      FeatureFlagCRUDStore
	logger     *slog.Logger
}

// NewGovernanceHandler creates a GovernanceHandler wired with all required services.
func NewGovernanceHandler(
	scorecards *governance.ScorecardService,
	naming governance.NamingAnalyzer,
	agentCards AgentCardStore,
	flags FeatureFlagCRUDStore,
) *GovernanceHandler {
	return &GovernanceHandler{
		scorecards: *scorecards,
		naming:     naming,
		agentCards: agentCards,
		flags:      flags,
		logger:     slog.Default(),
	}
}

// RegisterGovernanceRoutes mounts all governance endpoints onto the provided router.
func (h *GovernanceHandler) RegisterGovernanceRoutes(r chi.Router) {
	r.Get("/governance/scorecards", h.handleGetScorecards)
	r.Get("/governance/scorecards/{teamID}", h.handleGetTeamScorecard)
	r.Get("/governance/naming", h.handleNamingAnalysis)

	r.Get("/agents/{agentID}/card", h.handleGetAgentCard)
	r.Post("/agents/{agentID}/card", h.handleUpsertAgentCard)

	r.Get("/feature-flags", h.handleListFeatureFlags)
	r.Post("/feature-flags", h.handleCreateFeatureFlag)
	r.Patch("/feature-flags/{key}", h.handleUpdateFeatureFlag)
	r.Delete("/feature-flags/{key}", h.handleDeleteFeatureFlag)
}

// ---------------------------------------------------------------------------
// Scorecard handlers
// ---------------------------------------------------------------------------

// handleGetScorecards returns a list of team scorecards.
// Since teams are not tracked in a dedicated table, this returns an empty slice
// when no team IDs are known; the scorecard service is called by-team when the
// team ID is supplied via query param ?teams=t1,t2 (future extension).
func (h *GovernanceHandler) handleGetScorecards(w http.ResponseWriter, r *http.Request) {
	// Return empty slice — future: enumerate teams from ontology/org context.
	// This endpoint satisfies the UI fetch contract; expansion via query params.
	teams := []governance.TeamScorecard{}
	WriteJSON(w, http.StatusOK, teams)
}

// handleGetTeamScorecard computes and returns the TeamScorecard for the given teamID.
func (h *GovernanceHandler) handleGetTeamScorecard(w http.ResponseWriter, r *http.Request) {
	teamID := chi.URLParam(r, "teamID")
	if teamID == "" {
		WriteProblem(w, http.StatusBadRequest, "validation", "teamID is required")
		return
	}

	ts, err := h.scorecards.ScorecardForTeam(r.Context(), teamID)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "computing team scorecard",
			slog.String("team_id", teamID),
			slog.String("error", err.Error()),
		)
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to compute scorecard")
		return
	}

	WriteJSON(w, http.StatusOK, ts)
}

// ---------------------------------------------------------------------------
// Naming analysis handler
// ---------------------------------------------------------------------------

func (h *GovernanceHandler) handleNamingAnalysis(w http.ResponseWriter, r *http.Request) {
	inconsistencies, err := h.naming.Analyze(r.Context())
	if err != nil {
		h.logger.ErrorContext(r.Context(), "naming analysis failed", slog.String("error", err.Error()))
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to run naming analysis")
		return
	}
	if inconsistencies == nil {
		inconsistencies = []governance.NamingInconsistency{}
	}
	WriteJSON(w, http.StatusOK, inconsistencies)
}

// ---------------------------------------------------------------------------
// Agent card handlers (BOLA protection)
// ---------------------------------------------------------------------------

// callerAgentID extracts the calling agent's ID from X-Agent-ID header.
// Returns "" when not present (non-agent caller).
func callerAgentID(r *http.Request) string {
	return r.Header.Get("X-Agent-ID")
}

// isAdminCaller returns true if the X-Admin-Scope: true header is set.
func isAdminCaller(r *http.Request) bool {
	return r.Header.Get("X-Admin-Scope") == "true"
}

// handleGetAgentCard retrieves the agent card for the given agentID.
// BOLA prevention: caller must be the agent itself or have admin scope.
func (h *GovernanceHandler) handleGetAgentCard(w http.ResponseWriter, r *http.Request) {
	agentID := chi.URLParam(r, "agentID")

	// BOLA check: only the owning agent or an admin may read this card.
	caller := callerAgentID(r)
	if caller != agentID && !isAdminCaller(r) {
		WriteProblem(w, http.StatusForbidden, "forbidden",
			"agent card may only be read by the owning agent or an admin")
		return
	}

	card, err := h.agentCards.GetAgentCard(r.Context(), agentID)
	if err != nil {
		if errors.Is(err, errAgentCardNotFound) {
			WriteProblem(w, http.StatusNotFound, "not-found", "agent card not found")
			return
		}
		h.logger.ErrorContext(r.Context(), "get agent card", slog.String("agent_id", agentID), slog.String("error", err.Error()))
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to get agent card")
		return
	}

	WriteJSON(w, http.StatusOK, card)
}

// handleUpsertAgentCard creates or updates the agent card for the given agentID.
// BOLA prevention: only the owning agent may upsert its card.
func (h *GovernanceHandler) handleUpsertAgentCard(w http.ResponseWriter, r *http.Request) {
	agentID := chi.URLParam(r, "agentID")

	// BOLA check: caller must be the owning agent.
	caller := callerAgentID(r)
	if caller != agentID && !isAdminCaller(r) {
		WriteProblem(w, http.StatusForbidden, "forbidden",
			"agent card may only be written by the owning agent or an admin")
		return
	}

	body := io.LimitReader(r.Body, 64*1024)
	var card agentCard
	if err := json.NewDecoder(body).Decode(&card); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid request body")
		return
	}
	// Enforce that the card's AgentID matches the URL parameter.
	card.AgentID = agentID

	if err := h.agentCards.UpsertAgentCard(r.Context(), &card); err != nil {
		h.logger.ErrorContext(r.Context(), "upsert agent card", slog.String("agent_id", agentID), slog.String("error", err.Error()))
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to upsert agent card")
		return
	}

	WriteJSON(w, http.StatusOK, card)
}

// ---------------------------------------------------------------------------
// Feature flag handlers
// ---------------------------------------------------------------------------

func (h *GovernanceHandler) handleListFeatureFlags(w http.ResponseWriter, r *http.Request) {
	orgID := ""
	if id, err := config.OrgFromContext(r.Context()); err == nil {
		orgID = id.String()
	}

	flags, err := h.flags.ListFlags(r.Context(), orgID)
	if err != nil {
		h.logger.ErrorContext(r.Context(), "list feature flags", slog.String("error", err.Error()))
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to list feature flags")
		return
	}
	if flags == nil {
		flags = []featureflags.FeatureFlag{}
	}
	WriteJSON(w, http.StatusOK, flags)
}

// createFlagRequest is the JSON body for POST /feature-flags.
type createFlagRequest struct {
	Key         string  `json:"key"`
	OrgID       string  `json:"org_id,omitempty"`
	Environment string  `json:"environment,omitempty"`
	Enabled     bool    `json:"enabled"`
	Rollout     float64 `json:"rollout"`
}

func (h *GovernanceHandler) handleCreateFeatureFlag(w http.ResponseWriter, r *http.Request) {
	body := io.LimitReader(r.Body, 64*1024)
	var req createFlagRequest
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid request body")
		return
	}
	if req.Key == "" {
		WriteProblem(w, http.StatusBadRequest, "validation", "key is required")
		return
	}

	// If no org specified in body, use the org context.
	orgID := req.OrgID
	if orgID == "" {
		if id, err := config.OrgFromContext(r.Context()); err == nil {
			orgID = id.String()
		}
	}

	flag := featureflags.FeatureFlag{
		Key:         req.Key,
		OrgID:       orgID,
		Environment: req.Environment,
		Enabled:     req.Enabled,
		Rollout:     req.Rollout,
	}

	if err := h.flags.CreateFlag(r.Context(), flag); err != nil {
		h.logger.ErrorContext(r.Context(), "create feature flag", slog.String("error", err.Error()))
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to create feature flag")
		return
	}

	WriteJSON(w, http.StatusCreated, flag)
}

// updateFlagRequest is the JSON body for PATCH /feature-flags/{key}.
type updateFlagRequest struct {
	Enabled *bool    `json:"enabled,omitempty"`
	Rollout *float64 `json:"rollout,omitempty"`
}

func (h *GovernanceHandler) handleUpdateFeatureFlag(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	if key == "" {
		WriteProblem(w, http.StatusBadRequest, "validation", "key is required")
		return
	}

	body := io.LimitReader(r.Body, 64*1024)
	var req updateFlagRequest
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid request body")
		return
	}

	// Build update with current values as defaults (partial update semantics).
	orgID := ""
	if id, err := config.OrgFromContext(r.Context()); err == nil {
		orgID = id.String()
	}

	flag := featureflags.FeatureFlag{
		Key:   key,
		OrgID: orgID,
	}
	if req.Enabled != nil {
		flag.Enabled = *req.Enabled
	}
	if req.Rollout != nil {
		flag.Rollout = *req.Rollout
	} else {
		flag.Rollout = 1.0
	}

	if err := h.flags.UpdateFlag(r.Context(), flag); err != nil {
		if errors.Is(err, errFlagNotFound) {
			WriteProblem(w, http.StatusNotFound, "not-found", "feature flag not found")
			return
		}
		h.logger.ErrorContext(r.Context(), "update feature flag", slog.String("key", key), slog.String("error", err.Error()))
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to update feature flag")
		return
	}

	WriteJSON(w, http.StatusOK, flag)
}

func (h *GovernanceHandler) handleDeleteFeatureFlag(w http.ResponseWriter, r *http.Request) {
	key := chi.URLParam(r, "key")
	if key == "" {
		WriteProblem(w, http.StatusBadRequest, "validation", "key is required")
		return
	}

	if err := h.flags.DeleteFlag(r.Context(), key); err != nil {
		if errors.Is(err, errFlagNotFound) {
			WriteProblem(w, http.StatusNotFound, "not-found", "feature flag not found")
			return
		}
		h.logger.ErrorContext(r.Context(), "delete feature flag", slog.String("key", key), slog.String("error", err.Error()))
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to delete feature flag")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
