//go:build integration

package masking_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/security/masking"
	"github.com/flexgateway/flexgateway/internal/testutil"
)

func TestPostgresPolicyStore_LoadForOrg_EmptyReturnsEmptyMap(t *testing.T) {
	pool, _ := testutil.SetupTestDB(t, config.Migrations, "migrations")
	store := masking.NewPostgresPolicyStore(pool)
	orgID := uuid.New()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	policies, err := store.LoadForOrg(ctx, orgID)
	require.NoError(t, err)
	assert.NotNil(t, policies)
	assert.Empty(t, policies, "no policies for unknown org should return empty map")
}

func TestPostgresPolicyStore_LoadForOrg_ReturnsPoliciesGroupedByConsumer(t *testing.T) {
	pool, _ := testutil.SetupTestDB(t, config.Migrations, "migrations")
	store := masking.NewPostgresPolicyStore(pool)

	orgID := uuid.New()
	consumerA := uuid.New()
	consumerB := uuid.New()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Insert policies directly.
	_, err := pool.Exec(ctx, `
		INSERT INTO masking_policies (org_id, consumer_id, field_path, strategy, pii_type)
		VALUES ($1, $2, 'email', 'redact', 'email'),
		       ($1, $2, 'ssn', 'hash', 'ssn'),
		       ($1, $3, 'phone', 'synthetic', 'phone')
	`, orgID, consumerA, consumerB)
	require.NoError(t, err)

	policies, err := store.LoadForOrg(ctx, orgID)
	require.NoError(t, err)
	require.Len(t, policies, 2, "should have policies for 2 consumers")

	polA, ok := policies[consumerA]
	require.True(t, ok)
	assert.Len(t, polA.Fields, 2)

	polB, ok := policies[consumerB]
	require.True(t, ok)
	assert.Len(t, polB.Fields, 1)
	assert.Equal(t, "phone", polB.Fields[0].Field)
	assert.Equal(t, "synthetic", polB.Fields[0].Strategy)
}

func TestPostgresPolicyStore_LoadForOrg_IgnoresDisabledPolicies(t *testing.T) {
	pool, _ := testutil.SetupTestDB(t, config.Migrations, "migrations")
	store := masking.NewPostgresPolicyStore(pool)

	orgID := uuid.New()
	consumerA := uuid.New()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := pool.Exec(ctx, `
		INSERT INTO masking_policies (org_id, consumer_id, field_path, strategy, pii_type, is_enabled)
		VALUES ($1, $2, 'email', 'redact', 'email', FALSE)
	`, orgID, consumerA)
	require.NoError(t, err)

	policies, err := store.LoadForOrg(ctx, orgID)
	require.NoError(t, err)
	assert.Empty(t, policies, "disabled policies should not be returned")
}
