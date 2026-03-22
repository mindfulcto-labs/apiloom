package webhook

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
)

// Store provides CRUD operations for webhook endpoints and delivery logging.
type Store struct {
	pool *pgxpool.Pool
}

// NewStore creates a webhook Store backed by the given connection pool.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// CreateEndpoint registers a new webhook endpoint for an organization.
func (s *Store) CreateEndpoint(ctx context.Context, ep *WebhookEndpoint) (*WebhookEndpoint, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	orgID, err := config.OrgFromContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("creating webhook endpoint: %w", err)
	}

	var result WebhookEndpoint
	err = config.WithOrgTx(ctx, s.pool, orgID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`INSERT INTO webhook_endpoints (organization_id, url, secret, events, description, active)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 RETURNING id, organization_id, url, secret, events, description, active, created_at, updated_at`,
			orgID, ep.URL, ep.Secret, ep.Events, ep.Description, ep.Active,
		).Scan(
			&result.ID, &result.OrganizationID, &result.URL, &result.Secret,
			&result.Events, &result.Description, &result.Active,
			&result.CreatedAt, &result.UpdatedAt,
		)
	})
	if err != nil {
		return nil, fmt.Errorf("creating webhook endpoint: %w", err)
	}
	return &result, nil
}

// ListEndpoints returns all webhook endpoints for the given org.
func (s *Store) ListEndpoints(ctx context.Context, orgID uuid.UUID) ([]WebhookEndpoint, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var endpoints []WebhookEndpoint
	err := config.WithOrgTx(ctx, s.pool, orgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT id, organization_id, url, secret, events, description, active, created_at, updated_at
			 FROM webhook_endpoints
			 ORDER BY created_at DESC`)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var ep WebhookEndpoint
			if err := rows.Scan(
				&ep.ID, &ep.OrganizationID, &ep.URL, &ep.Secret,
				&ep.Events, &ep.Description, &ep.Active,
				&ep.CreatedAt, &ep.UpdatedAt,
			); err != nil {
				return err
			}
			endpoints = append(endpoints, ep)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("listing webhook endpoints: %w", err)
	}
	return endpoints, nil
}

// ListEndpointsByEvent returns active endpoints subscribed to the given event type.
func (s *Store) ListEndpointsByEvent(ctx context.Context, orgID uuid.UUID, event string) ([]WebhookEndpoint, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var endpoints []WebhookEndpoint
	err := config.WithOrgTx(ctx, s.pool, orgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT id, organization_id, url, secret, events, description, active, created_at, updated_at
			 FROM webhook_endpoints
			 WHERE active = true AND ($1 = ANY(events) OR events = '{}')
			 ORDER BY created_at DESC`,
			event)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var ep WebhookEndpoint
			if err := rows.Scan(
				&ep.ID, &ep.OrganizationID, &ep.URL, &ep.Secret,
				&ep.Events, &ep.Description, &ep.Active,
				&ep.CreatedAt, &ep.UpdatedAt,
			); err != nil {
				return err
			}
			endpoints = append(endpoints, ep)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("listing webhook endpoints by event: %w", err)
	}
	return endpoints, nil
}

// GetEndpoint returns a single endpoint by ID.
func (s *Store) GetEndpoint(ctx context.Context, orgID uuid.UUID, id uuid.UUID) (*WebhookEndpoint, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var ep WebhookEndpoint
	err := config.WithOrgTx(ctx, s.pool, orgID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`SELECT id, organization_id, url, secret, events, description, active, created_at, updated_at
			 FROM webhook_endpoints
			 WHERE id = $1`,
			id,
		).Scan(
			&ep.ID, &ep.OrganizationID, &ep.URL, &ep.Secret,
			&ep.Events, &ep.Description, &ep.Active,
			&ep.CreatedAt, &ep.UpdatedAt,
		)
	})
	if err != nil {
		if err.Error() == "no rows in result set" || err == pgx.ErrNoRows {
			return nil, fmt.Errorf("webhook endpoint %s: %w", id, domain.ErrNotFound)
		}
		return nil, fmt.Errorf("getting webhook endpoint: %w", err)
	}
	return &ep, nil
}

// DeleteEndpoint removes an endpoint by ID (hard delete, cascades to deliveries via FK).
func (s *Store) DeleteEndpoint(ctx context.Context, orgID uuid.UUID, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	return config.WithOrgTx(ctx, s.pool, orgID, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`DELETE FROM webhook_endpoints WHERE id = $1`, id)
		if err != nil {
			return fmt.Errorf("deleting webhook endpoint: %w", err)
		}
		if tag.RowsAffected() == 0 {
			return fmt.Errorf("webhook endpoint %s: %w", id, domain.ErrNotFound)
		}
		return nil
	})
}

// RecordDelivery logs a delivery attempt.
func (s *Store) RecordDelivery(ctx context.Context, d *WebhookDelivery) (*WebhookDelivery, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var result WebhookDelivery
	err := config.WithOrgTx(ctx, s.pool, d.OrganizationID, func(tx pgx.Tx) error {
		return tx.QueryRow(ctx,
			`INSERT INTO webhook_deliveries
			   (id, endpoint_id, organization_id, event, payload, status, response_code, response_body, attempts, max_attempts, last_attempted_at)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
			 ON CONFLICT (id) DO UPDATE SET
			   status = EXCLUDED.status,
			   response_code = EXCLUDED.response_code,
			   response_body = EXCLUDED.response_body,
			   attempts = EXCLUDED.attempts,
			   last_attempted_at = EXCLUDED.last_attempted_at
			 RETURNING id, endpoint_id, organization_id, event, payload, status, response_code, response_body, attempts, max_attempts, last_attempted_at, created_at`,
			d.ID, d.EndpointID, d.OrganizationID, d.Event, d.Payload, d.Status,
			d.ResponseCode, d.ResponseBody, d.Attempts, d.MaxAttempts, d.LastAttemptedAt,
		).Scan(
			&result.ID, &result.EndpointID, &result.OrganizationID, &result.Event,
			&result.Payload, &result.Status, &result.ResponseCode, &result.ResponseBody,
			&result.Attempts, &result.MaxAttempts, &result.LastAttemptedAt, &result.CreatedAt,
		)
	})
	if err != nil {
		return nil, fmt.Errorf("recording webhook delivery: %w", err)
	}
	return &result, nil
}

// ListDeliveries returns delivery history for an endpoint, ordered by created_at DESC.
func (s *Store) ListDeliveries(ctx context.Context, orgID uuid.UUID, endpointID uuid.UUID, limit, offset int) ([]WebhookDelivery, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	var deliveries []WebhookDelivery
	err := config.WithOrgTx(ctx, s.pool, orgID, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx,
			`SELECT id, endpoint_id, organization_id, event, payload, status, response_code, response_body, attempts, max_attempts, last_attempted_at, created_at
			 FROM webhook_deliveries
			 WHERE endpoint_id = $1
			 ORDER BY created_at DESC
			 LIMIT $2 OFFSET $3`,
			endpointID, limit, offset)
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			var d WebhookDelivery
			if err := rows.Scan(
				&d.ID, &d.EndpointID, &d.OrganizationID, &d.Event,
				&d.Payload, &d.Status, &d.ResponseCode, &d.ResponseBody,
				&d.Attempts, &d.MaxAttempts, &d.LastAttemptedAt, &d.CreatedAt,
			); err != nil {
				return err
			}
			deliveries = append(deliveries, d)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("listing webhook deliveries: %w", err)
	}
	return deliveries, nil
}
