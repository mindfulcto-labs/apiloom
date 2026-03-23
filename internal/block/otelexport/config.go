package otelexport

import "time"

const (
	blockName    = "otel-export"
	blockVersion = "1.0.0"
	defaultBatch = 512
	defaultFlush = 5 * time.Second
	channelCap   = 8_192
)

// Config configures the OTel export block.
// Set via ExtraConfig["github.com/apiloom/block/otel-export"].
type Config struct {
	// Endpoint is the OTLP gRPC endpoint. Required.
	// Examples:
	//   New Relic:  otlp.nr-data.net:4317
	//   Datadog:    otel-agent:4317
	//   Grafana:    otlp-gateway-prod-us-east-0.grafana.net:443
	//   Local:      localhost:4317
	Endpoint string `json:"endpoint"`

	// Headers are additional gRPC metadata sent with every export request.
	// Use for API keys, auth tokens, etc.
	Headers map[string]string `json:"headers,omitempty"`

	// BatchSize is max spans per export batch (default 512).
	BatchSize int `json:"batch_size,omitempty"`

	// FlushInterval is how often to flush (default 5s).
	FlushInterval time.Duration `json:"flush_interval_ms,omitempty"`

	// SampleRate is 0.0-1.0 fraction of spans to export (default 1.0 = all).
	SampleRate float64 `json:"sample_rate,omitempty"`

	// Insecure connects without TLS (for local/dev environments).
	Insecure bool `json:"insecure,omitempty"`
}
