package billing

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
)

func TestPlanStore_ListPlans_Empty(t *testing.T) {
	t.Parallel()
	store := NewPlanStore(nil)
	plans, err := store.ListPlans(context.Background())
	require.NoError(t, err)
	assert.Empty(t, plans)
}

func TestPlanStore_GetPlan_NotFound(t *testing.T) {
	t.Parallel()
	store := NewPlanStore(nil)
	_, err := store.GetPlan(context.Background(), uuid.New())
	require.Error(t, err)
}

func TestPlanStore_GetPlanBySlug_NotFound(t *testing.T) {
	t.Parallel()
	store := NewPlanStore(nil)
	_, err := store.GetPlanBySlug(context.Background(), "nonexistent")
	require.Error(t, err)
}

func TestPlanStore_GetOrgSubscription_NotFound(t *testing.T) {
	t.Parallel()
	store := NewPlanStore(nil)
	sub, err := store.GetOrgSubscription(context.Background(), uuid.New())
	require.NoError(t, err)
	assert.Nil(t, sub)
}

func TestPlanStore_UpsertSubscription(t *testing.T) {
	t.Parallel()
	store := NewPlanStore(nil)
	sub := &domain.Subscription{
		ID:             uuid.New(),
		OrganizationID: uuid.New(),
		PlanID:         uuid.New(),
		Status:         "active",
		CurrentPeriodStart: time.Now(),
		CurrentPeriodEnd:   time.Now().Add(30 * 24 * time.Hour),
	}
	err := store.UpsertSubscription(context.Background(), sub)
	require.NoError(t, err)

	// Verify it was stored.
	got, err := store.GetOrgSubscription(context.Background(), sub.OrganizationID)
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, sub.ID, got.ID)
	assert.Equal(t, sub.PlanID, got.PlanID)
}

func TestPlanStore_UpdateSubscriptionStatus(t *testing.T) {
	t.Parallel()
	store := NewPlanStore(nil)

	sub := &domain.Subscription{
		ID:                   uuid.New(),
		OrganizationID:       uuid.New(),
		PlanID:               uuid.New(),
		StripeSubscriptionID: "sub_test123",
		Status:               "active",
		CurrentPeriodStart:   time.Now(),
		CurrentPeriodEnd:     time.Now().Add(30 * 24 * time.Hour),
	}
	err := store.UpsertSubscription(context.Background(), sub)
	require.NoError(t, err)

	err = store.UpdateSubscriptionStatus(context.Background(), "sub_test123", "canceled")
	require.NoError(t, err)

	got, err := store.GetOrgSubscription(context.Background(), sub.OrganizationID)
	require.NoError(t, err)
	// After canceling, GetOrgSubscription only returns active, so should be nil.
	assert.Nil(t, got)
}
