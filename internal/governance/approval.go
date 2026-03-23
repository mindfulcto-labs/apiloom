package governance

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// ApprovalStatus tracks the lifecycle state of a pending approval.
type ApprovalStatus string

const (
	// ApprovalPending is the initial state; awaiting human decision.
	ApprovalPending ApprovalStatus = "pending"
	// ApprovalApproved means the action was approved for execution.
	ApprovalApproved ApprovalStatus = "approved"
	// ApprovalRejected means the action was denied by a human reviewer.
	ApprovalRejected ApprovalStatus = "rejected"
	// ApprovalExpired means the approval window passed without a decision.
	ApprovalExpired ApprovalStatus = "expired"
)

// approvalTTL is how long a pending approval remains valid.
const approvalTTL = 24 * time.Hour

// PendingApproval represents a high-risk agent action awaiting human review.
type PendingApproval struct {
	ID          uuid.UUID      `json:"id"`
	OrgID       uuid.UUID      `json:"org_id"`
	AgentID     uuid.UUID      `json:"agent_id"`
	ActionType  ActionType     `json:"action_type"`
	ResourceID  string         `json:"resource_id"`
	RiskLevel   RiskLevel      `json:"risk_level"`
	RequestedBy string         `json:"requested_by"`
	Status      ApprovalStatus `json:"status"`
	Reason      string         `json:"reason"`
	DecidedBy   *string        `json:"decided_by,omitempty"`
	DecidedAt   *time.Time     `json:"decided_at,omitempty"`
	ExpiresAt   time.Time      `json:"expires_at"`
	CreatedAt   time.Time      `json:"created_at"`
}

// ApprovalStore manages pending approvals for high-risk agent actions.
type ApprovalStore interface {
	// Create persists a new PendingApproval and returns it with a generated ID.
	Create(ctx context.Context, a *PendingApproval) (*PendingApproval, error)
	// Get retrieves an approval by ID; returns ErrNotFound if missing.
	Get(ctx context.Context, id uuid.UUID) (*PendingApproval, error)
	// Decide transitions an approval from pending to approved/rejected.
	// Returns ErrForbidden if already decided, ErrNotFound if not found.
	Decide(ctx context.Context, id uuid.UUID, status ApprovalStatus, decidedBy string) error
	// ListPending returns all pending (only) approvals for an org, newest first.
	ListPending(ctx context.Context, orgID uuid.UUID) ([]*PendingApproval, error)
}

// ApprovalURL returns the REST URL for a specific approval.
func ApprovalURL(baseURL string, approvalID uuid.UUID) string {
	return baseURL + "/api/v1/approvals/" + approvalID.String()
}

// MemoryApprovalStore is a thread-safe in-memory ApprovalStore for unit testing.
type MemoryApprovalStore struct {
	mu        sync.RWMutex
	approvals map[uuid.UUID]*PendingApproval
}

// NewMemoryApprovalStore creates an empty MemoryApprovalStore.
func NewMemoryApprovalStore() *MemoryApprovalStore {
	return &MemoryApprovalStore{
		approvals: make(map[uuid.UUID]*PendingApproval),
	}
}

// Create stores the approval with a new UUID and default fields set.
func (s *MemoryApprovalStore) Create(_ context.Context, a *PendingApproval) (*PendingApproval, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now().UTC()
	copy := *a
	copy.ID = uuid.New()
	copy.Status = ApprovalPending
	copy.CreatedAt = now
	copy.ExpiresAt = now.Add(approvalTTL)

	s.approvals[copy.ID] = &copy
	result := copy
	return &result, nil
}

// Get retrieves an approval by ID.
func (s *MemoryApprovalStore) Get(_ context.Context, id uuid.UUID) (*PendingApproval, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	a, ok := s.approvals[id]
	if !ok {
		return nil, fmt.Errorf("approval %s: %w", id, domain.ErrNotFound)
	}
	copy := *a
	return &copy, nil
}

// Decide transitions an approval from pending to the given status.
func (s *MemoryApprovalStore) Decide(_ context.Context, id uuid.UUID, status ApprovalStatus, decidedBy string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	a, ok := s.approvals[id]
	if !ok {
		return fmt.Errorf("approval %s: %w", id, domain.ErrNotFound)
	}

	if a.Status != ApprovalPending {
		return fmt.Errorf("approval %s already decided (status=%s): %w", id, a.Status, domain.ErrForbidden)
	}

	if time.Now().After(a.ExpiresAt) {
		a.Status = ApprovalExpired
		return fmt.Errorf("approval %s has expired: %w", id, domain.ErrNotFound)
	}

	now := time.Now().UTC()
	a.Status = status
	a.DecidedBy = &decidedBy
	a.DecidedAt = &now
	return nil
}

