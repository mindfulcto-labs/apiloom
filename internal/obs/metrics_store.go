// Package obs provides the observability backend for metrics, traces, alerts, and dashboards.
package obs

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// GroupBy defines the dimension to group metrics by.
type GroupBy string

const (
	GroupByRoute      GroupBy = "route"
	GroupByConsumer   GroupBy = "consumer"
	GroupByMethod     GroupBy = "method"
	GroupByStatusCode GroupBy = "status_code"
)

// MetricPoint is a single data point in a time-series.
type MetricPoint struct {
	Timestamp time.Time `json:"timestamp"`
	Requests  int64     `json:"requests"`
	Errors    int64     `json:"errors"`
	P50Ms     float64   `json:"p50_ms"`
	P95Ms     float64   `json:"p95_ms"`
	P99Ms     float64   `json:"p99_ms"`
	RPS       float64   `json:"rps"`
}

// MetricSeries is a labeled set of time-series data points.
type MetricSeries struct {
	Label  string        `json:"label"` // route name, consumer name, method, or status code string
	Points []MetricPoint `json:"points"`
}

// SummaryMetrics is an aggregate metric snapshot for a time window.
type SummaryMetrics struct {
	RPS       float64 `json:"rps"`
	ErrorRate float64 `json:"error_rate"` // 0.0-1.0
	P50Ms     float64 `json:"p50_ms"`
	P95Ms     float64 `json:"p95_ms"`
	P99Ms     float64 `json:"p99_ms"`
	TotalReqs int64   `json:"total_reqs"`
}

// TimeSeriesQuery describes a time-series metrics query.
type TimeSeriesQuery struct {
	OrgID   uuid.UUID
	GroupBy GroupBy
	Window  string // "5m", "1h", "24h", "7d"
	RouteID *uuid.UUID
}

// MetricBucket is a pre-aggregated 1-minute metrics bucket for ingestion.
type MetricBucket struct {
	OrgID       uuid.UUID
	BucketTime  time.Time
	RouteID     *uuid.UUID
	ConsumerID  *uuid.UUID
	Method      string
	StatusCode  int
	ReqCount    int64
	ErrorCount  int64
	P50Ms       float64
	P95Ms       float64
	P99Ms       float64
	TotalLatMs  float64
}

// MetricsStore abstracts the persistent store for aggregated metrics.
type MetricsStore interface {
	QueryTimeSeries(ctx context.Context, q TimeSeriesQuery) ([]MetricSeries, error)
	QuerySummary(ctx context.Context, orgID uuid.UUID, window string) (*SummaryMetrics, error)
	IngestBucket(ctx context.Context, bucket MetricBucket) error
}

// parseWindow converts a window string to a time.Duration.
func parseWindow(s string) (time.Duration, error) {
	switch s {
	case "5m":
		return 5 * time.Minute, nil
	case "1h":
		return time.Hour, nil
	case "24h":
		return 24 * time.Hour, nil
	case "7d":
		return 7 * 24 * time.Hour, nil
	default:
		return 0, fmt.Errorf("unsupported window %q: use 5m, 1h, 24h, or 7d", s)
	}
}

// postgresMetricsStore implements MetricsStore backed by PostgreSQL.
type postgresMetricsStore struct {
	pool *pgxpool.Pool
}

// NewPostgresMetricsStore returns a MetricsStore backed by the given pool.
func NewPostgresMetricsStore(pool *pgxpool.Pool) MetricsStore {
	return &postgresMetricsStore{pool: pool}
}

