package ontology

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flexgateway/flexgateway/internal/domain"
)

const (
	defaultWindowInterval = 60 * time.Second
	defaultWindowBatch    = 10_000
	// advisoryLockKey is a stable Postgres advisory lock key for the window aggregator.
	// Prevents double-processing in multi-instance deployments.
	advisoryLockKey = int64(3141592653)
)

// requestTraceRow is an internal representation of a fetched request_traces row.
type requestTraceRow struct {
	ID         int64
	OrgID      uuid.UUID
	ConsumerID *uuid.UUID
	RouteID    uuid.UUID
	BackendID  *uuid.UUID
	Method     string
	Path       string
	Status     int
	LatencyMs  float64
	TracedAt   time.Time
}

// profileKey uniquely identifies a (org, consumer, route) combination.
type profileKey struct {
	OrgID      uuid.UUID
	ConsumerID uuid.UUID
	RouteID    uuid.UUID
}

// relKey uniquely identifies a (org, route → backend) relationship.
type relKey struct {
	OrgID    uuid.UUID
	SourceID uuid.UUID // route_id
	TargetID uuid.UUID // backend_id
}

// relAccumulator accumulates traffic metrics for a single (route → backend) relationship.
type relAccumulator struct {
	orgID            uuid.UUID
	sourceID         uuid.UUID
	targetID         uuid.UUID
	observationCount int64
	errorCount       int64
	totalLatencyMs   float64
	avgLatencyMs     float64
}

// errorRate computes the fraction of requests that resulted in errors.
func (r *relAccumulator) errorRate() float64 {
	if r.observationCount == 0 {
		return 0
	}
	return float64(r.errorCount) / float64(r.observationCount)
}

// WindowAggregator processes batches of request_traces every interval,
// aggregating into consumer_profiles and relationships tables.
type WindowAggregator struct {
	pool     *pgxpool.Pool
	interval time.Duration
	batch    int
	logger   *slog.Logger
}

// AggregatorOption configures WindowAggregator.
type AggregatorOption func(*WindowAggregator)

// WithAggregatorInterval sets the tick interval. Default: 60s.
func WithAggregatorInterval(d time.Duration) AggregatorOption {
	return func(a *WindowAggregator) { a.interval = d }
}

// WithAggregatorBatch sets the maximum rows per window. Default: 10000.
func WithAggregatorBatch(n int) AggregatorOption {
	return func(a *WindowAggregator) { a.batch = n }
}

// WithAggregatorLogger sets the logger.
func WithAggregatorLogger(l *slog.Logger) AggregatorOption {
	return func(a *WindowAggregator) { a.logger = l }
}

// NewWindowAggregator creates a WindowAggregator backed by pool.
func NewWindowAggregator(pool *pgxpool.Pool, opts ...AggregatorOption) *WindowAggregator {
	a := &WindowAggregator{
		pool:     pool,
		interval: defaultWindowInterval,
		batch:    defaultWindowBatch,
		logger:   slog.Default(),
	}
	for _, o := range opts {
		o(a)
	}
	return a
}

// Run starts the aggregation loop. Blocks until ctx is cancelled; returns nil on clean shutdown.
func (a *WindowAggregator) Run(ctx context.Context) error {
	ticker := time.NewTicker(a.interval)
	defer ticker.Stop()

	a.logger.Info("window aggregator started", "interval", a.interval)

	for {
		select {
		case <-ctx.Done():
			a.logger.Info("window aggregator stopping")
			return nil
		case <-ticker.C:
			if err := a.processWindow(ctx); err != nil {
				if ctx.Err() != nil {
					return nil
				}
				a.logger.Error("window aggregation failed", "error", err)
			}
		}
	}
}

