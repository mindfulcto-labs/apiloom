package billing

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// AlertThresholds defines the usage percentage thresholds that trigger alerts.
var AlertThresholds = []int{80, 90, 100}

// AlertChecker checks organization usage against plan limits and creates
// budget alert records at configured thresholds.
type AlertChecker struct {
	pool      *pgxpool.Pool
	planStore *PlanStore
	querier   *UsageQuerier
}

// NewAlertChecker creates an AlertChecker with the given dependencies.
func NewAlertChecker(pool *pgxpool.Pool, planStore *PlanStore, querier *UsageQuerier) *AlertChecker {
	return &AlertChecker{
		pool:      pool,
		planStore: planStore,
		querier:   querier,
	}
}

// Check evaluates current usage against plan thresholds and returns any new
// alerts that should be fired (not previously notified for this period).
func (c *AlertChecker) Check(ctx context.Context, orgID uuid.UUID) ([]domain.BudgetAlert, error) {
	// Get org subscription.
	sub, err := c.planStore.GetOrgSubscription(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("checking alerts: getting subscription: %w", err)
	}
	if sub == nil {
		return nil, nil
	}

	// Get plan to determine limit.
	plan, err := c.planStore.GetPlan(ctx, sub.PlanID)
	if err != nil {
		return nil, fmt.Errorf("checking alerts: getting plan: %w", err)
	}
	if plan.RequestLimit <= 0 {
		return nil, nil // Unlimited plan, no alerts.
	}

	// Get current period usage.
	usage, err := c.querier.CurrentPeriodUsage(ctx, orgID, sub.CurrentPeriodStart)
	if err != nil {
		return nil, fmt.Errorf("checking alerts: getting usage: %w", err)
	}

	return c.evaluateThresholds(ctx, orgID, usage, plan.RequestLimit, sub.CurrentPeriodStart)
}

// evaluateThresholds checks each threshold and creates alerts for newly
// crossed thresholds.
func (c *AlertChecker) evaluateThresholds(ctx context.Context, orgID uuid.UUID, usage, limit int64, periodStart time.Time) ([]domain.BudgetAlert, error) {
	usagePct := float64(usage) / float64(limit) * 100

	var newAlerts []domain.BudgetAlert
	for _, threshold := range AlertThresholds {
		if usagePct < float64(threshold) {
			continue
		}

		// Check if already notified for this threshold in this period.
		exists, err := c.alertExists(ctx, orgID, threshold, periodStart)
		if err != nil {
			return nil, err
		}
		if exists {
			continue
		}

		// Create new alert.
		alert, err := c.createAlert(ctx, orgID, threshold, periodStart)
		if err != nil {
			return nil, err
		}
		newAlerts = append(newAlerts, *alert)
	}
	return newAlerts, nil
}

