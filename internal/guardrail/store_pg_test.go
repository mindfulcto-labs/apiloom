//go:build integration

package guardrail_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/guardrail"
)

var integPool *pgxpool.Pool

func TestMain(m *testing.M) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://localhost:5432/flexgateway_test?sslmode=disable"
	}
	var err error
	integPool, err = pgxpool.New(context.Background(), dsn)
	if err != nil {
		panic("connecting to test DB: " + err.Error())
	}
	defer integPool.Close()
	os.Exit(m.Run())
}

func TestPGStore_ListEnabled_SystemGuardrails(t *testing.T) {
	store := guardrail.NewPGStore(integPool)
	orgID := uuid.New()

	// System guardrails seeded in migration 039 should be returned for any org
	guardrails, err := store.ListEnabled(context.Background(), orgID)
	require.NoError(t, err)
	assert.NotEmpty(t, guardrails)

	// Verify the system guardrails are present
	found := false
	for _, g := range guardrails {
		if g.RuleValue == "auth-jwt" {
			found = true
			break
		}
	}
	assert.True(t, found, "expected system guardrail requiring auth-jwt")
}

func TestPGStore_SaveAndListViolations(t *testing.T) {
	store := guardrail.NewPGStore(integPool)
	ctx := context.Background()
	orgID := uuid.New()

	// Get a system guardrail ID to reference
	guardrails, err := store.ListEnabled(ctx, orgID)
	require.NoError(t, err)
	require.NotEmpty(t, guardrails)
	guardrailID := guardrails[0].ID

	v := &guardrail.ViolationRecord{
		ID:          uuid.New(),
		OrgID:       orgID,
		RouteID:     uuid.New(),
		GuardrailID: guardrailID,
		DetectedAt:  time.Now().UTC(),
		Details: guardrail.Violation{
			GuardrailID:   guardrailID,
			GuardrailName: "Test guardrail",
			RuleType:      guardrail.RuleRequiredBlock,
			RuleValue:     "auth-jwt",
			Detail:        "auth-jwt missing",
		},
	}

	require.NoError(t, store.SaveViolation(ctx, v))

	violations, err := store.ListViolations(ctx, orgID, true)
	require.NoError(t, err)
	require.Len(t, violations, 1)
	assert.Equal(t, v.ID, violations[0].ID)
}

func TestPGStore_ResolveViolation(t *testing.T) {
	store := guardrail.NewPGStore(integPool)
	ctx := context.Background()
	orgID := uuid.New()

	guardrails, err := store.ListEnabled(ctx, orgID)
	require.NoError(t, err)
	require.NotEmpty(t, guardrails)
	guardrailID := guardrails[0].ID
	routeID := uuid.New()

	v := &guardrail.ViolationRecord{
		ID:          uuid.New(),
		OrgID:       orgID,
		RouteID:     routeID,
		GuardrailID: guardrailID,
		DetectedAt:  time.Now().UTC(),
		Details:     guardrail.Violation{GuardrailID: guardrailID},
	}
	require.NoError(t, store.SaveViolation(ctx, v))
	require.NoError(t, store.ResolveViolation(ctx, routeID, guardrailID))

	// Active-only should return empty now
	violations, err := store.ListViolations(ctx, orgID, true)
	require.NoError(t, err)
	assert.Empty(t, violations)
}
