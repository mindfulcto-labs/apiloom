package obs

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"
)

// Supported metric names for alert rules.
const (
	MetricRPS          = "rps"
	MetricErrorRate    = "error_rate"
	MetricP50LatencyMs = "p50_latency_ms"
	MetricP95LatencyMs = "p95_latency_ms"
	MetricP99LatencyMs = "p99_latency_ms"
	MetricLLMCostUSD   = "llm_cost_usd"
)

// Condition operators for alert rules.
const (
	ConditionGT  = "gt"
	ConditionLT  = "lt"
	ConditionGTE = "gte"
	ConditionLTE = "lte"
)

// AlertRule describes a threshold-based alert configuration.
type AlertRule struct {
	ID                  uuid.UUID `json:"id"`
	OrgID               uuid.UUID `json:"org_id"`
	Name                string    `json:"name"`
	Metric              string    `json:"metric"`
	Condition           string    `json:"condition"`
	Threshold           float64   `json:"threshold"`
	WindowSeconds       int       `json:"window_seconds"`
	Severity            string    `json:"severity"`
	Enabled             bool      `json:"enabled"`
	NotificationChannel string    `json:"notification_channel"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

// AlertState is the current firing state for an alert rule.
type AlertState struct {
	RuleID     uuid.UUID  `json:"rule_id"`
	Firing     bool       `json:"firing"`
	LastValue  float64    `json:"last_value"`
	FiredAt    *time.Time `json:"fired_at,omitempty"`
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`
}

// AlertRuleWithState combines a rule with its current state.
type AlertRuleWithState struct {
	AlertRule
	State *AlertState `json:"state,omitempty"`
}

// AlertRuleUpdate contains optional fields for partial rule updates.
type AlertRuleUpdate struct {
	Name                *string
	Threshold           *float64
	Enabled             *bool
	NotificationChannel *string
}

// AlertEngineStore abstracts Postgres for the alert engine.
type AlertEngineStore interface {
	ListRules(ctx context.Context, orgID uuid.UUID) ([]AlertRule, error)
	GetState(ctx context.Context, ruleID uuid.UUID) (*AlertState, error)
	UpsertState(ctx context.Context, state AlertState) error
}

// AlertEngine evaluates alert rules against the MetricsStore and persists state.
type AlertEngine struct {
	store   AlertEngineStore
	metrics MetricsStore
	pool    *pgxpool.Pool
}

// NewAlertEngine creates an AlertEngine backed by the given pool and metrics store.
func NewAlertEngine(pool *pgxpool.Pool, metrics MetricsStore) *AlertEngine {
	store := &postgresAlertEngineStore{pool: pool}
	return &AlertEngine{
		store:   store,
		metrics: metrics,
		pool:    pool,
	}
}

// NewAlertEngineWithStore creates an AlertEngine with explicit store (for testing).
func NewAlertEngineWithStore(store AlertEngineStore, metrics MetricsStore) *AlertEngine {
	return &AlertEngine{store: store, metrics: metrics}
}

// Evaluate loads all enabled rules for orgID, queries current metrics, and upserts alert state.
func (e *AlertEngine) Evaluate(ctx context.Context, orgID uuid.UUID) error {
	rules, err := e.store.ListRules(ctx, orgID)
	if err != nil {
		return fmt.Errorf("listing rules for org %s: %w", orgID, err)
	}

	for _, rule := range rules {
		if !rule.Enabled {
			continue
		}

		window := windowFromSeconds(rule.WindowSeconds)
		summary, err := e.metrics.QuerySummary(ctx, orgID, window)
		if err != nil {
			slog.Warn("alert engine: query summary", "rule", rule.ID, "err", err)
			continue
		}

		value, err := extractMetricValue(summary, rule.Metric)
		if err != nil {
			slog.Warn("alert engine: unknown metric", "rule", rule.ID, "metric", rule.Metric)
			continue
		}

		shouldFire, err := evaluateCondition(value, rule.Threshold, rule.Condition)
		if err != nil {
			slog.Warn("alert engine: evaluate condition", "rule", rule.ID, "err", err)
			continue
		}

		// Get current state to compare
		currentState, _ := e.store.GetState(ctx, rule.ID)

		state := AlertState{
			RuleID:    rule.ID,
			Firing:    shouldFire,
			LastValue: value,
		}

		now := time.Now()
		if shouldFire {
			if currentState == nil || !currentState.Firing {
				state.FiredAt = &now
			} else {
				state.FiredAt = currentState.FiredAt
			}
		} else {
			if currentState != nil && currentState.Firing {
				state.ResolvedAt = &now
			}
		}

		if err := e.store.UpsertState(ctx, state); err != nil {
			slog.Error("alert engine: upsert state", "rule", rule.ID, "err", err)
		}
	}

	return nil
}

