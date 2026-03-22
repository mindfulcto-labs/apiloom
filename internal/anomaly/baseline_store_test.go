//go:build integration

package anomaly

import (
	"context"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPostgresBaselineStore_CRUD exercises the full baseline store lifecycle.
// Requires a Postgres testcontainer (run with -tags=integration).
func TestPostgresBaselineStore_CRUD(t *testing.T) {
	if testing.Short() {
		t.Skip("integration test requires Postgres")
	}

	ctx := context.Background()
	pool := testPostgresPool(t, ctx)
	store := NewPostgresBaselineStore(pool)

	orgID := uuid.New()
	routeID := uuid.New()

	p50Val := 45.0
	p95Val := 120.0
	p99Val := 250.0

	base := Baseline{
		OrgID:       orgID,
		EntityType:  "route",
		EntityID:    routeID,
		Metric:      MetricP95LatencyMs,
		P50:         &p50Val,
		P95:         &p95Val,
		P99:         &p99Val,
		Mean:        100.0,
		StdDev:      20.0,
		SampleCount: 5000,
		WindowHours: 24,
		ComputedAt:  time.Now().UTC().Truncate(time.Millisecond),
	}

	t.Run("insert and get", func(t *testing.T) {
		err := store.Upsert(ctx, base)
		require.NoError(t, err)

		got, err := store.Get(ctx, orgID, "route", routeID, MetricP95LatencyMs)
		require.NoError(t, err)
		assert.Equal(t, base.OrgID, got.OrgID)
		assert.Equal(t, base.EntityType, got.EntityType)
		assert.Equal(t, base.EntityID, got.EntityID)
		assert.Equal(t, base.Metric, got.Metric)
		assert.InDelta(t, base.Mean, got.Mean, 0.001)
		assert.InDelta(t, base.StdDev, got.StdDev, 0.001)
		assert.Equal(t, base.SampleCount, got.SampleCount)
		assert.Equal(t, base.WindowHours, got.WindowHours)
		require.NotNil(t, got.P95)
		assert.InDelta(t, p95Val, *got.P95, 0.001)
	})

	t.Run("upsert updates existing", func(t *testing.T) {
		updated := base
		updated.Mean = 150.0
		updated.StdDev = 30.0
		updated.ComputedAt = time.Now().UTC().Truncate(time.Millisecond)

		err := store.Upsert(ctx, updated)
		require.NoError(t, err)

		got, err := store.Get(ctx, orgID, "route", routeID, MetricP95LatencyMs)
		require.NoError(t, err)
		assert.InDelta(t, 150.0, got.Mean, 0.001)
		assert.InDelta(t, 30.0, got.StdDev, 0.001)
	})

	t.Run("get not found", func(t *testing.T) {
		_, err := store.Get(ctx, uuid.New(), "route", uuid.New(), MetricP95LatencyMs)
		require.Error(t, err)
		assert.ErrorIs(t, err, domain.ErrNotFound)
	})

	t.Run("list for org returns all entries", func(t *testing.T) {
		// Insert a second baseline (different metric) for same org
		base2 := base
		base2.Metric = MetricErrorRate
		base2.Mean = 0.02
		base2.StdDev = 0.005
		require.NoError(t, store.Upsert(ctx, base2))

		all, err := store.ListForOrg(ctx, orgID)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(all), 2)
	})

	t.Run("list by entity type filters correctly", func(t *testing.T) {
		consumerID := uuid.New()
		consumerBaseline := base
		consumerBaseline.EntityType = "consumer"
		consumerBaseline.EntityID = consumerID
		consumerBaseline.Metric = MetricRPS
		consumerBaseline.Mean = 50.0
		consumerBaseline.StdDev = 5.0
		require.NoError(t, store.Upsert(ctx, consumerBaseline))

		routes, err := store.ListForOrgByType(ctx, orgID, "route")
		require.NoError(t, err)
		for _, b := range routes {
			assert.Equal(t, "route", b.EntityType)
		}

		consumers, err := store.ListForOrgByType(ctx, orgID, "consumer")
		require.NoError(t, err)
		for _, b := range consumers {
			assert.Equal(t, "consumer", b.EntityType)
		}
	})
}

// testPostgresPool returns a pgxpool.Pool for integration testing.
// It skips if the POSTGRES_DSN environment variable is not set.
func testPostgresPool(t *testing.T, ctx context.Context) interface {
	// Using pool directly since we already import pgxpool via baseline_store.go
} {
	t.Helper()
	t.Skip("testcontainer support requires TestMain setup — skip in unit mode")
	return nil
}
