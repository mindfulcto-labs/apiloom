package anomaly

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockPromQuerier implements PromQuerier for testing.
type mockPromQuerier struct {
	mu       sync.Mutex
	instants map[string]float64
	stats    map[string]*MetricSnapshot
	errOn    map[string]error
}

func newMockProm() *mockPromQuerier {
	return &mockPromQuerier{
		instants: make(map[string]float64),
		stats:    make(map[string]*MetricSnapshot),
		errOn:    make(map[string]error),
	}
}

func (m *mockPromQuerier) QueryInstant(_ context.Context, query string) (float64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err, ok := m.errOn[query]; ok {
		return 0, err
	}
	v, ok := m.instants[query]
	if !ok {
		return 0, fmt.Errorf("no instant data for query: %s", query)
	}
	return v, nil
}

func (m *mockPromQuerier) QueryStats(_ context.Context, query string, _ time.Duration) (*MetricSnapshot, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if err, ok := m.errOn[query]; ok {
		return nil, err
	}
	s, ok := m.stats[query]
	if !ok {
		return nil, fmt.Errorf("no stats data for query: %s", query)
	}
	return s, nil
}

func (m *mockPromQuerier) setMetric(query string, current float64, mean, stddev float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.instants[query] = current
	m.stats[query] = &MetricSnapshot{
		Current: current,
		Mean:    mean,
		StdDev:  stddev,
	}
}

func (m *mockPromQuerier) setError(query string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.errOn[query] = err
}

func TestSeverityFromSigma(t *testing.T) {
	tests := []struct {
		name     string
		sigma    float64
		wantSev  Severity
		wantOK   bool
	}{
		{"below threshold", 1.5, "", false},
		{"exactly 2 sigma", 2.0, SeverityLow, true},
		{"2.5 sigma", 2.5, SeverityLow, true},
		{"exactly 3 sigma", 3.0, SeverityMedium, true},
		{"3.5 sigma", 3.5, SeverityMedium, true},
		{"exactly 4 sigma", 4.0, SeverityHigh, true},
		{"4.5 sigma", 4.5, SeverityHigh, true},
		{"exactly 5 sigma", 5.0, SeverityCritical, true},
		{"6 sigma", 6.0, SeverityCritical, true},
		{"zero", 0, "", false},
		{"negative", -1.0, "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sev, ok := SeverityFromSigma(tt.sigma)
			assert.Equal(t, tt.wantSev, sev)
			assert.Equal(t, tt.wantOK, ok)
		})
	}
}

func TestDetectAnomalies_LatencySpike(t *testing.T) {
	prom := newMockProm()
	cfg := DefaultDetectorConfig()
	d := NewDetector(prom, cfg)

	checks := defaultChecks()
	latencyQL := checks[0].instantQL

	// Latency at ~4.5 sigma above mean: should detect high severity.
	// Mean=0.1, StdDev=0.02, Current=0.1 + 4.5*0.02 = 0.19
	prom.setMetric(latencyQL, 0.19, 0.1, 0.02)

	// Set other metrics to normal (within 1 sigma).
	for _, chk := range checks[1:] {
		prom.setMetric(chk.instantQL, 0.01, 0.01, 0.01)
	}

	anomalies, err := d.DetectAnomalies(context.Background())
	require.NoError(t, err)
	require.Len(t, anomalies, 1)

	a := anomalies[0]
	assert.Equal(t, AnomalyLatencySpike, a.Type)
	assert.Equal(t, SeverityHigh, a.Severity)
	assert.InDelta(t, 4.5, a.Sigma, 0.01)
	assert.Equal(t, 0.19, a.CurrentVal)
	assert.Equal(t, 0.1, a.BaselineVal)
}

func TestDetectAnomalies_ErrorRateJump(t *testing.T) {
	prom := newMockProm()
	cfg := DefaultDetectorConfig()
	d := NewDetector(prom, cfg)

	checks := defaultChecks()
	errorQL := checks[1].instantQL

	// Error rate at 3.5 sigma: medium severity.
	// Mean=0.01, StdDev=0.002, Current=0.01 + 3.5*0.002 = 0.017
	prom.setMetric(errorQL, 0.017, 0.01, 0.002)

	// Other metrics normal.
	for i, chk := range checks {
		if i == 1 {
			continue
		}
		prom.setMetric(chk.instantQL, 0.01, 0.01, 0.01)
	}

	anomalies, err := d.DetectAnomalies(context.Background())
	require.NoError(t, err)
	require.Len(t, anomalies, 1)

	a := anomalies[0]
	assert.Equal(t, AnomalyErrorRateJump, a.Type)
	assert.Equal(t, SeverityMedium, a.Severity)
	assert.InDelta(t, 3.5, a.Sigma, 0.01)
}

func TestDetectAnomalies_ThroughputDrop(t *testing.T) {
	prom := newMockProm()
	cfg := DefaultDetectorConfig()
	d := NewDetector(prom, cfg)

	checks := defaultChecks()
	throughputQL := checks[2].instantQL

	// Throughput drop: current well below mean.
	// Mean=1000, StdDev=100, Current=1000 - 3*100 = 700
	prom.setMetric(throughputQL, 700, 1000, 100)

	// Other metrics normal.
	for i, chk := range checks {
		if i == 2 {
			continue
		}
		prom.setMetric(chk.instantQL, 0.01, 0.01, 0.01)
	}

	anomalies, err := d.DetectAnomalies(context.Background())
	require.NoError(t, err)
	require.Len(t, anomalies, 1)

	a := anomalies[0]
	assert.Equal(t, AnomalyThroughputDrop, a.Type)
	assert.Equal(t, SeverityMedium, a.Severity)
	assert.InDelta(t, 3.0, a.Sigma, 0.01)
}

