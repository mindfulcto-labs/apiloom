package intelligence

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Mocks ---

type mockConfigChangeStore struct {
	changes []ConfigChange
	err     error
}

func (m *mockConfigChangeStore) ListChangesSince(_ context.Context, _ uuid.UUID, _ time.Time, _ int) ([]ConfigChange, error) {
	return m.changes, m.err
}

type mockAnomalyTimestampLookup struct {
	timestamps map[uuid.UUID]time.Time
	missing    map[uuid.UUID]bool
}

func (m *mockAnomalyTimestampLookup) GetDetectedAt(_ context.Context, anomalyID uuid.UUID) (time.Time, error) {
	if m.missing[anomalyID] {
		return time.Time{}, fmt.Errorf("anomaly %s: %w", anomalyID, domain.ErrNotFound)
	}
	t, ok := m.timestamps[anomalyID]
	if !ok {
		return time.Time{}, fmt.Errorf("anomaly %s: %w", anomalyID, domain.ErrNotFound)
	}
	return t, nil
}

// --- confidenceScore Tests ---

func TestConfidenceScore(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		lagSeconds     float64
		wantConfidence float64
	}{
		{"10 seconds lag → 1.0", 10, 1.0},
		{"exactly 60 seconds → 1.0", 60, 1.0},
		{"61 seconds → 0.8", 61, 0.8},
		{"300 seconds (5 min) → 0.8", 300, 0.8},
		{"301 seconds → 0.6", 301, 0.6},
		{"900 seconds (15 min) → 0.6", 900, 0.6},
		{"901 seconds → 0.3", 901, 0.3},
		{"1800 seconds (30 min) → 0.3", 1800, 0.3},
		{"1801 seconds → 0.0 (excluded)", 1801, 0.0},
		{"3600 seconds → 0.0 (excluded)", 3600, 0.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := confidenceScore(tt.lagSeconds)
			assert.Equal(t, tt.wantConfidence, got)
		})
	}
}

// --- CorrelationEngine.Correlate Tests ---

func TestCorrelationEngine_Correlate(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	anomalyID := uuid.New()

	// Anomaly detected at T=1000s (arbitrary reference point).
	anomalyTime := time.Date(2026, 1, 1, 0, 16, 40, 0, time.UTC) // T=1000s from epoch-ish

	tests := []struct {
		name            string
		anomalyID       uuid.UUID
		anomalyMissing  bool
		changes         []ConfigChange
		changesErr      error
		wantCount       int
		wantFirstConf   float64 // confidence of first result (sorted desc)
		wantErr         bool
		wantErrIs       error
	}{
		{
			name:      "10s lag → confidence 1.0",
			anomalyID: anomalyID,
			changes: []ConfigChange{
				{
					ID:          uuid.New(),
					Version:     47,
					Author:      "alice",
					Description: "changed auth block timeout",
					ChangedAt:   anomalyTime.Add(-10 * time.Second), // 10s before anomaly
				},
			},
			wantCount:     1,
			wantFirstConf: 1.0,
		},
		{
			name:      "600s lag → confidence 0.6",
			anomalyID: anomalyID,
			changes: []ConfigChange{
				{
					ID:          uuid.New(),
					Version:     46,
					Author:      "bob",
					Description: "updated rate limit config",
					ChangedAt:   anomalyTime.Add(-600 * time.Second), // 10 min before
				},
			},
			wantCount:     1,
			wantFirstConf: 0.6,
		},
		{
			name:      "change exactly at 30min → confidence 0.3",
			anomalyID: anomalyID,
			changes: []ConfigChange{
				{
					ID:          uuid.New(),
					Version:     45,
					Author:      "carol",
					Description: "config tweak",
					ChangedAt:   anomalyTime.Add(-1800 * time.Second),
				},
			},
			wantCount:     1,
			wantFirstConf: 0.3,
		},
		{
			name:      "change 31 minutes ago → excluded (confidence 0.0)",
			anomalyID: anomalyID,
			changes: []ConfigChange{
				{
					ID:          uuid.New(),
					Version:     44,
					Author:      "dave",
					Description: "old change",
					ChangedAt:   anomalyTime.Add(-1801 * time.Second),
				},
			},
			wantCount: 0, // excluded
		},
		{
			name:      "multiple changes sorted by confidence descending",
			anomalyID: anomalyID,
			changes: []ConfigChange{
				{
					ID:          uuid.New(),
					Version:     44,
					Author:      "dave",
					Description: "15 min ago",
					ChangedAt:   anomalyTime.Add(-900 * time.Second), // confidence 0.6
				},
				{
					ID:          uuid.New(),
					Version:     45,
					Author:      "eve",
					Description: "30 seconds ago",
					ChangedAt:   anomalyTime.Add(-30 * time.Second), // confidence 1.0
				},
				{
					ID:          uuid.New(),
					Version:     43,
					Author:      "frank",
					Description: "5 min ago",
					ChangedAt:   anomalyTime.Add(-300 * time.Second), // confidence 0.8
				},
			},
			wantCount:     3,
			wantFirstConf: 1.0,
		},
		{
			name:      "anomaly not found returns ErrNotFound",
			anomalyID: uuid.New(),
			anomalyMissing: true,
			wantErr:   true,
			wantErrIs: domain.ErrNotFound,
		},
		{
			name:       "config store error propagates",
			anomalyID:  anomalyID,
			changesErr: fmt.Errorf("db error"),
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			timestamps := map[uuid.UUID]time.Time{
				anomalyID: anomalyTime,
			}
			missing := map[uuid.UUID]bool{}
			if tt.anomalyMissing {
				missing[tt.anomalyID] = true
			}

			engine := NewCorrelationEngine(
				&mockConfigChangeStore{changes: tt.changes, err: tt.changesErr},
				&mockAnomalyTimestampLookup{timestamps: timestamps, missing: missing},
			)

			results, err := engine.Correlate(context.Background(), orgID, tt.anomalyID)

			if tt.wantErr {
				require.Error(t, err)
				if tt.wantErrIs != nil {
					assert.ErrorIs(t, err, tt.wantErrIs)
				}
				return
			}

			require.NoError(t, err)
			assert.Equal(t, tt.wantCount, len(results))

			if tt.wantCount > 0 {
				assert.Equal(t, tt.wantFirstConf, results[0].Confidence)

				// Verify sorted descending by confidence.
				for i := 1; i < len(results); i++ {
					assert.GreaterOrEqual(t, results[i-1].Confidence, results[i].Confidence)
				}
			}
		})
	}
}
