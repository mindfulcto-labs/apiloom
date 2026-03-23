package controlplane

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/audit"
	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
)

// --- Mock agent store ---

type mockAgentStore struct {
	createFunc       func(ctx context.Context, agent *domain.Agent) error
	getFunc          func(ctx context.Context, id uuid.UUID) (*domain.Agent, error)
	getByNameFunc    func(ctx context.Context, orgID uuid.UUID, name string) (*domain.Agent, error)
	listFunc         func(ctx context.Context, filter AgentListFilter, params ListParams) (*PagedResponse[domain.Agent], error)
	updateFunc       func(ctx context.Context, id uuid.UUID, req UpdateAgentRequest) (*domain.Agent, error)
	updateStatusFunc func(ctx context.Context, id uuid.UUID, newStatus domain.AgentStatus) (*domain.Agent, error)
}

func (m *mockAgentStore) Create(ctx context.Context, agent *domain.Agent) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, agent)
	}
	return nil
}

func (m *mockAgentStore) Get(ctx context.Context, id uuid.UUID) (*domain.Agent, error) {
	if m.getFunc != nil {
		return m.getFunc(ctx, id)
	}
	return nil, fmt.Errorf("agent %s: %w", id, domain.ErrNotFound)
}

func (m *mockAgentStore) GetByName(ctx context.Context, orgID uuid.UUID, name string) (*domain.Agent, error) {
	if m.getByNameFunc != nil {
		return m.getByNameFunc(ctx, orgID, name)
	}
	return nil, fmt.Errorf("not implemented")
}

func (m *mockAgentStore) List(ctx context.Context, filter AgentListFilter, params ListParams) (*PagedResponse[domain.Agent], error) {
	if m.listFunc != nil {
		return m.listFunc(ctx, filter, params)
	}
	return &PagedResponse[domain.Agent]{Data: []domain.Agent{}}, nil
}

func (m *mockAgentStore) Update(ctx context.Context, id uuid.UUID, req UpdateAgentRequest) (*domain.Agent, error) {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, id, req)
	}
	return nil, fmt.Errorf("not implemented")
}

func (m *mockAgentStore) UpdateStatus(ctx context.Context, id uuid.UUID, newStatus domain.AgentStatus) (*domain.Agent, error) {
	if m.updateStatusFunc != nil {
		return m.updateStatusFunc(ctx, id, newStatus)
	}
	return nil, fmt.Errorf("not implemented")
}

// --- Mock audit logger ---

type mockAuditLogger struct {
	entries []audit.AgentAuditEntry
	listFn  func(ctx context.Context, params audit.AuditListParams) (*audit.AuditPage, error)
}

func (m *mockAuditLogger) RecordAgentAction(_ context.Context, entry audit.AgentAuditEntry) error {
	m.entries = append(m.entries, entry)
	return nil
}

func (m *mockAuditLogger) ListAuditTrail(ctx context.Context, params audit.AuditListParams) (*audit.AuditPage, error) {
	if m.listFn != nil {
		return m.listFn(ctx, params)
	}
	return &audit.AuditPage{Data: []audit.AgentAuditEntry{}}, nil
}

// --- Test helpers ---

func agentRouter(store AgentStoreInterface, auditLog AgentAuditInterface) *chi.Mux {
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := config.ContextWithOrg(r.Context(), uuid.MustParse("00000000-0000-0000-0000-000000000001"))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	h := NewAgentHandler(store, auditLog)
	RegisterAgentRoutes(r, h)
	return r
}

// --- Tests ---

