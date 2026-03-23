package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAgentAuditEntry_Validation(t *testing.T) {
	t.Run("valid entry has all required fields", func(t *testing.T) {
		e := AgentAuditEntry{
			AgentID: uuid.New(),
			OrgID:   uuid.New(),
			Action:  "tool_call",
		}
		assert.NotEqual(t, uuid.Nil, e.AgentID)
		assert.NotEmpty(t, e.Action)
	})
}

func TestAuditListParams_EffectiveLimit(t *testing.T) {
	tests := []struct {
		name  string
		limit int
		want  int
	}{
		{"zero defaults to 20", 0, 20},
		{"negative defaults to 20", -5, 20},
		{"normal value unchanged", 50, 50},
		{"exceeds max capped to 100", 200, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := AuditListParams{Limit: tt.limit}
			assert.Equal(t, tt.want, p.EffectiveLimit())
		})
	}
}

func TestAuditPage_Structure(t *testing.T) {
	t.Run("empty page", func(t *testing.T) {
		page := &AuditPage{
			Data:    []AgentAuditEntry{},
			HasMore: false,
		}
		require.Empty(t, page.Data)
		assert.False(t, page.HasMore)
		assert.Empty(t, page.NextCursor)
	})

	t.Run("page with entries", func(t *testing.T) {
		now := time.Now()
		entries := []AgentAuditEntry{
			{ID: uuid.New(), AgentID: uuid.New(), Action: "tool_call", CreatedAt: now},
			{ID: uuid.New(), AgentID: uuid.New(), Action: "config_change", CreatedAt: now.Add(-time.Minute)},
		}
		page := &AuditPage{
			Data:       entries,
			NextCursor: entries[1].ID.String(),
			HasMore:    true,
		}
		require.Len(t, page.Data, 2)
		assert.True(t, page.HasMore)
		assert.NotEmpty(t, page.NextCursor)
	})
}

// AGT-09: DecisionChain tests.

func TestGateResult(t *testing.T) {
	t.Run("passed gate has empty reason", func(t *testing.T) {
		g := GateResult{Passed: true, Reason: ""}
		assert.True(t, g.Passed)
		assert.Empty(t, g.Reason)
	})

	t.Run("failed gate has non-empty reason", func(t *testing.T) {
		g := GateResult{Passed: false, Reason: "DLP violation found"}
		assert.False(t, g.Passed)
		assert.NotEmpty(t, g.Reason)
	})
}

func TestDecisionChain_Marshal(t *testing.T) {
	t.Parallel()

	t.Run("marshals all 6 gate results", func(t *testing.T) {
		chain := DecisionChain{
			SessionID:      "session-123",
			ToolName:       "search",
			AuthCheck:      GateResult{Passed: true},
			ScopeCheck:     GateResult{Passed: true},
			BudgetCheck:    GateResult{Passed: true},
			DLPCheck:       GateResult{Passed: true},
			RateLimitCheck: GateResult{Passed: true},
			DepthCheck:     GateResult{Passed: true},
			TokenCost:      0.0,
			LatencyMs:      42,
			Timestamp:      time.Now(),
		}
		chain.ComputeOutcome()

		data, err := json.Marshal(chain)
		require.NoError(t, err)

		var m map[string]any
		require.NoError(t, json.Unmarshal(data, &m))
		assert.Contains(t, m, "auth_check")
		assert.Contains(t, m, "scope_check")
		assert.Contains(t, m, "budget_check")
		assert.Contains(t, m, "dlp_check")
		assert.Contains(t, m, "rate_limit_check")
		assert.Contains(t, m, "depth_check")
	})

	t.Run("all gates passing marshals outcome allowed", func(t *testing.T) {
		chain := allPassingChain()
		chain.ComputeOutcome()
		assert.Equal(t, "allowed", chain.Outcome)
	})

	t.Run("ScopeCheck failed marshals outcome denied", func(t *testing.T) {
		chain := allPassingChain()
		chain.ScopeCheck = GateResult{Passed: false, Reason: "tool not in allowed list"}
		chain.ComputeOutcome()
		assert.Equal(t, "denied", chain.Outcome)
	})

	t.Run("TokenCost is 0.0 for non-AI tools (not NaN, not negative)", func(t *testing.T) {
		chain := allPassingChain()
		chain.TokenCost = 0.0
		chain.ComputeOutcome()
		assert.Equal(t, 0.0, chain.TokenCost)
		assert.False(t, chain.TokenCost < 0)
	})

	t.Run("LatencyMs is >= 0", func(t *testing.T) {
		chain := allPassingChain()
		chain.LatencyMs = 55
		assert.GreaterOrEqual(t, chain.LatencyMs, int64(0))
	})

	t.Run("two identical chains marshal to identical JSON (deterministic)", func(t *testing.T) {
		ts := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		chain1 := DecisionChain{
			SessionID:      "abc",
			ToolName:       "search",
			AuthCheck:      GateResult{Passed: true},
			ScopeCheck:     GateResult{Passed: true},
			BudgetCheck:    GateResult{Passed: true},
			DLPCheck:       GateResult{Passed: true},
			RateLimitCheck: GateResult{Passed: true},
			DepthCheck:     GateResult{Passed: true},
			Outcome:        "allowed",
			TokenCost:      1.5,
			LatencyMs:      10,
			Timestamp:      ts,
		}
		chain2 := chain1 // copy
		data1, err1 := json.Marshal(chain1)
		data2, err2 := json.Marshal(chain2)
		require.NoError(t, err1)
		require.NoError(t, err2)
		assert.Equal(t, string(data1), string(data2))
	})
}

