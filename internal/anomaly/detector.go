package anomaly

import (
	"context"
	"fmt"
	"strings"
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
	prom      PromQuerier
	cfg       DetectorConfig
	baselines BaselineStore        // optional; uses stored stats when present and fresh
	routes    RouteProvider        // optional; enables per-route and per-consumer checks
	recent    map[string]time.Time // key: type+nodeID, prevents re-fire within cooldown
	mu        sync.Mutex
	nowFunc   func() time.Time // for testing
}

// Option configures a Detector after construction.
type Option func(*Detector)

// WithBaselineStore sets an optional baseline store on the detector.
// When set, the detector uses pre-computed baselines instead of live QueryStats calls
// when the baseline is fresh (not stale).
func WithBaselineStore(s BaselineStore) Option {
	return func(d *Detector) {
		d.baselines = s
	}
}

// NewDetector creates a Detector with the given Prometheus querier and config.
func NewDetector(prom PromQuerier, cfg DetectorConfig, opts ...Option) *Detector {
	d := &Detector{
		prom:    prom,
		cfg:     cfg,
		recent:  make(map[string]time.Time),
		nowFunc: time.Now,
	}
	for _, opt := range opts {
		opt(d)
	}
	return d
}

// NewDetectorWithRoutes creates a Detector that also checks per-route and per-consumer metrics.
// The routes parameter may be nil — falls back to gateway-only detection.
func NewDetectorWithRoutes(prom PromQuerier, cfg DetectorConfig, routes RouteProvider, opts ...Option) *Detector {
	d := &Detector{
		prom:    prom,
		cfg:     cfg,
		routes:  routes,
		recent:  make(map[string]time.Time),
		nowFunc: time.Now,
	}
	for _, opt := range opts {
		opt(d)
	}
	return d
}

