package insights

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
)

// --- RateLimitSaturationRule ---

// RateLimitStatus represents rate limit saturation data for a single route.
type RateLimitStatus struct {
	RouteID              string
	RouteName            string
	TotalConsumers       int
	RateLimitedConsumers int
}

// RateLimitQuerier provides rate limit saturation data.
type RateLimitQuerier interface {
	ListRateLimitedRoutes(ctx context.Context, orgID uuid.UUID, window time.Duration) ([]RateLimitStatus, error)
}

// RateLimitSaturationRule fires when a route has ≥80% of consumers hitting rate limit errors.
type RateLimitSaturationRule struct {
	querier RateLimitQuerier
}

// NewRateLimitSaturationRule creates a RateLimitSaturationRule with the given data source.
func NewRateLimitSaturationRule(querier RateLimitQuerier) *RateLimitSaturationRule {
	return &RateLimitSaturationRule{querier: querier}
}

func (r *RateLimitSaturationRule) Name() string { return "rate_limit_saturation" }

func (r *RateLimitSaturationRule) Evaluate(ctx context.Context, orgID uuid.UUID) ([]Insight, error) {
	if r.querier == nil {
		log.Printf("insights: RateLimitSaturationRule: data source unavailable, skipping")
		return nil, nil
	}

	statuses, err := r.querier.ListRateLimitedRoutes(ctx, orgID, 1*time.Hour)
	if err != nil {
		return nil, fmt.Errorf("listing rate limited routes: %w", err)
	}

	var insights []Insight
	for _, s := range statuses {
		if s.TotalConsumers == 0 {
			continue // avoid division by zero
		}
		ratio := float64(s.RateLimitedConsumers) / float64(s.TotalConsumers)
		if ratio < 0.8 {
			continue
		}

		severity := "warning"
		if ratio >= 0.95 {
			severity = "critical"
		}

		pct := int(ratio * 100)
		insights = append(insights, Insight{
			ID:             uuid.New(),
			Type:           "rate_limit_saturation",
			Severity:       severity,
			Title:          fmt.Sprintf("Route '%s': %d%% of consumers rate limited", s.RouteName, pct),
			Description:    fmt.Sprintf("Route '%s' has %d of %d consumers hitting rate limit errors in the past hour.", s.RouteName, s.RateLimitedConsumers, s.TotalConsumers),
			Recommendation: "Consider increasing rate limit or segmenting by consumer plan tier",
			ActionURL:      fmt.Sprintf("/routes/%s", s.RouteID),
			NodeID:         s.RouteID,
			NodeType:       "route",
			CreatedAt:      time.Now(),
		})
	}

	return insights, nil
}

// --- ConsumerChurnRule ---

// ConsumerActivity represents the last-seen activity for a consumer.
type ConsumerActivity struct {
	ConsumerID   string
	ConsumerName string
	LastSeenAt   time.Time
}

// ConsumerActivityQuerier provides consumer activity data.
type ConsumerActivityQuerier interface {
	ListInactiveConsumers(ctx context.Context, orgID uuid.UUID, since time.Time) ([]ConsumerActivity, error)
}

// ConsumerChurnRule fires for consumers that have been inactive for ≥14 days.
type ConsumerChurnRule struct {
	querier  ConsumerActivityQuerier
	nowFunc  func() time.Time
}

// NewConsumerChurnRule creates a ConsumerChurnRule with the given data source.
func NewConsumerChurnRule(querier ConsumerActivityQuerier) *ConsumerChurnRule {
	return &ConsumerChurnRule{querier: querier, nowFunc: time.Now}
}

func (r *ConsumerChurnRule) Name() string { return "consumer_churn_risk" }

func (r *ConsumerChurnRule) Evaluate(ctx context.Context, orgID uuid.UUID) ([]Insight, error) {
	if r.querier == nil {
		log.Printf("insights: ConsumerChurnRule: data source unavailable, skipping")
		return nil, nil
	}

	now := r.nowFunc()
	since := now.Add(-14 * 24 * time.Hour)
	consumers, err := r.querier.ListInactiveConsumers(ctx, orgID, since)
	if err != nil {
		return nil, fmt.Errorf("listing inactive consumers: %w", err)
	}

	var insights []Insight
	for _, c := range consumers {
		days := int(now.Sub(c.LastSeenAt).Hours() / 24)
		if days < 14 {
			continue
		}

		insights = append(insights, Insight{
			ID:             uuid.New(),
			Type:           "consumer_churn_risk",
			Severity:       "info",
			Title:          fmt.Sprintf("Consumer '%s' has been inactive for %d days", c.ConsumerName, days),
			Description:    fmt.Sprintf("Consumer '%s' last seen %d days ago with no API requests.", c.ConsumerName, days),
			Recommendation: "Reach out proactively or check for integration issues",
			ActionURL:      fmt.Sprintf("/consumers/%s", c.ConsumerID),
			NodeID:         c.ConsumerID,
			NodeType:       "consumer",
			CreatedAt:      time.Now(),
		})
	}

	return insights, nil
}

// --- SchemaDriftRule ---

// DriftAlert represents an unacknowledged schema drift event.
type DriftAlert struct {
	RouteID        string
	RoutePath      string
	DetectedAt     time.Time
	OldFingerprint string
	NewFingerprint string
}

