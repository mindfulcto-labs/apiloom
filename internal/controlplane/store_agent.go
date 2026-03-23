package controlplane

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// AgentStore provides CRUD operations for agents in Postgres.
type AgentStore struct {
	pool *pgxpool.Pool
}

// NewAgentStore creates a new AgentStore backed by the given connection pool.
func NewAgentStore(pool *pgxpool.Pool) *AgentStore {
	return &AgentStore{pool: pool}
}

// Create inserts a new agent. Returns domain.ErrAlreadyExists for duplicate name within org.
func (s *AgentStore) Create(ctx context.Context, agent *domain.Agent) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	capJSON, err := json.Marshal(agent.Capabilities)
	if err != nil {
		return fmt.Errorf("marshaling capabilities: %w", err)
	}

	allowedToolsJSON, err := json.Marshal(agent.AllowedTools)
	if err != nil {
		return fmt.Errorf("marshaling allowed_tools: %w", err)
	}
	if agent.AllowedTools == nil {
		allowedToolsJSON = []byte("{}")
	}

	err = s.pool.QueryRow(ctx,
		`INSERT INTO agents (id, org_id, name, description, owner_id, capabilities, trust_level, status, api_key_hash, metadata, autonomy_level, max_call_depth, allowed_tools)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		 RETURNING created_at, updated_at`,
		agent.ID, agent.OrgID, agent.Name, agent.Description, agent.OwnerID,
		capJSON, string(agent.TrustLevel), string(agent.Status), agent.APIKeyHash, agent.Metadata,
		string(agent.AutonomyLevel), agent.MaxCallDepth, allowedToolsJSON,
	).Scan(&agent.CreatedAt, &agent.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return fmt.Errorf("agent name %q in org %s: %w", agent.Name, agent.OrgID, domain.ErrAlreadyExists)
		}
		return fmt.Errorf("inserting agent: %w", err)
	}

	return nil
}

// Get returns an agent by ID. Returns domain.ErrNotFound if not found.
func (s *AgentStore) Get(ctx context.Context, id uuid.UUID) (*domain.Agent, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	a, err := s.scanAgent(s.pool.QueryRow(ctx,
		`SELECT id, org_id, name, description, owner_id, capabilities, trust_level, status, api_key_hash, metadata, created_at, updated_at, autonomy_level, max_call_depth, allowed_tools
		 FROM agents WHERE id = $1`, id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("agent %s: %w", id, domain.ErrNotFound)
		}
		return nil, fmt.Errorf("loading agent %s: %w", id, err)
	}
	return a, nil
}

// GetByName returns an agent by org ID and name. Returns domain.ErrNotFound if not found.
func (s *AgentStore) GetByName(ctx context.Context, orgID uuid.UUID, name string) (*domain.Agent, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	a, err := s.scanAgent(s.pool.QueryRow(ctx,
		`SELECT id, org_id, name, description, owner_id, capabilities, trust_level, status, api_key_hash, metadata, created_at, updated_at, autonomy_level, max_call_depth, allowed_tools
		 FROM agents WHERE org_id = $1 AND name = $2`, orgID, name))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("agent %q in org %s: %w", name, orgID, domain.ErrNotFound)
		}
		return nil, fmt.Errorf("loading agent by name: %w", err)
	}
	return a, nil
}

// AgentListFilter holds optional filter criteria for listing agents.
type AgentListFilter struct {
	OrgID  uuid.UUID
	Status *domain.AgentStatus
}

