package ontology

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// TestBuildProfileMap tests in-memory aggregation logic without a database.
func TestBuildProfileMap(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	consumer1 := uuid.New()
	consumer2 := uuid.New()
	route1 := uuid.New()

	t.Run("empty batch returns empty map", func(t *testing.T) {
		t.Parallel()
		result := buildProfileMap(nil)
		assert.Empty(t, result)
	})

	t.Run("single trace creates single profile", func(t *testing.T) {
		t.Parallel()
		now := time.Now().UTC()
		traces := []requestTraceRow{
			{
				OrgID:      orgID,
				ConsumerID: &consumer1,
				RouteID:    route1,
				Status:     200,
				LatencyMs:  10.0,
				TracedAt:   now,
			},
		}
		result := buildProfileMap(traces)
		require.Len(t, result, 1)
		key := profileKey{OrgID: orgID, ConsumerID: consumer1, RouteID: route1}
		p, ok := result[key]
		require.True(t, ok)
		assert.Equal(t, int64(1), p.RequestCount)
		assert.Equal(t, int64(0), p.ErrorCount)
		assert.InDelta(t, 10.0, p.AvgLatencyMs, 0.001)
	})

	t.Run("3 traces same consumer-route merged into single profile", func(t *testing.T) {
		t.Parallel()
		now := time.Now().UTC()
		traces := []requestTraceRow{
			{OrgID: orgID, ConsumerID: &consumer1, RouteID: route1, Status: 200, LatencyMs: 10.0, TracedAt: now},
			{OrgID: orgID, ConsumerID: &consumer1, RouteID: route1, Status: 404, LatencyMs: 5.0, TracedAt: now},
			{OrgID: orgID, ConsumerID: &consumer1, RouteID: route1, Status: 200, LatencyMs: 15.0, TracedAt: now},
		}
		result := buildProfileMap(traces)
		require.Len(t, result, 1)
		key := profileKey{OrgID: orgID, ConsumerID: consumer1, RouteID: route1}
		p := result[key]
		assert.Equal(t, int64(3), p.RequestCount)
		assert.Equal(t, int64(1), p.ErrorCount) // 404
		assert.InDelta(t, 10.0, p.AvgLatencyMs, 0.001) // (10+5+15)/3
	})

	t.Run("2 different consumers same route produces 2 profiles", func(t *testing.T) {
		t.Parallel()
		now := time.Now().UTC()
		traces := []requestTraceRow{
			{OrgID: orgID, ConsumerID: &consumer1, RouteID: route1, Status: 200, LatencyMs: 10.0, TracedAt: now},
			{OrgID: orgID, ConsumerID: &consumer2, RouteID: route1, Status: 200, LatencyMs: 20.0, TracedAt: now},
		}
		result := buildProfileMap(traces)
		assert.Len(t, result, 2)
	})

	t.Run("nil consumer_id skips profile creation", func(t *testing.T) {
		t.Parallel()
		now := time.Now().UTC()
		traces := []requestTraceRow{
			{OrgID: orgID, ConsumerID: nil, RouteID: route1, Status: 200, LatencyMs: 10.0, TracedAt: now},
		}
		result := buildProfileMap(traces)
		assert.Empty(t, result, "nil consumer should not create a profile")
	})

	t.Run("hourly_buckets: 3 traces at hours 9, 9, 14", func(t *testing.T) {
		t.Parallel()
		base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		hour9 := base.Add(9 * time.Hour)
		hour14 := base.Add(14 * time.Hour)
		traces := []requestTraceRow{
			{OrgID: orgID, ConsumerID: &consumer1, RouteID: route1, Status: 200, LatencyMs: 5.0, TracedAt: hour9},
			{OrgID: orgID, ConsumerID: &consumer1, RouteID: route1, Status: 200, LatencyMs: 5.0, TracedAt: hour9},
			{OrgID: orgID, ConsumerID: &consumer1, RouteID: route1, Status: 200, LatencyMs: 5.0, TracedAt: hour14},
		}
		result := buildProfileMap(traces)
		require.Len(t, result, 1)
		key := profileKey{OrgID: orgID, ConsumerID: consumer1, RouteID: route1}
		p := result[key]
		assert.Equal(t, 2, p.HourlyBuckets[9], "hour 9 should have 2 requests")
		assert.Equal(t, 1, p.HourlyBuckets[14], "hour 14 should have 1 request")
	})
}

