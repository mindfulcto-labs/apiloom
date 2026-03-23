package controlplane

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/block/featureflags"
	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/governance"
)

// ---------------------------------------------------------------------------
// Mock ScorecardStore
// ---------------------------------------------------------------------------

type mockScorecardStore struct {
	blocks     map[string][]string
	hasSpec    map[string]bool
	hasDesc    map[string]bool
	hasEx      map[string]bool
	apisByTeam map[string][]string
}

func newMockScorecardStore() *mockScorecardStore {
	return &mockScorecardStore{
		blocks:     make(map[string][]string),
		hasSpec:    make(map[string]bool),
		hasDesc:    make(map[string]bool),
		hasEx:      make(map[string]bool),
		apisByTeam: make(map[string][]string),
	}
}

func (m *mockScorecardStore) ListBlocksForAPI(_ context.Context, apiID string) ([]string, error) {
	return m.blocks[apiID], nil
}

func (m *mockScorecardStore) HasOpenAPISpec(_ context.Context, apiID string) (bool, error) {
	return m.hasSpec[apiID], nil
}

func (m *mockScorecardStore) HasExamples(_ context.Context, apiID string) (bool, error) {
	return m.hasEx[apiID], nil
}

func (m *mockScorecardStore) HasDescription(_ context.Context, apiID string) (bool, error) {
	return m.hasDesc[apiID], nil
}

func (m *mockScorecardStore) TestCoverage(_ context.Context, _ string) (float64, bool, error) {
	return 0.8, true, nil
}

func (m *mockScorecardStore) ListAPIIDsForTeam(_ context.Context, teamID string) ([]string, error) {
	return m.apisByTeam[teamID], nil
}

// ---------------------------------------------------------------------------
// Mock NamingAnalyzer
// ---------------------------------------------------------------------------

type mockNamingAnalyzer struct {
	results []governance.NamingInconsistency
}

func (m *mockNamingAnalyzer) Analyze(_ context.Context) ([]governance.NamingInconsistency, error) {
	return m.results, nil
}

// ---------------------------------------------------------------------------
// Mock AgentCardStore
// ---------------------------------------------------------------------------

type mockAgentCardStore struct {
	cards map[string]*agentCard
}

func newMockAgentCardStore() *mockAgentCardStore {
	return &mockAgentCardStore{cards: make(map[string]*agentCard)}
}

func (m *mockAgentCardStore) GetAgentCard(_ context.Context, agentID string) (*agentCard, error) {
	card, ok := m.cards[agentID]
	if !ok {
		return nil, errAgentCardNotFound
	}
	return card, nil
}

func (m *mockAgentCardStore) UpsertAgentCard(_ context.Context, card *agentCard) error {
	m.cards[card.AgentID] = card
	return nil
}

// ---------------------------------------------------------------------------
// Mock FeatureFlagCRUDStore
// ---------------------------------------------------------------------------

type mockFlagCRUDStore struct {
	flags []featureflags.FeatureFlag
}

func (m *mockFlagCRUDStore) ListFlags(_ context.Context, orgID string) ([]featureflags.FeatureFlag, error) {
	var result []featureflags.FeatureFlag
	for _, f := range m.flags {
		if f.OrgID == orgID || f.OrgID == "" {
			result = append(result, f)
		}
	}
	if result == nil {
		result = []featureflags.FeatureFlag{}
	}
	return result, nil
}

func (m *mockFlagCRUDStore) CreateFlag(_ context.Context, flag featureflags.FeatureFlag) error {
	m.flags = append(m.flags, flag)
	return nil
}

func (m *mockFlagCRUDStore) UpdateFlag(_ context.Context, flag featureflags.FeatureFlag) error {
	for i, f := range m.flags {
		if f.Key == flag.Key {
			m.flags[i] = flag
			return nil
		}
	}
	return errFlagNotFound
}

func (m *mockFlagCRUDStore) DeleteFlag(_ context.Context, key string) error {
	for i, f := range m.flags {
		if f.Key == key {
			m.flags = append(m.flags[:i], m.flags[i+1:]...)
			return nil
		}
	}
	return errFlagNotFound
}

// ---------------------------------------------------------------------------
// Test helpers
// ---------------------------------------------------------------------------

func newGovernanceTestRouter(t *testing.T) (*chi.Mux, *mockScorecardStore, *mockNamingAnalyzer, *mockAgentCardStore, *mockFlagCRUDStore) {
	t.Helper()

	scorecardStore := newMockScorecardStore()
	namingAnalyzer := &mockNamingAnalyzer{}
	agentCardStore := newMockAgentCardStore()
	flagStore := &mockFlagCRUDStore{}

	scorecardSvc := governance.NewScorecardService(scorecardStore)
	handler := NewGovernanceHandler(scorecardSvc, namingAnalyzer, agentCardStore, flagStore)

	r := chi.NewRouter()
	orgID := uuid.New()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := config.ContextWithOrg(req.Context(), orgID)
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	handler.RegisterGovernanceRoutes(r)

	return r, scorecardStore, namingAnalyzer, agentCardStore, flagStore
}

// ---------------------------------------------------------------------------
// TestGovernanceHandler_Scorecards
// ---------------------------------------------------------------------------

func TestGovernanceHandler_Scorecards(t *testing.T) {
	t.Parallel()

	r, store, _, _, _ := newGovernanceTestRouter(t)

	// Seed a team with one API.
	store.apisByTeam["team-alpha"] = []string{"api-1"}
	store.blocks["api-1"] = []string{"jwt-auth", "rate-limit"}
	store.hasSpec["api-1"] = true
	store.hasDesc["api-1"] = true
	store.hasEx["api-1"] = true

	t.Run("list all scorecards returns 200", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/governance/scorecards", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		var resp []governance.TeamScorecard
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	})

	t.Run("get team scorecard returns 200 with per-API breakdown", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/governance/scorecards/team-alpha", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		var ts governance.TeamScorecard
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &ts))
		assert.Equal(t, "team-alpha", ts.TeamID)
		require.Len(t, ts.APIs, 1)
		assert.Equal(t, "api-1", ts.APIs[0].APIID)
		assert.Greater(t, ts.APIs[0].Overall, 0.0)
	})
}

