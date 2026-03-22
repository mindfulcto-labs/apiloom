// Package insights provides a proactive insight engine that periodically evaluates
// rules to surface issues (budget limits, SLO degradation, unused routes, etc.)
// before users discover them.
package insights

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
)

// Insight represents a proactive notification about a detected condition.
type Insight struct {
	ID             uuid.UUID  `json:"id"`
	OrgID          uuid.UUID  `json:"org_id"`
	Type           string     `json:"type"`     // "budget_approaching", "slo_degrading", "unused_route", "cert_expiry", "high_error_rate"
	Severity       string     `json:"severity"` // "info", "warning", "critical"
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	Recommendation string     `json:"recommendation"`
	ActionURL      string     `json:"action_url"`
	NodeID         string     `json:"node_id"`
	NodeType       string     `json:"node_type"`
	CreatedAt      time.Time  `json:"created_at"`
	DismissedAt    *time.Time `json:"dismissed_at,omitempty"`
}

// InsightFilter holds query parameters for listing insights.
type InsightFilter struct {
	Type     string
	Severity string
	Status   string // "active", "dismissed", or "" for all
	Cursor   string
	Limit    int
}

// InsightRule evaluates a condition for a given organization and returns insights.
type InsightRule interface {
	Name() string
	Evaluate(ctx context.Context, orgID uuid.UUID) ([]Insight, error)
}

// InsightStore persists insights.
type InsightStore interface {
	Save(ctx context.Context, insight Insight) error
	FindRecent(ctx context.Context, orgID uuid.UUID, insightType, nodeID string, since time.Time) ([]Insight, error)
	ListOrgs(ctx context.Context) ([]uuid.UUID, error)
	List(ctx context.Context, orgID uuid.UUID, filter InsightFilter) ([]Insight, string, error)
	Dismiss(ctx context.Context, id uuid.UUID) error
	Summary(ctx context.Context, orgID uuid.UUID) (map[string]int, error)
}

// Alerter delivers insight notifications through configured channels.
type Alerter interface {
	SendInsight(ctx context.Context, orgID uuid.UUID, insight Insight) error
}

// NotifPrefStore manages notification preferences per organization.
type NotifPrefStore interface {
	Get(ctx context.Context, orgID uuid.UUID) (*NotificationPreferences, error)
	Save(ctx context.Context, orgID uuid.UUID, prefs *NotificationPreferences) error
}

// NotificationPreferences controls which insight types and channels are enabled.
type NotificationPreferences struct {
	Channels     map[string]bool    `json:"channels"`
	InsightTypes map[string]bool    `json:"insight_types"`
	MuteRules    []MuteRule         `json:"mute_rules"`
	QuietHours   *QuietHoursConfig  `json:"quiet_hours,omitempty"`
}

// MuteRule suppresses a specific insight type for a specific node until a given time.
type MuteRule struct {
	Type   string    `json:"type"`
	NodeID string    `json:"node_id"`
	Until  time.Time `json:"until"`
}

// QuietHoursConfig defines a window during which notifications are suppressed.
type QuietHoursConfig struct {
	Start    string `json:"start"`    // "22:00"
	End      string `json:"end"`      // "08:00"
	Timezone string `json:"timezone"` // "America/New_York"
}

// defaultNotificationPreferences returns preferences with all types and channels enabled.
func defaultNotificationPreferences() *NotificationPreferences {
	return &NotificationPreferences{
		Channels: map[string]bool{
			"email":   true,
			"slack":   true,
			"webhook": true,
		},
		InsightTypes: map[string]bool{
			"budget_approaching":    true,
			"slo_degrading":         true,
			"unused_route":          true,
			"cert_expiry":           true,
			"high_error_rate":       true,
			"rate_limit_saturation": true,
			"consumer_churn_risk":   true,
			"schema_drift":          true,
			"team_budget_alert":     true,
		},
	}
}

const (
	defaultInterval  = 5 * time.Minute
	dedupeWindow     = 24 * time.Hour
)

// InsightEngine runs periodic evaluation of insight rules across all organizations.
type InsightEngine struct {
	rules     []InsightRule
	store     InsightStore
	alerter   Alerter
	notifPref NotifPrefStore
	interval  time.Duration
	g         *errgroup.Group
	cancel    context.CancelFunc
}

// Option configures the InsightEngine.
type Option func(*InsightEngine)

// WithRules sets the insight rules to evaluate.
func WithRules(rules ...InsightRule) Option {
	return func(e *InsightEngine) {
		e.rules = append(e.rules, rules...)
	}
}

// WithInterval sets the evaluation interval.
func WithInterval(d time.Duration) Option {
	return func(e *InsightEngine) {
		e.interval = d
	}
}

// NewInsightEngine creates an InsightEngine with the given dependencies.
func NewInsightEngine(store InsightStore, alerter Alerter, notifPref NotifPrefStore, opts ...Option) *InsightEngine {
	e := &InsightEngine{
		store:     store,
		alerter:   alerter,
		notifPref: notifPref,
		interval:  defaultInterval,
	}
	for _, opt := range opts {
		opt(e)
	}
	return e
}

