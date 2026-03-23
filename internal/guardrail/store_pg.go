package guardrail

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// PGStore implements Store using PostgreSQL via pgx/v5.
type PGStore struct {
	pool *pgxpool.Pool
}

// NewPGStore creates a PGStore backed by the provided connection pool.
func NewPGStore(pool *pgxpool.Pool) *PGStore {
	return &PGStore{pool: pool}
}

// ListEnabled returns all enabled guardrails for the given org plus system guardrails (zero UUID).
func (s *PGStore) ListEnabled(ctx context.Context, orgID uuid.UUID) ([]Guardrail, error) {
	sysOrgID := uuid.MustParse("00000000-0000-0000-0000-000000000000")
	rows, err := s.pool.Query(ctx, `
		SELECT id, org_id, name, rule_type, rule_value, is_enabled, created_at
		FROM guardrails
		WHERE (org_id = $1 OR org_id = $2) AND is_enabled = true
		ORDER BY created_at ASC`, orgID, sysOrgID)
	if err != nil {
		return nil, fmt.Errorf("listing enabled guardrails: %w", err)
	}
	defer rows.Close()

	var guardrails []Guardrail
	for rows.Next() {
		var g Guardrail
		if err := rows.Scan(&g.ID, &g.OrgID, &g.Name, &g.RuleType, &g.RuleValue, &g.IsEnabled, &g.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning guardrail: %w", err)
		}
		guardrails = append(guardrails, g)
	}
	return guardrails, rows.Err()
}

// SaveViolation persists a new compliance violation.
func (s *PGStore) SaveViolation(ctx context.Context, v *ViolationRecord) error {
	detailsJSON, err := json.Marshal(v.Details)
	if err != nil {
		return fmt.Errorf("marshaling violation details: %w", err)
	}

	_, err = s.pool.Exec(ctx, `
		INSERT INTO compliance_violations (id, org_id, route_id, guardrail_id, detected_at, details)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		v.ID, v.OrgID, v.RouteID, v.GuardrailID, v.DetectedAt, detailsJSON,
	)
	if err != nil {
		return fmt.Errorf("inserting compliance violation: %w", err)
	}
	return nil
}

// ResolveViolation marks a violation as resolved by setting resolved_at.
func (s *PGStore) ResolveViolation(ctx context.Context, routeID uuid.UUID, guardrailID uuid.UUID) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE compliance_violations
		SET resolved_at = NOW()
		WHERE route_id = $1 AND guardrail_id = $2 AND resolved_at IS NULL`,
		routeID, guardrailID,
	)
	if err != nil {
		return fmt.Errorf("resolving compliance violation: %w", err)
	}
	return nil
}

// ListViolations returns violations for the given org.
// If activeOnly is true, only unresolved violations are returned.
func (s *PGStore) ListViolations(ctx context.Context, orgID uuid.UUID, activeOnly bool) ([]ViolationRecord, error) {
	query := `
		SELECT id, org_id, route_id, guardrail_id, detected_at, resolved_at, details
		FROM compliance_violations
		WHERE org_id = $1`
	if activeOnly {
		query += ` AND resolved_at IS NULL`
	}
	query += ` ORDER BY detected_at DESC`

	rows, err := s.pool.Query(ctx, query, orgID)
	if err != nil {
		return nil, fmt.Errorf("listing compliance violations: %w", err)
	}
	defer rows.Close()

	var records []ViolationRecord
	for rows.Next() {
		var v ViolationRecord
		var detailsJSON []byte
		if err := rows.Scan(&v.ID, &v.OrgID, &v.RouteID, &v.GuardrailID, &v.DetectedAt, &v.ResolvedAt, &detailsJSON); err != nil {
			return nil, fmt.Errorf("scanning violation record: %w", err)
		}
		if err := json.Unmarshal(detailsJSON, &v.Details); err != nil {
			return nil, fmt.Errorf("unmarshaling violation details: %w", err)
		}
		records = append(records, v)
	}
	return records, rows.Err()
}

// Create inserts a new guardrail rule.
func (s *PGStore) Create(ctx context.Context, g *Guardrail) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO guardrails (id, org_id, name, rule_type, rule_value, is_enabled)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		g.ID, g.OrgID, g.Name, string(g.RuleType), g.RuleValue, g.IsEnabled,
	)
	if err != nil {
		return fmt.Errorf("inserting guardrail: %w", err)
	}
	return nil
}

// Delete removes a guardrail owned by the given org.
func (s *PGStore) Delete(ctx context.Context, orgID uuid.UUID, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM guardrails WHERE id = $1 AND org_id = $2`, id, orgID)
	if err != nil {
		return fmt.Errorf("deleting guardrail: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

