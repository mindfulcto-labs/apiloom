package a2a

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/mcp"
)

// AgentStore is the interface required by the A2A handler to look up agents.
// Defined in consumer package per interfaces-in-consumer-package convention.
type AgentStore interface {
	// ListActiveAgents lists all active agents (used for authentication).
	ListActiveAgents(ctx context.Context) ([]*domain.Agent, error)
	// GetAgentByID returns a specific agent by ID.
	GetAgentByID(ctx context.Context, id uuid.UUID) (*domain.Agent, error)
}

// maxBodyBytes is the maximum A2A request body size (10 MB).
const maxBodyBytes = 10 * 1024 * 1024

// upstreamTimeout is the timeout for proxied upstream A2A calls.
const upstreamTimeout = 30 * time.Second

// Handler implements the HTTP handler for A2A protocol endpoints:
//   - POST /a2a/{targetAgentID} — proxies an A2A call after policy checks
//   - GET /.well-known/agent.json — serves the local agent card
type Handler struct {
	mediator       *A2AMediator
	agentStore     AgentStore
	localAgentID   uuid.UUID
	upstreamClient *http.Client
	agentBaseURL   string
}

// NewHandler creates an A2A Handler.
func NewHandler(
	mediator *A2AMediator,
	agentStore AgentStore,
	localAgentID uuid.UUID,
	upstreamClient *http.Client,
	agentBaseURL string,
) *Handler {
	if upstreamClient == nil {
		upstreamClient = &http.Client{Timeout: upstreamTimeout}
	}
	return &Handler{
		mediator:       mediator,
		agentStore:     agentStore,
		localAgentID:   localAgentID,
		upstreamClient: upstreamClient,
		agentBaseURL:   agentBaseURL,
	}
}

// writeProblem writes an RFC 7807 Problem Details response.
func writeProblem(w http.ResponseWriter, status int, errType, detail string) {
	prob := domain.NewProblemError(status, errType, detail)
	body, _ := json.Marshal(prob)
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

// ServeA2A handles POST /a2a/{targetAgentID}.
// It authenticates the caller, runs mediation policy checks, and proxies
// the request to the target agent's endpoint with an extended call chain.
func (h *Handler) ServeA2A(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Step 1: Extract and validate targetAgentID from URL path (last segment).
	pathSegments := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")
	rawTargetID := pathSegments[len(pathSegments)-1]
	targetID, err := uuid.Parse(rawTargetID)
	if err != nil {
		writeProblem(w, http.StatusBadRequest, "invalid-target-id",
			fmt.Sprintf("target agent ID %q is not a valid UUID", rawTargetID))
		return
	}

	// Step 2: Extract API key from Authorization: Bearer <key>.
	authHeader := r.Header.Get("Authorization")
	if !strings.HasPrefix(authHeader, "Bearer ") {
		writeProblem(w, http.StatusUnauthorized, "missing-credentials",
			"Authorization header with Bearer token is required")
		return
	}
	apiKey := strings.TrimPrefix(authHeader, "Bearer ")

	// Step 3: Authenticate caller via bcrypt comparison.
	agents, err := h.agentStore.ListActiveAgents(ctx)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "auth-error",
			"failed to look up agent credentials")
		return
	}
	callerAgent := findAgentByKey(agents, apiKey)
	if callerAgent == nil {
		writeProblem(w, http.StatusUnauthorized, "invalid-credentials",
			"invalid or unknown API key")
		return
	}

	// Step 4: Parse X-FlexGW-Call-Chain header.
	callChain := mcp.ParseCallChainHeader(r.Header.Get(mcp.CallChainHeader))

	// Step 5: Run mediation (trust → rate limit → recursion).
	result := h.mediator.Mediate(ctx, callerAgent, targetID, callChain)
	if result.Denied {
		writeProblem(w, result.Code, "a2a-denied", result.Reason)
		return
	}

	// Step 6: Look up target agent.
	targetAgent, err := h.agentStore.GetAgentByID(ctx, targetID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			writeProblem(w, http.StatusNotFound, "agent-not-found",
				fmt.Sprintf("target agent %s not found", targetID))
		} else {
			writeProblem(w, http.StatusInternalServerError, "agent-lookup-error",
				"failed to look up target agent")
		}
		return
	}
	_ = targetAgent // used for routing; target URL derived from agentBaseURL

	// Step 7: Build upstream request.
	upstreamURL := h.agentBaseURL + "/a2a/" + targetID.String()
	upstreamCtx, cancel := context.WithTimeout(ctx, upstreamTimeout)
	defer cancel()

	body := io.LimitReader(r.Body, maxBodyBytes)
	upstreamReq, err := http.NewRequestWithContext(upstreamCtx, r.Method, upstreamURL, body)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "proxy-error",
			"failed to build upstream request")
		return
	}

	// Copy relevant headers from original request (strip auth and host).
	for key, vals := range r.Header {
		if strings.EqualFold(key, "Authorization") || strings.EqualFold(key, "Host") {
			continue
		}
		for _, v := range vals {
			upstreamReq.Header.Add(key, v)
		}
	}
	// Set A2A-specific headers.
	upstreamReq.Header.Set(mcp.CallChainHeader, result.ExtendedChain)
	upstreamReq.Header.Set("X-A2A-Caller-ID", callerAgent.ID.String())

	// Step 8: Execute upstream call.
	resp, err := h.upstreamClient.Do(upstreamReq)
	if err != nil {
		writeProblem(w, http.StatusBadGateway, "upstream-error",
			"upstream agent call failed")
		return
	}
	defer resp.Body.Close()

	// Step 9: Copy upstream response back (status, headers, body).
	for key, vals := range resp.Header {
		for _, v := range vals {
			w.Header().Add(key, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

// ServeAgentCard handles GET /.well-known/agent.json.
// Returns the Agent Card JSON for the local agent per A2A protocol spec.
func (h *Handler) ServeAgentCard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	localAgent, err := h.agentStore.GetAgentByID(ctx, h.localAgentID)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "agent-card-error",
			"failed to load local agent information")
		return
	}

	capabilities := localAgent.Capabilities
	if capabilities == nil {
		capabilities = []string{}
	}

	card := map[string]any{
		"name":        localAgent.Name,
		"description": localAgent.Description,
		"url":         h.agentBaseURL + "/a2a/" + localAgent.ID.String(),
		"version":     "1.0",
		"capabilities": capabilities,
		"authentication": map[string]any{
			"schemes": []string{"bearer"},
		},
	}

	body, err := json.Marshal(card)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "agent-card-error",
			"failed to serialize agent card")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "max-age=300")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(body)
}

// findAgentByKey searches active agents for one whose API key hash matches
// via bcrypt comparison. Returns nil if no match is found.
// Per security.md: uses crypto/subtle-compatible bcrypt comparison.
func findAgentByKey(agents []*domain.Agent, apiKey string) *domain.Agent {
	for _, agent := range agents {
		if agent.APIKeyHash == "" {
			continue
		}
		if err := bcrypt.CompareHashAndPassword([]byte(agent.APIKeyHash), []byte(apiKey)); err == nil {
			return agent
		}
	}
	return nil
}
