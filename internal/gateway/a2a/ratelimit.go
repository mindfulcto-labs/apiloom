package a2a

import (
	"context"
	"sync"
	"sync/atomic"

	"github.com/google/uuid"
)

// PairRateLimiter enforces per-pair (caller, target) rate limits.
// Keys are formatted as "a2a:{callerID}:{targetID}" to be isolated from
// per-agent MCP rate limit keys.
type PairRateLimiter interface {
	Allow(ctx context.Context, callerID, targetID uuid.UUID) (bool, error)
}

// buildPairKey returns the canonical key for a caller→target pair.
// Format: "a2a:{callerID}:{targetID}". This is isolated from MCP rate limit
// keys which use a different prefix convention.
func buildPairKey(callerID, targetID uuid.UUID) string {
	return "a2a:" + callerID.String() + ":" + targetID.String()
}

// pairCounter is an atomic request counter for a single agent pair.
type pairCounter struct {
	count atomic.Int64
}

// MemoryPairRateLimiter is an in-memory PairRateLimiter for unit testing.
// It counts total requests per pair and denies once maxRequests is exceeded.
type MemoryPairRateLimiter struct {
	mu          sync.Mutex
	counters    map[string]*pairCounter
	maxRequests int64
}

// NewMemoryPairRateLimiter creates a MemoryPairRateLimiter with the given max requests per pair.
func NewMemoryPairRateLimiter(maxRequests int64) *MemoryPairRateLimiter {
	return &MemoryPairRateLimiter{
		counters:    make(map[string]*pairCounter),
		maxRequests: maxRequests,
	}
}

// Allow returns true if the pair is under its request limit, false when exceeded.
// Fail-closed: errors always deny (no allow-on-error).
func (r *MemoryPairRateLimiter) Allow(_ context.Context, callerID, targetID uuid.UUID) (bool, error) {
	key := buildPairKey(callerID, targetID)

	r.mu.Lock()
	c, ok := r.counters[key]
	if !ok {
		c = &pairCounter{}
		r.counters[key] = c
	}
	r.mu.Unlock()

	current := c.count.Add(1)
	if current > r.maxRequests {
		return false, nil
	}
	return true, nil
}
