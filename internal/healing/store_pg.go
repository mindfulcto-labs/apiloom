package healing

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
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

// Save inserts a new healing pipeline event into the database.
func (s *PGStore) Save(ctx context.Context, e *Event) error {
	evidence, err := json.Marshal(e.Evidence)
	if err != nil {
		return fmt.Errorf("marshaling evidence: %w", err)
	}

	_, err = s.pool.Exec(ctx, `
		INSERT INTO healing_pipeline_events
		    (id, org_id, anomaly_id, action_type, risk_level, state, evidence, proposed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		e.ID, e.OrgID, e.AnomalyID, string(e.ActionType),
		string(e.RiskLevel), string(e.State), evidence, e.ProposedAt,
	)
	if err != nil {
		return fmt.Errorf("inserting healing event: %w", err)
	}
	return nil
}

// Get retrieves a healing pipeline event by ID.
func (s *PGStore) Get(ctx context.Context, id uuid.UUID) (*Event, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id, org_id, anomaly_id, action_type, risk_level, state, evidence,
		       proposed_at, approved_at, approved_by, executed_at, completed_at,
		       error_message, learned_at
		FROM healing_pipeline_events WHERE id = $1`, id)

	return scanEvent(row)
}

// UpdateState transitions a healing event to a new state.
func (s *PGStore) UpdateState(ctx context.Context, id uuid.UUID, state PipelineState) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE healing_pipeline_events SET state = $1 WHERE id = $2`,
		string(state), id,
	)
	if err != nil {
		return fmt.Errorf("updating healing event state: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// SetApproved records the approval of a healing event.
func (s *PGStore) SetApproved(ctx context.Context, id uuid.UUID, approverID uuid.UUID) error {
	now := time.Now().UTC()
	tag, err := s.pool.Exec(ctx,
		`UPDATE healing_pipeline_events SET state = 'approved', approved_at = $1, approved_by = $2 WHERE id = $3`,
		now, approverID, id,
	)
	if err != nil {
		return fmt.Errorf("setting healing event approved: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// SetCompleted marks a healing event as completed.
func (s *PGStore) SetCompleted(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	_, err := s.pool.Exec(ctx,
		`UPDATE healing_pipeline_events SET state = 'completed', completed_at = $1 WHERE id = $2`,
		now, id,
	)
	if err != nil {
		return fmt.Errorf("marking healing event completed: %w", err)
	}
	return nil
}

// SetFailed marks a healing event as failed with an error message.
func (s *PGStore) SetFailed(ctx context.Context, id uuid.UUID, errMsg string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE healing_pipeline_events SET state = 'failed', error_message = $1 WHERE id = $2`,
		errMsg, id,
	)
	if err != nil {
		return fmt.Errorf("marking healing event failed: %w", err)
	}
	return nil
}

// SetLearned marks a healing event as having updated baselines.
func (s *PGStore) SetLearned(ctx context.Context, id uuid.UUID) error {
	now := time.Now().UTC()
	_, err := s.pool.Exec(ctx,
		`UPDATE healing_pipeline_events SET learned_at = $1 WHERE id = $2`,
		now, id,
	)
	if err != nil {
		return fmt.Errorf("marking healing event learned: %w", err)
	}
	return nil
}

// ListPending returns events in proposed or approved states for the given org.
// If orgID is the zero UUID, returns pending events for all orgs (used by poller).
func (s *PGStore) ListPending(ctx context.Context, orgID uuid.UUID) ([]Event, error) {
	var rows pgx.Rows
	var err error
	if orgID == uuid.Nil {
		rows, err = s.pool.Query(ctx, `
			SELECT id, org_id, anomaly_id, action_type, risk_level, state, evidence,
			       proposed_at, approved_at, approved_by, executed_at, completed_at,
			       error_message, learned_at
			FROM healing_pipeline_events
			WHERE state IN ('proposed', 'approved', 'executing')
			ORDER BY proposed_at ASC`)
	} else {
		rows, err = s.pool.Query(ctx, `
			SELECT id, org_id, anomaly_id, action_type, risk_level, state, evidence,
			       proposed_at, approved_at, approved_by, executed_at, completed_at,
			       error_message, learned_at
			FROM healing_pipeline_events
			WHERE org_id = $1 AND state IN ('proposed', 'approved', 'executing')
			ORDER BY proposed_at ASC`, orgID)
	}
	if err != nil {
		return nil, fmt.Errorf("listing pending healing events: %w", err)
	}
	defer rows.Close()

	var events []Event
	for rows.Next() {
		e, err := scanEvent(rows)
		if err != nil {
			return nil, err
		}
		events = append(events, *e)
	}
	return events, rows.Err()
}

// scanEvent reads an Event from a pgx row (query row or rows).
type pgxScanner interface {
	Scan(dest ...any) error
}

func scanEvent(row pgxScanner) (*Event, error) {
	var e Event
	var evidenceJSON []byte
	var errMsg *string

	err := row.Scan(
		&e.ID, &e.OrgID, &e.AnomalyID,
		&e.ActionType, &e.RiskLevel, &e.State,
		&evidenceJSON,
		&e.ProposedAt, &e.ApprovedAt, &e.ApprovedBy,
		&e.ExecutedAt, &e.CompletedAt,
		&errMsg, &e.LearnedAt,
	)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("scanning healing event: %w", err)
	}

	if errMsg != nil {
		e.ErrorMsg = *errMsg
	}

	if len(evidenceJSON) > 0 {
		if err := json.Unmarshal(evidenceJSON, &e.Evidence); err != nil {
			return nil, fmt.Errorf("unmarshaling evidence: %w", err)
		}
	}
	return &e, nil
}
