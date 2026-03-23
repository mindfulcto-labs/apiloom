package a2a

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/mcp"
)

func TestMediator_Mediate(t *testing.T) {
	t.Parallel()

	callerID := uuid.New()
	targetID := uuid.New()
	thirdID := uuid.New()

	newMediator := func(trust TrustPolicyStore, rl PairRateLimiter) *A2AMediator {
		detector := mcp.NewRecursionDetector(3)
		cfg := MediatorConfig{MaxIterations: 3, AgentBaseURL: "http://localhost:8080"}
		return NewA2AMediator(trust, rl, detector, cfg)
	}

	tests := []struct {
		name          string
		setupTrust    func(*InMemoryTrustStore)
		rl            PairRateLimiter
		callChain     []string
		targetID      uuid.UUID
		wantDenied    bool
		wantCode      int
		wantChainHas  string // substring expected in ExtendedChain when allowed
	}{
		{
			name: "all checks pass returns success",
			setupTrust: func(s *InMemoryTrustStore) {
				_ = s.UpsertPolicy(context.Background(), &AgentPairPolicy{
					CallerID:            callerID,
					TargetID:            targetID,
					MinCallerTrustLevel: domain.TrustBasic,
				})
			},
			rl:           NewMemoryPairRateLimiter(100),
			callChain:    []string{},
			targetID:     targetID,
			wantDenied:   false,
			wantChainHas: targetID.String(),
		},
		{
			name: "unauthorized pair returns 403",
			setupTrust: func(s *InMemoryTrustStore) {
				// No policy: default deny.
			},
			rl:         NewMemoryPairRateLimiter(100),
			callChain:  []string{},
			targetID:   targetID,
			wantDenied: true,
			wantCode:   403,
		},
		{
			name: "rate limited returns 429",
			setupTrust: func(s *InMemoryTrustStore) {
				_ = s.UpsertPolicy(context.Background(), &AgentPairPolicy{
					CallerID:            callerID,
					TargetID:            targetID,
					MinCallerTrustLevel: domain.TrustBasic,
				})
			},
			rl:         NewMemoryPairRateLimiter(0), // 0 max = always deny
			callChain:  []string{},
			targetID:   targetID,
			wantDenied: true,
			wantCode:   429,
		},
		{
			name: "recursive chain A->B->C->A returns 508",
			setupTrust: func(s *InMemoryTrustStore) {
				// callerID is A, targetID is A (creating a cycle).
				_ = s.UpsertPolicy(context.Background(), &AgentPairPolicy{
					CallerID:            callerID,
					TargetID:            callerID, // A→A in chain
					MinCallerTrustLevel: domain.TrustBasic,
				})
			},
			rl: NewMemoryPairRateLimiter(100),
			// Chain already has callerID (the current caller ID = A).
			// We are checking if targetID=callerID creates a cycle.
			callChain:  []string{callerID.String(), thirdID.String()},
			targetID:   callerID, // A calls itself via chain: A→B→C→A
			wantDenied: true,
			wantCode:   508,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			trust := NewInMemoryTrustStore()
			tt.setupTrust(trust)

			caller := &domain.Agent{
				ID:         callerID,
				TrustLevel: domain.TrustElevated,
			}

			mediator := newMediator(trust, tt.rl)
			result := mediator.Mediate(context.Background(), caller, tt.targetID, tt.callChain)

			assert.Equal(t, tt.wantDenied, result.Denied)
			if tt.wantDenied {
				assert.Equal(t, tt.wantCode, result.Code)
				assert.NotEmpty(t, result.Reason)
			} else {
				assert.Contains(t, result.ExtendedChain, tt.wantChainHas)
			}
		})
	}
}

func TestMediator_ShortCircuit(t *testing.T) {
	t.Parallel()

	// Verify that trust check fails before rate limit is even consulted.
	callerID := uuid.New()
	targetID := uuid.New()

	trust := NewInMemoryTrustStore() // No policies: default deny.
	rl := NewMemoryPairRateLimiter(0) // Also denies.

	detector := mcp.NewRecursionDetector(3)
	cfg := MediatorConfig{MaxIterations: 3}
	mediator := NewA2AMediator(trust, rl, detector, cfg)

	caller := &domain.Agent{ID: callerID, TrustLevel: domain.TrustAdmin}
	result := mediator.Mediate(context.Background(), caller, targetID, nil)

	// Should get 403 (trust), not 429 (rate limit).
	require.True(t, result.Denied)
	assert.Equal(t, 403, result.Code)
}
