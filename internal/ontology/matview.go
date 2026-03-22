package ontology

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const defaultMatViewInterval = 30 * time.Second

// matViewNames lists the 10 materialized views refreshed by the ticker.
// Order matters for dependency: refresh node_degrees before high_confidence_edges.
var matViewNames = []string{
	"ont_mv_route_backends",
	"ont_mv_consumer_routes",
	"ont_mv_team_ownership",
	"ont_mv_agent_tools",
	"ont_mv_policy_targets",
	"ont_mv_budget_agents",
	"ont_mv_node_degrees",
	"ont_mv_high_confidence_edges",
	"ont_mv_org_node_counts",
	"ont_mv_direct_dependencies",
}

// MatViewRefresher refreshes ontology materialized views on a configurable ticker.
// It runs as a long-lived goroutine managed by errgroup (caller's responsibility).
type MatViewRefresher struct {
	pool     *pgxpool.Pool
	interval time.Duration
	logger   *slog.Logger
}

// MatViewOption configures optional MatViewRefresher behavior.
type MatViewOption func(*MatViewRefresher)

// WithMatViewInterval sets the refresh interval (default 30s).
func WithMatViewInterval(d time.Duration) MatViewOption {
	return func(r *MatViewRefresher) {
		r.interval = d
	}
}

// WithMatViewLogger sets the logger.
func WithMatViewLogger(l *slog.Logger) MatViewOption {
	return func(r *MatViewRefresher) {
		r.logger = l
	}
}

// NewMatViewRefresher creates a MatViewRefresher with the given pool.
// pool may be nil — refreshAll() is a no-op when pool is nil.
func NewMatViewRefresher(pool *pgxpool.Pool, opts ...MatViewOption) *MatViewRefresher {
	r := &MatViewRefresher{
		pool:     pool,
		interval: defaultMatViewInterval,
		logger:   slog.Default(),
	}
	for _, opt := range opts {
		opt(r)
	}
	return r
}

// Run starts the refresh ticker loop. Blocks until ctx is cancelled, returning nil.
// Designed to run under errgroup.Group.
func (r *MatViewRefresher) Run(ctx context.Context) error {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()

	r.logger.Info("materialized view refresher started", "interval", r.interval, "views", len(matViewNames))

	for {
		select {
		case <-ctx.Done():
			r.logger.Info("materialized view refresher stopping")
			return nil
		case <-ticker.C:
			if err := r.refreshAll(ctx); err != nil {
				if ctx.Err() != nil {
					return nil
				}
				r.logger.Error("refreshing materialized views failed", "error", err)
				// Non-fatal: log and continue — stale views are better than no views.
			}
		}
	}
}

// refreshAll refreshes all materialized views using REFRESH MATERIALIZED VIEW CONCURRENTLY.
// CONCURRENTLY allows reads to continue without locking during refresh.
// Returns the first error encountered, but attempts all views regardless.
func (r *MatViewRefresher) refreshAll(ctx context.Context) error {
	if r.pool == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, 25*time.Second) // must complete within one interval
	defer cancel()

	var firstErr error
	for _, name := range matViewNames {
		sql := fmt.Sprintf("REFRESH MATERIALIZED VIEW CONCURRENTLY %s", name) //nolint:gosec // view names are internal constants, not user input
		if _, err := r.pool.Exec(ctx, sql); err != nil {
			r.logger.Error("refresh failed for view", "view", name, "error", err)
			if firstErr == nil {
				firstErr = fmt.Errorf("refreshing %s: %w", name, err)
			}
			// Continue refreshing remaining views.
		}
	}

	if firstErr == nil {
		r.logger.Debug("materialized views refreshed", "count", len(matViewNames))
	}
	return firstErr
}

// ViewNames returns the list of materialized view names managed by this refresher.
// Exported for testing and introspection.
func ViewNames() []string {
	result := make([]string, len(matViewNames))
	copy(result, matViewNames)
	return result
}
