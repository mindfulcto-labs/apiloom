package a2a

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/mcp"
)

// mockAgentStore is a simple AgentLookup for tests.
type mockAgentStore struct {
	agents []*domain.Agent
}

func (m *mockAgentStore) ListActiveAgents(_ context.Context) ([]*domain.Agent, error) {
	return m.agents, nil
}

func (m *mockAgentStore) GetAgentByID(_ context.Context, id uuid.UUID) (*domain.Agent, error) {
	for _, a := range m.agents {
		if a.ID == id {
			return a, nil
		}
	}
	return nil, domain.ErrNotFound
}

func newTestHandler(t *testing.T, upstream *httptest.Server) (*Handler, *domain.Agent, *domain.Agent) {
	t.Helper()

	callerID := uuid.New()
	targetID := uuid.New()

	caller := &domain.Agent{
		ID:           callerID,
		OrgID:        uuid.New(),
		Name:         "caller-agent",
		TrustLevel:   domain.TrustElevated,
		Status:       domain.AgentActive,
		Capabilities: []string{"search"},
		// bcrypt hash of "test-api-key" at min cost for test speed.
		APIKeyHash:   "$2a$04$wbMCEFVEoYk9OY7v22BMkOi3mc.M3bVc40HCrkOuh4JkFN35xpzYi",
	}

	target := &domain.Agent{
		ID:           targetID,
		OrgID:        caller.OrgID,
		Name:         "target-agent",
		TrustLevel:   domain.TrustBasic,
		Status:       domain.AgentActive,
		Capabilities: []string{"execute"},
	}

	store := &mockAgentStore{agents: []*domain.Agent{caller, target}}

	trust := NewInMemoryTrustStore()
	_ = trust.UpsertPolicy(context.Background(), &AgentPairPolicy{
		CallerID:            callerID,
		TargetID:            targetID,
		MinCallerTrustLevel: domain.TrustBasic,
	})

	rl := NewMemoryPairRateLimiter(100)
	detector := mcp.NewRecursionDetector(3)

	var upstreamURL string
	if upstream != nil {
		upstreamURL = upstream.URL
	}

	cfg := MediatorConfig{MaxIterations: 3, AgentBaseURL: "http://localhost:8080"}
	mediator := NewA2AMediator(trust, rl, detector, cfg)
	handler := NewHandler(mediator, store, callerID, http.DefaultClient, upstreamURL)

	return handler, caller, target
}

