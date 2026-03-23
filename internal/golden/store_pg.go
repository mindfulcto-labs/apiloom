package golden

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// PGStore implements Store using PostgreSQL via pgx/v5.
type PGStore struct {
	pool *pgxpool.Pool
}

// NewPGStore creates a PGStore backed by the provided connection pool.
func NewPGStore(pool *pgxpool.Pool) *PGStore {
	return &PGStore{pool: pool}
}

// Get returns a template by slug for the given org, falling back to system templates (zero UUID).
func (s *PGStore) Get(ctx context.Context, orgID uuid.UUID, slug string) (*Template, error) {
	// First try org-specific template.
	t, err := s.queryOne(ctx, orgID, slug)
	if err == nil {
		return t, nil
	}
	if err != domain.ErrNotFound {
		return nil, err
	}

	// Fall back to system templates (zero UUID org).
	sysOrgID := uuid.MustParse("00000000-0000-0000-0000-000000000000")
	if orgID == sysOrgID {
		return nil, domain.ErrNotFound
	}
	return s.queryOne(ctx, sysOrgID, slug)
}

func (s *PGStore) queryOne(ctx context.Context, orgID uuid.UUID, slug string) (*Template, error) {
	row := s.pool.QueryRow(ctx, `
		SELECT id, org_id, name, slug, description, blocks, defaults, is_builtin, created_at, updated_at
		FROM golden_path_templates
		WHERE org_id = $1 AND slug = $2
		LIMIT 1`, orgID, slug)
	return scanTemplate(row)
}

// List returns all templates for the org plus system templates, builtins first.
func (s *PGStore) List(ctx context.Context, orgID uuid.UUID) ([]Template, error) {
	sysOrgID := uuid.MustParse("00000000-0000-0000-0000-000000000000")
	rows, err := s.pool.Query(ctx, `
		SELECT id, org_id, name, slug, description, blocks, defaults, is_builtin, created_at, updated_at
		FROM golden_path_templates
		WHERE org_id = $1 OR org_id = $2
		ORDER BY is_builtin DESC, name ASC`, orgID, sysOrgID)
	if err != nil {
		return nil, fmt.Errorf("listing golden path templates: %w", err)
	}
	defer rows.Close()

	var templates []Template
	for rows.Next() {
		t, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		templates = append(templates, *t)
	}
	return templates, rows.Err()
}

// Create inserts a new org-specific template.
func (s *PGStore) Create(ctx context.Context, t *Template) error {
	blocksJSON, err := json.Marshal(t.Blocks)
	if err != nil {
		return fmt.Errorf("marshaling blocks: %w", err)
	}
	defaultsJSON, err := json.Marshal(t.Defaults)
	if err != nil {
		return fmt.Errorf("marshaling defaults: %w", err)
	}

	_, err = s.pool.Exec(ctx, `
		INSERT INTO golden_path_templates
		    (id, org_id, name, slug, description, blocks, defaults, is_builtin)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		t.ID, t.OrgID, t.Name, t.Slug, t.Description, blocksJSON, defaultsJSON, t.IsBuiltin,
	)
	if err != nil {
		return fmt.Errorf("inserting golden path template: %w", err)
	}
	return nil
}

// Delete removes a template owned by the given org.
func (s *PGStore) Delete(ctx context.Context, orgID uuid.UUID, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM golden_path_templates WHERE id = $1 AND org_id = $2`, id, orgID)
	if err != nil {
		return fmt.Errorf("deleting golden path template: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// pgxTemplateScanner is the common row scanner interface.
type pgxTemplateScanner interface {
	Scan(dest ...any) error
}

func scanTemplate(row pgxTemplateScanner) (*Template, error) {
	var t Template
	var blocksJSON, defaultsJSON []byte

	err := row.Scan(
		&t.ID, &t.OrgID, &t.Name, &t.Slug, &t.Description,
		&blocksJSON, &defaultsJSON,
		&t.IsBuiltin, &t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows || err.Error() == "no rows in result set" {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("scanning golden path template: %w", err)
	}

	if err := json.Unmarshal(blocksJSON, &t.Blocks); err != nil {
		return nil, fmt.Errorf("unmarshaling blocks: %w", err)
	}
	if err := json.Unmarshal(defaultsJSON, &t.Defaults); err != nil {
		return nil, fmt.Errorf("unmarshaling defaults: %w", err)
	}
	return &t, nil
}