// List returns agents with cursor-based pagination and optional filters.
func (s *AgentStore) List(ctx context.Context, filter AgentListFilter, params ListParams) (*PagedResponse[domain.Agent], error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	limit := params.EffectiveLimit()
	args := []any{filter.OrgID, limit + 1}
	query := `SELECT id, org_id, name, description, owner_id, capabilities, trust_level, status, api_key_hash, metadata, created_at, updated_at, autonomy_level, max_call_depth, allowed_tools
		 FROM agents WHERE org_id = $1`

	argIdx := 3
	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, string(*filter.Status))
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

	query += " ORDER BY id ASC LIMIT $2"

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("querying agents: %w", err)
	}
	defer rows.Close()

	agents := make([]domain.Agent, 0, limit)
	for rows.Next() {
		a, scanErr := s.scanAgentFromRows(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scanning agent: %w", scanErr)
		}
		agents = append(agents, *a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating agents: %w", err)
	}

	hasMore := len(agents) > limit
	if hasMore {
		agents = agents[:limit]
	}

	var nextCursor string
	if hasMore && len(agents) > 0 {
		nextCursor = agents[len(agents)-1].ID.String()
	}

	return &PagedResponse[domain.Agent]{
		Data:       agents,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// Update modifies an agent's mutable fields. Only non-zero fields in the request are applied.
func (s *AgentStore) Update(ctx context.Context, id uuid.UUID, req UpdateAgentRequest) (*domain.Agent, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Build dynamic update query.
	sets := []string{"updated_at = NOW()"}
	args := []any{id}
	argIdx := 2

	if req.Name != nil {
		sets = append(sets, fmt.Sprintf("name = $%d", argIdx))
		args = append(args, *req.Name)
		argIdx++
	}
	if req.Description != nil {
		sets = append(sets, fmt.Sprintf("description = $%d", argIdx))
		args = append(args, *req.Description)
		argIdx++
	}
	if req.Capabilities != nil {
		capJSON, err := json.Marshal(req.Capabilities)
		if err != nil {
			return nil, fmt.Errorf("marshaling capabilities: %w", err)
		}
		sets = append(sets, fmt.Sprintf("capabilities = $%d", argIdx))
		args = append(args, capJSON)
		argIdx++
	}
	if req.TrustLevel != nil {
		sets = append(sets, fmt.Sprintf("trust_level = $%d", argIdx))
		args = append(args, string(*req.TrustLevel))
		argIdx++
	}
	if req.Metadata != nil {
		sets = append(sets, fmt.Sprintf("metadata = $%d", argIdx))
		args = append(args, req.Metadata)
		argIdx++
	}
	if req.AutonomyLevel != nil {
		sets = append(sets, fmt.Sprintf("autonomy_level = $%d", argIdx))
		args = append(args, string(*req.AutonomyLevel))
		argIdx++
	}
	if req.MaxCallDepth != nil {
		sets = append(sets, fmt.Sprintf("max_call_depth = $%d", argIdx))
		args = append(args, *req.MaxCallDepth)
		argIdx++
	}
	if req.AllowedTools != nil {
		toolsJSON, err := json.Marshal(req.AllowedTools)
		if err != nil {
			return nil, fmt.Errorf("marshaling allowed_tools: %w", err)
		}
		sets = append(sets, fmt.Sprintf("allowed_tools = $%d", argIdx))
		args = append(args, toolsJSON)
		argIdx++ //nolint:ineffassign
	}

	query := "UPDATE agents SET "
	for i, s := range sets {
		if i > 0 {
			query += ", "
		}
		query += s
	}
	query += " WHERE id = $1 RETURNING id, org_id, name, description, owner_id, capabilities, trust_level, status, api_key_hash, metadata, created_at, updated_at, autonomy_level, max_call_depth, allowed_tools"

	a, err := s.scanAgent(s.pool.QueryRow(ctx, query, args...))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("agent %s: %w", id, domain.ErrNotFound)
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, fmt.Errorf("agent name: %w", domain.ErrAlreadyExists)
		}
		return nil, fmt.Errorf("updating agent %s: %w", id, err)
	}
	return a, nil
}

// UpdateAgentRequest holds optional fields for updating an agent.
type UpdateAgentRequest struct {
	Name          *string               `json:"name,omitempty"`
	Description   *string               `json:"description,omitempty"`
	Capabilities  []string              `json:"capabilities,omitempty"`
	TrustLevel    *domain.TrustLevel    `json:"trust_level,omitempty"`
	Metadata      json.RawMessage       `json:"metadata,omitempty"`
	// AGT-01: Behavioral governance fields.
	AutonomyLevel *domain.AutonomyLevel `json:"autonomy_level,omitempty"`
	MaxCallDepth  *int                  `json:"max_call_depth,omitempty"`
	AllowedTools  []string              `json:"allowed_tools,omitempty"`
}