// SchemaDriftQuerier provides schema drift data.
type SchemaDriftQuerier interface {
	ListUnacknowledgedDrifts(ctx context.Context, orgID uuid.UUID, since time.Time) ([]DriftAlert, error)
}

// SchemaDriftRule fires when a schema fingerprint has changed and gone unacknowledged for >1h.
type SchemaDriftRule struct {
	querier SchemaDriftQuerier
	nowFunc func() time.Time
}

// NewSchemaDriftRule creates a SchemaDriftRule with the given data source.
func NewSchemaDriftRule(querier SchemaDriftQuerier) *SchemaDriftRule {
	return &SchemaDriftRule{querier: querier, nowFunc: time.Now}
}

func (r *SchemaDriftRule) Name() string { return "schema_drift" }

func (r *SchemaDriftRule) Evaluate(ctx context.Context, orgID uuid.UUID) ([]Insight, error) {
	if r.querier == nil {
		log.Printf("insights: SchemaDriftRule: data source unavailable, skipping")
		return nil, nil
	}

	now := r.nowFunc()
	since := now.Add(-1 * time.Hour)
	drifts, err := r.querier.ListUnacknowledgedDrifts(ctx, orgID, since)
	if err != nil {
		return nil, fmt.Errorf("listing unacknowledged drifts: %w", err)
	}

	var insights []Insight
	for _, d := range drifts {
		if d.DetectedAt.After(since) {
			// Still within the 1-hour grace period.
			continue
		}

		oldFP := truncateFingerprint(d.OldFingerprint)
		newFP := truncateFingerprint(d.NewFingerprint)

		insights = append(insights, Insight{
			ID:             uuid.New(),
			Type:           "schema_drift",
			Severity:       "warning",
			Title:          fmt.Sprintf("Schema drift detected on route '%s'", d.RoutePath),
			Description:    fmt.Sprintf("Schema changed from %s to %s (detected %s ago).", oldFP, newFP, formatDuration(now.Sub(d.DetectedAt))),
			Recommendation: "Review the schema change and update documentation or notify consumers",
			ActionURL:      fmt.Sprintf("/intelligence/drift?route=%s", d.RouteID),
			NodeID:         d.RouteID,
			NodeType:       "route",
			CreatedAt:      time.Now(),
		})
	}

	return insights, nil
}

// --- TeamBudgetAlertRule ---

// TeamBudgetStatus represents the AI budget status for a team.
type TeamBudgetStatus struct {
	TeamID     string
	TeamName   string
	UsedValue  float64
	LimitValue float64
	PeriodEnd  time.Time
}

// TeamBudgetQuerier provides team budget status data.
type TeamBudgetQuerier interface {
	ListTeamBudgetStatuses(ctx context.Context, orgID uuid.UUID) ([]TeamBudgetStatus, error)
}

// TeamBudgetAlertRule fires when a team AI budget is >80% consumed with >1h remaining in the period.
type TeamBudgetAlertRule struct {
	querier TeamBudgetQuerier
	nowFunc func() time.Time
}

// NewTeamBudgetAlertRule creates a TeamBudgetAlertRule with the given data source.
func NewTeamBudgetAlertRule(querier TeamBudgetQuerier) *TeamBudgetAlertRule {
	return &TeamBudgetAlertRule{querier: querier, nowFunc: time.Now}
}

func (r *TeamBudgetAlertRule) Name() string { return "team_budget_alert" }

func (r *TeamBudgetAlertRule) Evaluate(ctx context.Context, orgID uuid.UUID) ([]Insight, error) {
	if r.querier == nil {
		log.Printf("insights: TeamBudgetAlertRule: data source unavailable, skipping")
		return nil, nil
	}

	statuses, err := r.querier.ListTeamBudgetStatuses(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("listing team budget statuses: %w", err)
	}

	now := r.nowFunc()
	var insights []Insight
	for _, s := range statuses {
		if s.LimitValue <= 0 {
			continue // guard against division by zero
		}

		ratio := s.UsedValue / s.LimitValue
		remaining := s.PeriodEnd.Sub(now)

		if ratio < 0.8 || remaining <= time.Hour {
			continue // not yet at threshold, or period almost over
		}

		severity := "warning"
		if ratio >= 0.95 {
			severity = "critical"
		}

		insights = append(insights, Insight{
			ID:             uuid.New(),
			Type:           "team_budget_alert",
			Severity:       severity,
			Title:          fmt.Sprintf("Team '%s' AI budget %.0f%% consumed", s.TeamName, ratio*100),
			Description:    fmt.Sprintf("Team '%s' has used %.0f%% of its AI budget with %s remaining in the period.", s.TeamName, ratio*100, formatDuration(remaining)),
			Recommendation: "Review team AI usage or increase the budget ceiling",
			ActionURL:      fmt.Sprintf("/teams/%s", s.TeamID),
			NodeID:         s.TeamID,
			NodeType:       "team",
			CreatedAt:      time.Now(),
		})
	}

	return insights, nil
}

// --- Helpers ---

// truncateFingerprint returns a display-safe version of a fingerprint:
// first 8 chars. Guards against short fingerprints.
func truncateFingerprint(fp string) string {
	n := len(fp)
	if n == 0 {
		return "(empty)"
	}
	end := n
	if end > 8 {
		end = 8
	}
	return fp[:end] + "..."
}
