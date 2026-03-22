package anomaly

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

// SLODefinition describes a service level objective.
type SLODefinition struct {
	ID           uuid.UUID `json:"id"`
	OrgID        uuid.UUID `json:"org_id"`
	Name         string    `json:"name"`
	TargetMetric string    `json:"target_metric"` // "p99_latency_ms", "error_rate_percent", "availability_percent"
	TargetValue  float64   `json:"target_value"`  // e.g., 200 (ms), 1.0 (%), 99.9 (%)
	Window       string    `json:"window"`         // "7d", "30d"
	NodeID       string    `json:"node_id"`        // route or service in ontology
	NodeType     string    `json:"node_type"`
	CreatedAt    time.Time `json:"created_at"`
}

// WindowDuration parses the Window string (e.g., "7d", "30d") into a time.Duration.
func (s SLODefinition) WindowDuration() (time.Duration, error) {
	w := strings.TrimSpace(s.Window)
	if !strings.HasSuffix(w, "d") {
		return 0, fmt.Errorf("unsupported window format: %s (expected Nd)", w)
	}
	days, err := strconv.Atoi(strings.TrimSuffix(w, "d"))
	if err != nil {
		return 0, fmt.Errorf("parsing window days: %w", err)
	}
	return time.Duration(days) * 24 * time.Hour, nil
}

// SLOStatus holds the current evaluation of an SLO.
type SLOStatus struct {
	SLO                  SLODefinition `json:"slo"`
	CurrentValue         float64       `json:"current_value"`
	BurnRate             float64       `json:"burn_rate"`              // >1.0 = consuming budget too fast
	ErrorBudgetTotal     float64       `json:"error_budget_total"`     // total allowed failures in window
	ErrorBudgetRemaining float64       `json:"error_budget_remaining"` // remaining budget
	ErrorBudgetPercent   float64       `json:"error_budget_percent"`   // 0-100
	Breached             bool          `json:"breached"`
	LastEvaluated        time.Time     `json:"last_evaluated"`
}

// SLOMetricQuerier abstracts the metric queries needed for SLO evaluation.
// Defined in consumer package per interfaces-in-consumer rule.
type SLOMetricQuerier interface {
	// QueryCurrentValue returns the current value of the SLO target metric.
	QueryCurrentValue(ctx context.Context, metric, nodeID, nodeType string) (float64, error)

	// QueryErrorBudget returns the total requests and failed requests in the window.
	QueryErrorBudget(ctx context.Context, metric, nodeID, nodeType string, window time.Duration) (total float64, consumed float64, err error)
}

// SLOTracker evaluates SLO definitions against live metrics.
type SLOTracker struct {
	querier SLOMetricQuerier
}

// NewSLOTracker creates an SLO tracker with the given metric querier.
func NewSLOTracker(querier SLOMetricQuerier) *SLOTracker {
	return &SLOTracker{querier: querier}
}

// Evaluate computes the current status of an SLO definition.
func (t *SLOTracker) Evaluate(ctx context.Context, slo SLODefinition) (*SLOStatus, error) {
	window, err := slo.WindowDuration()
	if err != nil {
		return nil, fmt.Errorf("parsing SLO window: %w", err)
	}

	currentValue, err := t.querier.QueryCurrentValue(ctx, slo.TargetMetric, slo.NodeID, slo.NodeType)
	if err != nil {
		return nil, fmt.Errorf("querying current value: %w", err)
	}

	totalReqs, failedReqs, err := t.querier.QueryErrorBudget(ctx, slo.TargetMetric, slo.NodeID, slo.NodeType, window)
	if err != nil {
		return nil, fmt.Errorf("querying error budget: %w", err)
	}

	// Error budget: the number of "failures" allowed within the window.
	// For error_rate_percent with target 1.0: budget = 1% of total requests.
	// For p99_latency_ms: budget = 0.1% of total (the 99.9th percentile expectation).
	budgetFraction := errorBudgetFraction(slo.TargetMetric, slo.TargetValue)
	budgetTotal := totalReqs * budgetFraction
	budgetRemaining := budgetTotal - failedReqs

	var burnRate float64
	if budgetTotal > 0 {
		burnRate = failedReqs / budgetTotal
	}

	var budgetPercent float64
	if budgetTotal > 0 {
		budgetPercent = (budgetRemaining / budgetTotal) * 100
		if budgetPercent < 0 {
			budgetPercent = 0
		}
	}

	breached := budgetRemaining < 0

	return &SLOStatus{
		SLO:                  slo,
		CurrentValue:         currentValue,
		BurnRate:             burnRate,
		ErrorBudgetTotal:     budgetTotal,
		ErrorBudgetRemaining: budgetRemaining,
		ErrorBudgetPercent:   budgetPercent,
		Breached:             breached,
		LastEvaluated:        time.Now().UTC(),
	}, nil
}

// errorBudgetFraction returns the fraction of total requests that represents
// the error budget for the given metric type.
func errorBudgetFraction(metric string, targetValue float64) float64 {
	switch metric {
	case "error_rate_percent":
		// Target 1.0% error rate = budget of 1% of total requests.
		return targetValue / 100.0
	case "availability_percent":
		// Target 99.9% = budget of 0.1% of total requests.
		return (100.0 - targetValue) / 100.0
	case "p99_latency_ms":
		// For latency SLOs, budget is 0.1% of total (requests exceeding target).
		return 0.001
	default:
		return 0.001
	}
}

// SLOStore abstracts persistence for SLO definitions.
type SLOStore interface {
	SaveSLO(ctx context.Context, slo *SLODefinition) error
	GetSLO(ctx context.Context, id uuid.UUID) (*SLODefinition, error)
	ListSLOs(ctx context.Context, orgID uuid.UUID) ([]SLODefinition, error)
	DeleteSLO(ctx context.Context, id uuid.UUID) error
}
