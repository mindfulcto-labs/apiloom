// Package a2a implements the Agent-to-Agent (A2A) protocol mediation layer.
// It handles per-pair trust policy enforcement, per-pair rate limiting,
// recursive loop detection, and HTTP proxying for agent-to-agent calls.
package a2a

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// ErrUnauthorizedPair is returned when no trust policy permits a caller→target pair.
// Default-deny: absence of an explicit allow policy means unauthorized.
var ErrUnauthorizedPair = errors.New("agent pair not authorized")

// AgentPairPolicy defines the trust policy between a caller agent and a target agent.
type AgentPairPolicy struct {
	// CallerID is the ID of the agent initiating the A2A call.
	CallerID uuid.UUID
	// TargetID is the ID of the agent being called.
	TargetID uuid.UUID
	// MinCallerTrustLevel is the minimum trust level the caller must have.
	MinCallerTrustLevel domain.TrustLevel
	// AllowedCapabilities restricts which capabilities can be invoked.
	// nil means all capabilities are allowed.
	AllowedCapabilities []string
}

// TrustPolicyStore manages agent pair trust policies.
// Defined in consumer package per interfaces-in-consumer-package convention.
type TrustPolicyStore interface {
	GetPolicy(ctx context.Context, callerID, targetID uuid.UUID) (*AgentPairPolicy, error)
	UpsertPolicy(ctx context.Context, policy *AgentPairPolicy) error
	DeletePolicy(ctx context.Context, callerID, targetID uuid.UUID) error
}

// trustLevelRank maps trust levels to numeric ranks for comparison.
var trustLevelRank = map[domain.TrustLevel]int{
	domain.TrustUntrusted: 0,
	domain.TrustBasic:     1,
	domain.TrustElevated:  2,
	domain.TrustAdmin:     3,
}

// trustLevelMeets returns true if callerLevel meets or exceeds minLevel.
func trustLevelMeets(callerLevel, minLevel domain.TrustLevel) bool {
	callerRank, ok := trustLevelRank[callerLevel]
	if !ok {
		return false
	}
	minRank, ok := trustLevelRank[minLevel]
	if !ok {
		return false
	}
	return callerRank >= minRank
}

// IsAuthorized checks whether a caller agent is authorized to call a target agent
// according to the trust policy store. Default-deny: no policy means unauthorized.
// Returns nil on success, ErrUnauthorizedPair (or a wrapped version) on denial.
func IsAuthorized(ctx context.Context, store TrustPolicyStore, caller *domain.Agent, targetID uuid.UUID) error {
	policy, err := store.GetPolicy(ctx, caller.ID, targetID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return fmt.Errorf("no trust policy from %s to %s: %w", caller.ID, targetID, ErrUnauthorizedPair)
		}
		return fmt.Errorf("fetching trust policy: %w", err)
	}

	if !trustLevelMeets(caller.TrustLevel, policy.MinCallerTrustLevel) {
		return fmt.Errorf(
			"caller trust level %q does not meet minimum %q: %w",
			caller.TrustLevel,
			policy.MinCallerTrustLevel,
			ErrUnauthorizedPair,
		)
	}

	return nil
}

// pairKey is the map key for InMemoryTrustStore.
type pairKey struct {
	CallerID uuid.UUID
	TargetID uuid.UUID
}

// InMemoryTrustStore is a thread-safe in-memory TrustPolicyStore for testing.
type InMemoryTrustStore struct {
	mu       sync.RWMutex
	policies map[pairKey]*AgentPairPolicy
}

// NewInMemoryTrustStore creates an empty InMemoryTrustStore.
func NewInMemoryTrustStore() *InMemoryTrustStore {
	return &InMemoryTrustStore{
		policies: make(map[pairKey]*AgentPairPolicy),
	}
}

// GetPolicy retrieves the policy for a caller→target pair.
// Returns domain.ErrNotFound if no policy exists (wrapped).
func (s *InMemoryTrustStore) GetPolicy(_ context.Context, callerID, targetID uuid.UUID) (*AgentPairPolicy, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	key := pairKey{CallerID: callerID, TargetID: targetID}
	p, ok := s.policies[key]
	if !ok {
		return nil, fmt.Errorf("trust policy %s→%s: %w", callerID, targetID, domain.ErrNotFound)
	}

	// Return a copy to prevent external mutation.
	copy := *p
	return &copy, nil
}

// UpsertPolicy creates or replaces the policy for a caller→target pair.
func (s *InMemoryTrustStore) UpsertPolicy(_ context.Context, policy *AgentPairPolicy) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := pairKey{CallerID: policy.CallerID, TargetID: policy.TargetID}
	// Store a copy.
	copy := *policy
	s.policies[key] = &copy
	return nil
}

// DeletePolicy removes the policy for a caller→target pair.
func (s *InMemoryTrustStore) DeletePolicy(_ context.Context, callerID, targetID uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	key := pairKey{CallerID: callerID, TargetID: targetID}
	delete(s.policies, key)
	return nil
}
