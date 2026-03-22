package mcp

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"github.com/flexgateway/flexgateway/internal/audit"
	"github.com/flexgateway/flexgateway/internal/domain"
)

// mockAgentLookup implements AgentLookup for testing.
type mockAgentLookup struct {
	agents []*domain.Agent
	err    error
}

func (m *mockAgentLookup) ListActiveAgents(ctx context.Context) ([]*domain.Agent, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.agents, nil
}

// mockAuditLogger implements AuditLogger for testing.
type mockAuditLogger struct {
	entries []audit.AgentAuditEntry
}

func (m *mockAuditLogger) RecordAgentAction(_ context.Context, entry audit.AgentAuditEntry) error {
	m.entries = append(m.entries, entry)
	return nil
}

func hashKey(t *testing.T, rawKey string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(rawKey), bcrypt.MinCost)
	require.NoError(t, err)
	return string(hash)
}

func TestAgentAuth_Authenticate_ActiveAgent(t *testing.T) {
	agentID := uuid.New()
	rawKey := "test-api-key-1234"
	agent := &domain.Agent{
		ID:         agentID,
		OrgID:      uuid.New(),
		Name:       "test-agent",
		TrustLevel: domain.TrustBasic,
		Status:     domain.AgentActive,
		APIKeyHash: hashKey(t, rawKey),
	}

	store := &mockAgentLookup{agents: []*domain.Agent{agent}}
	auditLog := &mockAuditLogger{}
	auth := NewAgentAuthenticator(store, auditLog)

	got, err := auth.Authenticate(context.Background(), rawKey)
	require.NoError(t, err)
	assert.Equal(t, agentID, got.ID)
	assert.Equal(t, domain.TrustBasic, got.TrustLevel)

	// Verify audit entry was recorded.
	require.Len(t, auditLog.entries, 1)
	assert.Equal(t, "mcp_auth_success", auditLog.entries[0].Action)
	assert.Equal(t, agentID, auditLog.entries[0].AgentID)
}

func TestAgentAuth_Authenticate_SuspendedAgent(t *testing.T) {
	rawKey := "test-api-key-suspended"
	agent := &domain.Agent{
		ID:         uuid.New(),
		Name:       "suspended-agent",
		TrustLevel: domain.TrustBasic,
		Status:     domain.AgentSuspended,
		APIKeyHash: hashKey(t, rawKey),
	}

	store := &mockAgentLookup{agents: []*domain.Agent{agent}}
	auditLog := &mockAuditLogger{}
	auth := NewAgentAuthenticator(store, auditLog)

	_, err := auth.Authenticate(context.Background(), rawKey)
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrAgentSuspended)

	// Audit should record the failed attempt.
	require.Len(t, auditLog.entries, 1)
	assert.Equal(t, "mcp_auth_suspended", auditLog.entries[0].Action)
}

func TestAgentAuth_Authenticate_RevokedAgent(t *testing.T) {
	rawKey := "test-api-key-revoked"
	agent := &domain.Agent{
		ID:         uuid.New(),
		Name:       "revoked-agent",
		TrustLevel: domain.TrustBasic,
		Status:     domain.AgentRevoked,
		APIKeyHash: hashKey(t, rawKey),
	}

	store := &mockAgentLookup{agents: []*domain.Agent{agent}}
	auditLog := &mockAuditLogger{}
	auth := NewAgentAuthenticator(store, auditLog)

	_, err := auth.Authenticate(context.Background(), rawKey)
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrAgentRevoked)

	require.Len(t, auditLog.entries, 1)
	assert.Equal(t, "mcp_auth_revoked", auditLog.entries[0].Action)
}

func TestAgentAuth_Authenticate_InvalidKey(t *testing.T) {
	agent := &domain.Agent{
		ID:         uuid.New(),
		Name:       "agent",
		TrustLevel: domain.TrustBasic,
		Status:     domain.AgentActive,
		APIKeyHash: hashKey(t, "correct-key"),
	}

	store := &mockAgentLookup{agents: []*domain.Agent{agent}}
	auditLog := &mockAuditLogger{}
	auth := NewAgentAuthenticator(store, auditLog)

	_, err := auth.Authenticate(context.Background(), "wrong-key")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidCredentials)

	// No audit entry for invalid key (no agent to attribute it to).
	assert.Empty(t, auditLog.entries)
}

func TestAgentAuth_Authenticate_EmptyKey(t *testing.T) {
	store := &mockAgentLookup{agents: []*domain.Agent{}}
	auditLog := &mockAuditLogger{}
	auth := NewAgentAuthenticator(store, auditLog)

	_, err := auth.Authenticate(context.Background(), "")
	require.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidCredentials)
}

func TestAgentAuth_Authenticate_MultipleAgents(t *testing.T) {
	// Ensure the correct agent is matched among multiple.
	rawKey1 := "key-agent-one"
	rawKey2 := "key-agent-two"
	agent1 := &domain.Agent{
		ID:         uuid.New(),
		Name:       "agent-one",
		TrustLevel: domain.TrustBasic,
		Status:     domain.AgentActive,
		APIKeyHash: hashKey(t, rawKey1),
	}
	agent2 := &domain.Agent{
		ID:         uuid.New(),
		Name:       "agent-two",
		TrustLevel: domain.TrustElevated,
		Status:     domain.AgentActive,
		APIKeyHash: hashKey(t, rawKey2),
	}

	store := &mockAgentLookup{agents: []*domain.Agent{agent1, agent2}}
	auditLog := &mockAuditLogger{}
	auth := NewAgentAuthenticator(store, auditLog)

	got, err := auth.Authenticate(context.Background(), rawKey2)
	require.NoError(t, err)
	assert.Equal(t, agent2.ID, got.ID)
	assert.Equal(t, domain.TrustElevated, got.TrustLevel)
}

func TestAgentSession_Fields(t *testing.T) {
	agent := &domain.Agent{
		ID:         uuid.New(),
		TrustLevel: domain.TrustAdmin,
	}

	session := &AgentSession{
		Agent:     agent,
		SessionID: "sess-123",
		StartedAt: time.Now(),
	}

	assert.Equal(t, agent.ID, session.Agent.ID)
	assert.Equal(t, "sess-123", session.SessionID)
	assert.False(t, session.StartedAt.IsZero())
}
