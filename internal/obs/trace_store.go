package obs

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Span represents a single OTel span stored in Postgres.
type Span struct {
	SpanID     string            `json:"span_id"`
	TraceID    string            `json:"trace_id"`
	ParentID   string            `json:"parent_id"` // empty string = root
	Name       string            `json:"name"`
	Kind       string            `json:"kind"`
	Status     string            `json:"status"`
	StartTime  time.Time         `json:"start_time"`
	DurationMs float64           `json:"duration_ms"`
	Attributes map[string]any    `json:"attributes"`
	Events     []SpanEvent       `json:"events"`
	Children   []*Span           `json:"children,omitempty"` // populated by GetTrace
}

// SpanEvent is a time-stamped event within a span.
type SpanEvent struct {
	Name       string         `json:"name"`
	Timestamp  time.Time      `json:"timestamp"`
	Attributes map[string]any `json:"attributes"`
}

// Trace is a complete distributed trace with all its spans.
type Trace struct {
	TraceID    string         `json:"trace_id"`
	RootSpanID string         `json:"root_span_id"`
	RootName   string         `json:"root_name"`
	Status     string         `json:"status"`
	DurationMs float64        `json:"duration_ms"`
	StartTime  time.Time      `json:"start_time"`
	Spans      []*Span        `json:"spans"` // flat list with Children populated
	Attributes map[string]any `json:"attributes"`
}

// RequestLogSummary holds the key fields from request_logs for correlation.
type RequestLogSummary struct {
	ID           string    `json:"id"`
	Timestamp    time.Time `json:"timestamp"`
	Method       string    `json:"method"`
	Path         string    `json:"path"`
	Status       int       `json:"status"`
	LatencyMs    float64   `json:"latency_ms"`
	RouteName    string    `json:"route_name"`
	ConsumerName string    `json:"consumer_name"`
	Error        string    `json:"error,omitempty"`
}

// RequestContext is the correlated view of a single request's trace + logs + metrics.
type RequestContext struct {
	RequestID string             `json:"request_id"`
	Trace     *Trace             `json:"trace,omitempty"`
	LogEntry  *RequestLogSummary `json:"log_entry,omitempty"`
	Metrics   *SummaryMetrics    `json:"metrics,omitempty"`
}

// TraceFilter defines criteria for listing traces.
type TraceFilter struct {
	OrgID      uuid.UUID
	Status     string // "ok"|"error"|"" (all)
	RouteID    *uuid.UUID
	ConsumerID *uuid.UUID
	StartAfter time.Time
	Cursor     string
	Limit      int
}

// TraceStore abstracts the persistent store for OTel traces and spans.
type TraceStore interface {
	IngestSpan(ctx context.Context, span Span) error
	GetTrace(ctx context.Context, traceID string) (*Trace, error)
	ListTraces(ctx context.Context, f TraceFilter) ([]Trace, string, error) // traces, next_cursor, error
	GetRequestContext(ctx context.Context, requestID string) (*RequestContext, error)
}

// postgresTraceStore implements TraceStore backed by PostgreSQL.
type postgresTraceStore struct {
	pool *pgxpool.Pool
}

// NewPostgresTraceStore returns a TraceStore backed by the given pool.
func NewPostgresTraceStore(pool *pgxpool.Pool) TraceStore {
	return &postgresTraceStore{pool: pool}
}

