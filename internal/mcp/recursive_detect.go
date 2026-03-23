package mcp

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

const (
	// CallChainHeader is the HTTP header used to propagate the agent call chain.
	CallChainHeader = "X-FlexGW-Call-Chain"

	// RequestDepthHeader is the HTTP header for X-Request-Depth integer counter (AGT-07).
	RequestDepthHeader = "X-Request-Depth"

	// defaultMaxCallDepth is the default maximum call chain depth.
	defaultMaxCallDepth = 10
)

var recursionDetectedTotal = promauto.NewCounterVec(
	prometheus.CounterOpts{
		Name: "flexgw_agent_recursion_detected_total",
		Help: "Total number of recursive agent call chains detected.",
	},
	[]string{"agent_id"},
)

// RecursionDetector checks for recursive call chains across agent sessions.
type RecursionDetector struct {
	maxDepth int
}

// NewRecursionDetector creates a recursion detector with the given max depth.
// If maxDepth is <= 0, the default of 10 is used.
func NewRecursionDetector(maxDepth int) *RecursionDetector {
	if maxDepth <= 0 {
		maxDepth = defaultMaxCallDepth
	}
	return &RecursionDetector{maxDepth: maxDepth}
}

// CheckRecursion determines if adding currentAgentID to the call chain creates a cycle.
// Returns (recursive, path). Path contains the cycle if detected, or ["max depth exceeded"].
func (d *RecursionDetector) CheckRecursion(currentAgentID string, callChain []string) (bool, []string) {
	// Check max depth first.
	if len(callChain) >= d.maxDepth {
		recursionDetectedTotal.WithLabelValues(currentAgentID).Inc()
		return true, []string{"max depth exceeded"}
	}

	// Check for cycles: if current agent already appears in the chain.
	for _, id := range callChain {
		if id == currentAgentID {
			// Build the cycle path from the first occurrence of this agent.
			cycle := append(callChain, currentAgentID)
			recursionDetectedTotal.WithLabelValues(currentAgentID).Inc()
			return true, cycle
		}
	}

	return false, nil
}

// ParseCallChainHeader parses the X-FlexGW-Call-Chain header value into a slice of agent IDs.
// Returns nil for empty input.
func ParseCallChainHeader(header string) []string {
	header = strings.TrimSpace(header)
	if header == "" {
		return nil
	}

	parts := strings.Split(header, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	if len(result) == 0 {
		return nil
	}
	return result
}

// BuildCallChainHeader appends the current agent ID to the chain and returns the header value.
func BuildCallChainHeader(chain []string, currentAgentID string) string {
	extended := make([]string, 0, len(chain)+1)
	extended = append(extended, chain...)
	extended = append(extended, currentAgentID)
	return strings.Join(extended, ",")
}

// CheckDepth returns true if currentDepth >= maxDepth (request must be rejected).
// Used for HTTP X-Request-Depth header enforcement (AGT-07).
// Separate from CheckRecursion, which detects call-chain cycles.
func (d *RecursionDetector) CheckDepth(currentDepth, maxDepth int) bool {
	return currentDepth >= maxDepth
}

// ParseRequestDepthHeader parses the X-Request-Depth header value.
// Returns 0, nil if header is empty (root call — no depth propagated).
// Returns 0, error if header is present but not a valid non-negative integer.
func ParseRequestDepthHeader(header string) (int, error) {
	header = strings.TrimSpace(header)
	if header == "" {
		return 0, nil
	}

	n, err := strconv.Atoi(header)
	if err != nil {
		return 0, fmt.Errorf("invalid X-Request-Depth header %q: must be a non-negative integer", header)
	}
	if n < 0 {
		return 0, fmt.Errorf("invalid X-Request-Depth header %q: must not be negative (attempted bypass)", header)
	}
	return n, nil
}

// BuildRequestDepthHeader increments depth by 1 for outbound proxy calls.
// Returns the string representation of the incremented depth.
func BuildRequestDepthHeader(currentDepth int) string {
	return strconv.Itoa(currentDepth + 1)
}
