package anomaly

import (
	"context"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
)

// PromQuerier abstracts Prometheus metric queries for anomaly detection.
// Defined in consumer package per interfaces-in-consumer rule.
type PromQuerier interface {
	// QueryInstant returns the current value of a metric identified by a PromQL expression.
	QueryInstant(ctx context.Context, query string) (float64, error)

	// QueryStats returns the mean and standard deviation for a metric over a time window.
	QueryStats(ctx context.Context, query string, window time.Duration) (*MetricSnapshot, error)
}

// DetectorConfig holds tunable parameters for the anomaly detector.
type DetectorConfig struct {
	Interval time.Duration // detection tick interval (default 30s)
	Cooldown time.Duration // minimum time between re-firing same anomaly (default 5min)
}

// DefaultDetectorConfig returns the default configuration.
func DefaultDetectorConfig() DetectorConfig {
	return DetectorConfig{
		Interval: 30 * time.Second,
		Cooldown: 5 * time.Minute,
	}
}

// Detector continuously monitors Prometheus metrics for traffic anomalies
// using z-score based statistical detection.
type Detector struct {
	prom     PromQuerier
	cfg      DetectorConfig
	recent   map[string]time.Time // key: type+nodeID, prevents re-fire within cooldown
	mu       sync.Mutex
	nowFunc  func() time.Time // for testing
}

// NewDetector creates a Detector with the given Prometheus querier and config.
func NewDetector(prom PromQuerier, cfg DetectorConfig) *Detector {
	return &Detector{
		prom:    prom,
		cfg:     cfg,
		recent:  make(map[string]time.Time),
		nowFunc: time.Now,
	}
}

// metricCheck defines a single anomaly detection check.
type metricCheck struct {
	anomalyType AnomalyType
	instantQL   string
	statsQL     string
	window      time.Duration
	nodeID      string
	nodeType    string
	nodeLabel   string
}

// defaultChecks returns the standard set of metric checks.
func defaultChecks() []metricCheck {
	return []metricCheck{
		{
			anomalyType: AnomalyLatencySpike,
			instantQL:   `histogram_quantile(0.99, rate(flexgw_request_duration_seconds_bucket[5m]))`,
			statsQL:     `histogram_quantile(0.99, rate(flexgw_request_duration_seconds_bucket[5m]))`,
			window:      24 * time.Hour,
			nodeID:      "gateway",
			nodeType:    "Gateway",
			nodeLabel:   "gateway",
		},
		{
			anomalyType: AnomalyErrorRateJump,
			instantQL:   `rate(flexgw_request_errors_total[5m]) / rate(flexgw_requests_total[5m])`,
			statsQL:     `rate(flexgw_request_errors_total[5m]) / rate(flexgw_requests_total[5m])`,
			window:      24 * time.Hour,
			nodeID:      "gateway",
			nodeType:    "Gateway",
			nodeLabel:   "gateway",
		},
		{
			anomalyType: AnomalyThroughputDrop,
			instantQL:   `rate(flexgw_requests_total[5m])`,
			statsQL:     `rate(flexgw_requests_total[5m])`,
			window:      1 * time.Hour,
			nodeID:      "gateway",
			nodeType:    "Gateway",
			nodeLabel:   "gateway",
		},
		{
			anomalyType: AnomalyCostSpike,
			instantQL:   `rate(flexgw_llm_request_cost_dollars[1m])`,
			statsQL:     `rate(flexgw_llm_request_cost_dollars[1m])`,
			window:      1 * time.Hour,
			nodeID:      "gateway",
			nodeType:    "Gateway",
			nodeLabel:   "gateway",
		},
	}
}

// DetectAnomalies runs one detection cycle and returns any currently active anomalies.
func (d *Detector) DetectAnomalies(ctx context.Context) ([]Anomaly, error) {
	checks := defaultChecks()
	var anomalies []Anomaly

	for _, chk := range checks {
		a, err := d.checkMetric(ctx, chk)
		if err != nil {
			// Skip metrics that fail to query (e.g., no data yet).
			continue
		}
		if a != nil {
			anomalies = append(anomalies, *a)
		}
	}

	return anomalies, nil
}

// checkMetric evaluates a single metric check and returns an anomaly if detected.
func (d *Detector) checkMetric(ctx context.Context, chk metricCheck) (*Anomaly, error) {
	current, err := d.prom.QueryInstant(ctx, chk.instantQL)
	if err != nil {
		return nil, err
	}

	stats, err := d.prom.QueryStats(ctx, chk.statsQL, chk.window)
	if err != nil {
		return nil, err
	}

	// No baseline data: skip to avoid false positives.
	if stats.StdDev == 0 {
		return nil, nil
	}

	// For throughput drops, sigma is negative (current < mean), so we use absolute value
	// but we only alert if current is BELOW mean.
	var sigma float64
	switch chk.anomalyType {
	case AnomalyThroughputDrop:
		// Throughput drop: current < mean. Sigma is (mean - current) / stddev.
		if current >= stats.Mean {
			return nil, nil
		}
		sigma = (stats.Mean - current) / stats.StdDev
	default:
		// Spikes: current > mean.
		if current <= stats.Mean {
			return nil, nil
		}
		sigma = (current - stats.Mean) / stats.StdDev
	}

	sev, isAnomaly := SeverityFromSigma(sigma)
	if !isAnomaly {
		return nil, nil
	}

	// Cooldown: skip if same anomaly type+node fired recently.
	cooldownKey := string(chk.anomalyType) + ":" + chk.nodeID
	d.mu.Lock()
	if lastFired, ok := d.recent[cooldownKey]; ok {
		if d.now().Sub(lastFired) < d.cfg.Cooldown {
			d.mu.Unlock()
			return nil, nil
		}
	}
	d.recent[cooldownKey] = d.now()
	d.mu.Unlock()

	return &Anomaly{
		ID:          newUUID(),
		Type:        chk.anomalyType,
		Severity:    sev,
		NodeID:      chk.nodeID,
		NodeType:    chk.nodeType,
		NodeLabel:   chk.nodeLabel,
		CurrentVal:  current,
		BaselineVal: stats.Mean,
		Sigma:       sigma,
		DetectedAt:  d.now(),
	}, nil
}

// now returns the current time, using nowFunc for testability.
func (d *Detector) now() time.Time {
	return d.nowFunc()
}

// newUUID generates a new random UUID. Extracted for testability.
var newUUID = uuid.New

// Run starts the background detection loop. It blocks until the context is
// cancelled or an unrecoverable error occurs. Uses errgroup per project rules.
func (d *Detector) Run(ctx context.Context, handler func([]Anomaly)) error {
	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		ticker := time.NewTicker(d.cfg.Interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-ticker.C:
				anomalies, err := d.DetectAnomalies(ctx)
				if err != nil {
					continue
				}
				if len(anomalies) > 0 && handler != nil {
					handler(anomalies)
				}
			}
		}
	})

	return g.Wait()
}