func TestHandler_MissingAuthHeader(t *testing.T) {
	t.Parallel()

	handler, _, target := newTestHandler(t, nil)

	req := httptest.NewRequest(http.MethodPost, "/a2a/"+target.ID.String(), strings.NewReader("{}"))
	w := httptest.NewRecorder()
	handler.ServeA2A(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Equal(t, "application/problem+json", w.Header().Get("Content-Type"))
}

func TestHandler_InvalidTargetAgentID(t *testing.T) {
	t.Parallel()

	handler, _, _ := newTestHandler(t, nil)

	req := httptest.NewRequest(http.MethodPost, "/a2a/not-a-uuid", strings.NewReader("{}"))
	req.Header.Set("Authorization", "Bearer test-api-key")
	w := httptest.NewRecorder()
	handler.ServeA2A(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestHandler_UnauthorizedPair(t *testing.T) {
	t.Parallel()

	callerID := uuid.New()
	unauthorizedTargetID := uuid.New()

	caller := &domain.Agent{
		ID:           callerID,
		Name:         "caller",
		TrustLevel:   domain.TrustElevated,
		Status:       domain.AgentActive,
		Capabilities: []string{},
		// bcrypt hash of "test-api-key" at min cost for test speed.
		APIKeyHash:   "$2a$04$wbMCEFVEoYk9OY7v22BMkOi3mc.M3bVc40HCrkOuh4JkFN35xpzYi", // "test-api-key"
	}
	unauthorizedTarget := &domain.Agent{
		ID:           unauthorizedTargetID,
		Name:         "target",
		TrustLevel:   domain.TrustBasic,
		Status:       domain.AgentActive,
		Capabilities: []string{},
	}

	store := &mockAgentStore{agents: []*domain.Agent{caller, unauthorizedTarget}}
	trust := NewInMemoryTrustStore() // No policy = default deny.
	rl := NewMemoryPairRateLimiter(100)
	detector := mcp.NewRecursionDetector(3)
	cfg := MediatorConfig{MaxIterations: 3}
	mediator := NewA2AMediator(trust, rl, detector, cfg)
	handler := NewHandler(mediator, store, callerID, http.DefaultClient, "http://localhost:8080")

	req := httptest.NewRequest(http.MethodPost, "/a2a/"+unauthorizedTargetID.String(), strings.NewReader("{}"))
	req.Header.Set("Authorization", "Bearer test-api-key")
	w := httptest.NewRecorder()
	handler.ServeA2A(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
	assert.Equal(t, "application/problem+json", w.Header().Get("Content-Type"))
}

func TestHandler_RateLimited(t *testing.T) {
	t.Parallel()

	callerID := uuid.New()
	targetID := uuid.New()

	caller := &domain.Agent{
		ID:           callerID,
		Name:         "caller",
		TrustLevel:   domain.TrustElevated,
		Status:       domain.AgentActive,
		Capabilities: []string{},
		// bcrypt hash of "test-api-key" at min cost for test speed.
		APIKeyHash:   "$2a$04$wbMCEFVEoYk9OY7v22BMkOi3mc.M3bVc40HCrkOuh4JkFN35xpzYi",
	}
	target := &domain.Agent{
		ID:           targetID,
		Name:         "target",
		TrustLevel:   domain.TrustBasic,
		Status:       domain.AgentActive,
		Capabilities: []string{},
	}

	store := &mockAgentStore{agents: []*domain.Agent{caller, target}}
	trust := NewInMemoryTrustStore()
	_ = trust.UpsertPolicy(context.Background(), &AgentPairPolicy{
		CallerID:            callerID,
		TargetID:            targetID,
		MinCallerTrustLevel: domain.TrustBasic,
	})
	rl := NewMemoryPairRateLimiter(0) // 0 = always deny.
	detector := mcp.NewRecursionDetector(3)
	cfg := MediatorConfig{MaxIterations: 3}
	mediator := NewA2AMediator(trust, rl, detector, cfg)
	handler := NewHandler(mediator, store, callerID, http.DefaultClient, "http://localhost:8080")

	req := httptest.NewRequest(http.MethodPost, "/a2a/"+targetID.String(), strings.NewReader("{}"))
	req.Header.Set("Authorization", "Bearer test-api-key")
	w := httptest.NewRecorder()
	handler.ServeA2A(w, req)

	assert.Equal(t, http.StatusTooManyRequests, w.Code)
}

func TestHandler_SuccessProxiesWithChainHeader(t *testing.T) {
	t.Parallel()

	var receivedChain string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedChain = r.Header.Get("X-FlexGW-Call-Chain")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	defer upstream.Close()

	handler, _, target := newTestHandler(t, upstream)

	req := httptest.NewRequest(http.MethodPost, "/a2a/"+target.ID.String(), strings.NewReader(`{"task":"do something"}`))
	req.Header.Set("Authorization", "Bearer test-api-key")
	w := httptest.NewRecorder()
	handler.ServeA2A(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, receivedChain, target.ID.String())
}

func TestHandler_AgentCard(t *testing.T) {
	t.Parallel()

	handler, localAgent, _ := newTestHandler(t, nil)

	req := httptest.NewRequest(http.MethodGet, "/.well-known/agent.json", nil)
	w := httptest.NewRecorder()
	handler.ServeAgentCard(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var card map[string]any
	err := json.Unmarshal(w.Body.Bytes(), &card)
	require.NoError(t, err)

	assert.Equal(t, localAgent.Name, card["name"])
	assert.Equal(t, "1.0", card["version"])

	auth, ok := card["authentication"].(map[string]any)
	require.True(t, ok)
	schemes, ok := auth["schemes"].([]any)
	require.True(t, ok)
	assert.Equal(t, "bearer", schemes[0])
}