// QueryTimeSeries returns time-series data grouped by the requested dimension.
func (s *postgresMetricsStore) QueryTimeSeries(ctx context.Context, q TimeSeriesQuery) ([]MetricSeries, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	dur, err := parseWindow(q.Window)
	if err != nil {
		return nil, err
	}
	since := time.Now().Add(-dur)

	var groupCol string
	switch q.GroupBy {
	case GroupByRoute:
		groupCol = "COALESCE(r.name, m.route_id::text, 'unknown')"
	case GroupByConsumer:
		groupCol = "COALESCE(c.name, m.consumer_id::text, 'unknown')"
	case GroupByMethod:
		groupCol = "COALESCE(m.method, 'unknown')"
	case GroupByStatusCode:
		groupCol = "COALESCE(m.status_code::text, 'unknown')"
	default:
		return nil, fmt.Errorf("unsupported group_by %q", q.GroupBy)
	}

	query := fmt.Sprintf(`
		SELECT
			%s AS label,
			date_trunc('minute', m.bucket_time) AS bucket,
			SUM(m.request_count) AS requests,
			SUM(m.error_count) AS errors,
			AVG(m.latency_p50_ms) AS p50_ms,
			AVG(m.latency_p95_ms) AS p95_ms,
			AVG(m.latency_p99_ms) AS p99_ms
		FROM obs_metrics_agg m
		LEFT JOIN routes r ON r.id = m.route_id
		LEFT JOIN consumers c ON c.id = m.consumer_id
		WHERE m.org_id = $1
		  AND m.bucket_time >= $2
		GROUP BY label, bucket
		ORDER BY label, bucket
	`, groupCol)

	rows, err := s.pool.Query(ctx, query, q.OrgID, since)
	if err != nil {
		return nil, fmt.Errorf("querying time series: %w", err)
	}
	defer rows.Close()

	type rowData struct {
		Label    string
		Bucket   time.Time
		Requests int64
		Errors   int64
		P50      *float64
		P95      *float64
		P99      *float64
	}

	seriesMap := make(map[string]*MetricSeries)
	var order []string

	for rows.Next() {
		var rd rowData
		if err := rows.Scan(&rd.Label, &rd.Bucket, &rd.Requests, &rd.Errors, &rd.P50, &rd.P95, &rd.P99); err != nil {
			return nil, fmt.Errorf("scanning row: %w", err)
		}

		series, ok := seriesMap[rd.Label]
		if !ok {
			series = &MetricSeries{Label: rd.Label}
			seriesMap[rd.Label] = series
			order = append(order, rd.Label)
		}

		windowSecs := dur.Seconds()
		rps := 0.0
		if windowSecs > 0 {
			rps = float64(rd.Requests) / 60.0 // per-minute bucket
		}

		pt := MetricPoint{
			Timestamp: rd.Bucket,
			Requests:  rd.Requests,
			Errors:    rd.Errors,
			RPS:       rps,
		}
		if rd.P50 != nil {
			pt.P50Ms = *rd.P50
		}
		if rd.P95 != nil {
			pt.P95Ms = *rd.P95
		}
		if rd.P99 != nil {
			pt.P99Ms = *rd.P99
		}
		series.Points = append(series.Points, pt)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating rows: %w", err)
	}

	result := make([]MetricSeries, 0, len(order))
	for _, label := range order {
		result = append(result, *seriesMap[label])
	}
	return result, nil
}

// QuerySummary returns aggregate metrics for the given org and time window.
func (s *postgresMetricsStore) QuerySummary(ctx context.Context, orgID uuid.UUID, window string) (*SummaryMetrics, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	dur, err := parseWindow(window)
	if err != nil {
		return nil, err
	}
	since := time.Now().Add(-dur)

	var totalReqs, totalErrors int64
	var p50, p95, p99 *float64

	err = s.pool.QueryRow(ctx, `
		SELECT
			COALESCE(SUM(request_count), 0),
			COALESCE(SUM(error_count), 0),
			AVG(latency_p50_ms),
			AVG(latency_p95_ms),
			AVG(latency_p99_ms)
		FROM obs_metrics_agg
		WHERE org_id = $1 AND bucket_time >= $2
	`, orgID, since).Scan(&totalReqs, &totalErrors, &p50, &p95, &p99)
	if err != nil {
		return nil, fmt.Errorf("querying summary: %w", err)
	}

	windowSecs := dur.Seconds()
	rps := 0.0
	if windowSecs > 0 && totalReqs > 0 {
		rps = float64(totalReqs) / windowSecs
	}

	errorRate := 0.0
	if totalReqs > 0 {
		errorRate = float64(totalErrors) / float64(totalReqs)
	}

	sm := &SummaryMetrics{
		RPS:       rps,
		ErrorRate: errorRate,
		TotalReqs: totalReqs,
	}
	if p50 != nil {
		sm.P50Ms = *p50
	}
	if p95 != nil {
		sm.P95Ms = *p95
	}
	if p99 != nil {
		sm.P99Ms = *p99
	}
	return sm, nil
}

// IngestBucket inserts a pre-aggregated metrics bucket.
func (s *postgresMetricsStore) IngestBucket(ctx context.Context, bucket MetricBucket) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := s.pool.Exec(ctx, `
		INSERT INTO obs_metrics_agg
			(org_id, bucket_time, route_id, consumer_id, method, status_code,
			 request_count, error_count, latency_p50_ms, latency_p95_ms, latency_p99_ms, total_latency_ms)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`,
		bucket.OrgID, bucket.BucketTime, bucket.RouteID, bucket.ConsumerID,
		bucket.Method, bucket.StatusCode,
		bucket.ReqCount, bucket.ErrorCount,
		bucket.P50Ms, bucket.P95Ms, bucket.P99Ms, bucket.TotalLatMs,
	)
	if err != nil {
		return fmt.Errorf("ingesting bucket: %w", err)
	}
	return nil
}
