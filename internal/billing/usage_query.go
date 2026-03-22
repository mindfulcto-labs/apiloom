package billing

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DailyUsage represents usage counts for a single day.
type DailyUsage struct {
	Date     time.Time `json:"date"`
	Requests int64     `json:"requests"`
	Errors   int64     `json:"errors"`
}

// Forecast represents an estimated end-of-period usage projection.
type Forecast struct {
	EstimatedTotal  int64   `json:"estimated_total"`
	DaysRemaining   int     `json:"days_remaining"`
	DailyRate       float64 `json:"daily_rate"`
	WillExceedLimit bool    `json:"will_exceed_limit"`
	Limit           int64   `json:"limit"`
}

// UsageQuerier provides queries for billing usage data.
type UsageQuerier struct {
	pool *pgxpool.Pool
}

// NewUsageQuerier creates a UsageQuerier backed by the given connection pool.
func NewUsageQuerier(pool *pgxpool.Pool) *UsageQuerier {
	return &UsageQuerier{pool: pool}
}

// CurrentPeriodUsage returns the total request count for an organization since
// the given period start time.
func (q *UsageQuerier) CurrentPeriodUsage(ctx context.Context, orgID uuid.UUID, periodStart time.Time) (int64, error) {
	if q.pool == nil {
		return 0, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var count int64
	err := q.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM billing_outbox
		 WHERE organization_id = $1 AND created_at >= $2`,
		orgID, periodStart,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("querying current period usage: %w", err)
	}
	return count, nil
}

// DailyBreakdown returns per-day request and error counts for the last N days.
func (q *UsageQuerier) DailyBreakdown(ctx context.Context, orgID uuid.UUID, days int) ([]DailyUsage, error) {
	if q.pool == nil {
		return nil, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := q.pool.Query(ctx,
		`SELECT date_trunc('day', created_at) AS day,
		        COUNT(*) AS requests,
		        COUNT(*) FILTER (WHERE status_code >= 400) AS errors
		 FROM billing_outbox
		 WHERE organization_id = $1
		   AND created_at >= NOW() - make_interval(days => $2)
		 GROUP BY day
		 ORDER BY day`,
		orgID, days,
	)
	if err != nil {
		return nil, fmt.Errorf("querying daily breakdown: %w", err)
	}
	defer rows.Close()

	var result []DailyUsage
	for rows.Next() {
		var d DailyUsage
		if err := rows.Scan(&d.Date, &d.Requests, &d.Errors); err != nil {
			return nil, fmt.Errorf("scanning daily usage: %w", err)
		}
		result = append(result, d)
	}
	return result, rows.Err()
}

// CostForecast calculates an estimated end-of-period usage based on the
// current consumption rate.
func CostForecast(periodStart, periodEnd time.Time, currentUsage, limit int64) *Forecast {
	now := time.Now().UTC()
	elapsed := now.Sub(periodStart)
	remaining := periodEnd.Sub(now)

	daysElapsed := elapsed.Hours() / 24
	if daysElapsed < 1 {
		daysElapsed = 1
	}
	daysRemaining := int(remaining.Hours() / 24)
	if daysRemaining < 0 {
		daysRemaining = 0
	}

	dailyRate := float64(currentUsage) / daysElapsed
	estimatedTotal := currentUsage + int64(dailyRate*float64(daysRemaining))

	return &Forecast{
		EstimatedTotal:  estimatedTotal,
		DaysRemaining:   daysRemaining,
		DailyRate:       dailyRate,
		WillExceedLimit: limit > 0 && estimatedTotal > limit,
		Limit:           limit,
	}
}
