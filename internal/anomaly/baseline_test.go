package anomaly

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestBaseline_IsStale(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name        string
		windowHours int
		computedAt  time.Time
		wantStale   bool
	}{
		{
			name:        "fresh baseline (within window)",
			windowHours: 24,
			computedAt:  now.Add(-12 * time.Hour), // 12h ago, window=24h, stale threshold=48h
			wantStale:   false,
		},
		{
			name:        "stale baseline (older than 2x window)",
			windowHours: 24,
			computedAt:  now.Add(-49 * time.Hour), // 49h ago, stale threshold=48h
			wantStale:   true,
		},
		{
			name:        "exactly at stale threshold (not stale)",
			windowHours: 24,
			computedAt:  now.Add(-48 * time.Hour), // exactly 48h = 2x window, not > so not stale
			wantStale:   false,
		},
		{
			name:        "one second over threshold (stale)",
			windowHours: 24,
			computedAt:  now.Add(-48*time.Hour - time.Second),
			wantStale:   true,
		},
		{
			name:        "short window, fresh",
			windowHours: 1,
			computedAt:  now.Add(-1 * time.Hour), // 1h ago, stale threshold=2h
			wantStale:   false,
		},
		{
			name:        "short window, stale",
			windowHours: 1,
			computedAt:  now.Add(-3 * time.Hour), // 3h ago, stale threshold=2h
			wantStale:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			b := &Baseline{
				ID:          uuid.New(),
				OrgID:       uuid.New(),
				EntityType:  "route",
				EntityID:    uuid.New(),
				Metric:      MetricP95LatencyMs,
				Mean:        100.0,
				StdDev:      10.0,
				SampleCount: 1000,
				WindowHours: tt.windowHours,
				ComputedAt:  tt.computedAt,
			}
			assert.Equal(t, tt.wantStale, b.IsStale(now))
		})
	}
}

func TestAllBaselineMetrics(t *testing.T) {
	t.Parallel()
	metrics := AllBaselineMetrics()
	assert.Len(t, metrics, 5)
	assert.Contains(t, metrics, MetricP50LatencyMs)
	assert.Contains(t, metrics, MetricP95LatencyMs)
	assert.Contains(t, metrics, MetricP99LatencyMs)
	assert.Contains(t, metrics, MetricErrorRate)
	assert.Contains(t, metrics, MetricRPS)
}
