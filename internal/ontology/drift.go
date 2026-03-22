package ontology

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// DriftType classifies the kind of configuration drift detected.
type DriftType string

const (
	// DriftMissingDependency means config declares an edge but traffic doesn't confirm it.
	DriftMissingDependency DriftType = "missing_dependency"
	// DriftUndeclaredDependency means traffic shows a dependency not in config.
	DriftUndeclaredDependency DriftType = "undeclared_dependency"
	// DriftConfidenceDrop means edge confidence dropped below threshold.
	DriftConfidenceDrop DriftType = "confidence_drop"
)

// DriftItem represents a single drift discrepancy between config and traffic.
type DriftItem struct {
	NodeID    uuid.UUID `json:"node_id"`
	Expected  string    `json:"expected"`
	Observed  string    `json:"observed"`
	DriftType DriftType `json:"drift_type"`
}

// DriftDetector detects configuration drift by comparing config-declared
// edges against traffic-observed edges in the ontology graph.
type DriftDetector struct {
	store GraphStore
}

// NewDriftDetector creates a DriftDetector.
func NewDriftDetector(store GraphStore) *DriftDetector {
	return &DriftDetector{store: store}
}

// DetectDrift compares config-declared edges (confidence=1.0) against
// traffic-observed edges and returns discrepancies.
func (d *DriftDetector) DetectDrift(ctx context.Context) ([]DriftItem, error) {
	_ = ctx
	// Stub: full implementation in Task 2.
	return []DriftItem{}, nil
}

// ShadowAPI represents an API path observed in traffic but not declared in config.
type ShadowAPI struct {
	Path              string    `json:"path"`
	Method            string    `json:"method"`
	ObservedConsumers []string  `json:"observed_consumers"`
	FirstSeen         time.Time `json:"first_seen"`
	RequestCount      int64     `json:"request_count"`
}

// ShadowDetector discovers undeclared API routes from traffic observations.
type ShadowDetector struct {
	store GraphStore
}

// NewShadowDetector creates a ShadowDetector.
func NewShadowDetector(store GraphStore) *ShadowDetector {
	return &ShadowDetector{store: store}
}

// DiscoverShadowAPIs finds paths observed in traffic with no matching Route node.
func (s *ShadowDetector) DiscoverShadowAPIs(ctx context.Context) ([]ShadowAPI, error) {
	_ = ctx
	_ = fmt.Sprintf // prevent unused import if needed later
	// Stub: full implementation in Task 2.
	return []ShadowAPI{}, nil
}
