package mcp

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockRateLimitStore satisfies RateLimitStore for unit tests.
type mockRateLimitStore struct {
	countFunc  func(ctx context.Context, agentID uuid.UUID, toolName string, windowSeconds int) (int64, error)
	recordFunc func(ctx context.Context, agentID uuid.UUID, toolName, orgID string) error
}

func (m *mockRateLimitStore) CountRequests(ctx context.Context, agentID uuid.UUID, toolName string, windowSeconds int) (int64, error) {
	if m.countFunc != nil {
		return m.countFunc(ctx, agentID, toolName, windowSeconds)
	}
	return 0, nil
}

func (m *mockRateLimitStore) RecordRequest(ctx context.Context, agentID uuid.UUID, toolName, orgID string) error {
	if m.recordFunc != nil {
		return m.recordFunc(ctx, agentID, toolName, orgID)
	}
	return nil
}

func TestMCPRateLimiter_Check(t *testing.T) {
	t.Parallel()

	agentID := uuid.New()
	agentID2 := uuid.New()
	const limit = 5

	tests := []struct {
		name       string
		agentID    uuid.UUID
		toolName   string
		storeCount int64
		storeErr   error
		wantErr    error
	}{
		{
			name:       "0 requests in window allows call",
			agentID:    agentID,
			toolName:   "search",
			storeCount: 0,
			wantErr:    nil,
		},
		{
			name:       "N-1 requests in window allows call (at limit-1)",
			agentID:    agentID,
			toolName:   "search",
			storeCount: int64(limit - 1),
			wantErr:    nil,
		},
		{
			name:       "N requests in window denies call (at limit)",
			agentID:    agentID,
			toolName:   "search",
			storeCount: int64(limit),
			wantErr:    ErrRateLimitExceeded,
		},
		{
			name:       "store error fails closed with ErrRateLimitExceeded",
			agentID:    agentID,
			toolName:   "search",
			storeErr:   errors.New("postgres unreachable"),
			wantErr:    ErrRateLimitExceeded,
		},
		{
			name:       "different tool name is independent",
			agentID:    agentID,
			toolName:   "fetch", // different tool from "search"
			storeCount: 0,
			wantErr:    nil,
		},
		{
			name:       "different agent ID is independent",
			agentID:    agentID2, // different agent
			toolName:   "search",
			storeCount: 0,
			wantErr:    nil,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			store := &mockRateLimitStore{
				countFunc: func(_ context.Context, _ uuid.UUID, _ string, _ int) (int64, error) {
					return tt.storeCount, tt.storeErr
				},
			}

			limiter := NewMCPRateLimiter(store, limit, 60)
			err := limiter.Check(context.Background(), tt.agentID, tt.toolName)

			if tt.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestMCPRateLimiter_SlidingWindow(t *testing.T) {
	t.Parallel()

	// Test that CountRequests receives the correct window seconds.
	agentID := uuid.New()
	var receivedWindow int

	store := &mockRateLimitStore{
		countFunc: func(_ context.Context, _ uuid.UUID, _ string, window int) (int64, error) {
			receivedWindow = window
			return 0, nil
		},
	}

	limiter := NewMCPRateLimiter(store, 60, 30) // 30-second window
	err := limiter.Check(context.Background(), agentID, "search")
	require.NoError(t, err)
	assert.Equal(t, 30, receivedWindow, "window seconds should be passed to store")
}

func TestMCPRateLimiter_RecordRequestFailureDoesNotBlock(t *testing.T) {
	t.Parallel()

	// RecordRequest failure is best-effort and must NOT block the call.
	agentID := uuid.New()
	store := &mockRateLimitStore{
		countFunc: func(_ context.Context, _ uuid.UUID, _ string, _ int) (int64, error) {
			return 0, nil // under limit
		},
		recordFunc: func(_ context.Context, _ uuid.UUID, _, _ string) error {
			return errors.New("record failed") // record fails
		},
	}

	limiter := NewMCPRateLimiter(store, 10, 60)
	// Should still return nil even though record failed.
	err := limiter.Check(context.Background(), agentID, "tool")
	assert.NoError(t, err, "record failure should not block the call")
}
