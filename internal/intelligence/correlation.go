package intelligence

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
)

const (
	correlationWindow = 30 * time.Minute
	correlationLimit  = 100
)

// ConfigChange represents a configuration change event from the config_versions table.
type ConfigChange struct {
	ID          uuid.UUID `json:"id"`
	Version     int       `json:"version"`
	Author      string    `json:"author"`
	Description string    `json:"description"`
	ChangedAt   time.Time `json:"changed_at"`
}

// CorrelationResult describes a correlation between an anomaly and a config change.
type CorrelationResult struct {
	ConfigChangeID uuid.UUID `json:"config_change_id"`
	Version        int       `json:"version"`
	Author         string    `json:"author"`
	Description    string    `json:"description"`
	ChangedAt      time.Time `json:"changed_at"`
	LagSeconds     float64   `json:"lag_seconds"`
	Confidence     float64   `json:"confidence"`
	Evidence       string    `json:"evidence"`
}

// ConfigChangeStore provides config change records for correlation.
// Defined in consumer package per interfaces-in-consumer rule.
type ConfigChangeStore interface {
	ListChangesSince(ctx context.Context, orgID uuid.UUID, since time.Time, limit int) ([]ConfigChange, error)
}

// AnomalyTimestampLookup provides anomaly detection timestamps for correlation.
// Defined in consumer package per interfaces-in-consumer rule.
type AnomalyTimestampLookup interface {
	GetDetectedAt(ctx context.Context, anomalyID uuid.UUID) (time.Time, error)
}

// CorrelationEngine correlates anomaly timestamps with recent config changes
// to identify likely root causes.
type CorrelationEngine struct {
	changes   ConfigChangeStore
	anomalies AnomalyTimestampLookup
}

// NewCorrelationEngine creates a CorrelationEngine with the given dependencies.
func NewCorrelationEngine(changes ConfigChangeStore, anomalies AnomalyTimestampLookup) *CorrelationEngine {
	return &CorrelationEngine{
		changes:   changes,
		anomalies: anomalies,
	}
}

// Correlate returns config changes that occurred within 30 minutes before the anomaly,
// scored by temporal proximity. Results are sorted by confidence descending.
func (e *CorrelationEngine) Correlate(ctx context.Context, orgID, anomalyID uuid.UUID) ([]CorrelationResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	anomalyTimestamp, err := e.anomalies.GetDetectedAt(ctx, anomalyID)
	if err != nil {
		return nil, fmt.Errorf("getting anomaly timestamp %s: %w", anomalyID, err)
	}

	since := anomalyTimestamp.Add(-correlationWindow)
	changes, err := e.changes.ListChangesSince(ctx, orgID, since, correlationLimit)
	if err != nil {
		return nil, fmt.Errorf("listing config changes since %s: %w", since, err)
	}

	var results []CorrelationResult
	for _, c := range changes {
		lag := anomalyTimestamp.Sub(c.ChangedAt).Seconds()
		confidence := confidenceScore(lag)
		if confidence <= 0 {
			continue // outside the 30-minute window
		}

		results = append(results, CorrelationResult{
			ConfigChangeID: c.ID,
			Version:        c.Version,
			Author:         c.Author,
			Description:    c.Description,
			ChangedAt:      c.ChangedAt,
			LagSeconds:     lag,
			Confidence:     confidence,
			Evidence:       fmt.Sprintf("Config version %d by %s changed %s before anomaly", c.Version, c.Author, formatLag(time.Duration(lag)*time.Second)),
		})
	}

	// Sort by confidence descending.
	sort.Slice(results, func(i, j int) bool {
		return results[i].Confidence > results[j].Confidence
	})

	return results, nil
}

// confidenceScore returns the correlation confidence based on lag in seconds.
// Returns 0.0 for lags beyond 30 minutes (excluded from results).
func confidenceScore(lagSeconds float64) float64 {
	switch {
	case lagSeconds <= 60:
		return 1.0
	case lagSeconds <= 300:
		return 0.8
	case lagSeconds <= 900:
		return 0.6
	case lagSeconds <= 1800:
		return 0.3
	default:
		return 0.0
	}
}

// formatLag returns a human-readable string for a lag duration.
func formatLag(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%d seconds", int(d.Seconds()))
	}
	minutes := int(d.Minutes())
	if minutes < 60 {
		return fmt.Sprintf("%d minutes", minutes)
	}
	return fmt.Sprintf("%d hours", int(d.Hours()))
}

// ErrAnomalyNotFound is returned by AnomalyTimestampLookup when the anomaly does not exist.
var ErrAnomalyNotFound = domain.ErrNotFound