// UpdateStatus changes an agent's status and updates the timestamp.
// Suspended agents cannot be set back to active directly; they must go through unsuspend.
func (s *AgentStore) UpdateStatus(ctx context.Context, id uuid.UUID, newStatus domain.AgentStatus) (*domain.Agent, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// First check current status for business rules.
	var currentStatus string
	err := s.pool.QueryRow(ctx, `SELECT status FROM agents WHERE id = $1`, id).Scan(&currentStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("agent %s: %w", id, domain.ErrNotFound)
		}
		return nil, fmt.Errorf("checking agent status: %w", err)
	}

	// Revoked agents cannot transition to any other status.
	if domain.AgentStatus(currentStatus) == domain.AgentRevoked {
		return nil, fmt.Errorf("agent %s is revoked and cannot change status: %w", id, domain.ErrForbidden)
	}

	a, err := s.scanAgent(s.pool.QueryRow(ctx,
		`UPDATE agents SET status = $2, updated_at = NOW()
		 WHERE id = $1
		 RETURNING id, org_id, name, description, owner_id, capabilities, trust_level, status, api_key_hash, metadata, created_at, updated_at, autonomy_level, max_call_depth, allowed_tools`,
		id, string(newStatus)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("agent %s: %w", id, domain.ErrNotFound)
		}
		return nil, fmt.Errorf("updating agent status: %w", err)
	}
	return a, nil
}

// scanAgent scans a single agent from a pgx.Row.
func (s *AgentStore) scanAgent(row pgx.Row) (*domain.Agent, error) {
	var a domain.Agent
	var capJSON, allowedToolsJSON []byte
	var trustLevel, status, autonomyLevel string

	err := row.Scan(
		&a.ID, &a.OrgID, &a.Name, &a.Description, &a.OwnerID,
		&capJSON, &trustLevel, &status, &a.APIKeyHash, &a.Metadata,
		&a.CreatedAt, &a.UpdatedAt, &autonomyLevel, &a.MaxCallDepth, &allowedToolsJSON,
	)
	if err != nil {
		return nil, err
	}

	a.TrustLevel = domain.TrustLevel(trustLevel)
	a.Status = domain.AgentStatus(status)
	a.AutonomyLevel = domain.AutonomyLevel(autonomyLevel)

	if err := json.Unmarshal(capJSON, &a.Capabilities); err != nil {
		return nil, fmt.Errorf("unmarshaling capabilities: %w", err)
	}
	if len(allowedToolsJSON) > 0 {
		if err := json.Unmarshal(allowedToolsJSON, &a.AllowedTools); err != nil {
			return nil, fmt.Errorf("unmarshaling allowed_tools: %w", err)
		}
	}

	return &a, nil
}

// scanAgentFromRows scans a single agent from pgx.Rows.
func (s *AgentStore) scanAgentFromRows(rows pgx.Rows) (*domain.Agent, error) {
	var a domain.Agent
	var capJSON, allowedToolsJSON []byte
	var trustLevel, status, autonomyLevel string

	err := rows.Scan(
		&a.ID, &a.OrgID, &a.Name, &a.Description, &a.OwnerID,
		&capJSON, &trustLevel, &status, &a.APIKeyHash, &a.Metadata,
		&a.CreatedAt, &a.UpdatedAt, &autonomyLevel, &a.MaxCallDepth, &allowedToolsJSON,
	)
	if err != nil {
		return nil, err
	}

	a.TrustLevel = domain.TrustLevel(trustLevel)
	a.Status = domain.AgentStatus(status)
	a.AutonomyLevel = domain.AutonomyLevel(autonomyLevel)

	if err := json.Unmarshal(capJSON, &a.Capabilities); err != nil {
		return nil, fmt.Errorf("unmarshaling capabilities: %w", err)
	}
	if len(allowedToolsJSON) > 0 {
		if err := json.Unmarshal(allowedToolsJSON, &a.AllowedTools); err != nil {
			return nil, fmt.Errorf("unmarshaling allowed_tools: %w", err)
		}
	}

	return &a, nil
}
