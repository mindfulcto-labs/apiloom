package mcp

import (
	"context"
	"errors"
	"testing"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockFGA implements FGAClient for testing.
type mockFGA struct {
	allowed bool
	err     error
}

func (m *mockFGA) Check(_ context.Context, _, _, _ string) (bool, error) {
	return m.allowed, m.err
}

// mockScopeAudit implements ScopeAuditLogger for testing.
type mockScopeAudit struct {
	entries []scopeAuditEntry
}

type scopeAuditEntry struct {
	agentID  uuid.UUID
	toolName string
	allowed  bool
	reason   string
}

func (m *mockScopeAudit) RecordToolAccessDenied(_ context.Context, agentID uuid.UUID, toolName, reason string) {
	m.entries = append(m.entries, scopeAuditEntry{
		agentID:  agentID,
		toolName: toolName,
		allowed:  false,
		reason:   reason,
	})
}

func TestToolScope_ReadCapCanAccessReadTools(t *testing.T) {
	checker := NewToolScopeChecker(nil, nil, nil)
	agent := &domain.Agent{
		ID:           uuid.New(),
		Capabilities: []string{"routes:read"},
	}

	allowed, reason := checker.CheckToolAccess(context.Background(), agent, "list-routes")
	assert.True(t, allowed)
	assert.Empty(t, reason)

	allowed, reason = checker.CheckToolAccess(context.Background(), agent, "get-route")
	assert.True(t, allowed)
	assert.Empty(t, reason)
}

func TestToolScope_ReadCapCannotAccessWriteTools(t *testing.T) {
	audit := &mockScopeAudit{}
	checker := NewToolScopeChecker(nil, audit, nil)
	agent := &domain.Agent{
		ID:           uuid.New(),
		Capabilities: []string{"routes:read"},
	}

	allowed, reason := checker.CheckToolAccess(context.Background(), agent, "create-route")
	assert.False(t, allowed)
	assert.Contains(t, reason, "lacks capability")

	// Verify audit was recorded.
	require.Len(t, audit.entries, 1)
	assert.Equal(t, agent.ID, audit.entries[0].agentID)
	assert.Equal(t, "create-route", audit.entries[0].toolName)
}

func TestToolScope_WriteCapCanAccessWriteTools(t *testing.T) {
	checker := NewToolScopeChecker(nil, nil, nil)
	agent := &domain.Agent{
		ID:           uuid.New(),
		Capabilities: []string{"routes:write"},
	}

	for _, tool := range []string{"create-route", "update-route", "delete-route", "import-openapi"} {
		allowed, reason := checker.CheckToolAccess(context.Background(), agent, tool)
		assert.True(t, allowed, "tool %s should be allowed", tool)
		assert.Empty(t, reason)
	}
}

func TestToolScope_WildcardAdminCanAccessAnyTool(t *testing.T) {
	checker := NewToolScopeChecker(nil, nil, nil)
	agent := &domain.Agent{
		ID:           uuid.New(),
		Capabilities: []string{"*"},
	}

	tools := []string{"list-routes", "get-route", "create-route", "update-route",
		"delete-route", "import-openapi", "list-consumers", "manage-consumer-keys"}

	for _, tool := range tools {
		allowed, reason := checker.CheckToolAccess(context.Background(), agent, tool)
		assert.True(t, allowed, "admin should access %s", tool)
		assert.Empty(t, reason)
	}
}

func TestToolScope_NoMatchingCapability(t *testing.T) {
	audit := &mockScopeAudit{}
	checker := NewToolScopeChecker(nil, audit, nil)
	agent := &domain.Agent{
		ID:           uuid.New(),
		Capabilities: []string{"consumers:read"},
	}

	allowed, reason := checker.CheckToolAccess(context.Background(), agent, "create-route")
	assert.False(t, allowed)
	assert.Contains(t, reason, "lacks capability")
}

func TestToolScope_FGAAllowsAccess(t *testing.T) {
	fga := &mockFGA{allowed: true}
	checker := NewToolScopeChecker(fga, nil, nil)
	agent := &domain.Agent{
		ID:           uuid.New(),
		Capabilities: []string{}, // no local caps, but FGA allows
	}

	allowed, reason := checker.CheckToolAccess(context.Background(), agent, "create-route")
	assert.True(t, allowed)
	assert.Empty(t, reason)
}

func TestToolScope_FGADeniesButCapabilityAllows(t *testing.T) {
	fga := &mockFGA{allowed: false}
	checker := NewToolScopeChecker(fga, nil, nil)
	agent := &domain.Agent{
		ID:           uuid.New(),
		Capabilities: []string{"routes:write"},
	}

	// FGA says no, but local capability fallback allows.
	allowed, reason := checker.CheckToolAccess(context.Background(), agent, "create-route")
	assert.True(t, allowed)
	assert.Empty(t, reason)
}

func TestToolScope_FGAErrorFallsBackToCapability(t *testing.T) {
	fga := &mockFGA{allowed: false, err: errors.New("fga unavailable")}
	checker := NewToolScopeChecker(fga, nil, nil)
	agent := &domain.Agent{
		ID:           uuid.New(),
		Capabilities: []string{"routes:write"},
	}

	// FGA error, falls back to capability check which succeeds.
	allowed, reason := checker.CheckToolAccess(context.Background(), agent, "create-route")
	assert.True(t, allowed)
	assert.Empty(t, reason)
}

func TestToolScope_CustomToolCapabilities(t *testing.T) {
	custom := map[string][]string{
		"custom-tool": {"custom:execute"},
	}
	checker := NewToolScopeChecker(nil, nil, custom)
	agent := &domain.Agent{
		ID:           uuid.New(),
		Capabilities: []string{"custom:execute"},
	}

	allowed, reason := checker.CheckToolAccess(context.Background(), agent, "custom-tool")
	assert.True(t, allowed)
	assert.Empty(t, reason)
}

func TestToolScope_UnknownToolDenied(t *testing.T) {
	audit := &mockScopeAudit{}
	checker := NewToolScopeChecker(nil, audit, nil)
	agent := &domain.Agent{
		ID:           uuid.New(),
		Capabilities: []string{"routes:read"},
	}

	allowed, reason := checker.CheckToolAccess(context.Background(), agent, "unknown-tool")
	assert.False(t, allowed)
	assert.Contains(t, reason, "no capability mapping")
}

func TestToolScope_ConsumerCapabilities(t *testing.T) {
	checker := NewToolScopeChecker(nil, nil, nil)

	readAgent := &domain.Agent{
		ID:           uuid.New(),
		Capabilities: []string{"consumers:read"},
	}
	writeAgent := &domain.Agent{
		ID:           uuid.New(),
		Capabilities: []string{"consumers:write"},
	}

	allowed, _ := checker.CheckToolAccess(context.Background(), readAgent, "list-consumers")
	assert.True(t, allowed)

	allowed, _ = checker.CheckToolAccess(context.Background(), readAgent, "manage-consumer-keys")
	assert.False(t, allowed)

	allowed, _ = checker.CheckToolAccess(context.Background(), writeAgent, "manage-consumer-keys")
	assert.True(t, allowed)
}
