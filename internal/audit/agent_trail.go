// Package audit provides append-only audit logging for agent actions.
package audit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AgentAuditEntry represents a single audit log entry for an agent action.
type AgentAuditEntry struct {
	ID        uuid.UUID       `json:"id"`
	AgentID   uuid.UUID       `json:"agent_id"`
	OrgID     uuid.UUID       `json:"org_id"`
	Action    string          `json:"action"`
	Details   json.RawMessage `json:"details,omitempty"`
	IP        string          `json:"ip,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

// execPool abstracts the Exec method of pgxpool.Pool for testability.
// This allows AgentAuditLogger to be tested without a real Postgres connection.
type execPool interface {
	Exec(ctx context.Context, sql string, args ...any) error
}

// AgentAuditLogger provides append-only audit logging backed by Postgres.
type AgentAuditLogger struct {
	pool execPool
}

// pgxPoolAdapter adapts *pgxpool.Pool to execPool by wrapping Exec.
type pgxPoolAdapter struct {
	p *pgxpool.Pool
}

func (a *pgxPoolAdapter) Exec(ctx context.Context, sql string, args ...any) error {
	_, err := a.p.Exec(ctx, sql, args...)
	return err
}

// NewAgentAuditLogger creates a new audit logger backed by the given connection pool.
func NewAgentAuditLogger(pool *pgxpool.Pool) *AgentAuditLogger {
	return &AgentAuditLogger{pool: &pgxPoolAdapter{p: pool}}
}

// RecordAgentAction appends an audit entry. The entry ID and CreatedAt are set by the database.
func (l *AgentAuditLogger) RecordAgentAction(ctx context.Context, entry AgentAuditEntry) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if entry.AgentID == uuid.Nil {
		return fmt.Errorf("agent_id is required for audit entry")
	}
	if entry.Action == "" {
		return fmt.Errorf("action is required for audit entry")
	}

	// Use the underlying pgxpool.Pool for QueryRow (execPool only has Exec).
	adapter, ok := l.pool.(*pgxPoolAdapter)
	if !ok {
		return fmt.Errorf("RecordAgentAction requires pgxPoolAdapter, got %T", l.pool)
	}

	err := adapter.p.QueryRow(ctx,
		`INSERT INTO agent_audit_log (agent_id, org_id, action, details, ip)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, created_at`,
		entry.AgentID, entry.OrgID, entry.Action, entry.Details, entry.IP,
	).Scan(&entry.ID, &entry.CreatedAt)
	if err != nil {
		return fmt.Errorf("recording agent audit entry: %w", err)
	}
	return nil
}

// AuditListParams holds query parameters for listing audit entries.
type AuditListParams struct {
	AgentID uuid.UUID
	From    *time.Time
	To      *time.Time
	Cursor  string
	Limit   int
}

// EffectiveLimit returns the capped limit.
func (p AuditListParams) EffectiveLimit() int {
	if p.Limit <= 0 {
		return 20
	}
	if p.Limit > 100 {
		return 100
	}
	return p.Limit
}

// AuditPage is a paginated response of audit entries.
type AuditPage struct {
	Data       []AgentAuditEntry `json:"data"`
	NextCursor string            `json:"next_cursor,omitempty"`
	HasMore    bool              `json:"has_more"`
}

// ListAuditTrail returns paginated audit entries for an agent, optionally filtered by time range.
func (l *AgentAuditLogger) ListAuditTrail(ctx context.Context, params AuditListParams) (*AuditPage, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	adapter, ok := l.pool.(*pgxPoolAdapter)
	if !ok {
		return nil, fmt.Errorf("ListAuditTrail requires pgxPoolAdapter, got %T", l.pool)
	}

	limit := params.EffectiveLimit()
	args := []any{params.AgentID, limit + 1}
	query := `SELECT id, agent_id, org_id, action, details, ip, created_at
		 FROM agent_audit_log WHERE agent_id = $1`

	argIdx := 3
	if params.From != nil {
		query += fmt.Sprintf(" AND created_at >= $%d", argIdx)
		args = append(args, *params.From)
		argIdx++
	}
	if params.To != nil {
		query += fmt.Sprintf(" AND created_at <= $%d", argIdx)
		args = append(args, *params.To)
		argIdx++
	}
	if params.Cursor != "" {
		cursorID, err := uuid.Parse(params.Cursor)
		if err != nil {
			return nil, fmt.Errorf("invalid cursor: %w", err)
		}
		query += fmt.Sprintf(" AND id > $%d", argIdx)
		args = append(args, cursorID)
		argIdx++ //nolint:ineffassign
	}

	query += " ORDER BY created_at DESC, id DESC LIMIT $2"

	rows, err := adapter.p.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying audit trail: %w", err)
	}
	defer rows.Close()

	entries := make([]AgentAuditEntry, 0, limit)
	for rows.Next() {
		var e AgentAuditEntry
		if scanErr := rows.Scan(&e.ID, &e.AgentID, &e.OrgID, &e.Action, &e.Details, &e.IP, &e.CreatedAt); scanErr != nil {
			// Handle NULL ip column.
			if errors.Is(scanErr, pgx.ErrNoRows) {
				continue
			}
			return nil, fmt.Errorf("scanning audit entry: %w", scanErr)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating audit entries: %w", err)
	}

	hasMore := len(entries) > limit
	if hasMore {
		entries = entries[:limit]
	}

	var nextCursor string
	if hasMore && len(entries) > 0 {
		nextCursor = entries[len(entries)-1].ID.String()
	}

	return &AuditPage{
		Data:       entries,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// --- AGT-09: Decision Chain ---

// GateResult captures the outcome of one enforcement gate.
type GateResult struct {
	Passed bool   `json:"passed"`
	Reason string `json:"reason,omitempty"` // non-empty when Passed=false
}

// DecisionChain is the full enforcement decision record for one MCP tool call.
// It is stored as JSONB in agent_audit_log.details under action "mcp_tool_call".
type DecisionChain struct {
	SessionID      string     `json:"session_id"`
	ToolName       string     `json:"tool_name"`
	AuthCheck      GateResult `json:"auth_check"`
	ScopeCheck     GateResult `json:"scope_check"`
	BudgetCheck    GateResult `json:"budget_check"`
	DLPCheck       GateResult `json:"dlp_check"`
	RateLimitCheck GateResult `json:"rate_limit_check"`
	DepthCheck     GateResult `json:"depth_check"`
	Outcome        string     `json:"outcome"` // "allowed" or "denied"
	TokenCost      float64    `json:"token_cost"`  // 0.0 for non-AI tools
	LatencyMs      int64      `json:"latency_ms"`
	Timestamp      time.Time  `json:"timestamp"`
}

// DeniedBy returns the name of the first gate that failed, or "" if all passed.
func (d *DecisionChain) DeniedBy() string {
	if !d.AuthCheck.Passed {
		return "auth_check"
	}
	if !d.ScopeCheck.Passed {
		return "scope_check"
	}
	if !d.BudgetCheck.Passed {
		return "budget_check"
	}
	if !d.DLPCheck.Passed {
		return "dlp_check"
	}
	if !d.RateLimitCheck.Passed {
		return "rate_limit_check"
	}
	if !d.DepthCheck.Passed {
		return "depth_check"
	}
	return ""
}

// ComputeOutcome sets Outcome to "allowed" or "denied" based on gate results.
// Call before marshaling to ensure Outcome reflects current gate state.
func (d *DecisionChain) ComputeOutcome() {
	if d.DeniedBy() == "" {
		d.Outcome = "allowed"
	} else {
		d.Outcome = "denied"
	}
}

// RecordToolCall appends a full decision-chain audit entry for one MCP tool call.
// action is "mcp_tool_call" or "mcp_tool_call_denied" depending on chain.Outcome.
func (l *AgentAuditLogger) RecordToolCall(ctx context.Context, agentID, orgID uuid.UUID, chain DecisionChain) error {
	if l.pool == nil {
		return fmt.Errorf("audit pool is nil")
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	chain.ComputeOutcome()

	action := "mcp_tool_call"
	if chain.Outcome == "denied" {
		action = "mcp_tool_call_denied"
	}

	details, err := json.Marshal(chain)
	if err != nil {
		return fmt.Errorf("marshaling decision chain: %w", err)
	}

	if err := l.pool.Exec(ctx,
		`INSERT INTO agent_audit_log (agent_id, org_id, action, details, tool_name, token_cost)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		agentID, orgID, action, details, chain.ToolName, chain.TokenCost,
	); err != nil {
		return fmt.Errorf("recording tool call audit entry: %w", err)
	}
	return nil
}