func TestAgentHandler_Create(t *testing.T) {
	t.Run("success returns 201 with api key", func(t *testing.T) {
		store := &mockAgentStore{}
		auditLog := &mockAuditLogger{}
		router := agentRouter(store, auditLog)

		body := `{"name":"test-agent","owner_id":"00000000-0000-0000-0000-000000000002","capabilities":["tool_call"],"trust_level":"basic"}`
		req := httptest.NewRequest(http.MethodPost, "/agents", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)

		var resp AgentCreateResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.NotEmpty(t, resp.APIKey, "API key should be returned once")
		assert.Equal(t, "test-agent", resp.Agent.Name)
		assert.Equal(t, domain.TrustBasic, resp.Agent.TrustLevel)
		assert.Equal(t, domain.AgentActive, resp.Agent.Status)

		// Verify audit was recorded.
		require.Len(t, auditLog.entries, 1)
		assert.Equal(t, "agent_created", auditLog.entries[0].Action)
	})

	t.Run("duplicate name returns 409", func(t *testing.T) {
		store := &mockAgentStore{
			createFunc: func(_ context.Context, _ *domain.Agent) error {
				return fmt.Errorf("agent name: %w", domain.ErrAlreadyExists)
			},
		}
		router := agentRouter(store, &mockAuditLogger{})

		body := `{"name":"duplicate-agent","owner_id":"00000000-0000-0000-0000-000000000002","capabilities":[],"trust_level":"basic"}`
		req := httptest.NewRequest(http.MethodPost, "/agents", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusConflict, w.Code)
	})

	t.Run("invalid trust level returns 400", func(t *testing.T) {
		router := agentRouter(&mockAgentStore{}, &mockAuditLogger{})

		body := `{"name":"bad-agent","owner_id":"00000000-0000-0000-0000-000000000002","capabilities":[],"trust_level":"superadmin"}`
		req := httptest.NewRequest(http.MethodPost, "/agents", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("missing name returns 400", func(t *testing.T) {
		router := agentRouter(&mockAgentStore{}, &mockAuditLogger{})

		body := `{"owner_id":"00000000-0000-0000-0000-000000000002","capabilities":[],"trust_level":"basic"}`
		req := httptest.NewRequest(http.MethodPost, "/agents", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	// AGT-01: autonomy level tests
	t.Run("create with autonomy_level medium succeeds", func(t *testing.T) {
		var capturedAgent *domain.Agent
		store := &mockAgentStore{
			createFunc: func(_ context.Context, agent *domain.Agent) error {
				capturedAgent = agent
				return nil
			},
		}
		router := agentRouter(store, &mockAuditLogger{})

		body := `{"name":"medium-agent","owner_id":"00000000-0000-0000-0000-000000000002","capabilities":[],"trust_level":"basic","autonomy_level":"medium"}`
		req := httptest.NewRequest(http.MethodPost, "/agents", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		require.NotNil(t, capturedAgent)
		assert.Equal(t, domain.AutonomyMedium, capturedAgent.AutonomyLevel)
	})

	t.Run("create with invalid autonomy_level extreme returns 400", func(t *testing.T) {
		router := agentRouter(&mockAgentStore{}, &mockAuditLogger{})

		body := `{"name":"extreme-agent","owner_id":"00000000-0000-0000-0000-000000000002","capabilities":[],"trust_level":"basic","autonomy_level":"extreme"}`
		req := httptest.NewRequest(http.MethodPost, "/agents", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("create without autonomy_level defaults to low", func(t *testing.T) {
		var capturedAgent *domain.Agent
		store := &mockAgentStore{
			createFunc: func(_ context.Context, agent *domain.Agent) error {
				capturedAgent = agent
				return nil
			},
		}
		router := agentRouter(store, &mockAuditLogger{})

		body := `{"name":"default-agent","owner_id":"00000000-0000-0000-0000-000000000002","capabilities":[],"trust_level":"basic"}`
		req := httptest.NewRequest(http.MethodPost, "/agents", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		require.NotNil(t, capturedAgent)
		assert.Equal(t, domain.AutonomyLow, capturedAgent.AutonomyLevel)
	})

	t.Run("create with max_call_depth 5 succeeds", func(t *testing.T) {
		var capturedAgent *domain.Agent
		store := &mockAgentStore{
			createFunc: func(_ context.Context, agent *domain.Agent) error {
				capturedAgent = agent
				return nil
			},
		}
		router := agentRouter(store, &mockAuditLogger{})

		body := `{"name":"depth5-agent","owner_id":"00000000-0000-0000-0000-000000000002","capabilities":[],"trust_level":"basic","max_call_depth":5}`
		req := httptest.NewRequest(http.MethodPost, "/agents", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		require.NotNil(t, capturedAgent)
		assert.Equal(t, 5, capturedAgent.MaxCallDepth)
	})

	t.Run("create with max_call_depth 200 returns 400", func(t *testing.T) {
		router := agentRouter(&mockAgentStore{}, &mockAuditLogger{})

		body := `{"name":"depth200-agent","owner_id":"00000000-0000-0000-0000-000000000002","capabilities":[],"trust_level":"basic","max_call_depth":200}`
		req := httptest.NewRequest(http.MethodPost, "/agents", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("create without max_call_depth defaults to 10", func(t *testing.T) {
		var capturedAgent *domain.Agent
		store := &mockAgentStore{
			createFunc: func(_ context.Context, agent *domain.Agent) error {
				capturedAgent = agent
				return nil
			},
		}
		router := agentRouter(store, &mockAuditLogger{})

		body := `{"name":"nodepth-agent","owner_id":"00000000-0000-0000-0000-000000000002","capabilities":[],"trust_level":"basic"}`
		req := httptest.NewRequest(http.MethodPost, "/agents", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusCreated, w.Code)
		require.NotNil(t, capturedAgent)
		assert.Equal(t, 10, capturedAgent.MaxCallDepth)
	})
}

func TestAgentHandler_Get(t *testing.T) {
	agentID := uuid.New()
	agent := &domain.Agent{
		ID:            agentID,
		OrgID:         uuid.MustParse("00000000-0000-0000-0000-000000000001"),
		Name:          "my-agent",
		Capabilities:  []string{"tool_call"},
		TrustLevel:    domain.TrustBasic,
		Status:        domain.AgentActive,
		AutonomyLevel: domain.AutonomyMedium,
		MaxCallDepth:  5,
		AllowedTools:  []string{"search"},
	}

	t.Run("success returns 200 with new fields", func(t *testing.T) {
		store := &mockAgentStore{
			getFunc: func(_ context.Context, id uuid.UUID) (*domain.Agent, error) {
				if id == agentID {
					return agent, nil
				}
				return nil, fmt.Errorf("agent %s: %w", id, domain.ErrNotFound)
			},
		}
		router := agentRouter(store, &mockAuditLogger{})

		req := httptest.NewRequest(http.MethodGet, "/agents/"+agentID.String(), nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp AgentResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, "my-agent", resp.Name)
		assert.Equal(t, domain.AutonomyMedium, resp.AutonomyLevel)
		assert.Equal(t, 5, resp.MaxCallDepth)
		assert.Equal(t, []string{"search"}, resp.AllowedTools)
	})

	t.Run("not found returns 404", func(t *testing.T) {
		router := agentRouter(&mockAgentStore{}, &mockAuditLogger{})

		req := httptest.NewRequest(http.MethodGet, "/agents/"+uuid.New().String(), nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestAgentHandler_Update(t *testing.T) {
	agentID := uuid.New()

	t.Run("can update autonomy_level and max_call_depth", func(t *testing.T) {
		store := &mockAgentStore{
			updateFunc: func(_ context.Context, id uuid.UUID, req UpdateAgentRequest) (*domain.Agent, error) {
				agent := &domain.Agent{
					ID:            id,
					OrgID:         uuid.MustParse("00000000-0000-0000-0000-000000000001"),
					Name:          "updated-agent",
					Capabilities:  []string{},
					TrustLevel:    domain.TrustBasic,
					Status:        domain.AgentActive,
					AutonomyLevel: domain.AutonomyHigh,
					MaxCallDepth:  20,
				}
				if req.AutonomyLevel != nil {
					agent.AutonomyLevel = *req.AutonomyLevel
				}
				if req.MaxCallDepth != nil {
					agent.MaxCallDepth = *req.MaxCallDepth
				}
				return agent, nil
			},
		}
		router := agentRouter(store, &mockAuditLogger{})

		body := `{"autonomy_level":"high","max_call_depth":20}`
		req := httptest.NewRequest(http.MethodPut, "/agents/"+agentID.String(), bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		require.Equal(t, http.StatusOK, w.Code)
		var resp AgentResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, domain.AutonomyHigh, resp.AutonomyLevel)
		assert.Equal(t, 20, resp.MaxCallDepth)
	})
}

func TestAgentHandler_List(t *testing.T) {
	t.Run("returns paginated agents", func(t *testing.T) {
		agents := []domain.Agent{
			{ID: uuid.New(), Name: "agent-1", Capabilities: []string{}, TrustLevel: domain.TrustBasic, Status: domain.AgentActive},
			{ID: uuid.New(), Name: "agent-2", Capabilities: []string{}, TrustLevel: domain.TrustBasic, Status: domain.AgentActive},
		}
		store := &mockAgentStore{
			listFunc: func(_ context.Context, _ AgentListFilter, _ ListParams) (*PagedResponse[domain.Agent], error) {
				return &PagedResponse[domain.Agent]{Data: agents, HasMore: false}, nil
			},
		}
		router := agentRouter(store, &mockAuditLogger{})

		req := httptest.NewRequest(http.MethodGet, "/agents", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp PagedResponse[AgentResponse]
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Len(t, resp.Data, 2)
	})
}

func TestAgentHandler_Suspend(t *testing.T) {
	agentID := uuid.New()

	t.Run("success returns 200 with suspended status", func(t *testing.T) {
		store := &mockAgentStore{
			updateStatusFunc: func(_ context.Context, id uuid.UUID, status domain.AgentStatus) (*domain.Agent, error) {
				return &domain.Agent{
					ID: id, Name: "agent", Capabilities: []string{},
					TrustLevel: domain.TrustBasic, Status: status,
				}, nil
			},
		}
		auditLog := &mockAuditLogger{}
		router := agentRouter(store, auditLog)

		req := httptest.NewRequest(http.MethodPost, "/agents/"+agentID.String()+"/suspend", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp AgentResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, domain.AgentSuspended, resp.Status)

		// Verify audit.
		require.Len(t, auditLog.entries, 1)
		assert.Equal(t, "status_change", auditLog.entries[0].Action)
	})
}

func TestAgentHandler_Revoke(t *testing.T) {
	agentID := uuid.New()

	t.Run("success returns 200 with revoked status", func(t *testing.T) {
		store := &mockAgentStore{
			updateStatusFunc: func(_ context.Context, id uuid.UUID, status domain.AgentStatus) (*domain.Agent, error) {
				return &domain.Agent{
					ID: id, Name: "agent", Capabilities: []string{},
					TrustLevel: domain.TrustBasic, Status: status,
				}, nil
			},
		}
		auditLog := &mockAuditLogger{}
		router := agentRouter(store, auditLog)

		req := httptest.NewRequest(http.MethodPost, "/agents/"+agentID.String()+"/revoke", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp AgentResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, domain.AgentRevoked, resp.Status)
	})

	t.Run("revoked agent cannot be re-revoked returns 403", func(t *testing.T) {
		store := &mockAgentStore{
			updateStatusFunc: func(_ context.Context, id uuid.UUID, _ domain.AgentStatus) (*domain.Agent, error) {
				return nil, fmt.Errorf("agent %s is revoked: %w", id, domain.ErrForbidden)
			},
		}
		router := agentRouter(store, &mockAuditLogger{})

		req := httptest.NewRequest(http.MethodPost, "/agents/"+agentID.String()+"/revoke", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusForbidden, w.Code)
	})
}

func TestAgentHandler_AuditTrail(t *testing.T) {
	agentID := uuid.New()

	t.Run("returns paginated audit entries", func(t *testing.T) {
		auditLog := &mockAuditLogger{
			listFn: func(_ context.Context, params audit.AuditListParams) (*audit.AuditPage, error) {
				assert.Equal(t, agentID, params.AgentID)
				return &audit.AuditPage{
					Data: []audit.AgentAuditEntry{
						{ID: uuid.New(), AgentID: agentID, Action: "agent_created"},
					},
					HasMore: false,
				}, nil
			},
		}
		router := agentRouter(&mockAgentStore{}, auditLog)

		req := httptest.NewRequest(http.MethodGet, "/agents/"+agentID.String()+"/audit", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp audit.AuditPage
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		require.Len(t, resp.Data, 1)
		assert.Equal(t, "agent_created", resp.Data[0].Action)
	})

	t.Run("invalid from param returns 400", func(t *testing.T) {
		router := agentRouter(&mockAgentStore{}, &mockAuditLogger{})

		req := httptest.NewRequest(http.MethodGet, "/agents/"+agentID.String()+"/audit?from=not-a-date", nil)
		w := httptest.NewRecorder()

		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}
