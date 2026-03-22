package intelligence

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/flexgateway/flexgateway/internal/anomaly"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/google/uuid"
)

// AnomalyLookup retrieves anomalies by ID for root cause analysis.
// Defined in consumer package per interfaces-in-consumer rule.
type AnomalyLookup interface {
	Get(ctx context.Context, id uuid.UUID) (*anomaly.Anomaly, error)
}

// RootCauseAnalyzerIface wraps the anomaly.RootCauseAnalyzer for testability.
// Defined in consumer package per interfaces-in-consumer rule.
type RootCauseAnalyzerIface interface {
	AnalyzeRootCause(ctx context.Context, a *anomaly.Anomaly) (*anomaly.RootCause, error)
}

// ConfigCorrelationHint carries a hint about a config change correlated with an anomaly.
// Filled by Plan 03's CorrelationEngine.
type ConfigCorrelationHint struct {
	ConfigVersion int       `json:"config_version"`
	Author        string    `json:"author"`
	ChangedAt     time.Time `json:"changed_at"`
	Confidence    float64   `json:"confidence"`
}

// RootCauseResponse is the structured output of root cause analysis,
// combining the anomaly details with the traversal chain and optional correlation hints.
type RootCauseResponse struct {
	AnomalyID         uuid.UUID              `json:"anomaly_id"`
	AnomalyType       string                 `json:"anomaly_type"`
	Severity          string                 `json:"severity"`
	NodeLabel         string                 `json:"node_label"`
	Chain             []anomaly.ChainHop     `json:"chain"`
	Explanation       string                 `json:"explanation"`
	ConfigCorrelation *ConfigCorrelationHint `json:"config_correlation,omitempty"`
}

// RootCauseService composes AnomalyLookup and RootCauseAnalyzerIface to produce
// structured root cause reports for the intelligence API.
type RootCauseService struct {
	lookup   AnomalyLookup
	analyzer RootCauseAnalyzerIface
}

// NewRootCauseService creates a RootCauseService with the given dependencies.
func NewRootCauseService(lookup AnomalyLookup, analyzer RootCauseAnalyzerIface) *RootCauseService {
	return &RootCauseService{
		lookup:   lookup,
		analyzer: analyzer,
	}
}

// Analyze looks up the given anomaly and runs root cause traversal.
// Returns domain.ErrNotFound if the anomaly does not exist.
func (s *RootCauseService) Analyze(ctx context.Context, anomalyID uuid.UUID) (*RootCauseResponse, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()

	a, err := s.lookup.Get(ctx, anomalyID)
	if err != nil {
		return nil, fmt.Errorf("looking up anomaly %s: %w", anomalyID, err)
	}
	if a == nil {
		return nil, fmt.Errorf("anomaly %s: %w", anomalyID, domain.ErrNotFound)
	}

	rootCause, err := s.analyzer.AnalyzeRootCause(ctx, a)
	if err != nil {
		return nil, fmt.Errorf("analyzing root cause for anomaly %s: %w", anomalyID, err)
	}

	return &RootCauseResponse{
		AnomalyID:         a.ID,
		AnomalyType:       string(a.Type),
		Severity:          string(a.Severity),
		NodeLabel:         a.NodeLabel,
		Chain:             rootCause.Chain,
		Explanation:       rootCause.Explanation,
		ConfigCorrelation: nil, // filled by Plan 03
	}, nil
}

// --- Cost Attribution ---

// CostAttributionIface abstracts the cost attribution engine for testability.
// Defined in consumer package per interfaces-in-consumer rule.
type CostAttributionIface interface {
	CostAttribution(ctx context.Context, orgID uuid.UUID, tr ontology.TimeRange, groupBy string) ([]ontology.CostItem, error)
}

// CostPerRequestItem holds per-request cost breakdown for a single group.
type CostPerRequestItem struct {
	GroupValue             string  `json:"group_value"`
	AvgCostPerRequestUSD   float64 `json:"avg_cost_per_request_usd"`
	TotalCostUSD           float64 `json:"total_cost_usd"`
	RequestCount           int64   `json:"request_count"`
}

// CostPerRequestResult holds the full cost-per-request breakdown for an org.
type CostPerRequestResult struct {
	GroupBy string               `json:"group_by"`
	Items   []CostPerRequestItem `json:"items"`
}

// CostPerRequestService wraps CostAttributionIface to compute per-request averages.
type CostPerRequestService struct {
	engine CostAttributionIface
}

// NewCostPerRequestService creates a CostPerRequestService.
func NewCostPerRequestService(engine CostAttributionIface) *CostPerRequestService {
	return &CostPerRequestService{engine: engine}
}

// ComputePerRequest computes the average cost per request for each group.
// Items with RequestCount == 0 are excluded to avoid division by zero.
// Results are sorted by AvgCostPerRequestUSD descending.
func (s *CostPerRequestService) ComputePerRequest(ctx context.Context, orgID uuid.UUID, tr ontology.TimeRange, groupBy string) (*CostPerRequestResult, error) {
	items, err := s.engine.CostAttribution(ctx, orgID, tr, groupBy)
	if err != nil {
		return nil, fmt.Errorf("computing cost attribution: %w", err)
	}

	var result []CostPerRequestItem
	for _, item := range items {
		if item.RequestCount == 0 {
			continue // guard against division by zero
		}
		avgCost := item.TotalCostDollars / float64(item.RequestCount)
		result = append(result, CostPerRequestItem{
			GroupValue:           item.GroupValue,
			AvgCostPerRequestUSD: avgCost,
			TotalCostUSD:         item.TotalCostDollars,
			RequestCount:         item.RequestCount,
		})
	}

	// Sort by average cost descending.
	sort.Slice(result, func(i, j int) bool {
		return result[i].AvgCostPerRequestUSD > result[j].AvgCostPerRequestUSD
	})

	return &CostPerRequestResult{
		GroupBy: groupBy,
		Items:   result,
	}, nil
}
