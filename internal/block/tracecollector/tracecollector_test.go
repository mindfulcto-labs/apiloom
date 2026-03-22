package tracecollector_test

import (
	"context"
	"net/url"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/luraproject/lura/v2/proxy"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/block/tracecollector"
	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
)

// noopProxy is a test proxy that returns a 200 response.
func noopProxy(_ context.Context, _ *proxy.Request) (*proxy.Response, error) {
	return &proxy.Response{
		Data:       map[string]interface{}{},
		IsComplete: true,
		Metadata:   proxy.Metadata{StatusCode: 200},
	}, nil
}

// makeRequest builds a minimal proxy.Request for testing.
func makeRequest(method, path string) *proxy.Request {
	u, _ := url.Parse("http://upstream" + path)
	return &proxy.Request{
		Method:  method,
		Path:    path,
		URL:     u,
		Query:   url.Values{},
		Params:  map[string]string{},
		Headers: map[string][]string{},
	}
}

// contextWithOrg returns a context with org set.
func contextWithOrg(orgID uuid.UUID) context.Context {
	return config.ContextWithOrg(context.Background(), orgID)
}

func TestTraceCollector_Name(t *testing.T) {
	t.Parallel()

	ch := make(chan domain.RequestTrace, 1)
	tc := tracecollector.NewWithChannel(ch)
	assert.Equal(t, "trace-collector", tc.Name())
}

func TestTraceCollector_EmitsTrace(t *testing.T) {
	t.Parallel()

	ch := make(chan domain.RequestTrace, 1)
	tc := tracecollector.NewWithChannel(ch)

	orgID := uuid.New()
	ctx := contextWithOrg(orgID)
	req := makeRequest("GET", "/api/test")

	mw := tc.Middleware()
	resp, err := mw(noopProxy)(ctx, req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	// Trace should appear in channel.
	require.Eventually(t, func() bool {
		return len(ch) > 0
	}, 50*time.Millisecond, 1*time.Millisecond, "expected trace in channel")

	trace := <-ch
	assert.Equal(t, orgID, trace.OrgID)
	assert.Equal(t, "GET", trace.Method)
	assert.Equal(t, "/api/test", trace.Path)
	assert.Equal(t, 200, trace.Status)
	assert.GreaterOrEqual(t, trace.LatencyMs, float64(0))
	assert.False(t, trace.TracedAt.IsZero())
}

func TestTraceCollector_DropsWhenChannelFull(t *testing.T) {
	t.Parallel()

	// Channel capacity 1, pre-filled.
	ch := make(chan domain.RequestTrace, 1)

	dropsBefore := getCounterValue(t, tracecollector.TraceDropsCounter())

	tc := tracecollector.NewWithChannel(ch)
	orgID := uuid.New()
	ctx := contextWithOrg(orgID)
	req := makeRequest("POST", "/api/full")

	mw := tc.Middleware()

	// First call: fills the channel.
	_, err := mw(noopProxy)(ctx, req)
	require.NoError(t, err)

	// Second call: channel full, trace should be dropped.
	_, err = mw(noopProxy)(ctx, req)
	require.NoError(t, err)

	dropsAfter := getCounterValue(t, tracecollector.TraceDropsCounter())
	assert.Greater(t, dropsAfter, dropsBefore, "expected drop counter to increment")
}

func TestTraceCollector_MissingOrgSkipsEmit(t *testing.T) {
	t.Parallel()

	ch := make(chan domain.RequestTrace, 1)
	tc := tracecollector.NewWithChannel(ch)

	// Context without org.
	ctx := context.Background()
	req := makeRequest("GET", "/api/no-org")

	mw := tc.Middleware()
	resp, err := mw(noopProxy)(ctx, req)

	// Next proxy still called — no error propagated.
	require.NoError(t, err)
	require.NotNil(t, resp)

	// No trace should be emitted.
	time.Sleep(10 * time.Millisecond)
	assert.Equal(t, 0, len(ch), "expected no trace emitted when org missing")
}

func TestTraceCollector_ConsumerIDExtracted(t *testing.T) {
	t.Parallel()

	ch := make(chan domain.RequestTrace, 1)
	tc := tracecollector.NewWithChannel(ch)

	orgID := uuid.New()
	consumerID := uuid.New()
	ctx := contextWithOrg(orgID)
	ctx = tracecollector.ContextWithConsumer(ctx, consumerID)

	req := makeRequest("GET", "/api/with-consumer")

	mw := tc.Middleware()
	_, err := mw(noopProxy)(ctx, req)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return len(ch) > 0
	}, 50*time.Millisecond, 1*time.Millisecond)

	trace := <-ch
	require.NotNil(t, trace.ConsumerID)
	assert.Equal(t, consumerID, *trace.ConsumerID)
}

func TestTraceCollector_RouteIDExtractedFromParams(t *testing.T) {
	t.Parallel()

	ch := make(chan domain.RequestTrace, 1)
	tc := tracecollector.NewWithChannel(ch)

	orgID := uuid.New()
	routeID := uuid.New()
	ctx := contextWithOrg(orgID)

	req := makeRequest("GET", "/api/route")
	req.Params["route_id"] = routeID.String()

	mw := tc.Middleware()
	_, err := mw(noopProxy)(ctx, req)
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		return len(ch) > 0
	}, 50*time.Millisecond, 1*time.Millisecond)

	trace := <-ch
	assert.Equal(t, routeID, trace.RouteID)
}

// getCounterValue reads the current value of a prometheus counter.
func getCounterValue(t *testing.T, counter interface{ Write(*dto.Metric) error }) float64 {
	t.Helper()
	m := &dto.Metric{}
	require.NoError(t, counter.Write(m))
	if m.Counter != nil {
		return m.Counter.GetValue()
	}
	return 0
}
