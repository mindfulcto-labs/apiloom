package billing

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// MeteringEvent represents a single API request event for billing purposes.
// Events are written to the metering_events table (UNLOGGED for performance),
// then forwarded to OpenMeter by the OutboxWorker.
type MeteringEvent struct {
	ID         uuid.UUID  `json:"id"`
	ConsumerID uuid.UUID  `json:"consumer_id"`
	OrgID      uuid.UUID  `json:"org_id"`
	RouteID    uuid.UUID  `json:"route_id"`
	Method     string     `json:"method"`
	StatusCode int        `json:"status_code"`
	TokensIn   int64      `json:"tokens_in"`
	TokensOut  int64      `json:"tokens_out"`
	CostUSD    float64    `json:"cost_usd"`
	ModelName  string     `json:"model_name"`
	CreatedAt  time.Time  `json:"created_at"`
	SentAt     *time.Time `json:"sent_at,omitempty"`
}

// MeteringStore is the interface for writing and reading metering events from the outbox.
// Defined in this package (consumer/billing) per project conventions.
type MeteringStore interface {
	// Append writes a metering event to the metering_events table.
	Append(ctx context.Context, event MeteringEvent) error
	// Pending returns unsent events (sent_at IS NULL) ordered by created_at.
	Pending(ctx context.Context, limit int) ([]MeteringEvent, error)
	// MarkSent sets sent_at = NOW() for the given event IDs.
	MarkSent(ctx context.Context, ids []uuid.UUID) error
}

// PostgresMeteringStore implements MeteringStore using pgxpool.
// It writes to the metering_events UNLOGGED table (acceptable data loss on crash —
// events are a best-effort billing input and are recoverable from request_traces).
type PostgresMeteringStore struct {
	pool *pgxpool.Pool
}

// NewPostgresMeteringStore creates a PostgresMeteringStore backed by the given pool.
func NewPostgresMeteringStore(pool *pgxpool.Pool) *PostgresMeteringStore {
	return &PostgresMeteringStore{pool: pool}
}

// Append inserts a metering event into the metering_events table.
// If the event ID is zero, a new UUID is generated.
func (s *PostgresMeteringStore) Append(ctx context.Context, event MeteringEvent) error {
	if s.pool == nil {
		return fmt.Errorf("metering store: pool is nil")
	}
	if event.ID == uuid.Nil {
		event.ID = uuid.New()
	}
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now().UTC()
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := s.pool.Exec(ctx, `
		INSERT INTO metering_events
			(id, consumer_id, org_id, route_id, method, status_code,
			 tokens_in, tokens_out, cost_usd, model_name, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		event.ID, event.ConsumerID, event.OrgID, event.RouteID,
		event.Method, event.StatusCode,
		event.TokensIn, event.TokensOut, event.CostUSD, event.ModelName,
		event.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("metering store append: %w", err)
	}
	return nil
}

// Pending returns up to limit unsent events ordered by created_at ascending.
func (s *PostgresMeteringStore) Pending(ctx context.Context, limit int) ([]MeteringEvent, error) {
	if s.pool == nil {
		return nil, fmt.Errorf("metering store: pool is nil")
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := s.pool.Query(ctx, `
		SELECT id, consumer_id, org_id, route_id, method, status_code,
		       tokens_in, tokens_out, cost_usd, model_name, created_at, sent_at
		FROM metering_events
		WHERE sent_at IS NULL
		ORDER BY created_at
		LIMIT $1`, limit)
	if err != nil {
		return nil, fmt.Errorf("metering store pending: %w", err)
	}
	defer rows.Close()

	var events []MeteringEvent
	for rows.Next() {
		var e MeteringEvent
		if err := rows.Scan(
			&e.ID, &e.ConsumerID, &e.OrgID, &e.RouteID,
			&e.Method, &e.StatusCode,
			&e.TokensIn, &e.TokensOut, &e.CostUSD, &e.ModelName,
			&e.CreatedAt, &e.SentAt,
		); err != nil {
			return nil, fmt.Errorf("metering store pending scan: %w", err)
		}
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("metering store pending rows: %w", err)
	}
	return events, nil
}

// MarkSent sets sent_at = NOW() for the given event IDs in a single UPDATE.
func (s *PostgresMeteringStore) MarkSent(ctx context.Context, ids []uuid.UUID) error {
	if s.pool == nil {
		return fmt.Errorf("metering store: pool is nil")
	}
	if len(ids) == 0 {
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := s.pool.Exec(ctx,
		`UPDATE metering_events SET sent_at = NOW() WHERE id = ANY($1)`, ids)
	if err != nil {
		return fmt.Errorf("metering store mark sent: %w", err)
	}
	return nil
}