// ---------------------------------------------------------------------------
// TestGovernanceHandler_Naming
// ---------------------------------------------------------------------------

func TestGovernanceHandler_Naming(t *testing.T) {
	t.Parallel()

	r, _, namingAnalyzer, _, _ := newGovernanceTestRouter(t)

	namingAnalyzer.results = []governance.NamingInconsistency{
		{
			Concept: "userid",
			Styles:  []governance.NamingStyle{governance.CamelCase, governance.SnakeCase},
			Usages: []governance.NamingUsage{
				{APIID: "api-1", FieldName: "userId", Style: governance.CamelCase},
				{APIID: "api-2", FieldName: "user_id", Style: governance.SnakeCase},
				{APIID: "api-3", FieldName: "user_id", Style: governance.SnakeCase},
			},
		},
	}

	t.Run("GET /governance/naming returns inconsistencies", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/governance/naming", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		var results []governance.NamingInconsistency
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &results))
		require.Len(t, results, 1)
		assert.Equal(t, "userid", results[0].Concept)
	})
}

// ---------------------------------------------------------------------------
// TestGovernanceHandler_AgentCard
// ---------------------------------------------------------------------------

func TestGovernanceHandler_AgentCard(t *testing.T) {
	t.Parallel()

	r, _, _, agentCardStore, _ := newGovernanceTestRouter(t)

	agentID := uuid.New().String()

	t.Run("GET agent card not found returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/agents/"+agentID+"/card", nil)
		req.Header.Set("X-Agent-ID", agentID)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("POST upsert agent card returns 200", func(t *testing.T) {
		card := agentCard{
			AgentID:     agentID,
			DisplayName: "Research Assistant",
			Capabilities: []agentCapability{
				{Name: "search_web", Description: "Searches the web", PricePerCall: 0.001},
			},
			SLA: agentSLA{Availability: 0.99, LatencyP95Ms: 500},
		}
		body, _ := json.Marshal(card)
		req := httptest.NewRequest(http.MethodPost, "/agents/"+agentID+"/card", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		// Caller is the agent itself — BOLA prevention passes.
		req.Header.Set("X-Agent-ID", agentID)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("GET agent card after upsert returns 200", func(t *testing.T) {
		agentCardStore.cards[agentID] = &agentCard{AgentID: agentID, DisplayName: "Test Agent"}
		req := httptest.NewRequest(http.MethodGet, "/agents/"+agentID+"/card", nil)
		req.Header.Set("X-Agent-ID", agentID)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		var card agentCard
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &card))
		assert.Equal(t, agentID, card.AgentID)
	})

	t.Run("POST upsert card with wrong agent ID is forbidden (BOLA prevention)", func(t *testing.T) {
		otherAgentID := uuid.New().String()
		card := agentCard{AgentID: otherAgentID, DisplayName: "Other Agent"}
		body, _ := json.Marshal(card)
		// X-Agent-ID does NOT match the URL agentID — BOLA: caller tries to write another agent's card.
		req := httptest.NewRequest(http.MethodPost, "/agents/"+otherAgentID+"/card", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Agent-ID", agentID) // different caller
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusForbidden, w.Code)
	})

	t.Run("GET agent card for different agent without admin scope is forbidden (BOLA)", func(t *testing.T) {
		otherAgent := uuid.New().String()
		agentCardStore.cards[otherAgent] = &agentCard{AgentID: otherAgent, DisplayName: "Other Agent"}
		req := httptest.NewRequest(http.MethodGet, "/agents/"+otherAgent+"/card", nil)
		req.Header.Set("X-Agent-ID", agentID) // not the owner
		// No X-Admin-Scope header → must be denied
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusForbidden, w.Code)
	})
}

// ---------------------------------------------------------------------------
// TestGovernanceHandler_FeatureFlags
// ---------------------------------------------------------------------------

func TestGovernanceHandler_FeatureFlags(t *testing.T) {
	t.Parallel()

	r, _, _, _, flagStore := newGovernanceTestRouter(t)

	t.Run("GET feature-flags returns empty list", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/feature-flags", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		var flags []featureflags.FeatureFlag
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &flags))
		assert.NotNil(t, flags)
	})

	t.Run("POST feature-flags creates flag", func(t *testing.T) {
		body := `{"key":"new-agent-ui","enabled":true,"rollout":1.0}`
		req := httptest.NewRequest(http.MethodPost, "/feature-flags", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusCreated, w.Code)
	})

	t.Run("PATCH feature-flags/{key} updates flag", func(t *testing.T) {
		flagStore.flags = []featureflags.FeatureFlag{{Key: "my-flag", Enabled: true, Rollout: 1.0}}
		body := `{"enabled":false,"rollout":0.5}`
		req := httptest.NewRequest(http.MethodPatch, "/feature-flags/my-flag", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("DELETE feature-flags/{key} deletes flag", func(t *testing.T) {
		flagStore.flags = []featureflags.FeatureFlag{{Key: "old-flag", Enabled: true, Rollout: 1.0}}
		req := httptest.NewRequest(http.MethodDelete, "/feature-flags/old-flag", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusNoContent, w.Code)
	})

	t.Run("DELETE feature-flags/{key} not found returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/feature-flags/nonexistent", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}