// Run starts the evaluation loop. Ticks every 30 seconds per org.
// Uses errgroup — caller must handle the returned error.
func (e *AlertEngine) Run(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return nil
			case <-ticker.C:
				orgIDs, err := e.listActiveOrgIDs(ctx)
				if err != nil {
					slog.Error("alert engine: list org IDs", "err", err)
					continue
				}

				// Fan out with bounded concurrency (max 10 concurrent orgs)
				sem := make(chan struct{}, 10)
				inner, innerCtx := errgroup.WithContext(ctx)
				for _, orgID := range orgIDs {
					orgID := orgID
					sem <- struct{}{}
					inner.Go(func() error {
						defer func() { <-sem }()
						if err := e.Evaluate(innerCtx, orgID); err != nil {
							slog.Error("alert engine: evaluate org", "org", orgID, "err", err)
						}
						return nil
					})
				}
				if err := inner.Wait(); err != nil {
					slog.Error("alert engine: inner wait", "err", err)
				}
			}
		}
	})

	return g.Wait()
}

// listActiveOrgIDs returns distinct org IDs that have enabled alert rules.
func (e *AlertEngine) listActiveOrgIDs(ctx context.Context) ([]uuid.UUID, error) {
	if e.pool == nil {
		return nil, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := e.pool.Query(ctx, `
		SELECT DISTINCT org_id FROM obs_alert_rules WHERE enabled = true
	`)
	if err != nil {
		return nil, fmt.Errorf("listing active org IDs: %w", err)
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scanning org ID: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// extractMetricValue maps a metric name to its value from SummaryMetrics.
func extractMetricValue(m *SummaryMetrics, metricName string) (float64, error) {
	switch metricName {
	case MetricRPS:
		return m.RPS, nil
	case MetricErrorRate:
		return m.ErrorRate, nil
	case MetricP50LatencyMs:
		return m.P50Ms, nil
	case MetricP95LatencyMs:
		return m.P95Ms, nil
	case MetricP99LatencyMs:
		return m.P99Ms, nil
	case MetricLLMCostUSD:
		return 0, nil // placeholder until AI cost aggregation is complete
	default:
		return 0, domain.ErrInvalidMetric
	}
}

// evaluateCondition checks whether value satisfies the threshold condition.
// It is a pure function with no side effects.
func evaluateCondition(value, threshold float64, condition string) (bool, error) {
	switch condition {
	case ConditionGT:
		return value > threshold, nil
	case ConditionLT:
		return value < threshold, nil
	case ConditionGTE:
		return value >= threshold, nil
	case ConditionLTE:
		return value <= threshold, nil
	default:
		return false, fmt.Errorf("unknown condition %q", condition)
	}
}

// windowFromSeconds converts a window in seconds to a valid window string.
func windowFromSeconds(seconds int) string {
	switch {
	case seconds <= 300:
		return "5m"
	case seconds <= 3600:
		return "1h"
	case seconds <= 86400:
		return "24h"
	default:
		return "7d"
	}
}

// postgresAlertEngineStore implements AlertEngineStore backed by PostgreSQL.
type postgresAlertEngineStore struct {
	pool *pgxpool.Pool
}

func (s *postgresAlertEngineStore) ListRules(ctx context.Context, orgID uuid.UUID) ([]AlertRule, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := s.pool.Query(ctx, `
		SELECT id, org_id, name, metric, condition, threshold, window_seconds,
		       severity, enabled, COALESCE(notification_channel, ''), created_at, updated_at
		FROM obs_alert_rules
		WHERE org_id = $1 AND enabled = true
		ORDER BY created_at DESC
	`, orgID)
	if err != nil {
		return nil, fmt.Errorf("listing rules: %w", err)
	}
	defer rows.Close()

	var rules []AlertRule
	for rows.Next() {
		var r AlertRule
		if err := rows.Scan(&r.ID, &r.OrgID, &r.Name, &r.Metric, &r.Condition, &r.Threshold,
			&r.WindowSeconds, &r.Severity, &r.Enabled, &r.NotificationChannel,
			&r.CreatedAt, &r.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning rule: %w", err)
		}
		rules = append(rules, r)
	}
	return rules, rows.Err()
}

func (s *postgresAlertEngineStore) GetState(ctx context.Context, ruleID uuid.UUID) (*AlertState, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var st AlertState
	err := s.pool.QueryRow(ctx, `
		SELECT rule_id, firing, COALESCE(last_value, 0), fired_at, resolved_at
		FROM obs_alert_state WHERE rule_id = $1
	`, ruleID).Scan(&st.RuleID, &st.Firing, &st.LastValue, &st.FiredAt, &st.ResolvedAt)
	if err != nil {
		if isNoRows(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("getting state: %w", err)
	}
	return &st, nil
}

func (s *postgresAlertEngineStore) UpsertState(ctx context.Context, state AlertState) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := s.pool.Exec(ctx, `
		INSERT INTO obs_alert_state (rule_id, firing, last_value, fired_at, resolved_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (rule_id) DO UPDATE SET
			firing = EXCLUDED.firing,
			last_value = EXCLUDED.last_value,
			fired_at = EXCLUDED.fired_at,
			resolved_at = EXCLUDED.resolved_at
	`, state.RuleID, state.Firing, state.LastValue, state.FiredAt, state.ResolvedAt)
	if err != nil {
		return fmt.Errorf("upserting state: %w", err)
	}
	return nil
}
