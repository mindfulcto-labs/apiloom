package mcp

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// ErrRateLimitExceeded is returned when an agent+tool exceeds its request quota.
var ErrRateLimitExceeded = errors.New("rate limit exceeded")

// RateLimitStore abstracts rate limit counter persistence.
// Defined in the consumer (mcp) package per project convention.
// The Postgres implementation uses the mcp_rate_limits UNLOGGED table.
type RateLimitStore interface {
	// CountRequests returns the number of requests for agentID+toolName in the last windowSeconds.
	CountRequests(ctx context.Context, agentID uuid.UUID, toolName string, windowSeconds int) (int64, error)
	// RecordRequest inserts one request record for agentID+toolName.
	RecordRequest(ctx context.Context, agentID uuid.UUID, toolName, orgID string) error
}

// MCPRateLimiter enforces per-agent-per-tool sliding window rate limits.
// Fail-closed: if the store is unreachable, requests are denied.
type MCPRateLimiter struct {
	store             RateLimitStore
	requestsPerMinute int
	windowSeconds     int
}

// NewMCPRateLimiter creates a rate limiter with the given store and config.
// requestsPerMinute is the max requests allowed per (agentID, toolName) in windowSeconds.
func NewMCPRateLimiter(store RateLimitStore, requestsPerMinute, windowSeconds int) *MCPRateLimiter {
	if requestsPerMinute <= 0 {
		requestsPerMinute = 60 // default
	}
	if windowSeconds <= 0 {
		windowSeconds = 60 // default 1 minute
	}
	return &MCPRateLimiter{
		store:             store,
		requestsPerMinute: requestsPerMinute,
		windowSeconds:     windowSeconds,
	}
}

// Check verifies the agent+tool is within its rate limit.
// Returns nil if allowed, ErrRateLimitExceeded if over limit.
// Fails closed: store errors return ErrRateLimitExceeded (per security rules).
func (r *MCPRateLimiter) Check(ctx context.Context, agentID uuid.UUID, toolName string) error {
	checkCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	count, err := r.store.CountRequests(checkCtx, agentID, toolName, r.windowSeconds)
	if err != nil {
		// Fail closed: if the store is unreachable, deny the request.
		return fmt.Errorf("rate limit check failed (fail-closed): %w", ErrRateLimitExceeded)
	}

	if count >= int64(r.requestsPerMinute) {
		return fmt.Errorf("rate limit %d/min exceeded for tool %q: %w",
			r.requestsPerMinute, toolName, ErrRateLimitExceeded)
	}

	// RecordRequest is best-effort: failure here does NOT block the request.
	// Only CountRequests determines allow/deny.
	recordCtx, recordCancel := context.WithTimeout(ctx, 5*time.Second)
	defer recordCancel()
	_ = r.store.RecordRequest(recordCtx, agentID, toolName, "")

	return nil
}
