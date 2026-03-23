package a2a

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
)

func TestIsAuthorized(t *testing.T) {
	t.Parallel()

	callerID := uuid.New()
	targetID := uuid.New()

	tests := []struct {
		name         string
		setupStore   func(*InMemoryTrustStore)
		callerTrust  domain.TrustLevel
		wantErr      error
	}{
		{
			name: "policy found and trust level sufficient",
			setupStore: func(s *InMemoryTrustStore) {
				err := s.UpsertPolicy(context.Background(), &AgentPairPolicy{
					CallerID:            callerID,
					TargetID:            targetID,
					MinCallerTrustLevel: domain.TrustBasic,
					AllowedCapabilities: nil,
				})
				require.NoError(t, err)
			},
			callerTrust: domain.TrustElevated,
			wantErr:     nil,
		},
		{
			name: "policy found but trust level too low",
			setupStore: func(s *InMemoryTrustStore) {
				err := s.UpsertPolicy(context.Background(), &AgentPairPolicy{
					CallerID:            callerID,
					TargetID:            targetID,
					MinCallerTrustLevel: domain.TrustAdmin,
					AllowedCapabilities: nil,
				})
				require.NoError(t, err)
			},
			callerTrust: domain.TrustElevated,
			wantErr:     ErrUnauthorizedPair,
		},
		{
			name: "no policy - default deny",
			setupStore: func(s *InMemoryTrustStore) {
				// Empty store: no policy exists.
			},
			callerTrust: domain.TrustAdmin,
			wantErr:     ErrUnauthorizedPair,
		},
		{
			name: "exact trust level match is authorized",
			setupStore: func(s *InMemoryTrustStore) {
				err := s.UpsertPolicy(context.Background(), &AgentPairPolicy{
					CallerID:            callerID,
					TargetID:            targetID,
					MinCallerTrustLevel: domain.TrustElevated,
					AllowedCapabilities: nil,
				})
				require.NoError(t, err)
			},
			callerTrust: domain.TrustElevated,
			wantErr:     nil,
		},
		{
			name: "nil capabilities means allow all",
			setupStore: func(s *InMemoryTrustStore) {
				err := s.UpsertPolicy(context.Background(), &AgentPairPolicy{
					CallerID:            callerID,
					TargetID:            targetID,
					MinCallerTrustLevel: domain.TrustBasic,
					AllowedCapabilities: nil,
				})
				require.NoError(t, err)
			},
			callerTrust: domain.TrustBasic,
			wantErr:     nil,
		},
		{
			name: "untrusted caller below basic policy",
			setupStore: func(s *InMemoryTrustStore) {
				err := s.UpsertPolicy(context.Background(), &AgentPairPolicy{
					CallerID:            callerID,
					TargetID:            targetID,
					MinCallerTrustLevel: domain.TrustBasic,
				})
				require.NoError(t, err)
			},
			callerTrust: domain.TrustUntrusted,
			wantErr:     ErrUnauthorizedPair,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			store := NewInMemoryTrustStore()
			tt.setupStore(store)

			caller := &domain.Agent{
				ID:         callerID,
				TrustLevel: tt.callerTrust,
			}

			err := IsAuthorized(context.Background(), store, caller, targetID)
			if tt.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestTrustLevelOrdering(t *testing.T) {
	t.Parallel()

	// Verify the ordering: untrusted < basic < elevated < admin
	tests := []struct {
		caller domain.TrustLevel
		min    domain.TrustLevel
		want   bool
	}{
		{domain.TrustAdmin, domain.TrustUntrusted, true},
		{domain.TrustAdmin, domain.TrustBasic, true},
		{domain.TrustAdmin, domain.TrustElevated, true},
		{domain.TrustAdmin, domain.TrustAdmin, true},
		{domain.TrustElevated, domain.TrustUntrusted, true},
		{domain.TrustElevated, domain.TrustBasic, true},
		{domain.TrustElevated, domain.TrustElevated, true},
		{domain.TrustElevated, domain.TrustAdmin, false},
		{domain.TrustBasic, domain.TrustUntrusted, true},
		{domain.TrustBasic, domain.TrustBasic, true},
		{domain.TrustBasic, domain.TrustElevated, false},
		{domain.TrustBasic, domain.TrustAdmin, false},
		{domain.TrustUntrusted, domain.TrustUntrusted, true},
		{domain.TrustUntrusted, domain.TrustBasic, false},
	}

	for _, tt := range tests {
		t.Run(string(tt.caller)+"_meets_"+string(tt.min), func(t *testing.T) {
			t.Parallel()
			got := trustLevelMeets(tt.caller, tt.min)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestInMemoryTrustStoreDeletePolicy(t *testing.T) {
	t.Parallel()

	callerID := uuid.New()
	targetID := uuid.New()
	store := NewInMemoryTrustStore()

	err := store.UpsertPolicy(context.Background(), &AgentPairPolicy{
		CallerID:            callerID,
		TargetID:            targetID,
		MinCallerTrustLevel: domain.TrustBasic,
	})
	require.NoError(t, err)

	// Policy exists.
	p, err := store.GetPolicy(context.Background(), callerID, targetID)
	require.NoError(t, err)
	assert.Equal(t, callerID, p.CallerID)

	// Delete it.
	err = store.DeletePolicy(context.Background(), callerID, targetID)
	require.NoError(t, err)

	// Now it should be gone.
	_, err = store.GetPolicy(context.Background(), callerID, targetID)
	require.ErrorIs(t, err, domain.ErrNotFound)
}
