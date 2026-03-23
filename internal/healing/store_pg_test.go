//go:build integration

package healing_test

import (
	"context"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/anomaly"
	"github.com/flexgateway/flexgateway/internal/healing"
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

func TestPGStore_SaveAndGet(t *testing.T) {
	store := healing.NewPGStore(integPool)
	ctx := context.Background()

	e := &healing.Event{
		ID:         uuid.New(),
		OrgID:      uuid.New(),
		AnomalyID:  uuid.New(),
		ActionType: healing.ActionCacheClear,
		RiskLevel:  healing.RiskLow,
		State:      healing.StateProposed,
		Evidence: healing.Evidence{
			Anomaly: anomaly.Anomaly{ID: uuid.New()},
			Metrics: map[string]float64{"latency_p99": 500.0},
		},
	}
	e.ProposedAt = e.ProposedAt.UTC()

	require.NoError(t, store.Save(ctx, e))

	got, err := store.Get(ctx, e.ID)
	require.NoError(t, err)
	assert.Equal(t, e.ID, got.ID)
	assert.Equal(t, healing.StateProposed, got.State)
	assert.Equal(t, healing.ActionCacheClear, got.ActionType)
}

func TestPGStore_UpdateState(t *testing.T) {
	store := healing.NewPGStore(integPool)
	ctx := context.Background()

	e := &healing.Event{
		ID:         uuid.New(),
		OrgID:      uuid.New(),
		AnomalyID:  uuid.New(),
		ActionType: healing.ActionCertRotation,
		RiskLevel:  healing.RiskLow,
		State:      healing.StateProposed,
		Evidence:   healing.Evidence{Metrics: map[string]float64{}},
	}
	require.NoError(t, store.Save(ctx, e))
	require.NoError(t, store.UpdateState(ctx, e.ID, healing.StateExecuting))

	got, err := store.Get(ctx, e.ID)
	require.NoError(t, err)
	assert.Equal(t, healing.StateExecuting, got.State)
}
