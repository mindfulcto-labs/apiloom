package authz

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
)

// StubAuthorizer allows any authenticated org member.
// Use when OpenFGA is not configured. Fail-closed: unauthenticated = denied.
// This stub has no RBAC model — it permits any action for authenticated members.
type StubAuthorizer struct {
	logger *slog.Logger
}

// NewStubAuthorizer creates a StubAuthorizer backed by the given logger.
// If logger is nil, slog.Default() is used.
func NewStubAuthorizer(logger *slog.Logger) *StubAuthorizer {
	if logger == nil {
		logger = slog.Default()
	}
	return &StubAuthorizer{logger: logger}
}

// Check grants access to any authenticated org member (UserID non-empty, OrgID non-nil).
// Returns error=nil in all cases — the stub is deterministic and infallible.
func (a *StubAuthorizer) Check(ctx context.Context, req AuthzRequest) (AuthzResult, error) {
	// Fail-closed: deny if no user identity.
	if req.UserID == "" {
		return AuthzResult{Allowed: false, Reason: "no user identity"}, nil
	}
	// Fail-closed: deny if no org context.
	if req.OrgID == uuid.Nil {
		return AuthzResult{Allowed: false, Reason: "no org context"}, nil
	}

	a.logger.InfoContext(ctx, "authz stub allow",
		slog.String("user", req.UserID),
		slog.String("org", req.OrgID.String()),
		slog.String("resource", req.Resource),
		slog.String("action", req.Action),
	)
	return AuthzResult{Allowed: true, Relation: "member", Reason: "stub: authenticated org member"}, nil
}
