//go:build integration

package ontology

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// createTrafficTables creates the traffic tables needed for the window aggregator
// tests. These tables are created by migration 027 in production; in the integration
// test environment (AGE container, no automatic migrations) we create them inline.
// t.Cleanup drops them to avoid interference between test runs.
func createTrafficTables(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_, err := testPool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS request_traces (
		    id              BIGSERIAL PRIMARY KEY,
		    org_id          UUID        NOT NULL,
		    consumer_id     UUID,
		    route_id        UUID        NOT NULL,
		    method          TEXT        NOT NULL,
		    path            TEXT        NOT NULL,
		    status          INT         NOT NULL,
		    latency_ms      FLOAT       NOT NULL,
		    backend_id      UUID,
		    traced_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		    processed       BOOLEAN     NOT NULL DEFAULT FALSE
		);
		CREATE TABLE IF NOT EXISTS consumer_profiles (
		    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
		    org_id          UUID        NOT NULL,
		    consumer_id     UUID        NOT NULL,
		    route_id        UUID        NOT NULL,
		    request_count   BIGINT      NOT NULL DEFAULT 0,
		    error_count     BIGINT      NOT NULL DEFAULT 0,
		    avg_latency_ms  FLOAT       NOT NULL DEFAULT 0,
		    last_seen       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		    hourly_buckets  INT[]       NOT NULL DEFAULT ARRAY_FILL(0, ARRAY[24]),
		    window_start    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		    CONSTRAINT uq_consumer_profile_integ UNIQUE (org_id, consumer_id, route_id)
		);
		CREATE TABLE IF NOT EXISTS relationships (
		    id              UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
		    organization_id UUID        NOT NULL,
		    source_type     TEXT        NOT NULL,
		    source_id       UUID        NOT NULL,
		    relationship    TEXT        NOT NULL,
		    target_type     TEXT        NOT NULL,
		    target_id       UUID        NOT NULL,
		    metadata        JSONB       NOT NULL DEFAULT '{}',
		    first_seen      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		    last_seen       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		    CONSTRAINT uq_relationship_integ UNIQUE (organization_id, source_id, relationship, target_id)
		);
	`)
	require.NoError(t, err, "creating traffic tables")

	t.Cleanup(func() {
		cleanCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, _ = testPool.Exec(cleanCtx, `
			DROP TABLE IF EXISTS request_traces;
			DROP TABLE IF EXISTS consumer_profiles;
			DROP TABLE IF EXISTS relationships;
		`)
	})
}

func TestWindowAggregator_ProcessWindow(t *testing.T) {
	createTrafficTables(t)

	ctx := context.Background()
	orgID := uuid.New()
	c1 := uuid.New()
	c2 := uuid.New()
	r1 := uuid.New()
	b1 := uuid.New()

	now := time.Now().UTC()

	// Insert 15 request_traces:
	//   5 traces: org=A, consumer=C1, route=R1, backend=B1, status=200, latency=50ms
	//   5 traces: org=A, consumer=C1, route=R1, backend=B1, status=404, latency=30ms
	//   5 traces: org=A, consumer=C2, route=R1, backend=B1, status=200, latency=80ms
	type traceRow struct {
		orgID      uuid.UUID
		consumerID uuid.UUID
		routeID    uuid.UUID
		backendID  uuid.UUID
		status     int
		latencyMs  float64
	}

	traces := []traceRow{}
	for i := 0; i < 5; i++ {
		traces = append(traces, traceRow{orgID, c1, r1, b1, 200, 50.0})
	}
	for i := 0; i < 5; i++ {
		traces = append(traces, traceRow{orgID, c1, r1, b1, 404, 30.0})
	}
	for i := 0; i < 5; i++ {
		traces = append(traces, traceRow{orgID, c2, r1, b1, 200, 80.0})
	}

	insertCtx, insertCancel := context.WithTimeout(ctx, 5*time.Second)
	defer insertCancel()
	for _, tr := range traces {
		_, err := testPool.Exec(insertCtx, `
			INSERT INTO request_traces
			    (org_id, consumer_id, route_id, backend_id, method, path, status, latency_ms, traced_at)
			VALUES ($1, $2, $3, $4, 'GET', '/api/test', $5, $6, $7)
		`, tr.orgID, tr.consumerID, tr.routeID, tr.backendID, tr.status, tr.latencyMs, now)
		require.NoError(t, err, "inserting test trace")
	}

	// Run processWindow directly (not via Run so we don't need a ticker).
	aggregator := NewWindowAggregator(testPool,
		WithAggregatorInterval(time.Hour), // irrelevant — we call processWindow directly
	)
	err := aggregator.processWindow(ctx)
	require.NoError(t, err, "processWindow must not error")

	// Assert consumer_profiles has 2 rows (C1 and C2).
	var profileCount int
	countCtx, countCancel := context.WithTimeout(ctx, 5*time.Second)
	defer countCancel()
	err = testPool.QueryRow(countCtx,
		"SELECT COUNT(*) FROM consumer_profiles WHERE org_id = $1", orgID,
	).Scan(&profileCount)
	require.NoError(t, err)
	require.Equal(t, 2, profileCount, "expected 2 consumer profiles (C1 and C2)")

	// Assert C1 profile: request_count=10, error_count=5, avg_latency_ms=40.0
	// C1 has 5×200 (50ms each) + 5×404 (30ms each) = 10 requests, 5 errors
	// avg = (5*50 + 5*30) / 10 = 400 / 10 = 40.0
	var c1Count, c1ErrorCount int64
	var c1AvgLatency float64
	c1Ctx, c1Cancel := context.WithTimeout(ctx, 5*time.Second)
	defer c1Cancel()
	err = testPool.QueryRow(c1Ctx,
		`SELECT request_count, error_count, avg_latency_ms
		 FROM consumer_profiles
		 WHERE org_id = $1 AND consumer_id = $2 AND route_id = $3`,
		orgID, c1, r1,
	).Scan(&c1Count, &c1ErrorCount, &c1AvgLatency)
	require.NoError(t, err, "querying C1 profile")
	require.Equal(t, int64(10), c1Count, "C1 request_count must be 10")
	require.Equal(t, int64(5), c1ErrorCount, "C1 error_count must be 5")
	require.InDelta(t, 40.0, c1AvgLatency, 0.01, "C1 avg_latency_ms must be 40.0")

	// Assert relationships has 1 row (R1 → B1, data_flows_to).
	var relCount int
	relCtx, relCancel := context.WithTimeout(ctx, 5*time.Second)
	defer relCancel()
	err = testPool.QueryRow(relCtx,
		`SELECT COUNT(*) FROM relationships
		 WHERE organization_id = $1 AND source_id = $2 AND target_id = $3
		 AND relationship = 'data_flows_to'`,
		orgID, r1, b1,
	).Scan(&relCount)
	require.NoError(t, err)
	require.Equal(t, 1, relCount, "expected 1 relationship row (R1 → B1)")

	// Assert relationships.metadata observation_count = 15 (all 15 traces share same route→backend).
	var obsCount int
	obsCtx, obsCancel := context.WithTimeout(ctx, 5*time.Second)
	defer obsCancel()
	err = testPool.QueryRow(obsCtx,
		`SELECT (metadata->>'observation_count')::int
		 FROM relationships
		 WHERE organization_id = $1 AND source_id = $2 AND target_id = $3`,
		orgID, r1, b1,
	).Scan(&obsCount)
	require.NoError(t, err)
	require.Equal(t, 15, obsCount, "relationships observation_count must be 15")

	// Assert all 15 request_traces rows have processed=true.
	var processedCount int
	procCtx, procCancel := context.WithTimeout(ctx, 5*time.Second)
	defer procCancel()
	err = testPool.QueryRow(procCtx,
		"SELECT COUNT(*) FROM request_traces WHERE org_id = $1 AND processed = TRUE", orgID,
	).Scan(&processedCount)
	require.NoError(t, err)
	require.Equal(t, 15, processedCount, "all 15 traces must be marked processed=true")
}
