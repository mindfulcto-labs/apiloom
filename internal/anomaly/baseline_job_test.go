package anomaly

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Mock implementations ---

type mockRouteQuerier struct {
	orgIDs      []uuid.UUID
	routeIDs    map[uuid.UUID][]uuid.UUID
	consumerIDs map[uuid.UUID][]uuid.UUID
}

func (m *mockRouteQuerier) ListOrgIDs(_ context.Context) ([]uuid.UUID, error) {
	return m.orgIDs, nil
}

func (m *mockRouteQuerier) ListRouteIDs(_ context.Context, orgID uuid.UUID) ([]uuid.UUID, error) {
	return m.routeIDs[orgID], nil
}

func (m *mockRouteQuerier) ListConsumerIDs(_ context.Context, orgID uuid.UUID) ([]uuid.UUID, error) {
	return m.consumerIDs[orgID], nil
}

type mockBaselinePromQuerier struct {
	callCount atomic.Int64
	failNext  bool
}

func (m *mockBaselinePromQuerier) QueryPercentiles(_ context.Context, _ string, _ map[string]string, _ time.Duration) (p50, p95, p99, mean, stddev float64, count int, err error) {
	m.callCount.Add(1)
	if m.failNext {
		return 0, 0, 0, 0, 0, 0, errTest
	}
	return 10.0, 50.0, 100.0, 30.0, 5.0, 1000, nil
}

var errTest = &testError{msg: "mock prom error"}

type testError struct{ msg string }

func (e *testError) Error() string { return e.msg }

type mockBaselineStore struct {
	mu       sync.Mutex
	upserted []Baseline
	failAll  bool
}

func (m *mockBaselineStore) Upsert(_ context.Context, b Baseline) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.failAll {
		return errTest
	}
	m.upserted = append(m.upserted, b)
	return nil
}

func (m *mockBaselineStore) Get(_ context.Context, _ uuid.UUID, _ string, _ uuid.UUID, _ BaselineMetric) (*Baseline, error) {
	return nil, nil
}

func (m *mockBaselineStore) ListForOrg(_ context.Context, _ uuid.UUID) ([]Baseline, error) {
	return nil, nil
}

func (m *mockBaselineStore) ListForOrgByType(_ context.Context, _ uuid.UUID, _ string) ([]Baseline, error) {
	return nil, nil
}

// --- Tests ---

func TestBaselineJob_RecomputeCallsUpsertForEachMetric(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	routeID1 := uuid.New()
	routeID2 := uuid.New()

	querier := &mockRouteQuerier{
		orgIDs: []uuid.UUID{orgID},
		routeIDs: map[uuid.UUID][]uuid.UUID{
			orgID: {routeID1, routeID2},
		},
		consumerIDs: map[uuid.UUID][]uuid.UUID{
			orgID: {}, // no consumers
		},
	}
	prom := &mockBaselinePromQuerier{}
	store := &mockBaselineStore{}

	cfg := DefaultBaselineJobConfig()
	cfg.PromQueryTimeout = 5 * time.Second
	job := NewBaselineJob(store, querier, prom, cfg)

	job.recompute(context.Background())

	// 5 metrics * 2 routes = 10 upserts
	store.mu.Lock()
	upsertCount := len(store.upserted)
	store.mu.Unlock()

	assert.Equal(t, 10, upsertCount, "expected 5 metrics * 2 routes = 10 upserts")
}

func TestBaselineJob_RecomputeWithConsumers(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	routeID := uuid.New()
	consumerID := uuid.New()

	querier := &mockRouteQuerier{
		orgIDs: []uuid.UUID{orgID},
		routeIDs: map[uuid.UUID][]uuid.UUID{
			orgID: {routeID},
		},
		consumerIDs: map[uuid.UUID][]uuid.UUID{
			orgID: {consumerID},
		},
	}
	prom := &mockBaselinePromQuerier{}
	store := &mockBaselineStore{}

	cfg := DefaultBaselineJobConfig()
	cfg.PromQueryTimeout = 5 * time.Second
	job := NewBaselineJob(store, querier, prom, cfg)

	job.recompute(context.Background())

	// 5 metrics * (1 route + 1 consumer) = 10 upserts
	store.mu.Lock()
	upsertCount := len(store.upserted)
	store.mu.Unlock()

	assert.Equal(t, 10, upsertCount)
}

func TestBaselineJob_PromQueryErrorContinues(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	routeID := uuid.New()

	querier := &mockRouteQuerier{
		orgIDs: []uuid.UUID{orgID},
		routeIDs: map[uuid.UUID][]uuid.UUID{
			orgID: {routeID},
		},
		consumerIDs: map[uuid.UUID][]uuid.UUID{
			orgID: {},
		},
	}
	prom := &mockBaselinePromQuerier{failNext: true} // all queries fail
	store := &mockBaselineStore{}

	cfg := DefaultBaselineJobConfig()
	cfg.PromQueryTimeout = 5 * time.Second
	job := NewBaselineJob(store, querier, prom, cfg)

	// Should not panic or return error even when prom fails all queries
	job.recompute(context.Background())

	// No upserts should have happened
	store.mu.Lock()
	upsertCount := len(store.upserted)
	store.mu.Unlock()

	assert.Equal(t, 0, upsertCount, "prom errors should cause skip, not abort")
}

func TestBaselineJob_RunStopsOnContextCancel(t *testing.T) {
	t.Parallel()

	querier := &mockRouteQuerier{
		orgIDs: []uuid.UUID{},
	}
	prom := &mockBaselinePromQuerier{}
	store := &mockBaselineStore{}

	cfg := DefaultBaselineJobConfig()
	cfg.Interval = 100 * time.Millisecond // fast tick for test

	job := NewBaselineJob(store, querier, prom, cfg)

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() {
		done <- job.Run(ctx)
	}()

	cancel()

	require.Eventually(t, func() bool {
		select {
		case <-done:
			return true
		default:
			return false
		}
	}, 2*time.Second, 10*time.Millisecond, "Run should return after context cancel")
}

func TestDefaultBaselineJobConfig(t *testing.T) {
	t.Parallel()
	cfg := DefaultBaselineJobConfig()
	assert.Equal(t, 30*time.Minute, cfg.Interval)
	assert.Equal(t, 24, cfg.WindowHours)
	assert.Equal(t, 10*time.Second, cfg.PromQueryTimeout)
}
