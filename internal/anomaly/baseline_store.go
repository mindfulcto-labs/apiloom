package anomaly

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// BaselineStore persists and retrieves pre-computed metric baselines.
// Defined in the consumer (anomaly) package per interfaces-in-consumer rule.
type BaselineStore interface {
	// Upsert inserts or updates a baseline. Uses ON CONFLICT to update existing records.
	Upsert(ctx context.Context, b Baseline) error

	// Get retrieves a single baseline for the given org, entity type, entity ID, and metric.
	// Returns domain.ErrNotFound if no baseline exists.
	Get(ctx context.Context, orgID uuid.UUID, entityType string, entityID uuid.UUID, metric BaselineMetric) (*Baseline, error)

	// ListForOrg returns all baselines for an organization.
	ListForOrg(ctx context.Context, orgID uuid.UUID) ([]Baseline, error)

	// ListForOrgByType returns all baselines for an organization filtered by entity type.
	ListForOrgByType(ctx context.Context, orgID uuid.UUID, entityType string) ([]Baseline, error)
}

// PostgresBaselineStore implements BaselineStore using a pgx/v5 connection pool.
type PostgresBaselineStore struct {
	pool *pgxpool.Pool
}

// NewPostgresBaselineStore creates a PostgresBaselineStore with the given pool.
func NewPostgresBaselineStore(pool *pgxpool.Pool) *PostgresBaselineStore {
	return &PostgresBaselineStore{pool: pool}
}

// Upsert inserts or updates a baseline record using ON CONFLICT DO UPDATE.
func (s *PostgresBaselineStore) Upsert(ctx context.Context, b Baseline) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := s.pool.Exec(ctx,
		`INSERT INTO baselines
		 (org_id, entity_type, entity_id, metric, p50, p95, p99, mean, std_dev, sample_count, window_hours, computed_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		 ON CONFLICT (org_id, entity_type, entity_id, metric, window_hours)
		 DO UPDATE SET
		   p50 = EXCLUDED.p50,
		   p95 = EXCLUDED.p95,
		   p99 = EXCLUDED.p99,
		   mean = EXCLUDED.mean,
		   std_dev = EXCLUDED.std_dev,
		   sample_count = EXCLUDED.sample_count,
		   computed_at = EXCLUDED.computed_at`,
		b.OrgID, b.EntityType, b.EntityID, string(b.Metric),
		b.P50, b.P95, b.P99,
		b.Mean, b.StdDev, b.SampleCount, b.WindowHours, b.ComputedAt,
	)
	if err != nil {
		return fmt.Errorf("upserting baseline: %w", err)
	}
	return nil
}

// Get retrieves a single baseline by org, entity type, entity ID, and metric.
// Returns domain.ErrNotFound if no baseline exists.
func (s *PostgresBaselineStore) Get(ctx context.Context, orgID uuid.UUID, entityType string, entityID uuid.UUID, metric BaselineMetric) (*Baseline, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var b Baseline
	err := s.pool.QueryRow(ctx,
		`SELECT id, org_id, entity_type, entity_id, metric, p50, p95, p99, mean, std_dev, sample_count, window_hours, computed_at
		 FROM baselines
		 WHERE org_id = $1 AND entity_type = $2 AND entity_id = $3 AND metric = $4
		 ORDER BY computed_at DESC
		 LIMIT 1`,
		orgID, entityType, entityID, string(metric),
	).Scan(
		&b.ID, &b.OrgID, &b.EntityType, &b.EntityID,
		&b.Metric, &b.P50, &b.P95, &b.P99,
		&b.Mean, &b.StdDev, &b.SampleCount, &b.WindowHours, &b.ComputedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("baseline for entity %s metric %s: %w", entityID, metric, domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting baseline: %w", err)
	}
	return &b, nil
}

// ListForOrg returns all baselines for an organization.
func (s *PostgresBaselineStore) ListForOrg(ctx context.Context, orgID uuid.UUID) ([]Baseline, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := s.pool.Query(ctx,
		`SELECT id, org_id, entity_type, entity_id, metric, p50, p95, p99, mean, std_dev, sample_count, window_hours, computed_at
		 FROM baselines
		 WHERE org_id = $1
		 ORDER BY entity_type, entity_id, metric`,
		orgID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing baselines for org %s: %w", orgID, err)
	}
	defer rows.Close()

	return scanBaselines(rows)
}

// ListForOrgByType returns all baselines for an organization filtered by entity type.
func (s *PostgresBaselineStore) ListForOrgByType(ctx context.Context, orgID uuid.UUID, entityType string) ([]Baseline, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := s.pool.Query(ctx,
		`SELECT id, org_id, entity_type, entity_id, metric, p50, p95, p99, mean, std_dev, sample_count, window_hours, computed_at
		 FROM baselines
		 WHERE org_id = $1 AND entity_type = $2
		 ORDER BY entity_id, metric`,
		orgID, entityType,
	)
	if err != nil {
		return nil, fmt.Errorf("listing baselines for org %s entity type %s: %w", orgID, entityType, err)
	}
	defer rows.Close()

	return scanBaselines(rows)
}

// scanBaselines scans a rows result set into a slice of Baseline.
func scanBaselines(rows pgx.Rows) ([]Baseline, error) {
	var baselines []Baseline
	for rows.Next() {
		var b Baseline
		if err := rows.Scan(
			&b.ID, &b.OrgID, &b.EntityType, &b.EntityID,
			&b.Metric, &b.P50, &b.P95, &b.P99,
			&b.Mean, &b.StdDev, &b.SampleCount, &b.WindowHours, &b.ComputedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning baseline: %w", err)
		}
		baselines = append(baselines, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating baselines: %w", err)
	}
	return baselines, nil
}