// alertExists checks whether an alert has already been recorded for this
// org/threshold/period combination.
func (c *AlertChecker) alertExists(ctx context.Context, orgID uuid.UUID, threshold int, periodStart time.Time) (bool, error) {
	if c.pool == nil {
		return false, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var exists bool
	err := c.pool.QueryRow(ctx,
		`SELECT EXISTS(
			SELECT 1 FROM budget_alerts
			WHERE organization_id = $1 AND threshold = $2 AND period_start = $3
		)`,
		orgID, threshold, periodStart,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("checking alert existence: %w", err)
	}
	return exists, nil
}

// createAlert inserts a new budget alert record.
func (c *AlertChecker) createAlert(ctx context.Context, orgID uuid.UUID, threshold int, periodStart time.Time) (*domain.BudgetAlert, error) {
	now := time.Now().UTC()
	alert := &domain.BudgetAlert{
		ID:             uuid.New(),
		OrganizationID: orgID,
		Threshold:      threshold,
		NotifiedAt:     &now,
		PeriodStart:    periodStart,
		CreatedAt:      now,
	}

	if c.pool == nil {
		return alert, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := c.pool.Exec(ctx,
		`INSERT INTO budget_alerts (id, organization_id, threshold, notified_at, period_start, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		alert.ID, alert.OrganizationID, alert.Threshold,
		alert.NotifiedAt, alert.PeriodStart, alert.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("creating budget alert: %w", err)
	}
	return alert, nil
}

// GetAlerts returns all budget alerts for an organization in the current
// billing period.
func (c *AlertChecker) GetAlerts(ctx context.Context, orgID uuid.UUID) ([]domain.BudgetAlert, error) {
	sub, err := c.planStore.GetOrgSubscription(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("getting alerts: getting subscription: %w", err)
	}
	if sub == nil {
		return nil, nil
	}

	return c.getAlertsByPeriod(ctx, orgID, sub.CurrentPeriodStart)
}

// getAlertsByPeriod returns alerts for the given period.
func (c *AlertChecker) getAlertsByPeriod(ctx context.Context, orgID uuid.UUID, periodStart time.Time) ([]domain.BudgetAlert, error) {
	if c.pool == nil {
		return nil, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := c.pool.Query(ctx,
		`SELECT id, organization_id, threshold, notified_at, period_start, created_at
		 FROM budget_alerts
		 WHERE organization_id = $1 AND period_start = $2
		 ORDER BY threshold ASC`,
		orgID, periodStart,
	)
	if err != nil {
		return nil, fmt.Errorf("querying budget alerts: %w", err)
	}
	defer rows.Close()

	var alerts []domain.BudgetAlert
	for rows.Next() {
		var a domain.BudgetAlert
		if err := rows.Scan(&a.ID, &a.OrganizationID, &a.Threshold, &a.NotifiedAt, &a.PeriodStart, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning budget alert: %w", err)
		}
		alerts = append(alerts, a)
	}
	return alerts, rows.Err()
}

// CheckWithValues evaluates thresholds given pre-computed usage and limit.
// This is useful for testing without requiring database access.
func CheckWithValues(usage, limit int64) []int {
	if limit <= 0 {
		return nil
	}
	usagePct := float64(usage) / float64(limit) * 100
	var triggered []int
	for _, threshold := range AlertThresholds {
		if usagePct >= float64(threshold) {
			triggered = append(triggered, threshold)
		}
	}
	return triggered
}

// AlertExistsInList checks if a threshold is already present in an alerts
// slice — used for duplicate suppression logic.
func AlertExistsInList(alerts []domain.BudgetAlert, threshold int) bool {
	for _, a := range alerts {
		if a.Threshold == threshold {
			return true
		}
	}
	return false
}

// FilterNewAlerts returns thresholds from triggered that are not already in
// existing alerts — the core deduplication logic.
func FilterNewAlerts(triggered []int, existing []domain.BudgetAlert) []int {
	var newThresholds []int
	for _, t := range triggered {
		if !AlertExistsInList(existing, t) {
			newThresholds = append(newThresholds, t)
		}
	}
	return newThresholds
}

// ---- Handler response types ----

// UsageResponse is the JSON response for GET /api/v1/billing/usage.
type UsageResponse struct {
	CurrentUsage   int64       `json:"current_usage"`
	PlanLimit      int64       `json:"plan_limit"`
	DailyBreakdown []DailyUsage `json:"daily_breakdown"`
	Forecast       *Forecast   `json:"forecast"`
}

// AlertResponse is the JSON response for a single budget alert.
type AlertResponse struct {
	ID          uuid.UUID  `json:"id"`
	Threshold   int        `json:"threshold"`
	NotifiedAt  *time.Time `json:"notified_at"`
	PeriodStart time.Time  `json:"period_start"`
}

// ToAlertResponses converts domain alerts to API responses.
func ToAlertResponses(alerts []domain.BudgetAlert) []AlertResponse {
	resp := make([]AlertResponse, 0, len(alerts))
	for _, a := range alerts {
		resp = append(resp, AlertResponse{
			ID:          a.ID,
			Threshold:   a.Threshold,
			NotifiedAt:  a.NotifiedAt,
			PeriodStart: a.PeriodStart,
		})
	}
	return resp
}
