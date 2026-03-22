// Package intelligence provides business-level intelligence services that
// compose lower-level engines (graph, anomaly, attribution) into actionable outputs.
package intelligence

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/google/uuid"
)

// ImpactGraphQuerier abstracts graph impact analysis for the intelligence layer.
// Defined in consumer package per interfaces-in-consumer rule.
type ImpactGraphQuerier interface {
	ImpactAnalysis(ctx context.Context, nodeID uuid.UUID) ([]ontology.ImpactItem, error)
}

// RevenueQuerier provides consumer revenue data for risk calculation.
// Defined in consumer package per interfaces-in-consumer rule.
type RevenueQuerier interface {
	GetConsumerRevenue(ctx context.Context, orgID, consumerID uuid.UUID) (float64, error)
}

// ImpactAnalysisResult is the enriched output of an impact analysis,
// combining graph traversal with business-level revenue and effort estimates.
type ImpactAnalysisResult struct {
	AffectedNodes   []ontology.ImpactItem `json:"affected_nodes"`
	ConsumerCount   int                   `json:"consumer_count"`
	RevenueAtRiskUSD float64              `json:"revenue_at_risk_usd"`
	MigrationEffort string                `json:"migration_effort"` // "none" | "low" | "medium" | "high"
	Recommendations []string              `json:"recommendations"`
}

// ImpactAnalysisEngine wraps ImpactGraphQuerier with revenue enrichment to produce
// actionable impact assessments for deprecation and change management decisions.
type ImpactAnalysisEngine struct {
	graph   ImpactGraphQuerier
	revenue RevenueQuerier
}

// NewImpactAnalysisEngine creates an ImpactAnalysisEngine with the given dependencies.
func NewImpactAnalysisEngine(graph ImpactGraphQuerier, revenue RevenueQuerier) *ImpactAnalysisEngine {
	return &ImpactAnalysisEngine{
		graph:   graph,
		revenue: revenue,
	}
}

// Analyze returns a fully enriched impact analysis for the given node.
// It traverses the dependency graph, counts affected consumers, sums revenue at risk,
// and produces migration effort estimates and recommendations.
func (e *ImpactAnalysisEngine) Analyze(ctx context.Context, orgID, nodeID uuid.UUID) (*ImpactAnalysisResult, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	items, err := e.graph.ImpactAnalysis(ctx, nodeID)
	if err != nil {
		return nil, fmt.Errorf("analyzing impact for node %s: %w", nodeID, err)
	}

	// Count affected consumers and sum revenue at risk.
	var revenueAtRisk float64
	consumerCount := 0
	for _, item := range items {
		if item.NodeType == "Consumer" {
			consumerCount++
			rev, revErr := e.revenue.GetConsumerRevenue(ctx, orgID, item.NodeID)
			if revErr != nil {
				slog.Warn("intelligence: getting consumer revenue",
					"consumer_id", item.NodeID,
					"error", revErr,
				)
				// Continue — one error contributes 0 to revenue sum, does not abort
				continue
			}
			revenueAtRisk += rev
		}
	}

	return &ImpactAnalysisResult{
		AffectedNodes:    items,
		ConsumerCount:    consumerCount,
		RevenueAtRiskUSD: revenueAtRisk,
		MigrationEffort:  migrationEffort(consumerCount),
		Recommendations:  buildRecommendations(items, consumerCount),
	}, nil
}

// migrationEffort returns a human effort estimate based on consumer count.
func migrationEffort(consumerCount int) string {
	switch {
	case consumerCount == 0:
		return "none"
	case consumerCount <= 5:
		return "low"
	case consumerCount <= 20:
		return "medium"
	default:
		return "high"
	}
}

// buildRecommendations generates a deterministic set of recommendations
// based on what kinds of nodes are affected by the change.
func buildRecommendations(items []ontology.ImpactItem, consumerCount int) []string {
	var recs []string

	// Always include the baseline recommendation.
	recs = append(recs, "Verify deprecation timeline with all dependent teams")

	if consumerCount > 0 {
		recs = append(recs, fmt.Sprintf("Notify %d consumer(s) of deprecation timeline", consumerCount))
	}

	hasBackend := false
	hasAgent := false
	for _, item := range items {
		switch item.NodeType {
		case "Backend", "Service":
			hasBackend = true
		case "Agent":
			hasAgent = true
		}
	}

	if hasBackend {
		recs = append(recs, "Update backend routing rules and connection strings")
	}
	if hasAgent {
		recs = append(recs, "Review agent tool policies that reference this route")
	}

	return recs
}
