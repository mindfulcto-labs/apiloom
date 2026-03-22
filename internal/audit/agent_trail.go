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

// AgentAuditLogger provides append-only audit logging backed by Postgres.
type AgentAuditLogger struct {
	pool *pgxpool.Pool
}

// NewAgentAuditLogger creates a new audit logger backed by the given connection pool.
func NewAgentAuditLogger(pool *pgxpool.Pool) *AgentAuditLogger {
	return &AgentAuditLogger{pool: pool}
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

	err := l.pool.QueryRow(ctx,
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

	rows, err := l.pool.Query(ctx, query, args...)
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
