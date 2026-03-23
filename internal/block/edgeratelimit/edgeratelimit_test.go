//go:build !cgo

package edgeratelimit_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/block/edgeratelimit"
)

func TestCheck(t *testing.T) {
	t.Parallel()

	now := time.Now().Unix()

	tests := []struct {
		name          string
		key           string
		limitPerMin   int
		windowJSON    []byte
		wantAllowed   bool
		wantRemaining int // exact match if >= 0, otherwise ignored
	}{
		{
			name:          "empty window — first request allowed",
			key:           "user:1",
			limitPerMin:   10,
			windowJSON:    []byte("{}"),
			wantAllowed:   true,
			wantRemaining: 9,
		},
		{
			name:        "at limit — denied",
			key:         "user:2",
			limitPerMin: 3,
			windowJSON: func() []byte {
				// 3 requests in the current second
				w := map[int64]int{now: 3}
				b, _ := json.Marshal(w)
				return b
			}(),
			wantAllowed:   false,
			wantRemaining: 0,
		},
		{
			name:        "over limit — denied",
			key:         "user:3",
			limitPerMin: 2,
			windowJSON: func() []byte {
				w := map[int64]int{now: 5}
				b, _ := json.Marshal(w)
				return b
			}(),
			wantAllowed:   false,
			wantRemaining: 0,
		},
		{
			name:        "stale entries pruned — allowed",
			key:         "user:4",
			limitPerMin: 5,
			windowJSON: func() []byte {
				stale := now - 61
				// 5 requests more than 60s ago — should be pruned
				w := map[int64]int{stale: 5}
				b, _ := json.Marshal(w)
				return b
			}(),
			wantAllowed:   true,
			wantRemaining: 4,
		},
		{
			name:        "mixed fresh and stale — counts only fresh",
			key:         "user:5",
			limitPerMin: 5,
			windowJSON: func() []byte {
				stale := now - 61
				fresh := now - 30
				w := map[int64]int{stale: 3, fresh: 2}
				b, _ := json.Marshal(w)
				return b
			}(),
			wantAllowed:   true,
			wantRemaining: 2, // 5 - 2 fresh - 1 new = 2
		},
		{
			name:          "nil window JSON treated as empty",
			key:           "user:6",
			limitPerMin:   5,
			windowJSON:    nil,
			wantAllowed:   true,
			wantRemaining: 4,
		},
		{
			name:          "invalid JSON treated as empty",
			key:           "user:7",
			limitPerMin:   5,
			windowJSON:    []byte("not-valid-json"),
			wantAllowed:   true,
			wantRemaining: 4,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			allowed, remaining, updatedWindow := edgeratelimit.Check(tc.key, tc.limitPerMin, tc.windowJSON)
			require.Equal(t, tc.wantAllowed, allowed, "allowed mismatch")
			require.Equal(t, tc.wantRemaining, remaining, "remaining mismatch")
			// updatedWindow must be valid JSON
			if allowed {
				var m map[string]int
				require.NoError(t, json.Unmarshal(updatedWindow, &m), "updatedWindow must be valid JSON")
			}
		})
	}
}

func TestCheckUpdatedWindowPruned(t *testing.T) {
	t.Parallel()

	now := time.Now().Unix()
	stale := now - 61

	// Start with stale + fresh entries
	initial := map[int64]int{stale: 5, now - 30: 2}
	b, _ := json.Marshal(initial)

	_, _, updated := edgeratelimit.Check("prunetest", 10, b)

	// Parse updated window — stale key must be absent
	var parsed map[int64]int
	require.NoError(t, json.Unmarshal(updated, &parsed))
	_, hasStale := parsed[stale]
	require.False(t, hasStale, "stale entries must be pruned from updated window")
}
