package audit

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ChainVerifier verifies the integrity of the immutable audit log hash chain.
type ChainVerifier struct {
	pool *pgxpool.Pool
}

// NewChainVerifier creates a new chain verifier.
func NewChainVerifier(pool *pgxpool.Pool) *ChainVerifier {
	return &ChainVerifier{pool: pool}
}

// VerifyChain checks the hash chain integrity of the given entries (ordered by
// created_at ASC). Returns (true, -1) if valid, or (false, index) where index
// is the position of the first entry whose hash does not match the recomputed value.
func VerifyChain(entries []ImmutableAuditEntry) (bool, int) {
	if len(entries) == 0 {
		return true, -1
	}

	prevHash := genesisHash()
	for i, entry := range entries {
		detailsStr := string(entry.Details)
		if detailsStr == "" {
			detailsStr = "null"
		}
		expected := ComputeHash(entry.ID.String(), entry.Action, detailsStr, prevHash)
		if entry.PrevHash != expected {
			return false, i
		}
		prevHash = entry.PrevHash
	}
	return true, -1
}

// VerifyFromDB fetches entries for an org within the given time range and
// verifies their hash chain integrity. Returns (valid, brokenAt, error).
// A brokenAt value of -1 means the chain is intact.
func (v *ChainVerifier) VerifyFromDB(ctx context.Context, orgID uuid.UUID, from, to time.Time) (bool, int, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	rows, err := v.pool.Query(ctx,
		`SELECT id, org_id, actor_type, actor_id, action, resource_type, resource_id,
		        details, ip, prev_hash, created_at
		 FROM immutable_audit_log
		 WHERE org_id = $1 AND created_at >= $2 AND created_at <= $3
		 ORDER BY created_at ASC, id ASC`,
		orgID, from, to,
	)
	if err != nil {
		return false, -1, fmt.Errorf("querying immutable audit log for verification: %w", err)
	}
	defer rows.Close()

	var entries []ImmutableAuditEntry
	for rows.Next() {
		var e ImmutableAuditEntry
		if err := rows.Scan(
			&e.ID, &e.OrgID, &e.ActorType, &e.ActorID, &e.Action,
			&e.ResourceType, &e.ResourceID, &e.Details, &e.IP, &e.PrevHash, &e.CreatedAt,
		); err != nil {
			return false, -1, fmt.Errorf("scanning immutable audit entry: %w", err)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return false, -1, fmt.Errorf("iterating immutable audit entries: %w", err)
	}

	valid, brokenAt := VerifyChain(entries)
	return valid, brokenAt, nil
}

// ImmutableAuditListParams holds query parameters for listing immutable audit entries.
type ImmutableAuditListParams struct {
	OrgID  uuid.UUID
	From   *time.Time
	To     *time.Time
	Cursor string
	Limit  int
}

// EffectiveLimit returns the capped limit.
func (p ImmutableAuditListParams) EffectiveLimit() int {
	if p.Limit <= 0 {
		return 20
	}
	if p.Limit > 100 {
		return 100
	}
	return p.Limit
}

// ImmutableAuditPage is a paginated response of immutable audit entries.
type ImmutableAuditPage struct {
	Data       []ImmutableAuditEntry `json:"data"`
	NextCursor string                `json:"next_cursor,omitempty"`
	HasMore    bool                  `json:"has_more"`
}

// ListImmutableAudit returns paginated immutable audit entries for an org.
func ListImmutableAudit(ctx context.Context, pool *pgxpool.Pool, params ImmutableAuditListParams) (*ImmutableAuditPage, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	limit := params.EffectiveLimit()
	args := []any{params.OrgID, limit + 1}
	query := `SELECT id, org_id, actor_type, actor_id, action, resource_type, resource_id,
	                 details, ip, prev_hash, created_at
	          FROM immutable_audit_log WHERE org_id = $1`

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
		query += fmt.Sprintf(" AND id < $%d", argIdx)
		args = append(args, cursorID)
		argIdx++ //nolint:ineffassign
	}

	query += " ORDER BY created_at DESC, id DESC LIMIT $2"

	rows, err := pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying immutable audit log: %w", err)
	}
	defer rows.Close()

	entries := make([]ImmutableAuditEntry, 0, limit)
	for rows.Next() {
		var e ImmutableAuditEntry
		if err := rows.Scan(
			&e.ID, &e.OrgID, &e.ActorType, &e.ActorID, &e.Action,
			&e.ResourceType, &e.ResourceID, &e.Details, &e.IP, &e.PrevHash, &e.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning immutable audit entry: %w", err)
		}
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating immutable audit entries: %w", err)
	}

	hasMore := len(entries) > limit
	if hasMore {
		entries = entries[:limit]
	}

	var nextCursor string
	if hasMore && len(entries) > 0 {
		nextCursor = entries[len(entries)-1].ID.String()
	}

	return &ImmutableAuditPage{
		Data:       entries,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}
