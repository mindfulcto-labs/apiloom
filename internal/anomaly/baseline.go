package anomaly

import (
	"time"

	"github.com/google/uuid"
)

// BaselineMetric identifies which metric a baseline measurement covers.
type BaselineMetric string

const (
	MetricP50LatencyMs BaselineMetric = "p50_ms"
	MetricP95LatencyMs BaselineMetric = "p95_ms"
	MetricP99LatencyMs BaselineMetric = "p99_ms"
	MetricErrorRate    BaselineMetric = "error_rate"
	MetricRPS          BaselineMetric = "rps"
)

// AllBaselineMetrics returns all known baseline metric constants.
func AllBaselineMetrics() []BaselineMetric {
	return []BaselineMetric{
		MetricP50LatencyMs,
		MetricP95LatencyMs,
		MetricP99LatencyMs,
		MetricErrorRate,
		MetricRPS,
	}
}

// Baseline holds pre-computed statistical values for a single metric
// of a specific route or consumer over a rolling time window.
type Baseline struct {
	ID          uuid.UUID
	OrgID       uuid.UUID
	EntityType  string // "route" | "consumer"
	EntityID    uuid.UUID
	Metric      BaselineMetric
	P50         *float64
	P95         *float64
	P99         *float64
	Mean        float64
	StdDev      float64
	SampleCount int
	WindowHours int
	ComputedAt  time.Time
}

// IsStale returns true if the baseline was computed more than twice its
// window ago, meaning it is too old to be reliable.
func (b *Baseline) IsStale(now time.Time) bool {
	staleCutoff := time.Duration(b.WindowHours*2) * time.Hour
	return now.Sub(b.ComputedAt) > staleCutoff
}
