package anomaly

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// stubConfigVersionQuerier implements ConfigVersionQuerier for testing.
type stubConfigVersionQuerier struct {
	versions []ConfigVersionSummary
	err      error
}

func (s *stubConfigVersionQuerier) ListRecentVersions(_ context.Context, _ uuid.UUID, since time.Time) ([]ConfigVersionSummary, error) {
	if s.err != nil {
		return nil, s.err
	}
	var out []ConfigVersionSummary
	for _, v := range s.versions {
		if !v.CreatedAt.Before(since) {
			out = append(out, v)
		}
	}
	return out, nil
}

var (
	testOrgID = uuid.MustParse("aaaaaaaa-0000-0000-0000-000000000001")
	testVerID = uuid.MustParse("bbbbbbbb-0000-0000-0000-000000000002")
)

func makeAnomaly(detectedAt time.Time) *Anomaly {
	return &Anomaly{
		ID:         uuid.New(),
		Type:       KindLatencySpike,
		Severity:   SeverityHigh,
		NodeID:     "gateway",
		NodeType:   "Gateway",
		DetectedAt: detectedAt,
	}
}

func TestComputeConfidence(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		lag            time.Duration
		wantConfidence float64
	}{
		{"30 seconds", 30 * time.Second, 0.9},
		{"exactly 1 minute", 1 * time.Minute, 0.8},
		{"2 minutes", 2 * time.Minute, 0.8},
		{"exactly 3 minutes", 3 * time.Minute, 0.7},
		{"4 minutes", 4 * time.Minute, 0.7},
		{"exactly 5 minutes", 5 * time.Minute, 0.0},
		{"6 minutes", 6 * time.Minute, 0.0},
		{"zero", 0, 0.9},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := computeConfidence(tt.lag)
			assert.InDelta(t, tt.wantConfidence, got, 0.001)
		})
	}
}

func TestCorrelate_FoundWithHighConfidence(t *testing.T) {
	t.Parallel()

	detectedAt := time.Date(2026, 3, 23, 10, 5, 0, 0, time.UTC)
	changedAt := detectedAt.Add(-30 * time.Second) // 30s before anomaly → 0.9 confidence

	querier := &stubConfigVersionQuerier{
		versions: []ConfigVersionSummary{
			{
				ID:          testVerID,
				OrgID:       testOrgID,
				Version:     42,
				Author:      "ops-bot",
				Description: "updated auth timeout",
				CreatedAt:   changedAt,
			},
		},
	}

	correlator := NewCorrelator(querier)
	anomaly := makeAnomaly(detectedAt)

	corr, err := correlator.Correlate(context.Background(), testOrgID, anomaly)
	require.NoError(t, err)
	require.NotNil(t, corr)

	assert.Equal(t, testVerID, corr.ConfigVersionID)
	assert.Equal(t, 42, corr.ConfigVersion)
	assert.Equal(t, "ops-bot", corr.Author)
	assert.InDelta(t, 0.9, corr.Confidence, 0.001)
	assert.Equal(t, 30*time.Second, corr.Lag)
}

func TestCorrelate_LagTwoMinutes_MediumConfidence(t *testing.T) {
	t.Parallel()

	detectedAt := time.Date(2026, 3, 23, 10, 5, 0, 0, time.UTC)
	changedAt := detectedAt.Add(-2 * time.Minute)

	querier := &stubConfigVersionQuerier{
		versions: []ConfigVersionSummary{
			{ID: testVerID, OrgID: testOrgID, Version: 7, Author: "alice", CreatedAt: changedAt},
		},
	}

	corr, err := NewCorrelator(querier).Correlate(context.Background(), testOrgID, makeAnomaly(detectedAt))
	require.NoError(t, err)
	require.NotNil(t, corr)
	assert.InDelta(t, 0.8, corr.Confidence, 0.001)
}

