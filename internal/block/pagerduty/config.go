package pagerduty

const (
	blockName    = "pagerduty"
	blockVersion = "1.0.0"
	pdEndpoint   = "https://events.pagerduty.com/v2/enqueue"
)

// Severity maps Apiloom alert levels to PagerDuty severities.
type Severity string

const (
	SeverityCritical Severity = "critical" // PD: critical
	SeverityHigh     Severity = "high"     // PD: error
	SeverityMedium   Severity = "medium"   // PD: warning
	SeverityLow      Severity = "low"      // PD: info
)

// Config configures the PagerDuty integration block.
type Config struct {
	// RoutingKey is the PagerDuty Events API v2 Integration Key. Required.
	// Find at: PagerDuty -> Services -> Integrations -> Events API v2
	RoutingKey string `json:"routing_key"`

	// DefaultSeverity is the incident severity (default: high → PD error).
	DefaultSeverity Severity `json:"default_severity,omitempty"`

	// Source is the originating system identifier (default: "apiloom-gateway").
	Source string `json:"source,omitempty"`

	// Component is an optional component identifier (e.g., route name).
	Component string `json:"component,omitempty"`

	// ErrorRateThreshold: create incident when error rate % exceeds this value.
	// 0 = disabled (block is passthrough).
	ErrorRateThreshold float64 `json:"error_rate_threshold,omitempty"`

	// CooldownMinutes between repeated incidents for the same route (default 15).
	CooldownMinutes int `json:"cooldown_minutes,omitempty"`
}
