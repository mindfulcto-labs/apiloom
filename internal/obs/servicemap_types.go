package obs

import (
	"context"

	"github.com/google/uuid"
)

// ServiceMapNode represents a node in the service topology map.
type ServiceMapNode struct {
	ID          string  `json:"id"`
	Label       string  `json:"label"`
	Type        string  `json:"type"` // route | backend | consumer | external
	HealthScore float64 `json:"health_score"`
	RPS         float64 `json:"rps"`
	ErrorRate   float64 `json:"error_rate"`
}

// ServiceMapEdge represents a directed connection in the service map.
type ServiceMapEdge struct {
	Source        string  `json:"source"`
	Target        string  `json:"target"`
	ThroughputRPS float64 `json:"throughput_rps"`
	AvgLatencyMs  float64 `json:"avg_latency_ms"`
	ErrorRate     float64 `json:"error_rate"`
}

// ServiceMapData is the full service map response.
type ServiceMapData struct {
	Nodes []ServiceMapNode `json:"nodes"`
	Edges []ServiceMapEdge `json:"edges"`
}

// ServiceMapQuerier builds the service map for an org.
type ServiceMapQuerier interface {
	BuildServiceMap(ctx context.Context, orgID uuid.UUID) (*ServiceMapData, error)
}
