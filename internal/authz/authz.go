package authz

import (
	"context"

	"github.com/google/uuid"
)

// AuthzRequest is the input to an authorization check.
type AuthzRequest struct {
	UserID   string    // identity of the caller (e.g., JWT sub claim)
	OrgID    uuid.UUID // organization being accessed
	Resource string    // resource type (e.g., "route", "consumer", "secret")
	Action   string    // action (e.g., "read", "write", "delete")
}

// AuthzResult is the output of an authorization check.
type AuthzResult struct {
	Allowed  bool
	Relation string // e.g., "owner", "writer", "viewer" — the granted relation
	Reason   string // human-readable explanation (for logging)
}

// Authorizer performs per-request authorization checks.
// Implementations must be goroutine-safe. Checks must complete within ctx deadline.
type Authorizer interface {
	Check(ctx context.Context, req AuthzRequest) (AuthzResult, error)
}

// grantKey is the unexported context key for storing AuthzResult (per go-standards.md).
type grantKey struct{}

// ContextWithGrant stores an AuthzResult in the context.
func ContextWithGrant(ctx context.Context, result AuthzResult) context.Context {
	return context.WithValue(ctx, grantKey{}, result)
}

// GrantFromContext retrieves the AuthzResult from context. ok is false if not set.
func GrantFromContext(ctx context.Context) (AuthzResult, bool) {
	result, ok := ctx.Value(grantKey{}).(AuthzResult)
	return result, ok
}
