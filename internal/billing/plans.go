// Package billing provides subscription plan management and Stripe payment
// integration for FlexGateway organizations.
package billing

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// PlanStore provides CRUD operations for subscription plans and organization
// subscriptions. When pool is nil it operates as an in-memory store suitable
// for unit tests.
type PlanStore struct {
	pool *pgxpool.Pool

	// In-memory fallback for nil pool (tests).
	mu            sync.RWMutex
	memSubs       map[uuid.UUID]*domain.Subscription // orgID -> subscription
	memSubsByStripe map[string]*domain.Subscription   // stripeSubID -> subscription
}

// NewPlanStore creates a PlanStore backed by the given connection pool. Pass
// nil for unit tests (in-memory mode).
func NewPlanStore(pool *pgxpool.Pool) *PlanStore {
	return &PlanStore{
		pool:            pool,
		memSubs:         make(map[uuid.UUID]*domain.Subscription),
		memSubsByStripe: make(map[string]*domain.Subscription),
	}
}

// ListPlans returns all active subscription plans ordered by price ascending.
func (s *PlanStore) ListPlans(ctx context.Context) ([]domain.SubscriptionPlan, error) {
	if s.pool == nil {
		return nil, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := s.pool.Query(ctx,
		`SELECT id, name, slug, tier, price_monthly, request_limit, rate_limit_rps,
		        features, is_active, created_at, updated_at
		 FROM subscription_plans
		 WHERE is_active = true
		 ORDER BY price_monthly ASC`)
	if err != nil {
		return nil, fmt.Errorf("listing plans: %w", err)
	}
	defer rows.Close()

	var plans []domain.SubscriptionPlan
	for rows.Next() {
		var p domain.SubscriptionPlan
		if err := rows.Scan(
			&p.ID, &p.Name, &p.Slug, &p.Tier, &p.PriceMonthly,
			&p.RequestLimit, &p.RateLimitRPS, &p.Features, &p.IsActive,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning plan: %w", err)
		}
		plans = append(plans, p)
	}
	return plans, rows.Err()
}

// GetPlan returns a single plan by ID.
func (s *PlanStore) GetPlan(ctx context.Context, id uuid.UUID) (*domain.SubscriptionPlan, error) {
	if s.pool == nil {
		return nil, fmt.Errorf("getting plan %s: %w", id, domain.ErrNotFound)
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var p domain.SubscriptionPlan
	err := s.pool.QueryRow(ctx,
		`SELECT id, name, slug, tier, price_monthly, request_limit, rate_limit_rps,
		        features, is_active, created_at, updated_at
		 FROM subscription_plans WHERE id = $1`, id).Scan(
		&p.ID, &p.Name, &p.Slug, &p.Tier, &p.PriceMonthly,
		&p.RequestLimit, &p.RateLimitRPS, &p.Features, &p.IsActive,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("getting plan %s: %w", id, domain.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("getting plan %s: %w", id, err)
	}
	return &p, nil
}

// GetPlanBySlug returns a single plan by slug.
func (s *PlanStore) GetPlanBySlug(ctx context.Context, slug string) (*domain.SubscriptionPlan, error) {
	if s.pool == nil {
		return nil, fmt.Errorf("getting plan by slug %q: %w", slug, domain.ErrNotFound)
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var p domain.SubscriptionPlan
	err := s.pool.QueryRow(ctx,
		`SELECT id, name, slug, tier, price_monthly, request_limit, rate_limit_rps,
		        features, is_active, created_at, updated_at
		 FROM subscription_plans WHERE slug = $1 AND is_active = true`, slug).Scan(
		&p.ID, &p.Name, &p.Slug, &p.Tier, &p.PriceMonthly,
		&p.RequestLimit, &p.RateLimitRPS, &p.Features, &p.IsActive,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, fmt.Errorf("getting plan by slug %q: %w", slug, domain.ErrNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("getting plan by slug %q: %w", slug, err)
	}
	return &p, nil
}

// GetOrgSubscription returns the active subscription for an organization, or
// nil if none exists.
func (s *PlanStore) GetOrgSubscription(ctx context.Context, orgID uuid.UUID) (*domain.Subscription, error) {
	if s.pool == nil {
		s.mu.RLock()
		defer s.mu.RUnlock()
		sub, ok := s.memSubs[orgID]
		if !ok || sub.Status != "active" {
			return nil, nil
		}
		cp := *sub
		return &cp, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var sub domain.Subscription
	err := s.pool.QueryRow(ctx,
		`SELECT id, organization_id, plan_id, stripe_subscription_id,
		        stripe_customer_id, status, current_period_start,
		        current_period_end, created_at, updated_at
		 FROM subscriptions
		 WHERE organization_id = $1 AND status = 'active'`, orgID).Scan(
		&sub.ID, &sub.OrganizationID, &sub.PlanID,
		&sub.StripeSubscriptionID, &sub.StripeCustomerID,
		&sub.Status, &sub.CurrentPeriodStart, &sub.CurrentPeriodEnd,
		&sub.CreatedAt, &sub.UpdatedAt,
	)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("getting org subscription: %w", err)
	}
	return &sub, nil
}

// UpsertSubscription creates or updates an organization's active subscription.
func (s *PlanStore) UpsertSubscription(ctx context.Context, sub *domain.Subscription) error {
	if s.pool == nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		cp := *sub
		cp.UpdatedAt = time.Now()
		s.memSubs[sub.OrganizationID] = &cp
		if sub.StripeSubscriptionID != "" {
			s.memSubsByStripe[sub.StripeSubscriptionID] = &cp
		}
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := s.pool.Exec(ctx,
		`INSERT INTO subscriptions (
			id, organization_id, plan_id, stripe_subscription_id,
			stripe_customer_id, status, current_period_start,
			current_period_end, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NOW(), NOW())
		ON CONFLICT (organization_id) WHERE status = 'active'
		DO UPDATE SET
			plan_id = EXCLUDED.plan_id,
			stripe_subscription_id = EXCLUDED.stripe_subscription_id,
			stripe_customer_id = EXCLUDED.stripe_customer_id,
			status = EXCLUDED.status,
			current_period_start = EXCLUDED.current_period_start,
			current_period_end = EXCLUDED.current_period_end,
			updated_at = NOW()`,
		sub.ID, sub.OrganizationID, sub.PlanID,
		sub.StripeSubscriptionID, sub.StripeCustomerID,
		sub.Status, sub.CurrentPeriodStart, sub.CurrentPeriodEnd,
	)
	if err != nil {
		return fmt.Errorf("upserting subscription: %w", err)
	}
	return nil
}

// UpdateSubscriptionStatus sets the status of a subscription identified by its
// Stripe subscription ID.
func (s *PlanStore) UpdateSubscriptionStatus(ctx context.Context, stripeSubID, status string) error {
	if s.pool == nil {
		s.mu.Lock()
		defer s.mu.Unlock()
		sub, ok := s.memSubsByStripe[stripeSubID]
		if ok {
			sub.Status = status
			sub.UpdatedAt = time.Now()
		}
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := s.pool.Exec(ctx,
		`UPDATE subscriptions SET status = $2, updated_at = NOW()
		 WHERE stripe_subscription_id = $1`,
		stripeSubID, status,
	)
	if err != nil {
		return fmt.Errorf("updating subscription status: %w", err)
	}
	return nil
}
