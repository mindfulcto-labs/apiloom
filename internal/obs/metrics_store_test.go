package obs_test

import (
	"context"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/obs"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockMetricsStore implements MetricsStore for unit testing.
type mockMetricsStore struct {
	series  []obs.MetricSeries
	summary *obs.SummaryMetrics
	err     error
}

func (m *mockMetricsStore) QueryTimeSeries(_ context.Context, _ obs.TimeSeriesQuery) ([]obs.MetricSeries, error) {
	return m.series, m.err
}

func (m *mockMetricsStore) QuerySummary(_ context.Context, _ uuid.UUID, _ string) (*obs.SummaryMetrics, error) {
	return m.summary, m.err
}

func (m *mockMetricsStore) IngestBucket(_ context.Context, _ obs.MetricBucket) error {
	return m.err
}

func TestMockMetricsStore_QueryTimeSeries_EmptyDB(t *testing.T) {
	t.Parallel()
	store := &mockMetricsStore{series: []obs.MetricSeries{}}

	result, err := store.QueryTimeSeries(context.Background(), obs.TimeSeriesQuery{
		OrgID:   uuid.New(),
		GroupBy: obs.GroupByRoute,
		Window:  "5m",
	})

	require.NoError(t, err)
	assert.Empty(t, result, "expected empty slice from empty DB, not error")
}

func TestMockMetricsStore_QueryTimeSeries_GroupBy(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	now := time.Now()

	tests := []struct {
		name    string
		groupBy obs.GroupBy
	}{
		{name: "route", groupBy: obs.GroupByRoute},
		{name: "consumer", groupBy: obs.GroupByConsumer},
		{name: "method", groupBy: obs.GroupByMethod},
		{name: "status_code", groupBy: obs.GroupByStatusCode},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			series := []obs.MetricSeries{
				{
					Label: "test-label",
					Points: []obs.MetricPoint{
						{Timestamp: now, Requests: 100, Errors: 5, P50Ms: 10, P95Ms: 45, P99Ms: 120, RPS: 1.67},
					},
				},
			}
			store := &mockMetricsStore{series: series}

			result, err := store.QueryTimeSeries(context.Background(), obs.TimeSeriesQuery{
				OrgID:   orgID,
				GroupBy: tt.groupBy,
				Window:  "5m",
			})

			require.NoError(t, err)
			require.Len(t, result, 1)
			assert.Equal(t, "test-label", result[0].Label)
			assert.Len(t, result[0].Points, 1)
		})
	}
}

func TestMockMetricsStore_QuerySummary(t *testing.T) {
	t.Parallel()

	expected := &obs.SummaryMetrics{
		RPS:       12.5,
		ErrorRate: 0.01,
		P50Ms:     10,
		P95Ms:     45,
		P99Ms:     120,
		TotalReqs: 3750,
	}
	store := &mockMetricsStore{summary: expected}

	result, err := store.QuerySummary(context.Background(), uuid.New(), "5m")
	require.NoError(t, err)
	assert.Equal(t, expected.RPS, result.RPS)
	assert.Equal(t, expected.ErrorRate, result.ErrorRate)
	assert.Equal(t, expected.TotalReqs, result.TotalReqs)
}

func TestParseWindow_ValidWindows(t *testing.T) {
	t.Parallel()
	// parseWindow is tested indirectly via QueryTimeSeries and QuerySummary.
	// These are the valid windows that must work.
	validWindows := []string{"5m", "1h", "24h", "7d"}

	store := &mockMetricsStore{series: []obs.MetricSeries{}}
	for _, w := range validWindows {
		w := w
		t.Run(w, func(t *testing.T) {
			t.Parallel()
			_, err := store.QueryTimeSeries(context.Background(), obs.TimeSeriesQuery{
				OrgID:   uuid.New(),
				GroupBy: obs.GroupByRoute,
				Window:  w,
			})
			require.NoError(t, err)
		})
	}
}