func TestCorrelate_LagFourMinutes_LowConfidence(t *testing.T) {
	t.Parallel()

	detectedAt := time.Date(2026, 3, 23, 10, 5, 0, 0, time.UTC)
	changedAt := detectedAt.Add(-4 * time.Minute)

	querier := &stubConfigVersionQuerier{
		versions: []ConfigVersionSummary{
			{ID: testVerID, OrgID: testOrgID, Version: 3, Author: "bob", CreatedAt: changedAt},
		},
	}

	corr, err := NewCorrelator(querier).Correlate(context.Background(), testOrgID, makeAnomaly(detectedAt))
	require.NoError(t, err)
	require.NotNil(t, corr)
	assert.InDelta(t, 0.7, corr.Confidence, 0.001)
}

func TestCorrelate_LagSixMinutes_NoCorrelation(t *testing.T) {
	t.Parallel()

	detectedAt := time.Date(2026, 3, 23, 10, 5, 0, 0, time.UTC)
	// 6 minutes before detectedAt: outside the 5-minute lookback window
	changedAt := detectedAt.Add(-6 * time.Minute)

	querier := &stubConfigVersionQuerier{
		versions: []ConfigVersionSummary{
			{ID: testVerID, OrgID: testOrgID, Version: 1, Author: "carol", CreatedAt: changedAt},
		},
	}

	// The stub filters by since = detectedAt - 5min, so this version will not be returned.
	corr, err := NewCorrelator(querier).Correlate(context.Background(), testOrgID, makeAnomaly(detectedAt))
	require.NoError(t, err)
	assert.Nil(t, corr, "version outside lookback window should produce no correlation")
}

func TestCorrelate_NoRecentVersions_ReturnsNil(t *testing.T) {
	t.Parallel()

	querier := &stubConfigVersionQuerier{versions: nil}
	corr, err := NewCorrelator(querier).Correlate(context.Background(), testOrgID, makeAnomaly(time.Now()))
	require.NoError(t, err)
	assert.Nil(t, corr, "no versions in window should return nil, not error")
}

func TestCorrelate_TwoVersions_SelectsClosest(t *testing.T) {
	t.Parallel()

	detectedAt := time.Date(2026, 3, 23, 10, 5, 0, 0, time.UTC)
	older := detectedAt.Add(-4 * time.Minute)   // 4 min before
	closer := detectedAt.Add(-90 * time.Second) // 90s before (closer)

	querier := &stubConfigVersionQuerier{
		versions: []ConfigVersionSummary{
			{ID: uuid.New(), OrgID: testOrgID, Version: 10, Author: "older-change", CreatedAt: older},
			{ID: testVerID, OrgID: testOrgID, Version: 11, Author: "closer-change", CreatedAt: closer},
		},
	}

	corr, err := NewCorrelator(querier).Correlate(context.Background(), testOrgID, makeAnomaly(detectedAt))
	require.NoError(t, err)
	require.NotNil(t, corr)
	assert.Equal(t, "closer-change", corr.Author, "should select the most recent (closest) version")
	assert.Equal(t, 11, corr.ConfigVersion)
}

func TestCorrelate_QuerierError_ReturnsError(t *testing.T) {
	t.Parallel()

	querier := &stubConfigVersionQuerier{err: errors.New("database timeout")}
	corr, err := NewCorrelator(querier).Correlate(context.Background(), testOrgID, makeAnomaly(time.Now()))
	assert.Error(t, err)
	assert.Nil(t, corr)
}

func TestCorrelate_VersionAfterAnomaly_Excluded(t *testing.T) {
	t.Parallel()

	detectedAt := time.Date(2026, 3, 23, 10, 5, 0, 0, time.UTC)
	// Version created AFTER the anomaly — should be excluded.
	afterAnomaly := detectedAt.Add(30 * time.Second)

	querier := &stubConfigVersionQuerier{
		versions: []ConfigVersionSummary{
			{ID: testVerID, OrgID: testOrgID, Version: 99, Author: "future", CreatedAt: afterAnomaly},
		},
	}

	corr, err := NewCorrelator(querier).Correlate(context.Background(), testOrgID, makeAnomaly(detectedAt))
	require.NoError(t, err)
	assert.Nil(t, corr, "version created after anomaly should not correlate")
}