// IngestSpan writes a span to obs_spans and upserts the trace summary in obs_traces.
func (s *postgresTraceStore) IngestSpan(ctx context.Context, span Span) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	attrsJSON, err := json.Marshal(span.Attributes)
	if err != nil {
		return fmt.Errorf("marshaling span attributes: %w", err)
	}

	eventsJSON, err := json.Marshal(span.Events)
	if err != nil {
		return fmt.Errorf("marshaling span events: %w", err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// Upsert trace summary (root span creates/updates the trace record)
	if span.ParentID == "" {
		endTime := span.StartTime.Add(time.Duration(span.DurationMs * float64(time.Millisecond)))
		_, err = tx.Exec(ctx, `
			INSERT INTO obs_traces (trace_id, root_span_id, root_name, status, duration_ms, start_time, end_time, attributes)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			ON CONFLICT (trace_id) DO UPDATE
			SET root_span_id = EXCLUDED.root_span_id,
			    root_name = EXCLUDED.root_name,
			    status = EXCLUDED.status,
			    duration_ms = EXCLUDED.duration_ms,
			    start_time = EXCLUDED.start_time,
			    end_time = EXCLUDED.end_time
		`, span.TraceID, span.SpanID, span.Name, span.Status, span.DurationMs,
			span.StartTime, endTime, attrsJSON)
		if err != nil {
			return fmt.Errorf("upserting trace: %w", err)
		}
	} else {
		// Ensure trace exists (child span may arrive before root)
		endTime := span.StartTime.Add(time.Duration(span.DurationMs * float64(time.Millisecond)))
		_, err = tx.Exec(ctx, `
			INSERT INTO obs_traces (trace_id, root_span_id, root_name, status, duration_ms, start_time, end_time)
			VALUES ($1, $1, 'unknown', 'ok', $2, $3, $4)
			ON CONFLICT (trace_id) DO NOTHING
		`, span.TraceID, span.DurationMs, span.StartTime, endTime)
		if err != nil {
			return fmt.Errorf("ensuring trace exists: %w", err)
		}
	}

	// Insert the span
	_, err = tx.Exec(ctx, `
		INSERT INTO obs_spans (span_id, trace_id, parent_id, name, kind, status, start_time, duration_ms, attributes, events)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (span_id, trace_id) DO NOTHING
	`, span.SpanID, span.TraceID, nullableString(span.ParentID), span.Name, span.Kind,
		span.Status, span.StartTime, span.DurationMs, attrsJSON, eventsJSON)
	if err != nil {
		return fmt.Errorf("inserting span: %w", err)
	}

	return tx.Commit(ctx)
}

// GetTrace fetches all spans for a trace and reconstructs the tree.
func (s *postgresTraceStore) GetTrace(ctx context.Context, traceID string) (*Trace, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Fetch trace summary
	var trace Trace
	var attrsJSON []byte
	err := s.pool.QueryRow(ctx, `
		SELECT trace_id, root_span_id, root_name, status, duration_ms, start_time, attributes
		FROM obs_traces WHERE trace_id = $1
	`, traceID).Scan(&trace.TraceID, &trace.RootSpanID, &trace.RootName, &trace.Status,
		&trace.DurationMs, &trace.StartTime, &attrsJSON)
	if err != nil {
		if isNoRows(err) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("fetching trace: %w", err)
	}
	if err := json.Unmarshal(attrsJSON, &trace.Attributes); err != nil {
		trace.Attributes = map[string]any{}
	}

	// Fetch all spans
	rows, err := s.pool.Query(ctx, `
		SELECT span_id, trace_id, COALESCE(parent_id, ''), name, kind, status,
		       start_time, duration_ms, attributes, events
		FROM obs_spans WHERE trace_id = $1
		ORDER BY start_time
	`, traceID)
	if err != nil {
		return nil, fmt.Errorf("fetching spans: %w", err)
	}
	defer rows.Close()

	spanMap := make(map[string]*Span)
	var spans []*Span

	for rows.Next() {
		var sp Span
		var attrJSON, evJSON []byte
		if err := rows.Scan(&sp.SpanID, &sp.TraceID, &sp.ParentID, &sp.Name, &sp.Kind, &sp.Status,
			&sp.StartTime, &sp.DurationMs, &attrJSON, &evJSON); err != nil {
			return nil, fmt.Errorf("scanning span: %w", err)
		}
		if err := json.Unmarshal(attrJSON, &sp.Attributes); err != nil {
			sp.Attributes = map[string]any{}
		}
		if err := json.Unmarshal(evJSON, &sp.Events); err != nil {
			sp.Events = []SpanEvent{}
		}
		spanMap[sp.SpanID] = &sp
		spans = append(spans, &sp)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating spans: %w", err)
	}

	// Reconstruct tree: wire Children pointers
	for _, sp := range spans {
		if sp.ParentID != "" {
			if parent, ok := spanMap[sp.ParentID]; ok {
				parent.Children = append(parent.Children, sp)
			}
		}
	}

	trace.Spans = spans
	return &trace, nil
}

// ListTraces returns a paginated list of traces matching the filter.
func (s *postgresTraceStore) ListTraces(ctx context.Context, f TraceFilter) ([]Trace, string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	limit := f.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}

	args := []any{limit + 1} // fetch one extra to detect has_more
	cond := "WHERE 1=1"

	if f.OrgID != uuid.Nil {
		args = append(args, f.OrgID)
		cond += fmt.Sprintf(" AND org_id = $%d", len(args))
	}
	if f.Status != "" {
		args = append(args, f.Status)
		cond += fmt.Sprintf(" AND status = $%d", len(args))
	}
	if !f.StartAfter.IsZero() {
		args = append(args, f.StartAfter)
		cond += fmt.Sprintf(" AND start_time < $%d", len(args))
	}

	query := fmt.Sprintf(`
		SELECT trace_id, root_span_id, root_name, status, duration_ms, start_time, attributes
		FROM obs_traces %s
		ORDER BY start_time DESC
		LIMIT $1
	`, cond)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, "", fmt.Errorf("listing traces: %w", err)
	}
	defer rows.Close()

	var traces []Trace
	for rows.Next() {
		var t Trace
		var attrsJSON []byte
		if err := rows.Scan(&t.TraceID, &t.RootSpanID, &t.RootName, &t.Status, &t.DurationMs, &t.StartTime, &attrsJSON); err != nil {
			return nil, "", fmt.Errorf("scanning trace: %w", err)
		}
		if err := json.Unmarshal(attrsJSON, &t.Attributes); err != nil {
			t.Attributes = map[string]any{}
		}
		traces = append(traces, t)
	}
	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("iterating traces: %w", err)
	}

	var nextCursor string
	if len(traces) > limit {
		traces = traces[:limit]
		nextCursor = traces[limit-1].StartTime.Format(time.RFC3339Nano)
	}

	return traces, nextCursor, nil
}

