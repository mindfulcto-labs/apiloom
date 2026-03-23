package obs

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// WidgetConfig describes a single widget on a dashboard.
type WidgetConfig struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Title   string `json:"title"`
	Metric  string `json:"metric,omitempty"`
	GroupBy string `json:"group_by,omitempty"`
	Window  string `json:"window,omitempty"`
	Col     int    `json:"col"`
	Row     int    `json:"row"`
	W       int    `json:"w"`
	H       int    `json:"h"`
}

// Dashboard is a named collection of widgets.
type Dashboard struct {
	ID        uuid.UUID      `json:"id"`
	OrgID     uuid.UUID      `json:"org_id"`
	Name      string         `json:"name"`
	IsDefault bool           `json:"is_default"`
	Widgets   []WidgetConfig `json:"widgets"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
}

// DashboardUpdate holds optional fields to update on a dashboard.
type DashboardUpdate struct {
	Name      *string
	IsDefault *bool
	Widgets   []WidgetConfig // nil = don't update, empty slice = clear all
}

// DashboardStore is the persistence interface for dashboards.
type DashboardStore interface {
	List(ctx context.Context, orgID uuid.UUID) ([]Dashboard, error)
	Create(ctx context.Context, d Dashboard) (*Dashboard, error)
	Get(ctx context.Context, id uuid.UUID) (*Dashboard, error)
	GetDefault(ctx context.Context, orgID uuid.UUID) (*Dashboard, error)
	Update(ctx context.Context, id uuid.UUID, updates DashboardUpdate) (*Dashboard, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

// -- Postgres implementation -------------------------------------------

type postgresDashboardStore struct {
	pool *pgxpool.Pool
}

// NewPostgresDashboardStore creates a DashboardStore backed by Postgres.
func NewPostgresDashboardStore(pool *pgxpool.Pool) DashboardStore {
	return &postgresDashboardStore{pool: pool}
}

func (s *postgresDashboardStore) List(ctx context.Context, orgID uuid.UUID) ([]Dashboard, error) {
	const q = `
		SELECT id, org_id, name, is_default, layout, created_at, updated_at
		FROM obs_dashboards WHERE org_id = $1 ORDER BY created_at ASC
	`
	rows, err := s.pool.Query(ctx, q, orgID)
	if err != nil {
		return nil, fmt.Errorf("listing dashboards: %w", err)
	}
	defer rows.Close()

	var result []Dashboard
	for rows.Next() {
		var d Dashboard
		var layoutJSON []byte
		if err := rows.Scan(&d.ID, &d.OrgID, &d.Name, &d.IsDefault, &layoutJSON, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning dashboard: %w", err)
		}
		if err := json.Unmarshal(layoutJSON, &d.Widgets); err != nil {
			d.Widgets = []WidgetConfig{}
		}
		result = append(result, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating dashboards: %w", err)
	}
	if result == nil {
		result = []Dashboard{}
	}
	return result, nil
}

func (s *postgresDashboardStore) Create(ctx context.Context, d Dashboard) (*Dashboard, error) {
	if d.ID == uuid.Nil {
		d.ID = uuid.New()
	}
	if d.Widgets == nil {
		d.Widgets = []WidgetConfig{}
	}
	layoutJSON, err := json.Marshal(d.Widgets)
	if err != nil {
		return nil, fmt.Errorf("marshaling widgets: %w", err)
	}

	const q = `
		INSERT INTO obs_dashboards(id, org_id, name, is_default, layout)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, org_id, name, is_default, layout, created_at, updated_at
	`
	row := s.pool.QueryRow(ctx, q, d.ID, d.OrgID, d.Name, d.IsDefault, layoutJSON)

	var created Dashboard
	var createdLayout []byte
	if err := row.Scan(&created.ID, &created.OrgID, &created.Name, &created.IsDefault, &createdLayout, &created.CreatedAt, &created.UpdatedAt); err != nil {
		// Check for unique constraint violation.
		if isUniqueViolation(err) {
			return nil, domain.ErrAlreadyExists
		}
		return nil, fmt.Errorf("inserting dashboard: %w", err)
	}
	if err := json.Unmarshal(createdLayout, &created.Widgets); err != nil {
		created.Widgets = []WidgetConfig{}
	}
	return &created, nil
}

func (s *postgresDashboardStore) Get(ctx context.Context, id uuid.UUID) (*Dashboard, error) {
	const q = `
		SELECT id, org_id, name, is_default, layout, created_at, updated_at
		FROM obs_dashboards WHERE id = $1
	`
	row := s.pool.QueryRow(ctx, q, id)
	var d Dashboard
	var layoutJSON []byte
	if err := row.Scan(&d.ID, &d.OrgID, &d.Name, &d.IsDefault, &layoutJSON, &d.CreatedAt, &d.UpdatedAt); err != nil {
		if isNoRows(err) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("getting dashboard: %w", err)
	}
	if err := json.Unmarshal(layoutJSON, &d.Widgets); err != nil {
		d.Widgets = []WidgetConfig{}
	}
	return &d, nil
}

func (s *postgresDashboardStore) GetDefault(ctx context.Context, orgID uuid.UUID) (*Dashboard, error) {
	const q = `
		SELECT id, org_id, name, is_default, layout, created_at, updated_at
		FROM obs_dashboards WHERE org_id = $1 AND is_default = true LIMIT 1
	`
	row := s.pool.QueryRow(ctx, q, orgID)
	var d Dashboard
	var layoutJSON []byte
	if err := row.Scan(&d.ID, &d.OrgID, &d.Name, &d.IsDefault, &layoutJSON, &d.CreatedAt, &d.UpdatedAt); err != nil {
		if isNoRows(err) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("getting default dashboard: %w", err)
	}
	if err := json.Unmarshal(layoutJSON, &d.Widgets); err != nil {
		d.Widgets = []WidgetConfig{}
	}
	return &d, nil
}

func (s *postgresDashboardStore) Update(ctx context.Context, id uuid.UUID, updates DashboardUpdate) (*Dashboard, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("beginning tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	// If setting as default, unset all others first.
	if updates.IsDefault != nil && *updates.IsDefault {
		_, err := tx.Exec(ctx, `
			UPDATE obs_dashboards SET is_default = false
			WHERE org_id = (SELECT org_id FROM obs_dashboards WHERE id = $1)
		`, id)
		if err != nil {
			return nil, fmt.Errorf("unsetting defaults: %w", err)
		}
	}

	// Build SET clause dynamically.
	args := []any{id}
	sets := []string{}

	if updates.Name != nil {
		args = append(args, *updates.Name)
		sets = append(sets, fmt.Sprintf("name = $%d", len(args)))
	}
	if updates.IsDefault != nil {
		args = append(args, *updates.IsDefault)
		sets = append(sets, fmt.Sprintf("is_default = $%d", len(args)))
	}
	if updates.Widgets != nil {
		layoutJSON, err := json.Marshal(updates.Widgets)
		if err != nil {
			return nil, fmt.Errorf("marshaling widgets: %w", err)
		}
		args = append(args, layoutJSON)
		sets = append(sets, fmt.Sprintf("layout = $%d", len(args)))
	}

	if len(sets) == 0 {
		return s.Get(ctx, id)
	}

	var setClause string
	for i, s := range sets {
		if i > 0 {
			setClause += ", "
		}
		setClause += s
	}

	query := fmt.Sprintf(`
		UPDATE obs_dashboards
		SET %s, updated_at = NOW()
		WHERE id = $1
		RETURNING id, org_id, name, is_default, layout, created_at, updated_at
	`, setClause)

	row := tx.QueryRow(ctx, query, args...)
	var d Dashboard
	var layoutJSON []byte
	if err := row.Scan(&d.ID, &d.OrgID, &d.Name, &d.IsDefault, &layoutJSON, &d.CreatedAt, &d.UpdatedAt); err != nil {
		if isNoRows(err) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("updating dashboard: %w", err)
	}
	if err := json.Unmarshal(layoutJSON, &d.Widgets); err != nil {
		d.Widgets = []WidgetConfig{}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing tx: %w", err)
	}
	return &d, nil
}

func (s *postgresDashboardStore) Delete(ctx context.Context, id uuid.UUID) error {
	result, err := s.pool.Exec(ctx, `DELETE FROM obs_dashboards WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("deleting dashboard: %w", err)
	}
	if result.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// isUniqueViolation checks if the error is a Postgres unique constraint violation.
func isUniqueViolation(err error) bool {
	return err != nil && (containsStr(err.Error(), "23505") || containsStr(err.Error(), "unique"))
}

func containsStr(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && findStr(s, substr))
}

func findStr(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
