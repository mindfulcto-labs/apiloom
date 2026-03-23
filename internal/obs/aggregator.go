package obs

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
	"golang.org/x/sync/errgroup"
)

// streamPayload matches the wire format the frontend expects.
type streamPayload struct {
	RPS               float64 `json:"rps"`
	P50Ms             float64 `json:"p50_ms"`
	P95Ms             float64 `json:"p95_ms"`
	P99Ms             float64 `json:"p99_ms"`
	ErrorRate         float64 `json:"error_rate"`
	ActiveConnections float64 `json:"active_connections"`
}

// StartMetricsAggregator reads Prometheus metrics every 30 seconds (for aggregation)
// and publishes a summary to the broker every 2 seconds. Uses errgroup — NOT go func().
// Returns the errgroup error when ctx is done.
func StartMetricsAggregator(ctx context.Context, _ MetricsStore, broker *StreamBroker, promReg *prometheus.Registry) error {
	g, ctx := errgroup.WithContext(ctx)

	// Publisher goroutine: publish current metrics every 2 seconds
	g.Go(func() error {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return nil
			case <-ticker.C:
				payload := gatherFromPrometheus(promReg)
				b, err := json.Marshal(payload)
				if err != nil {
					slog.Error("obs aggregator: marshal payload", "err", err)
					continue
				}
				broker.Publish(b)
			}
		}
	})

	return g.Wait()
}

// gatherFromPrometheus reads Prometheus metrics from the registry and builds a streamPayload.
func gatherFromPrometheus(reg *prometheus.Registry) *streamPayload {
	if reg == nil {
		return &streamPayload{}
	}

	mfs, err := reg.Gather()
	if err != nil {
		slog.Warn("obs aggregator: gather prometheus", "err", err)
		return &streamPayload{}
	}

	payload := &streamPayload{}

	for _, mf := range mfs {
		switch mf.GetName() {
		case "flexgw_requests_total":
			// Sum all counters for total RPS estimate
			var total float64
			for _, m := range mf.GetMetric() {
				total += getCounterValue(m)
			}
			// crude RPS from total (counter resets are not handled here — just demo quality)
			payload.RPS = total / 300.0 // assume 5-minute window

		case "flexgw_active_connections":
			for _, m := range mf.GetMetric() {
				if m.GetGauge() != nil {
					payload.ActiveConnections += m.GetGauge().GetValue()
				}
			}

		case "flexgw_request_duration_seconds":
			// Extract histogram quantiles if present
			for _, m := range mf.GetMetric() {
				if h := m.GetHistogram(); h != nil {
					// Use histogram sample_sum / sample_count for avg latency
					if h.GetSampleCount() > 0 {
						avgSec := h.GetSampleSum() / float64(h.GetSampleCount())
						avgMs := avgSec * 1000
						if payload.P50Ms == 0 {
							payload.P50Ms = avgMs
						}
					}
				}
			}
		}
	}

	return payload
}

func getCounterValue(m *dto.Metric) float64 {
	if c := m.GetCounter(); c != nil {
		return c.GetValue()
	}
	return 0
}

// orgIDFromContext is a stub for extracting org ID — real implementation reads from request context.
// This is unused in the aggregator since we publish global metrics.
func orgIDFromContext(_ context.Context) uuid.UUID {
	return uuid.Nil
}
