package masking

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PolicyStore is the interface for loading masking policies from persistent storage.
type PolicyStore interface {
	// LoadForOrg returns all enabled masking policies for the given org,
	// keyed by consumer_id. Returns an empty (non-nil) map when no policies exist.
	LoadForOrg(ctx context.Context, orgID uuid.UUID) (map[uuid.UUID]MaskingPolicy, error)
}

// PostgresPolicyStore loads masking policies from Postgres.
// Uses pgx/v5 directly (not database/sql). Context timeout 5s enforced per query.
type PostgresPolicyStore struct {
	pool *pgxpool.Pool
}

// NewPostgresPolicyStore creates a PostgresPolicyStore backed by the given pool.
func NewPostgresPolicyStore(pool *pgxpool.Pool) *PostgresPolicyStore {
	return &PostgresPolicyStore{pool: pool}
}

// LoadForOrg queries masking_policies for all enabled entries under the org,
// groups them by consumer_id, and returns a map[consumerID]MaskingPolicy.
//
// Security: parameterized query ($1 for org_id). No fmt.Sprintf for SQL.
func (s *PostgresPolicyStore) LoadForOrg(ctx context.Context, orgID uuid.UUID) (map[uuid.UUID]MaskingPolicy, error) {
	qCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	const query = `
		SELECT consumer_id, field_path, strategy, pii_type
		FROM masking_policies
		WHERE org_id = $1
		  AND is_enabled = TRUE
		ORDER BY consumer_id, field_path
	`

	rows, err := s.pool.Query(qCtx, query, orgID)
	if err != nil {
		return nil, fmt.Errorf("masking: query masking_policies for org %s: %w", orgID, err)
	}
	defer rows.Close()

	result := make(map[uuid.UUID]MaskingPolicy)

	for rows.Next() {
		var (
			consumerID uuid.UUID
			fieldPath  string
			strategy   string
			piiType    string
		)
		if err := rows.Scan(&consumerID, &fieldPath, &strategy, &piiType); err != nil {
			return nil, fmt.Errorf("masking: scanning masking_policy row: %w", err)
		}

		policy := result[consumerID]
		policy.ConsumerID = consumerID
		policy.Fields = append(policy.Fields, FieldPolicy{
			Field:    fieldPath,
			Strategy: strategy,
			PIIType:  piiType,
		})
		result[consumerID] = policy
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("masking: iterating masking_policy rows: %w", err)
	}

	return result, nil
}