// TestBuildRelMap tests relationship accumulation logic without a database.
func TestBuildRelMap(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	route1 := uuid.New()
	backend1 := uuid.New()
	backend2 := uuid.New()

	t.Run("empty batch returns empty map", func(t *testing.T) {
		t.Parallel()
		result := buildRelMap(nil)
		assert.Empty(t, result)
	})

	t.Run("nil backend_id skips relationship", func(t *testing.T) {
		t.Parallel()
		now := time.Now().UTC()
		traces := []requestTraceRow{
			{OrgID: orgID, RouteID: route1, BackendID: nil, Status: 200, LatencyMs: 10.0, TracedAt: now},
		}
		result := buildRelMap(traces)
		assert.Empty(t, result, "nil backend should not create a relationship")
	})

	t.Run("3 traces same route-backend produces single accumulator", func(t *testing.T) {
		t.Parallel()
		now := time.Now().UTC()
		traces := []requestTraceRow{
			{OrgID: orgID, RouteID: route1, BackendID: &backend1, Status: 200, LatencyMs: 10.0, TracedAt: now},
			{OrgID: orgID, RouteID: route1, BackendID: &backend1, Status: 500, LatencyMs: 20.0, TracedAt: now},
			{OrgID: orgID, RouteID: route1, BackendID: &backend1, Status: 200, LatencyMs: 15.0, TracedAt: now},
		}
		result := buildRelMap(traces)
		require.Len(t, result, 1)
		key := relKey{OrgID: orgID, SourceID: route1, TargetID: backend1}
		acc, ok := result[key]
		require.True(t, ok)
		assert.Equal(t, int64(3), acc.observationCount)
		assert.Equal(t, int64(1), acc.errorCount) // 500
		assert.InDelta(t, 15.0, acc.avgLatencyMs, 0.001) // (10+20+15)/3
	})

	t.Run("different backends produce different relationships", func(t *testing.T) {
		t.Parallel()
		now := time.Now().UTC()
		traces := []requestTraceRow{
			{OrgID: orgID, RouteID: route1, BackendID: &backend1, Status: 200, LatencyMs: 10.0, TracedAt: now},
			{OrgID: orgID, RouteID: route1, BackendID: &backend2, Status: 200, LatencyMs: 20.0, TracedAt: now},
		}
		result := buildRelMap(traces)
		assert.Len(t, result, 2)
	})

	t.Run("nil consumer_id still creates relationship", func(t *testing.T) {
		t.Parallel()
		now := time.Now().UTC()
		traces := []requestTraceRow{
			{OrgID: orgID, ConsumerID: nil, RouteID: route1, BackendID: &backend1, Status: 200, LatencyMs: 10.0, TracedAt: now},
		}
		result := buildRelMap(traces)
		assert.Len(t, result, 1, "nil consumer should not prevent relationship creation")
	})
}

// TestWindowAggregator_RunExitsOnCancel tests the clean shutdown of the aggregation loop.
func TestWindowAggregator_RunExitsOnCancel(t *testing.T) {
	t.Parallel()

	a := NewWindowAggregator(nil,
		WithAggregatorInterval(1*time.Hour), // long interval, won't fire
	)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	err := a.Run(ctx)
	assert.NoError(t, err, "Run should return nil on context cancellation")
}

// TestWindowAggregator_ProfileKeyUniqueness verifies profile key equality behavior.
func TestWindowAggregator_ProfileKeyUniqueness(t *testing.T) {
	t.Parallel()

	org := uuid.New()
	consumer := uuid.New()
	route := uuid.New()

	k1 := profileKey{OrgID: org, ConsumerID: consumer, RouteID: route}
	k2 := profileKey{OrgID: org, ConsumerID: consumer, RouteID: route}
	k3 := profileKey{OrgID: org, ConsumerID: uuid.New(), RouteID: route}

	m := map[profileKey]int{}
	m[k1] = 1
	m[k2]++
	m[k3] = 1

	assert.Equal(t, 2, m[k1], "same keys should map to same entry")
	assert.Equal(t, 1, m[k3], "different consumer ID should be separate key")
}

// TestWindowAggregator_ErrorRateComputation verifies error_rate calculation.
func TestWindowAggregator_ErrorRateComputation(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	route := uuid.New()
	backend := uuid.New()
	now := time.Now().UTC()

	traces := []requestTraceRow{
		{OrgID: orgID, RouteID: route, BackendID: &backend, Status: 200, LatencyMs: 10.0, TracedAt: now},
		{OrgID: orgID, RouteID: route, BackendID: &backend, Status: 500, LatencyMs: 20.0, TracedAt: now},
		{OrgID: orgID, RouteID: route, BackendID: &backend, Status: 404, LatencyMs: 5.0, TracedAt: now},
		{OrgID: orgID, RouteID: route, BackendID: &backend, Status: 200, LatencyMs: 15.0, TracedAt: now},
	}

	result := buildRelMap(traces)
	key := relKey{OrgID: orgID, SourceID: route, TargetID: backend}
	acc := result[key]

	// 2 errors out of 4 = 0.5 error rate
	assert.Equal(t, int64(4), acc.observationCount)
	assert.Equal(t, int64(2), acc.errorCount)
	expectedErrorRate := 0.5
	assert.InDelta(t, expectedErrorRate, acc.errorRate(), 0.001)
}

// helper to make context available in test file (unexported test-only access)
// since we're in the same package (package ontology), we can access unexported symbols.
var _ = domain.RequestTrace{} // ensure domain import used