// processWindow processes one batch of unprocessed request_traces in a transaction.
// It acquires a Postgres advisory lock to prevent double-processing in multi-instance deploys.
func (a *WindowAggregator) processWindow(ctx context.Context) error {
	if a.pool == nil {
		return nil
	}

	txCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	tx, err := a.pool.Begin(txCtx)
	if err != nil {
		return fmt.Errorf("beginning window tx: %w", err)
	}
	defer tx.Rollback(txCtx) //nolint:errcheck

	// Acquire advisory lock — returns false if another instance holds it.
	var locked bool
	if err := tx.QueryRow(txCtx, "SELECT pg_try_advisory_xact_lock($1)", advisoryLockKey).Scan(&locked); err != nil {
		return fmt.Errorf("acquiring advisory lock: %w", err)
	}
	if !locked {
		a.logger.Debug("window already processing on another instance, skipping")
		return nil
	}

	// Fetch unprocessed traces.
	traces, err := a.fetchUnprocessed(txCtx, tx)
	if err != nil {
		return fmt.Errorf("fetching unprocessed traces: %w", err)
	}
	if len(traces) == 0 {
		return nil
	}

	// Aggregate in-memory.
	profiles := buildProfileMap(traces)
	rels := buildRelMap(traces)

	// Upsert consumer profiles.
	if err := a.upsertProfiles(txCtx, tx, profiles); err != nil {
		return fmt.Errorf("upserting consumer profiles: %w", err)
	}

	// Upsert relationships.
	if err := a.upsertRelationships(txCtx, tx, rels); err != nil {
		return fmt.Errorf("upserting relationships: %w", err)
	}

	// Mark traces as processed.
	ids := make([]int64, len(traces))
	for i, t := range traces {
		ids[i] = t.ID
	}
	if err := a.markProcessed(txCtx, tx, ids); err != nil {
		return fmt.Errorf("marking traces processed: %w", err)
	}

	if err := tx.Commit(txCtx); err != nil {
		return fmt.Errorf("committing window tx: %w", err)
	}

	a.logger.Info("window processed",
		"traces", len(traces),
		"profiles", len(profiles),
		"relationships", len(rels),
	)
	return nil
}