func TestDetectAnomalies_CostSpike(t *testing.T) {
	prom := newMockProm()
	cfg := DefaultDetectorConfig()
	d := NewDetector(prom, cfg)

	checks := defaultChecks()
	costQL := checks[3].instantQL

	// Cost spike at 5.5 sigma: critical.
	// Mean=0.5, StdDev=0.1, Current=0.5 + 5.5*0.1 = 1.05
	prom.setMetric(costQL, 1.05, 0.5, 0.1)

	// Other metrics normal.
	for i, chk := range checks {
		if i == 3 {
			continue
		}
		prom.setMetric(chk.instantQL, 0.01, 0.01, 0.01)
	}

	anomalies, err := d.DetectAnomalies(context.Background())
	require.NoError(t, err)
	require.Len(t, anomalies, 1)

	a := anomalies[0]
	assert.Equal(t, AnomalyCostSpike, a.Type)
	assert.Equal(t, SeverityCritical, a.Severity)
	assert.InDelta(t, 5.5, a.Sigma, 0.01)
}

func TestDetectAnomalies_CooldownPreventsRefire(t *testing.T) {
	prom := newMockProm()
	cfg := DefaultDetectorConfig()
	cfg.Cooldown = 5 * time.Minute
	d := NewDetector(prom, cfg)

	now := time.Date(2026, 3, 22, 10, 0, 0, 0, time.UTC)
	d.nowFunc = func() time.Time { return now }

	checks := defaultChecks()
	latencyQL := checks[0].instantQL

	// Set all metrics: latency anomalous, rest normal.
	prom.setMetric(latencyQL, 0.18, 0.1, 0.02)
	for _, chk := range checks[1:] {
		prom.setMetric(chk.instantQL, 0.01, 0.01, 0.01)
	}

	// First detection should fire.
	anomalies, err := d.DetectAnomalies(context.Background())
	require.NoError(t, err)
	require.Len(t, anomalies, 1)

	// Second detection within cooldown: should NOT fire.
	now = now.Add(2 * time.Minute)
	anomalies, err = d.DetectAnomalies(context.Background())
	require.NoError(t, err)
	assert.Empty(t, anomalies)

	// Third detection after cooldown expires: should fire again.
	now = now.Add(4 * time.Minute) // total 6 min from first
	anomalies, err = d.DetectAnomalies(context.Background())
	require.NoError(t, err)
	require.Len(t, anomalies, 1)
}

func TestDetectAnomalies_EmptyMetrics_NoFalsePositives(t *testing.T) {
	prom := newMockProm()
	cfg := DefaultDetectorConfig()
	d := NewDetector(prom, cfg)

	// All queries return errors (no data).
	checks := defaultChecks()
	for _, chk := range checks {
		prom.setError(chk.instantQL, fmt.Errorf("no data"))
	}

	anomalies, err := d.DetectAnomalies(context.Background())
	require.NoError(t, err)
	assert.Empty(t, anomalies, "empty metrics should produce no anomalies")
}

func TestDetectAnomalies_ZeroStdDev_NoFalsePositives(t *testing.T) {
	prom := newMockProm()
	cfg := DefaultDetectorConfig()
	d := NewDetector(prom, cfg)

	// All metrics have stddev=0 (constant value, no variance).
	checks := defaultChecks()
	for _, chk := range checks {
		prom.setMetric(chk.instantQL, 0.1, 0.1, 0)
	}

	anomalies, err := d.DetectAnomalies(context.Background())
	require.NoError(t, err)
	assert.Empty(t, anomalies, "zero stddev should produce no anomalies")
}

func TestDetectAnomalies_NormalMetrics_NoAnomalies(t *testing.T) {
	prom := newMockProm()
	cfg := DefaultDetectorConfig()
	d := NewDetector(prom, cfg)

	// All metrics within 1 sigma.
	checks := defaultChecks()
	for _, chk := range checks {
		prom.setMetric(chk.instantQL, 0.105, 0.1, 0.01)
	}

	anomalies, err := d.DetectAnomalies(context.Background())
	require.NoError(t, err)
	assert.Empty(t, anomalies, "normal metrics should produce no anomalies")
}

func TestDetectorRun_ContextCancellation(t *testing.T) {
	prom := newMockProm()
	cfg := DefaultDetectorConfig()
	cfg.Interval = 10 * time.Millisecond
	d := NewDetector(prom, cfg)

	// Set up normal metrics so detection runs without errors.
	checks := defaultChecks()
	for _, chk := range checks {
		prom.setMetric(chk.instantQL, 0.1, 0.1, 0.01)
	}

	ctx, cancel := context.WithCancel(context.Background())
	var called int
	var mu sync.Mutex

	done := make(chan error, 1)
	go func() {
		done <- d.Run(ctx, func(anomalies []Anomaly) {
			mu.Lock()
			called++
			mu.Unlock()
		})
	}()

	// Let it run a few ticks.
	require.Eventually(t, func() bool {
		return true
	}, 100*time.Millisecond, 10*time.Millisecond)

	cancel()

	err := <-done
	assert.ErrorIs(t, err, context.Canceled)
}