// metricCheck defines a single anomaly detection check.
type metricCheck struct {
	anomalyType Kind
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
			anomalyType: KindLatencySpike,
			instantQL:   `histogram_quantile(0.99, rate(flexgw_request_duration_seconds_bucket[5m]))`,
			statsQL:     `histogram_quantile(0.99, rate(flexgw_request_duration_seconds_bucket[5m]))`,
			window:      24 * time.Hour,
			nodeID:      "gateway",
			nodeType:    "Gateway",
			nodeLabel:   "gateway",
		},
		{
			anomalyType: KindErrorRateJump,
			instantQL:   `rate(flexgw_request_errors_total[5m]) / rate(flexgw_requests_total[5m])`,
			statsQL:     `rate(flexgw_request_errors_total[5m]) / rate(flexgw_requests_total[5m])`,
			window:      24 * time.Hour,
			nodeID:      "gateway",
			nodeType:    "Gateway",
			nodeLabel:   "gateway",
		},
		{
			anomalyType: KindThroughputDrop,
			instantQL:   `rate(flexgw_requests_total[5m])`,
			statsQL:     `rate(flexgw_requests_total[5m])`,
			window:      1 * time.Hour,
			nodeID:      "gateway",
			nodeType:    "Gateway",
			nodeLabel:   "gateway",
		},
		{
			anomalyType: KindCostSpike,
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
// If a RouteProvider is configured (via NewDetectorWithRoutes), it also runs per-route
// and per-consumer checks in addition to gateway-level checks.
func (d *Detector) DetectAnomalies(ctx context.Context) ([]Anomaly, error) {
	checks := defaultChecks()
	var anomalies []Anomaly

	for i := range checks {
		a, err := d.checkMetric(ctx, &checks[i])
		if err != nil {
			// Skip metrics that fail to query (e.g., no data yet).
			continue
		}
		if a != nil {
			anomalies = append(anomalies, *a)
		}
	}

	if d.routes != nil {
		routeAnomalies, err := d.detectRouteAnomalies(ctx)
		if err != nil {
			fmt.Printf("WARN: anomaly/detector: route check failed: %v\n", err)
		} else {
			anomalies = append(anomalies, routeAnomalies...)
		}
	}

	return anomalies, nil
}

// detectRouteAnomalies runs per-route and per-consumer checks using the configured RouteProvider.
// Returns an error only if ListRoutes fails; consumer errors are logged and skipped.
func (d *Detector) detectRouteAnomalies(ctx context.Context) ([]Anomaly, error) {
	routes, err := d.routes.ListRoutes(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing routes: %w", err)
	}

	consumers, err := d.routes.ListConsumers(ctx)
	if err != nil {
		// Consumer errors are non-fatal — skip consumer checks but continue with routes.
		fmt.Printf("WARN: anomaly/detector: listing consumers failed: %v\n", err)
		consumers = nil
	}

	var anomalies []Anomaly

	for _, route := range routes {
		checks := BuildRouteChecks(route.ID, route.Label)
		for i := range checks {
			if ctx.Err() != nil {
				return anomalies, nil
			}
			a, checkErr := d.checkMetric(ctx, &checks[i])
			if checkErr != nil {
				// Individual route check failure: skip, continue with others.
				continue
			}
			if a != nil {
				anomalies = append(anomalies, *a)
			}
		}
	}

	for _, consumer := range consumers {
		checks := BuildConsumerChecks(consumer.ID, consumer.Label)
		for i := range checks {
			if ctx.Err() != nil {
				return anomalies, nil
			}
			a, checkErr := d.checkMetric(ctx, &checks[i])
			if checkErr != nil {
				continue
			}
			if a != nil {
				anomalies = append(anomalies, *a)
			}
		}
	}

	return anomalies, nil
}

// checkMetric evaluates a single metric check and returns an anomaly if detected.
func (d *Detector) checkMetric(ctx context.Context, chk *metricCheck) (*Anomaly, error) {
	return d.checkMetricForOrg(ctx, chk, uuid.Nil)
}

// checkMetricForOrg evaluates a single metric check using stored baselines when
// orgID and nodeID are provided. Falls back to live QueryStats when no fresh baseline exists.
func (d *Detector) checkMetricForOrg(ctx context.Context, chk *metricCheck, orgID uuid.UUID) (*Anomaly, error) {
	current, err := d.prom.QueryInstant(ctx, chk.instantQL)
	if err != nil {
		return nil, err
	}

	var stats *MetricSnapshot

	// Attempt to use a stored baseline when BaselineStore is configured.
	if d.baselines != nil && orgID != uuid.Nil && chk.nodeID != "" {
		nodeID, parseErr := uuid.Parse(chk.nodeID)
		if parseErr == nil {
			bm := kindToBaselineMetric(chk.anomalyType)
			entityType := strings.ToLower(chk.nodeType)
			if entityType == "" {
				entityType = "route"
			}
			baseline, getErr := d.baselines.Get(ctx, orgID, entityType, nodeID, bm)
			if getErr == nil && !baseline.IsStale(d.now()) {
				stats = &MetricSnapshot{
					Current: current,
					Mean:    baseline.Mean,
					StdDev:  baseline.StdDev,
				}
			}
		}
	}

	// Fall back to live QueryStats if no fresh baseline was found.
	if stats == nil {
		var qErr error
		stats, qErr = d.prom.QueryStats(ctx, chk.statsQL, chk.window)
		if qErr != nil {
			return nil, qErr
		}
	}

	// No baseline data: skip to avoid false positives.
	if stats.StdDev == 0 {
		return nil, nil
	}

	// For throughput drops, sigma is negative (current < mean), so we use absolute value
	// but we only alert if current is BELOW mean.
	var sigma float64
	switch chk.anomalyType {
	case KindThroughputDrop:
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

// CheckRoute runs all metric checks for a specific route and returns any anomalies
// with NodeID=routeID, NodeType="Route". Uses stored baselines when available.
func (d *Detector) CheckRoute(ctx context.Context, orgID, routeID uuid.UUID) ([]Anomaly, error) {
	routeIDStr := routeID.String()
	checks := []metricCheck{
		{
			anomalyType: KindLatencySpike,
			instantQL:   fmt.Sprintf(`histogram_quantile(0.99, rate(flexgw_request_duration_seconds_bucket{route=%q}[5m]))`, routeIDStr),
			statsQL:     fmt.Sprintf(`histogram_quantile(0.99, rate(flexgw_request_duration_seconds_bucket{route=%q}[5m]))`, routeIDStr),
			window:      24 * time.Hour,
			nodeID:      routeIDStr,
			nodeType:    "Route",
			nodeLabel:   routeIDStr,
		},
		{
			anomalyType: KindErrorRateJump,
			instantQL:   fmt.Sprintf(`rate(flexgw_request_errors_total{route=%q}[5m]) / rate(flexgw_requests_total{route=%q}[5m])`, routeIDStr, routeIDStr),
			statsQL:     fmt.Sprintf(`rate(flexgw_request_errors_total{route=%q}[5m]) / rate(flexgw_requests_total{route=%q}[5m])`, routeIDStr, routeIDStr),
			window:      24 * time.Hour,
			nodeID:      routeIDStr,
			nodeType:    "Route",
			nodeLabel:   routeIDStr,
		},
		{
			anomalyType: KindThroughputDrop,
			instantQL:   fmt.Sprintf(`rate(flexgw_requests_total{route=%q}[5m])`, routeIDStr),
			statsQL:     fmt.Sprintf(`rate(flexgw_requests_total{route=%q}[5m])`, routeIDStr),
			window:      1 * time.Hour,
			nodeID:      routeIDStr,
			nodeType:    "Route",
			nodeLabel:   routeIDStr,
		},
		{
			anomalyType: KindCostSpike,
			instantQL:   fmt.Sprintf(`rate(flexgw_llm_request_cost_dollars{route=%q}[1m])`, routeIDStr),
			statsQL:     fmt.Sprintf(`rate(flexgw_llm_request_cost_dollars{route=%q}[1m])`, routeIDStr),
			window:      1 * time.Hour,
			nodeID:      routeIDStr,
			nodeType:    "Route",
			nodeLabel:   routeIDStr,
		},
	}

	var anomalies []Anomaly
	for i := range checks {
		a, err := d.checkMetricForOrg(ctx, &checks[i], orgID)
		if err != nil {
			continue
		}
		if a != nil {
			anomalies = append(anomalies, *a)
		}
	}
	return anomalies, nil
}

// kindToBaselineMetric maps an anomaly Kind to the corresponding BaselineMetric.
func kindToBaselineMetric(k Kind) BaselineMetric {
	switch k {
	case KindLatencySpike:
		return MetricP99LatencyMs
	case KindErrorRateJump:
		return MetricErrorRate
	case KindThroughputDrop:
		return MetricRPS
	case KindCostSpike:
		return MetricP99LatencyMs // cost uses latency proxy
	default:
		return MetricP99LatencyMs
	}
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
