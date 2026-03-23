// Package anomaly provides traffic anomaly detection and ontology-powered
// root cause analysis for the FlexGateway platform.
package anomaly

import (
	"time"

	"github.com/google/uuid"
)

// Kind classifies the type of traffic anomaly detected.
type Kind string

const (
	KindLatencySpike   Kind = "latency_spike"
	KindErrorRateJump  Kind = "error_rate_jump"
	KindThroughputDrop Kind = "throughput_drop"
	KindCostSpike      Kind = "cost_spike"
)

// Severity indicates the magnitude of a detected anomaly based on
// standard deviations from the baseline.
type Severity string

const (
	SeverityLow      Severity = "low"      // >2 sigma
	SeverityMedium   Severity = "medium"   // >3 sigma
	SeverityHigh     Severity = "high"     // >4 sigma
	SeverityCritical Severity = "critical" // >5 sigma
)

// SeverityFromSigma maps a z-score to the appropriate severity level.
// Returns empty string and false if sigma is below the low threshold.
func SeverityFromSigma(sigma float64) (Severity, bool) {
	switch {
	case sigma >= 5.0:
		return SeverityCritical, true
	case sigma >= 4.0:
		return SeverityHigh, true
	case sigma >= 3.0:
		return SeverityMedium, true
	case sigma >= 2.0:
		return SeverityLow, true
	default:
		return "", false
	}
}

// Anomaly represents a detected traffic anomaly.
type Anomaly struct {
	ID                uuid.UUID          `json:"id"`
	Type              Kind               `json:"type"`
	Severity          Severity           `json:"severity"`
	NodeID            string             `json:"node_id"`
	NodeType          string             `json:"node_type"`
	NodeLabel         string             `json:"node_label"`
	CurrentVal        float64            `json:"current_val"`
	BaselineVal       float64            `json:"baseline_val"`
	Sigma             float64            `json:"sigma"`
	DetectedAt        time.Time          `json:"detected_at"`
	ResolvedAt        *time.Time         `json:"resolved_at,omitempty"`
	RootCause         *RootCause         `json:"root_cause,omitempty"`
	ConfigCorrelation *ConfigCorrelation `json:"config_correlation,omitempty"`
}

// RootCause describes the origin of an anomaly traced through the
// ontology dependency graph.
type RootCause struct {
	OriginNodeID    string     `json:"origin_node_id"`
	OriginNodeType  string     `json:"origin_node_type"`
	OriginNodeLabel string     `json:"origin_node_label"`
	Chain           []ChainHop `json:"chain"`
	Explanation     string     `json:"explanation"`
}

// ChainHop represents a single hop in the root cause chain from
// the symptomatic node back to the origin.
type ChainHop struct {
	NodeID   string  `json:"node_id"`
	NodeType string  `json:"node_type"`
	Label    string  `json:"label"`
	Metric   string  `json:"metric"`
	Value    float64 `json:"value"`
}

// MetricSnapshot holds the current and baseline values for a single metric.
type MetricSnapshot struct {
	Current float64
	Mean    float64
	StdDev  float64
}

// ConfigCorrelation records a config change that temporally preceded an anomaly.
// Populated by the Correlator when a recent config version change is found within
// the 5-minute lookback window.
type ConfigCorrelation struct {
	ConfigVersionID uuid.UUID     `json:"config_version_id"`
	ConfigVersion   int           `json:"config_version"`
	Author          string        `json:"author"`
	Description     string        `json:"description"`
	ChangedAt       time.Time     `json:"changed_at"`
	Lag             time.Duration `json:"lag"`
	Confidence      float64       `json:"confidence"`
}
