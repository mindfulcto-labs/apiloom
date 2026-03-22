package authz_test

import (
	"context"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/authz"
)

func TestStubAuthorizer(t *testing.T) {
	t.Parallel()

	logger := slog.Default()

	tests := []struct {
		name        string
		req         authz.AuthzRequest
		wantAllowed bool
	}{
		{
			name: "authenticated org member is allowed",
			req: authz.AuthzRequest{
				UserID:   "user-123",
				OrgID:    uuid.New(),
				Resource: "route",
				Action:   "write",
			},
			wantAllowed: true,
		},
		{
			name: "empty UserID is denied",
			req: authz.AuthzRequest{
				UserID:   "",
				OrgID:    uuid.New(),
				Resource: "route",
				Action:   "write",
			},
			wantAllowed: false,
		},
		{
			name: "nil OrgID (uuid.Nil) is denied",
			req: authz.AuthzRequest{
				UserID:   "user-123",
				OrgID:    uuid.Nil,
				Resource: "route",
				Action:   "write",
			},
			wantAllowed: false,
		},
		{
			name: "both empty UserID and nil OrgID is denied",
			req: authz.AuthzRequest{
				UserID:   "",
				OrgID:    uuid.Nil,
				Resource: "consumer",
				Action:   "delete",
			},
			wantAllowed: false,
		},
		{
			name: "different resource and action still allowed for authenticated member",
			req: authz.AuthzRequest{
				UserID:   "admin@example.com",
				OrgID:    uuid.New(),
				Resource: "consumer",
				Action:   "delete",
			},
			wantAllowed: true,
		},
		{
			name: "read action allowed for authenticated member",
			req: authz.AuthzRequest{
				UserID:   "viewer@example.com",
				OrgID:    uuid.New(),
				Resource: "route",
				Action:   "read",
			},
			wantAllowed: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			stub := authz.NewStubAuthorizer(logger)
			result, err := stub.Check(context.Background(), tt.req)
			require.NoError(t, err, "StubAuthorizer.Check must return nil error")
			assert.Equal(t, tt.wantAllowed, result.Allowed)
			if tt.wantAllowed {
				assert.Equal(t, "member", result.Relation)
			}
		})
	}
}

func TestStubAuthorizer_NilLogger(t *testing.T) {
	t.Parallel()
	// NewStubAuthorizer with nil logger should not panic (uses slog.Default()).
	stub := authz.NewStubAuthorizer(nil)
	result, err := stub.Check(context.Background(), authz.AuthzRequest{
		UserID:   "user-123",
		OrgID:    uuid.New(),
		Resource: "route",
		Action:   "write",
	})
	require.NoError(t, err)
	assert.True(t, result.Allowed)
}

func TestContextWithGrant(t *testing.T) {
	t.Parallel()

	t.Run("GrantFromContext returns false when not set", func(t *testing.T) {
		t.Parallel()
		_, ok := authz.GrantFromContext(context.Background())
		assert.False(t, ok)
	})

	t.Run("ContextWithGrant round-trip", func(t *testing.T) {
		t.Parallel()
		result := authz.AuthzResult{
			Allowed:  true,
			Relation: "owner",
			Reason:   "test",
		}
		ctx := authz.ContextWithGrant(context.Background(), result)
		got, ok := authz.GrantFromContext(ctx)
		require.True(t, ok)
		assert.Equal(t, result.Allowed, got.Allowed)
		assert.Equal(t, result.Relation, got.Relation)
		assert.Equal(t, result.Reason, got.Reason)
	})
}