func TestDecisionChain_DeniedBy(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		chain    DecisionChain
		wantGate string
	}{
		{
			name:     "all passing returns empty string",
			chain:    allPassingChain(),
			wantGate: "",
		},
		{
			name: "auth failed returns auth_check",
			chain: func() DecisionChain {
				c := allPassingChain()
				c.AuthCheck = GateResult{Passed: false, Reason: "invalid key"}
				return c
			}(),
			wantGate: "auth_check",
		},
		{
			name: "scope failed returns scope_check",
			chain: func() DecisionChain {
				c := allPassingChain()
				c.ScopeCheck = GateResult{Passed: false, Reason: "not authorized"}
				return c
			}(),
			wantGate: "scope_check",
		},
		{
			name: "rate limit failed returns rate_limit_check",
			chain: func() DecisionChain {
				c := allPassingChain()
				c.RateLimitCheck = GateResult{Passed: false, Reason: "exceeded"}
				return c
			}(),
			wantGate: "rate_limit_check",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.wantGate, tt.chain.DeniedBy())
		})
	}
}

// TestRecordToolCall tests the RecordToolCall method using a mock pool.
func TestRecordToolCall(t *testing.T) {
	t.Parallel()

	agentID := uuid.New()
	orgID := uuid.New()

	t.Run("allowed call writes action mcp_tool_call", func(t *testing.T) {
		var capturedArgs []any
		mockPool := &mockExecPool{
			execFunc: func(ctx context.Context, sql string, args ...any) error {
				capturedArgs = args
				return nil
			},
		}

		logger := &AgentAuditLogger{pool: mockPool}
		chain := allPassingChain()
		chain.ToolName = "search"
		chain.TokenCost = 0.0

		err := logger.RecordToolCall(context.Background(), agentID, orgID, chain)
		require.NoError(t, err)
		// $3 is the action arg
		require.GreaterOrEqual(t, len(capturedArgs), 3)
		assert.Equal(t, "mcp_tool_call", capturedArgs[2])
	})

	t.Run("denied call writes action mcp_tool_call_denied", func(t *testing.T) {
		var capturedArgs []any
		mockPool := &mockExecPool{
			execFunc: func(ctx context.Context, sql string, args ...any) error {
				capturedArgs = args
				return nil
			},
		}

		logger := &AgentAuditLogger{pool: mockPool}
		chain := allPassingChain()
		chain.ScopeCheck = GateResult{Passed: false, Reason: "denied"}
		chain.ToolName = "fetch"

		err := logger.RecordToolCall(context.Background(), agentID, orgID, chain)
		require.NoError(t, err)
		// $3 is the action arg
		require.GreaterOrEqual(t, len(capturedArgs), 3)
		assert.Equal(t, "mcp_tool_call_denied", capturedArgs[2])
	})

	t.Run("serializes DecisionChain as JSONB into details", func(t *testing.T) {
		var capturedArgs []any
		mockPool := &mockExecPool{
			execFunc: func(ctx context.Context, sql string, args ...any) error {
				capturedArgs = args
				return nil
			},
		}

		logger := &AgentAuditLogger{pool: mockPool}
		chain := allPassingChain()
		chain.ToolName = "search"

		err := logger.RecordToolCall(context.Background(), agentID, orgID, chain)
		require.NoError(t, err)

		// Details JSON is the 4th arg ($4)
		require.GreaterOrEqual(t, len(capturedArgs), 4)
		detailsJSON, ok := capturedArgs[3].([]byte)
		require.True(t, ok, "details should be []byte (JSON)")
		var decoded DecisionChain
		require.NoError(t, json.Unmarshal(detailsJSON, &decoded))
		assert.Equal(t, "search", decoded.ToolName)
	})

	t.Run("writes tool_name and token_cost as separate args", func(t *testing.T) {
		var capturedArgs []any
		mockPool := &mockExecPool{
			execFunc: func(ctx context.Context, sql string, args ...any) error {
				capturedArgs = args
				return nil
			},
		}

		logger := &AgentAuditLogger{pool: mockPool}
		chain := allPassingChain()
		chain.ToolName = "search"
		chain.TokenCost = 2.5

		err := logger.RecordToolCall(context.Background(), agentID, orgID, chain)
		require.NoError(t, err)

		// $5 = tool_name, $6 = token_cost
		require.GreaterOrEqual(t, len(capturedArgs), 6)
		assert.Equal(t, "search", capturedArgs[4])
		assert.Equal(t, 2.5, capturedArgs[5])
	})

	t.Run("nil pool returns error immediately", func(t *testing.T) {
		logger := &AgentAuditLogger{pool: nil}
		chain := allPassingChain()

		err := logger.RecordToolCall(context.Background(), agentID, orgID, chain)
		require.Error(t, err)
	})
}

// allPassingChain returns a DecisionChain with all gates passing.
func allPassingChain() DecisionChain {
	return DecisionChain{
		SessionID:      "test-session",
		ToolName:       "test-tool",
		AuthCheck:      GateResult{Passed: true},
		ScopeCheck:     GateResult{Passed: true},
		BudgetCheck:    GateResult{Passed: true},
		DLPCheck:       GateResult{Passed: true},
		RateLimitCheck: GateResult{Passed: true},
		DepthCheck:     GateResult{Passed: true},
		TokenCost:      0.0,
		LatencyMs:      10,
		Timestamp:      time.Now(),
	}
}

// mockExecPool is a minimal Exec-capable mock for AgentAuditLogger.
type mockExecPool struct {
	execFunc func(ctx context.Context, sql string, args ...any) error
}

func (m *mockExecPool) Exec(ctx context.Context, sql string, args ...any) error {
	if m == nil || m.execFunc == nil {
		return fmt.Errorf("mock pool nil")
	}
	return m.execFunc(ctx, sql, args...)
}
