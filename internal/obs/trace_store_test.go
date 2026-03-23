package obs_test

import (
	"context"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/obs"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockTraceStore implements TraceStore for unit testing.
type mockTraceStore struct {
	traces  map[string]*obs.Trace
	ctx     map[string]*obs.RequestContext
	err     error
	ingested []obs.Span
}

func newMockTraceStore() *mockTraceStore {
	return &mockTraceStore{
		traces: make(map[string]*obs.Trace),
		ctx:    make(map[string]*obs.RequestContext),
	}
}

func (m *mockTraceStore) IngestSpan(_ context.Context, span obs.Span) error {
	m.ingested = append(m.ingested, span)
	return m.err
}

func (m *mockTraceStore) GetTrace(_ context.Context, traceID string) (*obs.Trace, error) {
	if m.err != nil {
		return nil, m.err
	}
	t, ok := m.traces[traceID]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return t, nil
}

func (m *mockTraceStore) ListTraces(_ context.Context, f obs.TraceFilter) ([]obs.Trace, string, error) {
	if m.err != nil {
		return nil, "", m.err
	}
	var result []obs.Trace
	for _, t := range m.traces {
		if f.Status != "" && t.Status != f.Status {
			continue
		}
		result = append(result, *t)
	}
	return result, "", nil
}

func (m *mockTraceStore) GetRequestContext(_ context.Context, requestID string) (*obs.RequestContext, error) {
	if m.err != nil {
		return nil, m.err
	}
	rc, ok := m.ctx[requestID]
	if !ok {
		return nil, domain.ErrNotFound
	}
	return rc, nil
}

// buildTestTrace builds a Trace with parent-child spans for testing.
func buildTestTrace() *obs.Trace {
	now := time.Now()
	root := &obs.Span{
		SpanID:     "root-span",
		TraceID:    "trace-001",
		ParentID:   "",
		Name:       "POST /api/products",
		Kind:       "server",
		Status:     "ok",
		StartTime:  now,
		DurationMs: 150,
		Attributes: map[string]any{"http.method": "POST"},
		Events:     []obs.SpanEvent{},
	}
	child1 := &obs.Span{
		SpanID:     "child-1",
		TraceID:    "trace-001",
		ParentID:   "root-span",
		Name:       "SELECT * FROM products",
		Kind:       "client",
		Status:     "ok",
		StartTime:  now.Add(10 * time.Millisecond),
		DurationMs: 30,
		Attributes: map[string]any{"db.system": "postgresql"},
		Events:     []obs.SpanEvent{},
	}
	child1.Children = nil
	root.Children = []*obs.Span{child1}

	return &obs.Trace{
		TraceID:    "trace-001",
		RootSpanID: "root-span",
		RootName:   "POST /api/products",
		Status:     "ok",
		DurationMs: 150,
		StartTime:  now,
		Spans:      []*obs.Span{root, child1},
		Attributes: map[string]any{},
	}
}

func TestMockTraceStore_GetTrace_Found(t *testing.T) {
	t.Parallel()
	store := newMockTraceStore()
	trace := buildTestTrace()
	store.traces["trace-001"] = trace

	result, err := store.GetTrace(context.Background(), "trace-001")
	require.NoError(t, err)
	assert.Equal(t, "trace-001", result.TraceID)
	assert.Equal(t, "POST /api/products", result.RootName)
}

func TestMockTraceStore_GetTrace_NotFound(t *testing.T) {
	t.Parallel()
	store := newMockTraceStore()

	_, err := store.GetTrace(context.Background(), "nonexistent")
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestMockTraceStore_GetTrace_ChildrenPopulated(t *testing.T) {
	t.Parallel()
	store := newMockTraceStore()
	trace := buildTestTrace()
	store.traces[trace.TraceID] = trace

	result, err := store.GetTrace(context.Background(), trace.TraceID)
	require.NoError(t, err)

	// Root span should have one child
	var root *obs.Span
	for _, sp := range result.Spans {
		if sp.ParentID == "" {
			root = sp
			break
		}
	}
	require.NotNil(t, root, "root span not found")
	assert.Len(t, root.Children, 1, "root span should have 1 child")
}

func TestMockTraceStore_ListTraces_EmptyDB(t *testing.T) {
	t.Parallel()
	store := newMockTraceStore()

	traces, cursor, err := store.ListTraces(context.Background(), obs.TraceFilter{OrgID: uuid.New()})
	require.NoError(t, err)
	assert.Empty(t, traces)
	assert.Empty(t, cursor)
}

func TestMockTraceStore_ListTraces_StatusFilter(t *testing.T) {
	t.Parallel()
	store := newMockTraceStore()

	store.traces["t1"] = &obs.Trace{TraceID: "t1", Status: "ok"}
	store.traces["t2"] = &obs.Trace{TraceID: "t2", Status: "error"}

	// Filter for errors only
	traces, _, err := store.ListTraces(context.Background(), obs.TraceFilter{Status: "error"})
	require.NoError(t, err)
	require.Len(t, traces, 1)
	assert.Equal(t, "error", traces[0].Status)
}

func TestMockTraceStore_GetRequestContext_Found(t *testing.T) {
	t.Parallel()
	store := newMockTraceStore()
	trace := buildTestTrace()
	store.ctx["req-001"] = &obs.RequestContext{
		RequestID: "req-001",
		Trace:     trace,
		LogEntry: &obs.RequestLogSummary{
			ID:        "log-001",
			Timestamp: time.Now(),
			Method:    "POST",
			Path:      "/api/products",
			Status:    200,
			LatencyMs: 150,
		},
	}

	result, err := store.GetRequestContext(context.Background(), "req-001")
	require.NoError(t, err)
	assert.Equal(t, "req-001", result.RequestID)
	assert.NotNil(t, result.Trace)
	assert.NotNil(t, result.LogEntry)
}

func TestMockTraceStore_GetRequestContext_NotFound(t *testing.T) {
	t.Parallel()
	store := newMockTraceStore()

	_, err := store.GetRequestContext(context.Background(), "unknown-req")
	require.ErrorIs(t, err, domain.ErrNotFound)
}

func TestMockTraceStore_IngestSpan(t *testing.T) {
	t.Parallel()
	store := newMockTraceStore()
	span := obs.Span{
		SpanID:     "test-span",
		TraceID:    "test-trace",
		Name:       "GET /health",
		Kind:       "server",
		Status:     "ok",
		StartTime:  time.Now(),
		DurationMs: 5,
		Attributes: map[string]any{},
		Events:     []obs.SpanEvent{},
	}

	err := store.IngestSpan(context.Background(), span)
	require.NoError(t, err)
	require.Len(t, store.ingested, 1)
	assert.Equal(t, "test-span", store.ingested[0].SpanID)
}