// fetchUnprocessed queries up to a.batch unprocessed request_traces rows.
func (a *WindowAggregator) fetchUnprocessed(ctx context.Context, tx pgx.Tx) ([]requestTraceRow, error) {
	rows, err := tx.Query(ctx,
		`SELECT id, org_id, consumer_id, route_id, backend_id, method, path, status, latency_ms, traced_at
		 FROM request_traces
		 WHERE processed = FALSE
		 ORDER BY traced_at
		 LIMIT $1`,
		a.batch,
	)
	if err != nil {
		return nil, fmt.Errorf("querying request_traces: %w", err)
	}
	defer rows.Close()

	var result []requestTraceRow
	for rows.Next() {
		var r requestTraceRow
		if err := rows.Scan(
			&r.ID, &r.OrgID, &r.ConsumerID, &r.RouteID, &r.BackendID,
			&r.Method, &r.Path, &r.Status, &r.LatencyMs, &r.TracedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning request_trace row: %w", err)
		}
		result = append(result, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating request_traces: %w", err)
	}
	return result, nil
}

// buildProfileMap aggregates traces into ConsumerProfile entries by (org, consumer, route).
// Traces with nil ConsumerID are skipped — no consumer means no behavioral profile.
func buildProfileMap(traces []requestTraceRow) map[profileKey]*domain.ConsumerProfile {
	profiles := make(map[profileKey]*domain.ConsumerProfile, len(traces))
	for _, t := range traces {
		if t.ConsumerID == nil {
			continue
		}
		key := profileKey{OrgID: t.OrgID, ConsumerID: *t.ConsumerID, RouteID: t.RouteID}
		p, exists := profiles[key]
		if !exists {
			p = &domain.ConsumerProfile{
				OrgID:       t.OrgID,
				ConsumerID:  *t.ConsumerID,
				RouteID:     t.RouteID,
				WindowStart: t.TracedAt,
			}
			profiles[key] = p
		}

		// Update weighted average latency.
		newCount := p.RequestCount + 1
		p.AvgLatencyMs = (p.AvgLatencyMs*float64(p.RequestCount) + t.LatencyMs) / float64(newCount)
		p.RequestCount = newCount

		if t.Status >= 400 {
			p.ErrorCount++
		}
		if t.TracedAt.After(p.LastSeen) {
			p.LastSeen = t.TracedAt
		}
		p.IncrementHour(t.TracedAt.UTC().Hour())
	}
	return profiles
}

// buildRelMap aggregates traces into relationship accumulators by (org, route → backend).
// Traces with nil BackendID are skipped — can't determine the target.
// Traces with nil ConsumerID are included — consumer is not required for relationships.
func buildRelMap(traces []requestTraceRow) map[relKey]*relAccumulator {
	rels := make(map[relKey]*relAccumulator, len(traces))
	for _, t := range traces {
		if t.BackendID == nil {
			continue
		}
		key := relKey{OrgID: t.OrgID, SourceID: t.RouteID, TargetID: *t.BackendID}
		acc, exists := rels[key]
		if !exists {
			acc = &relAccumulator{
				orgID:    t.OrgID,
				sourceID: t.RouteID,
				targetID: *t.BackendID,
			}
			rels[key] = acc
		}

		// Update weighted average latency.
		newCount := acc.observationCount + 1
		acc.avgLatencyMs = (acc.avgLatencyMs*float64(acc.observationCount) + t.LatencyMs) / float64(newCount)
		acc.observationCount = newCount
		acc.totalLatencyMs += t.LatencyMs

		if t.Status >= 400 {
			acc.errorCount++
		}
	}
	return rels
}

// upsertProfiles writes consumer profiles to the database.
func (a *WindowAggregator) upsertProfiles(ctx context.Context, tx pgx.Tx, profiles map[profileKey]*domain.ConsumerProfile) error {
	for _, p := range profiles {
		// Convert [24]int to []int32 for Postgres INT[].
		hourly := make([]int32, 24)
		for i, v := range p.HourlyBuckets {
			hourly[i] = int32(v)
		}

		_, err := tx.Exec(ctx, `
			INSERT INTO consumer_profiles
			    (org_id, consumer_id, route_id, request_count, error_count, avg_latency_ms, last_seen, hourly_buckets, window_start)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (org_id, consumer_id, route_id) DO UPDATE SET
			    request_count  = consumer_profiles.request_count + EXCLUDED.request_count,
			    error_count    = consumer_profiles.error_count + EXCLUDED.error_count,
			    avg_latency_ms = CASE
			        WHEN consumer_profiles.request_count + EXCLUDED.request_count = 0 THEN 0
			        ELSE (consumer_profiles.avg_latency_ms * consumer_profiles.request_count +
			              EXCLUDED.avg_latency_ms * EXCLUDED.request_count) /
			             (consumer_profiles.request_count + EXCLUDED.request_count)
			    END,
			    last_seen      = GREATEST(consumer_profiles.last_seen, EXCLUDED.last_seen),
			    hourly_buckets = (
			        SELECT ARRAY(
			            SELECT consumer_profiles.hourly_buckets[i] + EXCLUDED.hourly_buckets[i]
			            FROM generate_series(1, 24) AS i
			        )
			    )
		`,
			p.OrgID, p.ConsumerID, p.RouteID,
			p.RequestCount, p.ErrorCount, p.AvgLatencyMs,
			p.LastSeen, hourly, p.WindowStart,
		)
		if err != nil {
			return fmt.Errorf("upserting consumer profile (%s,%s,%s): %w",
				p.OrgID, p.ConsumerID, p.RouteID, err)
		}
	}
	return nil
}

// upsertRelationships writes relationship observations to the database.
func (a *WindowAggregator) upsertRelationships(ctx context.Context, tx pgx.Tx, rels map[relKey]*relAccumulator) error {
	for _, acc := range rels {
		metadata, err := json.Marshal(map[string]interface{}{
			"observation_count": acc.observationCount,
			"avg_latency_ms":    acc.avgLatencyMs,
			"error_rate":        acc.errorRate(),
		})
		if err != nil {
			return fmt.Errorf("marshaling relationship metadata: %w", err)
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO relationships
			    (id, organization_id, source_type, source_id, relationship, target_type, target_id, metadata, last_seen)
			VALUES (gen_random_uuid(), $1, 'route', $2, 'data_flows_to', 'service', $3, $4, NOW())
			ON CONFLICT (organization_id, source_id, relationship, target_id) DO UPDATE SET
			    metadata = jsonb_set(
			        jsonb_set(
			            jsonb_set(
			                relationships.metadata,
			                '{observation_count}',
			                to_jsonb((COALESCE((relationships.metadata->>'observation_count')::bigint, 0)
			                          + (EXCLUDED.metadata->>'observation_count')::bigint))
			            ),
			            '{avg_latency_ms}',
			            to_jsonb(EXCLUDED.metadata->>'avg_latency_ms')
			        ),
			        '{error_rate}',
			        to_jsonb(EXCLUDED.metadata->>'error_rate')
			    ),
			    last_seen = NOW()
		`,
			acc.orgID, acc.sourceID, acc.targetID, metadata,
		)
		if err != nil {
			return fmt.Errorf("upserting relationship (%s→%s): %w",
				acc.sourceID, acc.targetID, err)
		}
	}
	return nil
}

// markProcessed marks a batch of request_traces rows as processed.
func (a *WindowAggregator) markProcessed(ctx context.Context, tx pgx.Tx, ids []int64) error {
	_, err := tx.Exec(ctx,
		`UPDATE request_traces SET processed = TRUE WHERE id = ANY($1)`,
		ids,
	)
	if err != nil {
		return fmt.Errorf("marking traces processed: %w", err)
	}
	return nil
}