// GetRequestContext returns the correlated trace, log, and metrics for a single request.
func (s *postgresTraceStore) GetRequestContext(ctx context.Context, requestID string) (*RequestContext, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rctx := &RequestContext{RequestID: requestID}

	// Try to find the log entry
	var logEntry RequestLogSummary
	var routeName, consumerName *string
	var errMsg *string
	err := s.pool.QueryRow(ctx, `
		SELECT id::text, timestamp, method, path, status_code, latency_ms,
		       COALESCE(r.name, ''), COALESCE(c.name, ''), ''
		FROM request_logs rl
		LEFT JOIN routes r ON r.id = rl.route_id
		LEFT JOIN consumers c ON c.id = rl.consumer_id
		WHERE rl.request_id = $1
		LIMIT 1
	`, requestID).Scan(
		&logEntry.ID, &logEntry.Timestamp, &logEntry.Method, &logEntry.Path,
		&logEntry.Status, &logEntry.LatencyMs, &routeName, &consumerName, &errMsg)
	if err != nil && !isNoRows(err) {
		return nil, fmt.Errorf("fetching request log: %w", err)
	}
	if err == nil {
		if routeName != nil {
			logEntry.RouteName = *routeName
		}
		if consumerName != nil {
			logEntry.ConsumerName = *consumerName
		}
		if errMsg != nil {
			logEntry.Error = *errMsg
		}
		rctx.LogEntry = &logEntry
	}

	// Try to find the associated trace
	var traceID string
	err = s.pool.QueryRow(ctx, `
		SELECT trace_id FROM obs_traces WHERE request_id = $1 LIMIT 1
	`, requestID).Scan(&traceID)
	if err == nil {
		trace, err := s.GetTrace(ctx, traceID)
		if err == nil {
			rctx.Trace = trace
		}
	}

	if rctx.LogEntry == nil && rctx.Trace == nil {
		return nil, domain.ErrNotFound
	}

	return rctx, nil
}

// nullableString converts an empty string to nil for nullable DB columns.
func nullableString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// isNoRows returns true if the error indicates no rows were found.
func isNoRows(err error) bool {
	return err != nil && err.Error() == "no rows in result set"
}