// Run starts the background evaluation loop.
func (e *InsightEngine) Run(ctx context.Context) {
	ctx, e.cancel = context.WithCancel(ctx)
	e.g, ctx = errgroup.WithContext(ctx)

	e.g.Go(func() error {
		return e.loop(ctx)
	})
}

// Stop cancels the context and waits for the evaluation loop to finish.
func (e *InsightEngine) Stop() error {
	if e.cancel != nil {
		e.cancel()
	}
	if e.g != nil {
		return e.g.Wait()
	}
	return nil
}

// loop runs evaluate on a ticker until context is cancelled.
func (e *InsightEngine) loop(ctx context.Context) error {
	// Run once immediately on start.
	e.evaluate(ctx)

	ticker := time.NewTicker(e.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			e.evaluate(ctx)
		}
	}
}

// evaluate runs all rules for all organizations.
func (e *InsightEngine) evaluate(ctx context.Context) {
	orgs, err := e.store.ListOrgs(ctx)
	if err != nil {
		log.Printf("insights: listing orgs: %v", err)
		return
	}

	for _, orgID := range orgs {
		if ctx.Err() != nil {
			return
		}
		e.evaluateOrg(ctx, orgID)
	}
}

// evaluateOrg runs all rules for a single organization.
func (e *InsightEngine) evaluateOrg(ctx context.Context, orgID uuid.UUID) {
	prefs, err := e.notifPref.Get(ctx, orgID)
	if err != nil {
		log.Printf("insights: getting notification prefs for org %s: %v", orgID, err)
		prefs = defaultNotificationPreferences()
	}

	for _, rule := range e.rules {
		if ctx.Err() != nil {
			return
		}

		insights, ruleErr := rule.Evaluate(ctx, orgID)
		if ruleErr != nil {
			log.Printf("insights: rule %s failed for org %s: %v", rule.Name(), orgID, ruleErr)
			continue
		}

		for _, ins := range insights {
			if ctx.Err() != nil {
				return
			}

			// Deduplicate: skip if same type+nodeID was created within 24h.
			recent, findErr := e.store.FindRecent(ctx, orgID, ins.Type, ins.NodeID, time.Now().Add(-dedupeWindow))
			if findErr != nil {
				log.Printf("insights: finding recent insights: %v", findErr)
				continue
			}
			if len(recent) > 0 {
				continue
			}

			// Persist the insight regardless of notification preference.
			if ins.ID == uuid.Nil {
				ins.ID = uuid.New()
			}
			if ins.CreatedAt.IsZero() {
				ins.CreatedAt = time.Now()
			}
			ins.OrgID = orgID

			if saveErr := e.store.Save(ctx, ins); saveErr != nil {
				log.Printf("insights: saving insight: %v", saveErr)
				continue
			}

			// Check notification preferences before alerting.
			if !e.shouldNotify(prefs, ins) {
				continue
			}

			if alertErr := e.alerter.SendInsight(ctx, orgID, ins); alertErr != nil {
				log.Printf("insights: alerting insight %s: %v", ins.ID, alertErr)
			}
		}
	}
}

// shouldNotify checks if this insight type is enabled in the org's notification preferences.
func (e *InsightEngine) shouldNotify(prefs *NotificationPreferences, ins Insight) bool {
	if prefs == nil || prefs.InsightTypes == nil {
		return true // default: notify
	}

	enabled, exists := prefs.InsightTypes[ins.Type]
	if !exists {
		return true // unknown types default to enabled
	}
	return enabled
}

// InsightSummary holds severity counts for the dashboard badge.
type InsightSummary struct {
	Info     int `json:"info"`
	Warning  int `json:"warning"`
	Critical int `json:"critical"`
	Total    int `json:"total"`
}

// FormatSummary converts a severity count map to an InsightSummary.
func FormatSummary(counts map[string]int) InsightSummary {
	s := InsightSummary{
		Info:     counts["info"],
		Warning:  counts["warning"],
		Critical: counts["critical"],
	}
	s.Total = s.Info + s.Warning + s.Critical
	return s
}

// ValidInsightTypes returns the set of valid insight type strings.
func ValidInsightTypes() map[string]bool {
	return map[string]bool{
		"budget_approaching":    true,
		"slo_degrading":         true,
		"unused_route":          true,
		"cert_expiry":           true,
		"high_error_rate":       true,
		"rate_limit_saturation": true,
		"consumer_churn_risk":   true,
		"schema_drift":          true,
		"team_budget_alert":     true,
	}
}

// ValidSeverities returns the set of valid severity strings.
func ValidSeverities() map[string]bool {
	return map[string]bool{
		"info":     true,
		"warning":  true,
		"critical": true,
	}
}

// FormatInsightType returns a human-readable label for an insight type.
func FormatInsightType(t string) string {
	labels := map[string]string{
		"budget_approaching": "Budget Approaching",
		"slo_degrading":      "SLO Degrading",
		"unused_route":       "Unused Route",
		"cert_expiry":        "Certificate Expiry",
		"high_error_rate":    "High Error Rate",
	}
	if label, ok := labels[t]; ok {
		return label
	}
	return fmt.Sprintf("Unknown (%s)", t)
}