// ListPending returns all approvals in pending status for the given org, newest first.
func (s *MemoryApprovalStore) ListPending(_ context.Context, orgID uuid.UUID) ([]*PendingApproval, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []*PendingApproval
	for _, a := range s.approvals {
		if a.OrgID == orgID && a.Status == ApprovalPending {
			copy := *a
			result = append(result, &copy)
		}
	}

	// Sort newest first (by CreatedAt desc).
	for i := 0; i < len(result); i++ {
		for j := i + 1; j < len(result); j++ {
			if result[j].CreatedAt.After(result[i].CreatedAt) {
				result[i], result[j] = result[j], result[i]
			}
		}
	}

	return result, nil
}

// PostgresApprovalStore is a production ApprovalStore backed by PostgreSQL.
type PostgresApprovalStore struct {
	pool    *pgxpool.Pool
	timeout time.Duration
}

// NewPostgresApprovalStore creates a PostgresApprovalStore with a 5-second query timeout.
func NewPostgresApprovalStore(pool *pgxpool.Pool) *PostgresApprovalStore {
	return &PostgresApprovalStore{
		pool:    pool,
		timeout: 5 * time.Second,
	}
}

// Create inserts a new pending approval into the database.
func (s *PostgresApprovalStore) Create(ctx context.Context, a *PendingApproval) (*PendingApproval, error) {
	queryCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	var created PendingApproval
	err := s.pool.QueryRow(queryCtx, `
		INSERT INTO pending_approvals
			(org_id, agent_id, action_type, resource_id, risk_level, requested_by, reason)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, org_id, agent_id, action_type, resource_id, risk_level,
		          requested_by, status, reason, expires_at, created_at`,
		a.OrgID, a.AgentID, string(a.ActionType), a.ResourceID,
		a.RiskLevel.String(), a.RequestedBy, a.Reason,
	).Scan(
		&created.ID, &created.OrgID, &created.AgentID,
		&created.ActionType, &created.ResourceID, &created.RiskLevel,
		&created.RequestedBy, &created.Status, &created.Reason,
		&created.ExpiresAt, &created.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("creating pending approval: %w", err)
	}
	return &created, nil
}

// Get retrieves an approval by ID.
func (s *PostgresApprovalStore) Get(ctx context.Context, id uuid.UUID) (*PendingApproval, error) {
	queryCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	var a PendingApproval
	err := s.pool.QueryRow(queryCtx, `
		SELECT id, org_id, agent_id, action_type, resource_id, risk_level,
		       requested_by, status, reason, decided_by, decided_at, expires_at, created_at
		FROM pending_approvals WHERE id = $1`, id,
	).Scan(
		&a.ID, &a.OrgID, &a.AgentID,
		&a.ActionType, &a.ResourceID, &a.RiskLevel,
		&a.RequestedBy, &a.Status, &a.Reason,
		&a.DecidedBy, &a.DecidedAt, &a.ExpiresAt, &a.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("getting approval %s: %w", id, domain.ErrNotFound)
	}
	return &a, nil
}

// Decide transitions the approval status in the database.
func (s *PostgresApprovalStore) Decide(ctx context.Context, id uuid.UUID, status ApprovalStatus, decidedBy string) error {
	queryCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	tag, err := s.pool.Exec(queryCtx, `
		UPDATE pending_approvals
		SET status = $1, decided_by = $2, decided_at = NOW(), updated_at = NOW()
		WHERE id = $3 AND status = 'pending' AND expires_at > NOW()`,
		string(status), decidedBy, id,
	)
	if err != nil {
		return fmt.Errorf("deciding approval %s: %w", id, err)
	}
	if tag.RowsAffected() == 0 {
		// Could be: not found, already decided, or expired.
		// Check which case it is.
		existing, getErr := s.Get(queryCtx, id)
		if getErr != nil {
			return fmt.Errorf("approval %s: %w", id, domain.ErrNotFound)
		}
		if existing.Status != ApprovalPending {
			return fmt.Errorf("approval %s already decided: %w", id, domain.ErrForbidden)
		}
		return fmt.Errorf("approval %s has expired: %w", id, domain.ErrNotFound)
	}
	return nil
}

// ListPending returns all pending approvals for an org, ordered by created_at desc.
func (s *PostgresApprovalStore) ListPending(ctx context.Context, orgID uuid.UUID) ([]*PendingApproval, error) {
	queryCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	rows, err := s.pool.Query(queryCtx, `
		SELECT id, org_id, agent_id, action_type, resource_id, risk_level,
		       requested_by, status, reason, decided_by, decided_at, expires_at, created_at
		FROM pending_approvals
		WHERE org_id = $1 AND status = 'pending'
		ORDER BY created_at DESC`, orgID,
	)
	if err != nil {
		return nil, fmt.Errorf("listing pending approvals: %w", err)
	}
	defer rows.Close()

	var result []*PendingApproval
	for rows.Next() {
		var a PendingApproval
		if err := rows.Scan(
			&a.ID, &a.OrgID, &a.AgentID,
			&a.ActionType, &a.ResourceID, &a.RiskLevel,
			&a.RequestedBy, &a.Status, &a.Reason,
			&a.DecidedBy, &a.DecidedAt, &a.ExpiresAt, &a.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning approval row: %w", err)
		}
		result = append(result, &a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating approval rows: %w", err)
	}
	return result, nil
}
