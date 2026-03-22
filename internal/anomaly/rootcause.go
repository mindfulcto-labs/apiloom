package anomaly

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
)

const (
	// maxTraversalDepth prevents infinite loops in cyclic graphs.
	maxTraversalDepth = 10

	// rootCauseQueryTimeout is the per-query timeout for upstream metric checks.
	rootCauseQueryTimeout = 5 * time.Second
)

// GraphQuerier abstracts ontology graph queries for root cause analysis.
// Defined in consumer package per interfaces-in-consumer rule.
type GraphQuerier interface {
	// GetUpstream returns the upstream dependencies of a node (nodes it depends on or routes to).
	GetUpstream(ctx context.Context, nodeID string) ([]GraphNode, error)
}

// GraphNode is a lightweight node representation for root cause traversal.
type GraphNode struct {
	ID    string
	Type  string
	Label string
}

// RootCauseAnalyzer traces anomalies through the ontology dependency graph
// to identify the originating service.
type RootCauseAnalyzer struct {
	graph GraphQuerier
	prom  PromQuerier
}

// NewRootCauseAnalyzer creates a RootCauseAnalyzer with the given dependencies.
func NewRootCauseAnalyzer(graph GraphQuerier, prom PromQuerier) *RootCauseAnalyzer {
	return &RootCauseAnalyzer{
		graph: graph,
		prom:  prom,
	}
}

// AnalyzeRootCause enriches an anomaly with root cause information by
// traversing upstream through the dependency graph. It follows the chain
// until it finds a node with no upstream anomaly (the root cause).
func (r *RootCauseAnalyzer) AnalyzeRootCause(ctx context.Context, a *Anomaly) (*RootCause, error) {
	if a == nil {
		return nil, fmt.Errorf("anomaly is nil")
	}

	visited := make(map[string]bool)
	var chain []ChainHop

	currentNodeID := a.NodeID

	// Add the symptomatic node as the first hop in the chain.
	chain = append(chain, ChainHop{
		NodeID:   a.NodeID,
		NodeType: a.NodeType,
		Label:    a.NodeLabel,
		Metric:   string(a.Type),
		Value:    a.CurrentVal,
	})
	visited[currentNodeID] = true

	for depth := 0; depth < maxTraversalDepth; depth++ {
		upstreams, err := r.graph.GetUpstream(ctx, currentNodeID)
		if err != nil {
			break
		}

		foundUpstream := false
		for _, upstream := range upstreams {
			if visited[upstream.ID] {
				continue
			}
			visited[upstream.ID] = true

			// Check if the upstream node also shows anomalous metrics.
			isAnomalous, metricVal, err := r.checkNodeAnomaly(ctx, upstream, a.Type)
			if err != nil {
				continue
			}
			if !isAnomalous {
				continue
			}

			chain = append(chain, ChainHop{
				NodeID:   upstream.ID,
				NodeType: upstream.Type,
				Label:    upstream.Label,
				Metric:   string(a.Type),
				Value:    metricVal,
			})

			currentNodeID = upstream.ID
			foundUpstream = true
			break
		}

		if !foundUpstream {
			break
		}
	}

	// The last node in the chain is the root cause.
	origin := chain[len(chain)-1]

	var explanation string
	if len(chain) == 1 {
		explanation = fmt.Sprintf("Issue appears to originate in %s itself (no upstream anomaly detected)", a.NodeLabel)
	} else {
		explanation = fmt.Sprintf("Root cause traced from %s through %d hops to %s",
			a.NodeLabel, len(chain)-1, origin.Label)
	}

	return &RootCause{
		OriginNodeID:    origin.NodeID,
		OriginNodeType:  origin.NodeType,
		OriginNodeLabel: origin.Label,
		Chain:           chain,
		Explanation:     explanation,
	}, nil
}

// checkNodeAnomaly checks whether a specific node shows anomalous metrics
// for the given anomaly type. Returns true if anomalous, the current value, and any error.
func (r *RootCauseAnalyzer) checkNodeAnomaly(ctx context.Context, node GraphNode, aType Kind) (anomalous bool, value float64, err error) {
	ctx, cancel := context.WithTimeout(ctx, rootCauseQueryTimeout)
	defer cancel()

	// Build node-specific queries using node ID as a label filter.
	instantQL := buildNodeQuery(aType, node.ID)
	statsQL := instantQL
	window := windowForType(aType)

	current, err := r.prom.QueryInstant(ctx, instantQL)
	if err != nil {
		return false, 0, err
	}

	stats, err := r.prom.QueryStats(ctx, statsQL, window)
	if err != nil {
		return false, 0, err
	}

	if stats.StdDev == 0 {
		return false, current, nil
	}

	var sigma float64
	switch aType {
	case KindThroughputDrop:
		if current >= stats.Mean {
			return false, current, nil
		}
		sigma = (stats.Mean - current) / stats.StdDev
	default:
		if current <= stats.Mean {
			return false, current, nil
		}
		sigma = (current - stats.Mean) / stats.StdDev
	}

	_, isAnomaly := SeverityFromSigma(sigma)
	return isAnomaly, current, nil
}

// buildNodeQuery returns a PromQL query for the given anomaly type and node.
func buildNodeQuery(aType Kind, nodeID string) string {
	switch aType {
	case KindLatencySpike:
		return fmt.Sprintf(`histogram_quantile(0.99, rate(flexgw_request_duration_seconds_bucket{service=%q}[5m]))`, nodeID)
	case KindErrorRateJump:
		return fmt.Sprintf(`rate(flexgw_request_errors_total{service=%q}[5m]) / rate(flexgw_requests_total{service=%q}[5m])`, nodeID, nodeID)
	case KindThroughputDrop:
		return fmt.Sprintf(`rate(flexgw_requests_total{service=%q}[5m])`, nodeID)
	case KindCostSpike:
		return fmt.Sprintf(`rate(flexgw_llm_request_cost_dollars{service=%q}[1m])`, nodeID)
	default:
		return ""
	}
}

// windowForType returns the rolling window duration for a given anomaly type.
func windowForType(aType Kind) time.Duration {
	switch aType {
	case KindLatencySpike, KindErrorRateJump:
		return 24 * time.Hour
	case KindThroughputDrop, KindCostSpike:
		return 1 * time.Hour
	default:
		return 24 * time.Hour
	}
}

// Store abstracts persistence for detected anomalies.
type Store interface {
	Save(ctx context.Context, a *Anomaly) error
	Get(ctx context.Context, id uuid.UUID) (*Anomaly, error)
	List(ctx context.Context, filter Filter) ([]Anomaly, error)
}

// Filter holds query parameters for listing anomalies.
type Filter struct {
	Severity *Severity
	Type     *Kind
	Status   string // "active" or "resolved"
	From     *time.Time
	To       *time.Time
	Cursor   string
	Limit    int
}
