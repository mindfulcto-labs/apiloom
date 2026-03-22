package ontology

import (
	"context"
	"fmt"

	"github.com/flexgateway/flexgateway/internal/domain"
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

// confidenceDropThreshold is the minimum traffic confidence to avoid a drift alert.
const confidenceDropThreshold = 0.5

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
	store        GraphStore
	configEdges  []domain.GraphEdge
	trafficEdges []domain.GraphEdge
}

// NewDriftDetector creates a DriftDetector that will query the store for edges.
func NewDriftDetector(store GraphStore) *DriftDetector {
	return &DriftDetector{store: store}
}

// NewDriftDetectorWithEdges creates a DriftDetector with pre-loaded edge sets.
// Used for unit testing without requiring a real graph store query.
func NewDriftDetectorWithEdges(store GraphStore, configEdges, trafficEdges []domain.GraphEdge) *DriftDetector {
	return &DriftDetector{
		store:        store,
		configEdges:  configEdges,
		trafficEdges: trafficEdges,
	}
}

// edgeKey uniquely identifies an edge by source, target, and relationship type.
type edgeKey struct {
	sourceID uuid.UUID
	targetID uuid.UUID
	edgeType domain.EdgeType
}

// DetectDrift compares config-declared edges (confidence=1.0) against
// traffic-observed edges and returns discrepancies.
//
// Drift types:
//   - missing_dependency: config declares edge, traffic has no corresponding edge
//   - undeclared_dependency: traffic shows edge not declared in config
//   - confidence_drop: config edge exists but traffic confidence dropped below threshold
func (d *DriftDetector) DetectDrift(ctx context.Context) ([]DriftItem, error) {
	_ = ctx // reserved for future store queries

	configMap := buildEdgeMap(d.configEdges)
	trafficMap := buildEdgeMap(d.trafficEdges)

	var items []DriftItem

	// Check config edges against traffic.
	for key, configEdge := range configMap {
		trafficEdge, found := trafficMap[key]
		if !found {
			// Config declares it, traffic doesn't confirm: missing_dependency.
			items = append(items, DriftItem{
				NodeID:    configEdge.SourceID,
				Expected:  fmt.Sprintf("%s -> %s (%s)", configEdge.SourceID, configEdge.TargetID, configEdge.Type),
				Observed:  "no traffic observed",
				DriftType: DriftMissingDependency,
			})
			continue
		}

		// Both exist -- check for confidence drop.
		if trafficEdge.Confidence < confidenceDropThreshold {
			items = append(items, DriftItem{
				NodeID:    configEdge.SourceID,
				Expected:  fmt.Sprintf("confidence >= %.1f", confidenceDropThreshold),
				Observed:  fmt.Sprintf("confidence = %.2f", trafficEdge.Confidence),
				DriftType: DriftConfidenceDrop,
			})
		}
	}

	// Check traffic edges against config: undeclared dependencies.
	for key, trafficEdge := range trafficMap {
		if _, found := configMap[key]; !found {
			items = append(items, DriftItem{
				NodeID:    trafficEdge.SourceID,
				Expected:  "no config declaration",
				Observed:  fmt.Sprintf("%s -> %s (%s) confidence=%.2f", trafficEdge.SourceID, trafficEdge.TargetID, trafficEdge.Type, trafficEdge.Confidence),
				DriftType: DriftUndeclaredDependency,
			})
		}
	}

	if items == nil {
		items = []DriftItem{}
	}
	return items, nil
}

// buildEdgeMap creates a lookup map from edge key to the edge.
func buildEdgeMap(edges []domain.GraphEdge) map[edgeKey]domain.GraphEdge {
	m := make(map[edgeKey]domain.GraphEdge, len(edges))
	for _, e := range edges {
		k := edgeKey{sourceID: e.SourceID, targetID: e.TargetID, edgeType: e.Type}
		m[k] = e
	}
	return m
}
