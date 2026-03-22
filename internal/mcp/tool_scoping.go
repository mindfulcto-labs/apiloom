package mcp

import (
	"context"
	"fmt"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
)

// FGAClient is the interface for OpenFGA authorization checks.
// Defined as consumer-side interface per project convention.
type FGAClient interface {
	Check(ctx context.Context, user, relation, object string) (bool, error)
}

// ScopeAuditLogger records tool access denial events.
type ScopeAuditLogger interface {
	RecordToolAccessDenied(ctx context.Context, agentID uuid.UUID, toolName, reason string)
}

// defaultToolCapabilities maps tool names to the capabilities required to call them.
var defaultToolCapabilities = map[string][]string{
	"list-routes":          {"routes:read"},
	"get-route":            {"routes:read"},
	"create-route":         {"routes:write"},
	"update-route":         {"routes:write"},
	"delete-route":         {"routes:write"},
	"import-openapi":       {"routes:write"},
	"list-consumers":       {"consumers:read"},
	"manage-consumer-keys": {"consumers:write"},
}

// ToolScopeChecker enforces tool-level access control for agents.
// It checks OpenFGA when available and falls back to capability-list matching.
type ToolScopeChecker struct {
	fga      FGAClient
	audit    ScopeAuditLogger
	toolCaps map[string][]string
}

// NewToolScopeChecker creates a tool scope checker.
// fga may be nil (disables OpenFGA checks). audit may be nil (disables denial logging).
// customCaps overrides the default tool-to-capability mapping; pass nil to use defaults.
func NewToolScopeChecker(fga FGAClient, audit ScopeAuditLogger, customCaps map[string][]string) *ToolScopeChecker {
	caps := defaultToolCapabilities
	if customCaps != nil {
		// Merge custom caps over defaults.
		merged := make(map[string][]string, len(caps)+len(customCaps))
		for k, v := range caps {
			merged[k] = v
		}
		for k, v := range customCaps {
			merged[k] = v
		}
		caps = merged
	}

	return &ToolScopeChecker{
		fga:      fga,
		audit:    audit,
		toolCaps: caps,
	}
}

// CheckToolAccess determines whether an agent is authorized to call a tool.
// Returns (allowed, reason). Reason is non-empty only when denied.
func (c *ToolScopeChecker) CheckToolAccess(ctx context.Context, agent *domain.Agent, toolName string) (bool, string) {
	requiredCaps, known := c.toolCaps[toolName]
	if !known {
		reason := fmt.Sprintf("no capability mapping for tool %q", toolName)
		c.recordDenial(ctx, agent.ID, toolName, reason)
		return false, reason
	}

	// Check OpenFGA first when available.
	if c.fga != nil {
		allowed, err := c.fga.Check(ctx,
			fmt.Sprintf("agent:%s", agent.ID.String()),
			"can_call",
			fmt.Sprintf("tool:%s", toolName),
		)
		if err == nil && allowed {
			return true, ""
		}
		// On FGA error or denial, fall through to capability check.
	}

	// Capability-list fallback.
	if hasWildcard(agent.Capabilities) {
		return true, ""
	}

	if hasAnyCap(agent.Capabilities, requiredCaps) {
		return true, ""
	}

	reason := fmt.Sprintf("agent %q lacks capability for tool %q (requires one of %v)", agent.ID, toolName, requiredCaps)
	c.recordDenial(ctx, agent.ID, toolName, reason)
	return false, reason
}

func (c *ToolScopeChecker) recordDenial(ctx context.Context, agentID uuid.UUID, toolName, reason string) {
	if c.audit != nil {
		c.audit.RecordToolAccessDenied(ctx, agentID, toolName, reason)
	}
}

// hasWildcard checks if the capability list contains the admin wildcard.
func hasWildcard(caps []string) bool {
	for _, c := range caps {
		if c == "*" {
			return true
		}
	}
	return false
}

// hasAnyCap checks if the agent has at least one of the required capabilities.
func hasAnyCap(agentCaps, required []string) bool {
	for _, req := range required {
		for _, ac := range agentCaps {
			if ac == req {
				return true
			}
		}
	}
	return false
}
