package governance

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
)

func makeApproval(orgID uuid.UUID) *PendingApproval {
	return &PendingApproval{
		OrgID:       orgID,
		AgentID:     uuid.New(),
		ActionType:  ActionDelete,
		ResourceID:  "resource-123",
		RiskLevel:   RiskHigh,
		RequestedBy: "agent@example.com",
		Reason:      "needs deletion",
	}
}

func TestMemoryApprovalStore_CreateAndGet(t *testing.T) {
	t.Parallel()

	store := NewMemoryApprovalStore()
	ctx := context.Background()
	orgID := uuid.New()

	approval := makeApproval(orgID)
	created, err := store.Create(ctx, approval)
	require.NoError(t, err)
	require.NotNil(t, created)
	assert.NotEqual(t, uuid.Nil, created.ID)
	assert.Equal(t, ApprovalPending, created.Status)
	assert.WithinDuration(t, time.Now().Add(24*time.Hour), created.ExpiresAt, 5*time.Second)

	// Get by ID.
	got, err := store.Get(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.ID, got.ID)
	assert.Equal(t, orgID, got.OrgID)
}

func TestMemoryApprovalStore_GetNotFound(t *testing.T) {
	t.Parallel()

	store := NewMemoryApprovalStore()
	_, err := store.Get(context.Background(), uuid.New())
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestMemoryApprovalStore_DecideApprove(t *testing.T) {
	t.Parallel()

	store := NewMemoryApprovalStore()
	ctx := context.Background()
	orgID := uuid.New()

	created, err := store.Create(ctx, makeApproval(orgID))
	require.NoError(t, err)

	err = store.Decide(ctx, created.ID, ApprovalApproved, "admin@example.com")
	require.NoError(t, err)

	got, err := store.Get(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, ApprovalApproved, got.Status)
	require.NotNil(t, got.DecidedBy)
	assert.Equal(t, "admin@example.com", *got.DecidedBy)
	require.NotNil(t, got.DecidedAt)
}

func TestMemoryApprovalStore_DecideReject(t *testing.T) {
	t.Parallel()

	store := NewMemoryApprovalStore()
	ctx := context.Background()
	orgID := uuid.New()

	created, err := store.Create(ctx, makeApproval(orgID))
	require.NoError(t, err)

	err = store.Decide(ctx, created.ID, ApprovalRejected, "admin@example.com")
	require.NoError(t, err)

	got, err := store.Get(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, ApprovalRejected, got.Status)
}

func TestMemoryApprovalStore_DoubleDecideReturnsForbidden(t *testing.T) {
	t.Parallel()

	store := NewMemoryApprovalStore()
	ctx := context.Background()
	orgID := uuid.New()

	created, err := store.Create(ctx, makeApproval(orgID))
	require.NoError(t, err)

	err = store.Decide(ctx, created.ID, ApprovalApproved, "admin@example.com")
	require.NoError(t, err)

	// Second decide: should return ErrForbidden.
	err = store.Decide(ctx, created.ID, ApprovalRejected, "admin@example.com")
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrForbidden)
}

func TestMemoryApprovalStore_DecideNotFound(t *testing.T) {
	t.Parallel()

	store := NewMemoryApprovalStore()
	err := store.Decide(context.Background(), uuid.New(), ApprovalApproved, "admin@example.com")
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrNotFound)
}

func TestMemoryApprovalStore_ListPending(t *testing.T) {
	t.Parallel()

	store := NewMemoryApprovalStore()
	ctx := context.Background()
	orgID := uuid.New()
	otherOrgID := uuid.New()

	// Create 3 for orgID, 1 for otherOrgID.
	a1, err := store.Create(ctx, makeApproval(orgID))
	require.NoError(t, err)
	a2, err := store.Create(ctx, makeApproval(orgID))
	require.NoError(t, err)
	_, err = store.Create(ctx, makeApproval(otherOrgID))
	require.NoError(t, err)

	// Approve one: it should no longer appear in pending list.
	err = store.Decide(ctx, a2.ID, ApprovalApproved, "admin")
	require.NoError(t, err)

	pending, err := store.ListPending(ctx, orgID)
	require.NoError(t, err)
	require.Len(t, pending, 1)
	assert.Equal(t, a1.ID, pending[0].ID)
}

func TestApprovalURL(t *testing.T) {
	t.Parallel()

	id := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	url := ApprovalURL("https://api.example.com", id)
	assert.Equal(t, "https://api.example.com/api/v1/approvals/11111111-1111-1111-1111-111111111111", url)
}
