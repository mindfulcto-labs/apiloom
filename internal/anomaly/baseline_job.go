package anomaly

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
)

// RouteQuerier provides organization and entity ID lists for baseline computation.
// Defined in consumer package per interfaces-in-consumer rule.
type RouteQuerier interface {
	// ListOrgIDs returns all organization IDs that should have baselines computed.
	ListOrgIDs(ctx context.Context) ([]uuid.UUID, error)

	// ListRouteIDs returns all route IDs for the given organization.
	ListRouteIDs(ctx context.Context, orgID uuid.UUID) ([]uuid.UUID, error)

	// ListConsumerIDs returns all consumer IDs for the given organization.
	ListConsumerIDs(ctx context.Context, orgID uuid.UUID) ([]uuid.UUID, error)
}

// BaselinePromQuerier fetches percentile statistics from the metrics backend.
// Defined in consumer package per interfaces-in-consumer rule.
type BaselinePromQuerier interface {
	// QueryPercentiles returns p50, p95, p99, mean, stddev, and sample count for a metric.
	// labels are applied as label matchers in the query.
	QueryPercentiles(ctx context.Context, metricName string, labels map[string]string, window time.Duration) (p50, p95, p99, mean, stddev float64, count int, err error)
}

// BaselineJobConfig holds tuneable parameters for the baseline computation job.
type BaselineJobConfig struct {
	// Interval is how often the job wakes up to recompute baselines.
	Interval time.Duration

	// WindowHours is the rolling window for historical data (default 24).
	WindowHours int

	// PromQueryTimeout is the per-entity timeout for PromQL queries.
	PromQueryTimeout time.Duration
}

// DefaultBaselineJobConfig returns a config with reasonable production defaults.
func DefaultBaselineJobConfig() BaselineJobConfig {
	return BaselineJobConfig{
		Interval:         30 * time.Minute,
		WindowHours:      24,
		PromQueryTimeout: 10 * time.Second,
	}
}

// BaselineJob runs in the background, periodically recomputing metric baselines
// for every route and consumer across all organizations.
type BaselineJob struct {
	store  BaselineStore
	routes RouteQuerier
	prom   BaselinePromQuerier
	cfg    BaselineJobConfig
}

// NewBaselineJob creates a BaselineJob with the given dependencies.
func NewBaselineJob(store BaselineStore, routes RouteQuerier, prom BaselinePromQuerier, cfg BaselineJobConfig) *BaselineJob {
	return &BaselineJob{
		store:  store,
		routes: routes,
		prom:   prom,
		cfg:    cfg,
	}
}

// Run starts the background baseline recomputation loop. It blocks until the
// context is cancelled. Uses errgroup per project concurrency rules.
func (j *BaselineJob) Run(ctx context.Context) error {
	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		ticker := time.NewTicker(j.cfg.Interval)
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-ticker.C:
				j.recompute(ctx)
			}
		}
	})

	return g.Wait()
}

// recompute runs one full recomputation cycle across all organizations.
// Errors from individual orgs are logged but do not abort other orgs.
func (j *BaselineJob) recompute(ctx context.Context) {
	orgIDs, err := j.routes.ListOrgIDs(ctx)
	if err != nil {
		slog.Error("baseline_job: listing org IDs", "error", err)
		return
	}

	// Process orgs in parallel but bound by errgroup.
	g, ctx := errgroup.WithContext(ctx)
	for _, orgID := range orgIDs {
		orgID := orgID // capture loop variable
		g.Go(func() error {
			if err := j.recomputeOrg(ctx, orgID); err != nil {
				slog.Error("baseline_job: recomputing org", "org_id", orgID, "error", err)
			}
			return nil // never propagate — one org failure should not stop others
		})
	}
	_ = g.Wait()
}

// recomputeOrg computes baselines for all routes and consumers in one organization.
func (j *BaselineJob) recomputeOrg(ctx context.Context, orgID uuid.UUID) error {
	window := time.Duration(j.cfg.WindowHours) * time.Hour

	// Routes.
	routeIDs, err := j.routes.ListRouteIDs(ctx, orgID)
	if err != nil {
		return err
	}
	for _, routeID := range routeIDs {
		j.computeEntityBaselines(ctx, orgID, "route", routeID, window)
	}

	// Consumers.
	consumerIDs, err := j.routes.ListConsumerIDs(ctx, orgID)
	if err != nil {
		return err
	}
	for _, consumerID := range consumerIDs {
		j.computeEntityBaselines(ctx, orgID, "consumer", consumerID, window)
	}

	return nil
}

// computeEntityBaselines computes and upserts baselines for all 5 metrics
// for a single entity (route or consumer). Per-metric errors are logged and skipped.
func (j *BaselineJob) computeEntityBaselines(ctx context.Context, orgID uuid.UUID, entityType string, entityID uuid.UUID, window time.Duration) {
	labels := map[string]string{entityType: entityID.String()}

	for _, metric := range AllBaselineMetrics() {
		metricName := metricToPromName(metric)

		queryCtx, cancel := context.WithTimeout(ctx, j.cfg.PromQueryTimeout)
		p50, p95, p99, mean, stddev, count, err := j.prom.QueryPercentiles(queryCtx, metricName, labels, window)
		cancel()

		if err != nil {
			slog.Warn("baseline_job: querying percentiles",
				"entity_type", entityType,
				"entity_id", entityID,
				"metric", metric,
				"error", err,
			)
			continue
		}

		b := Baseline{
			OrgID:       orgID,
			EntityType:  entityType,
			EntityID:    entityID,
			Metric:      metric,
			P50:         &p50,
			P95:         &p95,
			P99:         &p99,
			Mean:        mean,
			StdDev:      stddev,
			SampleCount: count,
			WindowHours: j.cfg.WindowHours,
			ComputedAt:  time.Now().UTC(),
		}

		upsertCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		if upsertErr := j.store.Upsert(upsertCtx, b); upsertErr != nil {
			slog.Error("baseline_job: upserting baseline",
				"entity_type", entityType,
				"entity_id", entityID,
				"metric", metric,
				"error", upsertErr,
			)
		}
		cancel()
	}
}

// metricToPromName maps a BaselineMetric to its Prometheus metric name.
func metricToPromName(m BaselineMetric) string {
	switch m {
	case MetricP50LatencyMs, MetricP95LatencyMs, MetricP99LatencyMs:
		return "flexgw_request_duration_seconds"
	case MetricErrorRate:
		return "flexgw_request_errors_total"
	case MetricRPS:
		return "flexgw_requests_total"
	default:
		return string(m)
	}
}
