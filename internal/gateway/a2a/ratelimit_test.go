package a2a

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildPairKey(t *testing.T) {
	t.Parallel()

	callerID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	targetID := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	key := buildPairKey(callerID, targetID)
	assert.Equal(t, "a2a:11111111-1111-1111-1111-111111111111:22222222-2222-2222-2222-222222222222", key)
}

func TestMemoryPairRateLimiter(t *testing.T) {
	t.Parallel()

	callerID := uuid.New()
	targetID := uuid.New()

	tests := []struct {
		name         string
		maxRequests  int64
		callCount    int
		wantAllowed  []bool
	}{
		{
			name:        "under limit always allows",
			maxRequests: 10,
			callCount:   3,
			wantAllowed: []bool{true, true, true},
		},
		{
			name:        "at limit denies on next",
			maxRequests: 2,
			callCount:   3,
			wantAllowed: []bool{true, true, false},
		},
		{
			name:        "limit of 1 denies after first",
			maxRequests: 1,
			callCount:   2,
			wantAllowed: []bool{true, false},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rl := NewMemoryPairRateLimiter(tt.maxRequests)
			for i, want := range tt.wantAllowed {
				allowed, err := rl.Allow(context.Background(), callerID, targetID)
				require.NoError(t, err, "call %d", i)
				assert.Equal(t, want, allowed, "call %d", i)
			}
		})
	}
}

func TestMemoryPairRateLimiterIndependentPairs(t *testing.T) {
	t.Parallel()

	// Different pairs have independent counters.
	rl := NewMemoryPairRateLimiter(1)

	caller1 := uuid.New()
	caller2 := uuid.New()
	target := uuid.New()

	// First call for pair1: allowed.
	allowed, err := rl.Allow(context.Background(), caller1, target)
	require.NoError(t, err)
	assert.True(t, allowed)

	// Second call for pair1: denied.
	allowed, err = rl.Allow(context.Background(), caller1, target)
	require.NoError(t, err)
	assert.False(t, allowed)

	// First call for pair2: allowed (independent counter).
	allowed, err = rl.Allow(context.Background(), caller2, target)
	require.NoError(t, err)
	assert.True(t, allowed)
}
