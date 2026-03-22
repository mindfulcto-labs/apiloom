// Package billing provides the durable usage event pipeline for API metering.
package billing

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// Outbox stores usage events durably in Postgres for later processing.
// It implements the transactional outbox pattern with SKIP LOCKED for
// concurrent drain workers.
type Outbox struct {
	pool *pgxpool.Pool
}

// NewOutbox creates a new Outbox backed by the given connection pool.
func NewOutbox(pool *pgxpool.Pool) *Outbox {
	return &Outbox{pool: pool}
}

// Insert writes a usage event to the billing_outbox table.
// If event.ID is zero, a new UUID is generated.
func (o *Outbox) Insert(ctx context.Context, event *domain.UsageEvent) error {
	if event.ID == uuid.Nil {
		event.ID = uuid.New()
	}
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now()
	}

	if o.pool == nil {
		return fmt.Errorf("inserting usage event: pool is nil")
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := o.pool.Exec(ctx,
		`INSERT INTO billing_outbox
			(id, organization_id, consumer_id, api_id, method, path,
			 status_code, latency_ms, tokens_used, bytes_in, bytes_out, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		event.ID, event.OrganizationID, event.ConsumerID, event.APIID,
		event.Method, event.Path, event.StatusCode, event.LatencyMs,
		event.TokensUsed, event.BytesIn, event.BytesOut, event.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("inserting usage event: %w", err)
	}
	return nil
}

// BatchClaim selects up to limit unsent events and locks them using
// FOR UPDATE SKIP LOCKED to allow concurrent drain workers.
func (o *Outbox) BatchClaim(ctx context.Context, limit int) ([]*domain.UsageEvent, error) {
	if o.pool == nil {
		return nil, fmt.Errorf("claiming usage events: pool is nil")
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := o.pool.Query(ctx,
		`SELECT id, organization_id, consumer_id, api_id, method, path,
		        status_code, latency_ms, tokens_used, bytes_in, bytes_out, created_at
		 FROM billing_outbox
		 WHERE sent_at IS NULL
		 ORDER BY created_at
		 LIMIT $1
		 FOR UPDATE SKIP LOCKED`, limit)
	if err != nil {
		return nil, fmt.Errorf("claiming usage events: %w", err)
	}
	defer rows.Close()

	var events []*domain.UsageEvent
	for rows.Next() {
		var e domain.UsageEvent
		if err := rows.Scan(
			&e.ID, &e.OrganizationID, &e.ConsumerID, &e.APIID,
			&e.Method, &e.Path, &e.StatusCode, &e.LatencyMs,
			&e.TokensUsed, &e.BytesIn, &e.BytesOut, &e.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning usage event: %w", err)
		}
		events = append(events, &e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating usage events: %w", err)
	}
	return events, nil
}

// MarkSent sets sent_at on the given event IDs.
func (o *Outbox) MarkSent(ctx context.Context, ids []uuid.UUID) error {
	if o.pool == nil {
		return fmt.Errorf("marking events sent: pool is nil")
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := o.pool.Exec(ctx,
		`UPDATE billing_outbox SET sent_at = NOW() WHERE id = ANY($1)`, ids)
	if err != nil {
		return fmt.Errorf("marking events sent: %w", err)
	}
	return nil
}

// DeleteOlderThan removes sent events older than the given retention period.
func (o *Outbox) DeleteOlderThan(ctx context.Context, age time.Duration) (int64, error) {
	if o.pool == nil {
		return 0, fmt.Errorf("deleting old events: pool is nil")
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tag, err := o.pool.Exec(ctx,
		`DELETE FROM billing_outbox WHERE sent_at IS NOT NULL AND sent_at < NOW() - $1::interval`,
		age.String())
	if err != nil {
		return 0, fmt.Errorf("deleting old events: %w", err)
	}
	return tag.RowsAffected(), nil
}

// CountPending returns the number of unsent events in the outbox.
func (o *Outbox) CountPending(ctx context.Context) (int64, error) {
	if o.pool == nil {
		return 0, fmt.Errorf("counting pending events: pool is nil")
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var count int64
	err := o.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM billing_outbox WHERE sent_at IS NULL`).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("counting pending events: %w", err)
	}
	return count, nil
}
