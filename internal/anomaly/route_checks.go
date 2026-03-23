package anomaly

import (
	"context"
	"fmt"
)

// RouteInfo is a lightweight route descriptor for the detector.
type RouteInfo struct {
	ID    string
	Label string
}

// ConsumerInfo is a lightweight consumer descriptor for the detector.
type ConsumerInfo struct {
	ID    string
	Label string
}

// RouteProvider supplies active routes and consumers for per-node anomaly detection.
// Defined in consumer package per interfaces-in-consumer rule.
type RouteProvider interface {
	ListRoutes(ctx context.Context) ([]RouteInfo, error)
	ListConsumers(ctx context.Context) ([]ConsumerInfo, error)
}

// BuildRouteChecks returns the set of metric checks for a specific route.
// Returns 3 checks: latency spike, error rate jump, and throughput drop,
// all filtered by route_id label in PromQL.
func BuildRouteChecks(routeID, routeLabel string) []metricCheck {
	return []metricCheck{
		{
			anomalyType: KindLatencySpike,
			instantQL:   fmt.Sprintf(`histogram_quantile(0.99, rate(flexgw_request_duration_seconds_bucket{route_id=%q}[5m]))`, routeID),
			statsQL:     fmt.Sprintf(`histogram_quantile(0.99, rate(flexgw_request_duration_seconds_bucket{route_id=%q}[5m]))`, routeID),
			window:      24 * hourDuration,
			nodeID:      routeID,
			nodeType:    "Route",
			nodeLabel:   routeLabel,
		},
		{
			anomalyType: KindErrorRateJump,
			instantQL:   fmt.Sprintf(`rate(flexgw_request_errors_total{route_id=%q}[5m]) / rate(flexgw_requests_total{route_id=%q}[5m])`, routeID, routeID),
			statsQL:     fmt.Sprintf(`rate(flexgw_request_errors_total{route_id=%q}[5m]) / rate(flexgw_requests_total{route_id=%q}[5m])`, routeID, routeID),
			window:      24 * hourDuration,
			nodeID:      routeID,
			nodeType:    "Route",
			nodeLabel:   routeLabel,
		},
		{
			anomalyType: KindThroughputDrop,
			instantQL:   fmt.Sprintf(`rate(flexgw_requests_total{route_id=%q}[5m])`, routeID),
			statsQL:     fmt.Sprintf(`rate(flexgw_requests_total{route_id=%q}[5m])`, routeID),
			window:      1 * hourDuration,
			nodeID:      routeID,
			nodeType:    "Route",
			nodeLabel:   routeLabel,
		},
	}
}

// BuildConsumerChecks returns the set of metric checks for a specific consumer.
// Returns 1 check: cost spike filtered by consumer_id label in PromQL.
func BuildConsumerChecks(consumerID, consumerLabel string) []metricCheck {
	return []metricCheck{
		{
			anomalyType: KindCostSpike,
			instantQL:   fmt.Sprintf(`rate(flexgw_llm_request_cost_dollars{consumer_id=%q}[1m])`, consumerID),
			statsQL:     fmt.Sprintf(`rate(flexgw_llm_request_cost_dollars{consumer_id=%q}[1m])`, consumerID),
			window:      1 * hourDuration,
			nodeID:      consumerID,
			nodeType:    "Consumer",
			nodeLabel:   consumerLabel,
		},
	}
}

// hourDuration is 1 hour as a time.Duration constant for use in slice literals.
const hourDuration = 1e9 * 3600 // time.Hour
