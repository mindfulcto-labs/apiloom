package a2a

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/mcp"
)

var (
	a2aRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "flexgw_a2a_requests_total",
			Help: "Total A2A mediation requests by caller trust level and denial reason.",
		},
		[]string{"caller_trust_level", "denied_reason"},
	)

	a2aMediationLatency = promauto.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "flexgw_a2a_mediation_latency_seconds",
			Help:    "Latency of A2AMediator.Mediate() in seconds.",
			Buckets: prometheus.DefBuckets,
		},
	)
)

// MediatorConfig holds configuration for the A2AMediator.
type MediatorConfig struct {
	// MaxIterations is the maximum call chain depth before circuit breaking.
	// Default: 3 (A→B→C→A triggers circuit break).
	MaxIterations int
	// AgentBaseURL is the base URL where A2A calls are proxied.
	AgentBaseURL string
}

// MediationResult describes the outcome of an A2A mediation check.
type MediationResult struct {
	// Denied is true when the call should be rejected.
	Denied bool
	// Code is the HTTP status code to return when Denied=true.
	Code int
	// Reason is a human-readable explanation of the denial.
	Reason string
	// ExtendedChain is the updated call-chain header value when Denied=false.
	ExtendedChain string
}

// A2AMediator enforces A2A protocol policies by sequentially checking:
// 1. Trust policy (403 on failure)
// 2. Per-pair rate limit (429 on failure)
// 3. Recursive loop detection (508 on failure)
// Short-circuit evaluation: the first failure stops further checks.
type A2AMediator struct {
	trust     TrustPolicyStore
	rl        PairRateLimiter
	recursion *mcp.RecursionDetector
	config    MediatorConfig
}

// NewA2AMediator creates an A2AMediator with the given dependencies.
func NewA2AMediator(
	trust TrustPolicyStore,
	rl PairRateLimiter,
	recursion *mcp.RecursionDetector,
	config MediatorConfig,
) *A2AMediator {
	if config.MaxIterations <= 0 {
		config.MaxIterations = 3
	}
	return &A2AMediator{
		trust:     trust,
		rl:        rl,
		recursion: recursion,
		config:    config,
	}
}

// Mediate runs all A2A policy checks in order for a call from caller to targetID.
// callChain is the current X-FlexGW-Call-Chain parsed header (may be nil for root calls).
// Returns a MediationResult describing whether the call is allowed or denied.
func (m *A2AMediator) Mediate(
	ctx context.Context,
	caller *domain.Agent,
	targetID uuid.UUID,
	callChain []string,
) MediationResult {
	start := time.Now()
	defer func() {
		a2aMediationLatency.Observe(time.Since(start).Seconds())
	}()

	// Step 1: Trust policy check.
	if err := IsAuthorized(ctx, m.trust, caller, targetID); err != nil {
		reason := "agent pair not authorized"
		if errors.Is(err, ErrUnauthorizedPair) {
			reason = fmt.Sprintf("agent pair not authorized: %s", err.Error())
		}
		a2aRequestsTotal.WithLabelValues(string(caller.TrustLevel), "unauthorized").Inc()
		return MediationResult{Denied: true, Code: 403, Reason: reason}
	}

	// Step 2: Per-pair rate limit.
	allowed, err := m.rl.Allow(ctx, caller.ID, targetID)
	if err != nil {
		// Fail-closed: rate limit error → deny.
		a2aRequestsTotal.WithLabelValues(string(caller.TrustLevel), "ratelimit_error").Inc()
		return MediationResult{Denied: true, Code: 429, Reason: "per-pair rate limit check failed"}
	}
	if !allowed {
		a2aRequestsTotal.WithLabelValues(string(caller.TrustLevel), "rate_limited").Inc()
		return MediationResult{Denied: true, Code: 429, Reason: "per-pair rate limit exceeded"}
	}

	// Step 3: Recursive loop detection.
	// Check if adding targetID to the chain creates a cycle.
	isRecursive, cycle := m.recursion.CheckRecursion(targetID.String(), callChain)
	if isRecursive {
		cycleDesc := strings.Join(cycle, "→")
		reason := fmt.Sprintf("recursive loop detected: %s", cycleDesc)
		a2aRequestsTotal.WithLabelValues(string(caller.TrustLevel), "recursive_loop").Inc()
		return MediationResult{Denied: true, Code: 508, Reason: reason}
	}

	// All checks passed: extend the call chain.
	extended := mcp.BuildCallChainHeader(callChain, targetID.String())
	a2aRequestsTotal.WithLabelValues(string(caller.TrustLevel), "").Inc()
	return MediationResult{
		Denied:        false,
		ExtendedChain: extended,
	}
}
