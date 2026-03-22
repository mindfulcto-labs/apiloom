package mcp

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/flexgateway/flexgateway/internal/audit"
	"github.com/flexgateway/flexgateway/internal/domain"
)

// Sentinel errors for agent authentication.
var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrAgentSuspended     = errors.New("agent suspended")
	ErrAgentRevoked       = errors.New("agent revoked")
)

// AgentLookup abstracts listing active agents for authentication.
// Defined in the consumer (mcp) package per project conventions.
type AgentLookup interface {
	ListActiveAgents(ctx context.Context) ([]*domain.Agent, error)
}

// AuditLogger abstracts audit recording for agent auth events.
type AuditLogger interface {
	RecordAgentAction(ctx context.Context, entry audit.AgentAuditEntry) error
}

// AgentSession carries authenticated agent identity for an MCP session.
type AgentSession struct {
	Agent     *domain.Agent
	SessionID string
	StartedAt time.Time
}

// AgentAuthenticator resolves agent identity from an API key
// by comparing against bcrypt hashes of active agents.
type AgentAuthenticator struct {
	store AgentLookup
	audit AuditLogger
}

// NewAgentAuthenticator creates an authenticator with the given dependencies.
func NewAgentAuthenticator(store AgentLookup, audit AuditLogger) *AgentAuthenticator {
	return &AgentAuthenticator{
		store: store,
		audit: audit,
	}
}

// Authenticate validates an API key against stored agent credentials.
// Returns the matched agent on success, or a specific error for invalid/suspended/revoked.
func (a *AgentAuthenticator) Authenticate(ctx context.Context, apiKey string) (*domain.Agent, error) {
	if apiKey == "" {
		return nil, fmt.Errorf("empty API key: %w", ErrInvalidCredentials)
	}

	agents, err := a.store.ListActiveAgents(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing agents for auth: %w", err)
	}

	// Iterate agents and compare API key against each bcrypt hash.
	// Agent count per deployment is small (tens), so this is acceptable.
	for _, agent := range agents {
		if bcrypt.CompareHashAndPassword([]byte(agent.APIKeyHash), []byte(apiKey)) != nil {
			continue
		}

		// Key matched this agent -- check status.
		switch agent.Status {
		case domain.AgentActive:
			a.recordAudit(ctx, agent, "mcp_auth_success")
			return agent, nil

		case domain.AgentSuspended:
			a.recordAudit(ctx, agent, "mcp_auth_suspended")
			return nil, fmt.Errorf("agent %s is suspended: %w", agent.Name, ErrAgentSuspended)

		case domain.AgentRevoked:
			a.recordAudit(ctx, agent, "mcp_auth_revoked")
			return nil, fmt.Errorf("agent %s is revoked: %w", agent.Name, ErrAgentRevoked)

		default:
			return nil, fmt.Errorf("agent %s has unknown status %q: %w", agent.Name, agent.Status, ErrInvalidCredentials)
		}
	}

	// No agent matched.
	return nil, fmt.Errorf("no agent matched the provided key: %w", ErrInvalidCredentials)
}

// NewAgentSession creates an AgentSession for a successfully authenticated agent.
func NewAgentSession(agent *domain.Agent) *AgentSession {
	return &AgentSession{
		Agent:     agent,
		SessionID: uuid.New().String(),
		StartedAt: time.Now(),
	}
}

// recordAudit logs an auth event. Failures are logged but not blocking.
func (a *AgentAuthenticator) recordAudit(ctx context.Context, agent *domain.Agent, action string) {
	if a.audit == nil {
		return
	}
	// Fire-and-forget: audit failures don't block authentication.
	_ = a.audit.RecordAgentAction(ctx, audit.AgentAuditEntry{
		AgentID: agent.ID,
		OrgID:   agent.OrgID,
		Action:  action,
	})
}
