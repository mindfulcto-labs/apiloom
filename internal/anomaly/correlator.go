package anomaly

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// correlationLookback is the window before an anomaly's DetectedAt in which
// we search for config changes.
const correlationLookback = 5 * time.Minute

// ConfigVersionSummary is a lightweight config version descriptor without
// the full snapshot payload. Used by the correlator to avoid large data transfers.
type ConfigVersionSummary struct {
	ID          uuid.UUID
	OrgID       uuid.UUID
	Version     int
	Author      string
	Description string
	CreatedAt   time.Time
}

// ConfigVersionQuerier retrieves recent config versions for correlation.
// Defined in consumer package (anomaly) per interfaces-in-consumer rule.
// Implemented by controlplane.Store.
type ConfigVersionQuerier interface {
	ListRecentVersions(ctx context.Context, orgID uuid.UUID, since time.Time) ([]ConfigVersionSummary, error)
}

// Correlator matches detected anomalies against recent config version changes
// to identify probable root causes.
type Correlator struct {
	querier ConfigVersionQuerier
}

// NewCorrelator creates a Correlator backed by the given ConfigVersionQuerier.
func NewCorrelator(querier ConfigVersionQuerier) *Correlator {
	return &Correlator{querier: querier}
}

// Correlate queries config versions in the 5-minute window before the anomaly
// was detected. Returns the closest preceding config change as a ConfigCorrelation,
// or nil if no recent changes were found. A nil return is not an error.
func (c *Correlator) Correlate(ctx context.Context, orgID uuid.UUID, a *Anomaly) (*ConfigCorrelation, error) {
	since := a.DetectedAt.Add(-correlationLookback)

	versions, err := c.querier.ListRecentVersions(ctx, orgID, since)
	if err != nil {
		return nil, fmt.Errorf("querying config versions: %w", err)
	}

	// Filter to versions created BEFORE the anomaly was detected.
	var candidates []ConfigVersionSummary
	for _, v := range versions {
		if v.CreatedAt.Before(a.DetectedAt) {
			candidates = append(candidates, v)
		}
	}

	if len(candidates) == 0 {
		return nil, nil
	}

	// Select the most recent version within the window (smallest lag).
	// Versions from ListRecentVersions are ordered DESC by CreatedAt, so first match is closest.
	closest := candidates[0]
	for _, v := range candidates[1:] {
		if v.CreatedAt.After(closest.CreatedAt) {
			closest = v
		}
	}

	lag := a.DetectedAt.Sub(closest.CreatedAt)
	confidence := computeConfidence(lag)
	if confidence == 0 {
		// Outside the confidence window; treat as no correlation.
		return nil, nil
	}

	return &ConfigCorrelation{
		ConfigVersionID: closest.ID,
		ConfigVersion:   closest.Version,
		Author:          closest.Author,
		Description:     closest.Description,
		ChangedAt:       closest.CreatedAt,
		Lag:             lag,
		Confidence:      confidence,
	}, nil
}

// computeConfidence maps a temporal lag to a correlation confidence score.
// Returns 0 if the lag is outside the 5-minute correlation window.
func computeConfidence(lag time.Duration) float64 {
	switch {
	case lag < 1*time.Minute:
		return 0.9
	case lag < 3*time.Minute:
		return 0.8
	case lag < 5*time.Minute:
		return 0.7
	default:
		return 0.0
	}
}
