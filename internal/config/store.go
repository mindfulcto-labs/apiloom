package config

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// ConfigStore provides CRUD operations for gateway configuration backed by Postgres.
type ConfigStore struct {
	pool *pgxpool.Pool
}

// NewConfigStore creates a new ConfigStore with the given connection pool.
func NewConfigStore(pool *pgxpool.Pool) *ConfigStore {
	return &ConfigStore{pool: pool}
}

// RunMigrations applies embedded SQL migrations to the database.
// Returns nil if migrations are already up to date.
func RunMigrations(ctx context.Context, dsn string) error {
	src, err := iofs.New(Migrations, "migrations")
	if err != nil {
		return fmt.Errorf("creating migration source: %w", err)
	}

	m, err := migrate.NewWithSourceInstance("iofs", src, dsn)
	if err != nil {
		return fmt.Errorf("creating migrator: %w", err)
	}
	defer func() {
		m.Close()
	}()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("running migrations: %w", err)
	}

	return nil
}

// SaveRoute validates and persists a RouteConfig. Computes checksum automatically.
// Returns the saved entity with generated ID and timestamps.
func (s *ConfigStore) SaveRoute(ctx context.Context, rc *domain.RouteConfig) (*domain.RouteConfig, error) {
	if err := ValidateRouteConfig(rc); err != nil {
		return nil, err
	}

	rc.Checksum = domain.ComputeChecksum(rc.Config)
	if rc.Version == 0 {
		rc.Version = 1
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var saved domain.RouteConfig
	err := s.pool.QueryRow(ctx,
		`INSERT INTO routes (name, version, config, metadata, checksum, is_active)
		 VALUES ($1, $2, $3, $4, $5, $6)
		 RETURNING id, name, version, config, metadata, checksum, is_active, created_at, updated_at`,
		rc.Name, rc.Version, rc.Config, rc.Metadata, rc.Checksum, true,
	).Scan(
		&saved.ID, &saved.Name, &saved.Version, &saved.Config,
		&saved.Metadata, &saved.Checksum, &saved.IsActive,
		&saved.CreatedAt, &saved.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, fmt.Errorf("route name %q: %w", rc.Name, domain.ErrAlreadyExists)
		}
		return nil, fmt.Errorf("inserting route: %w", err)
	}

	return &saved, nil
}

// LoadRoutes returns all active route configurations.
func (s *ConfigStore) LoadRoutes(ctx context.Context) ([]domain.RouteConfig, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := s.pool.Query(ctx,
		`SELECT id, name, version, config, metadata, checksum, is_active, created_at, updated_at
		 FROM routes
		 WHERE is_active = true
		 ORDER BY name`,
	)
	if err != nil {
		return nil, fmt.Errorf("querying routes: %w", err)
	}
	defer rows.Close()

	var routes []domain.RouteConfig
	for rows.Next() {
		var r domain.RouteConfig
		if err := rows.Scan(
			&r.ID, &r.Name, &r.Version, &r.Config,
			&r.Metadata, &r.Checksum, &r.IsActive,
			&r.CreatedAt, &r.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning route: %w", err)
		}
		routes = append(routes, r)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating routes: %w", err)
	}

	return routes, nil
}

// LoadRoute returns a single route by ID. Returns domain.ErrNotFound if no route exists.
func (s *ConfigStore) LoadRoute(ctx context.Context, id uuid.UUID) (*domain.RouteConfig, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var r domain.RouteConfig
	err := s.pool.QueryRow(ctx,
		`SELECT id, name, version, config, metadata, checksum, is_active, created_at, updated_at
		 FROM routes
		 WHERE id = $1`,
		id,
	).Scan(
		&r.ID, &r.Name, &r.Version, &r.Config,
		&r.Metadata, &r.Checksum, &r.IsActive,
		&r.CreatedAt, &r.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("route %s: %w", id, domain.ErrNotFound)
		}
		return nil, fmt.Errorf("loading route %s: %w", id, err)
	}

	return &r, nil
}

// DeleteRoute soft-deletes a route by setting is_active to false.
func (s *ConfigStore) DeleteRoute(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tag, err := s.pool.Exec(ctx,
		`UPDATE routes SET is_active = false WHERE id = $1 AND is_active = true`,
		id,
	)
	if err != nil {
		return fmt.Errorf("deleting route %s: %w", id, err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("route %s: %w", id, domain.ErrNotFound)
	}

	return nil
}

// SaveBackend validates and persists a BackendConfig.
// Returns the saved entity with generated ID and timestamps.
func (s *ConfigStore) SaveBackend(ctx context.Context, bc *domain.BackendConfig) (*domain.BackendConfig, error) {
	if err := ValidateBackendConfig(bc); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var saved domain.BackendConfig
	err := s.pool.QueryRow(ctx,
		`INSERT INTO backends (name, config, metadata)
		 VALUES ($1, $2, $3)
		 RETURNING id, name, config, metadata, created_at, updated_at`,
		bc.Name, bc.Config, bc.Metadata,
	).Scan(
		&saved.ID, &saved.Name, &saved.Config,
		&saved.Metadata, &saved.CreatedAt, &saved.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, fmt.Errorf("backend name %q: %w", bc.Name, domain.ErrAlreadyExists)
		}
		return nil, fmt.Errorf("inserting backend: %w", err)
	}

	return &saved, nil
}

// LoadBackends returns all backend configurations.
func (s *ConfigStore) LoadBackends(ctx context.Context) ([]domain.BackendConfig, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := s.pool.Query(ctx,
		`SELECT id, name, config, metadata, created_at, updated_at
		 FROM backends
		 ORDER BY name`,
	)
	if err != nil {
		return nil, fmt.Errorf("querying backends: %w", err)
	}
	defer rows.Close()

	var backends []domain.BackendConfig
	for rows.Next() {
		var b domain.BackendConfig
		if err := rows.Scan(
			&b.ID, &b.Name, &b.Config,
			&b.Metadata, &b.CreatedAt, &b.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning backend: %w", err)
		}
		backends = append(backends, b)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating backends: %w", err)
	}

	return backends, nil
}

// LoadBackend returns a single backend by ID. Returns domain.ErrNotFound if not found.
func (s *ConfigStore) LoadBackend(ctx context.Context, id uuid.UUID) (*domain.BackendConfig, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var b domain.BackendConfig
	err := s.pool.QueryRow(ctx,
		`SELECT id, name, config, metadata, created_at, updated_at
		 FROM backends
		 WHERE id = $1`,
		id,
	).Scan(
		&b.ID, &b.Name, &b.Config,
		&b.Metadata, &b.CreatedAt, &b.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("backend %s: %w", id, domain.ErrNotFound)
		}
		return nil, fmt.Errorf("loading backend %s: %w", id, err)
	}

	return &b, nil
}

// DeleteBackend removes a backend by ID.
func (s *ConfigStore) DeleteBackend(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tag, err := s.pool.Exec(ctx,
		`DELETE FROM backends WHERE id = $1`,
		id,
	)
	if err != nil {
		return fmt.Errorf("deleting backend %s: %w", id, err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("backend %s: %w", id, domain.ErrNotFound)
	}

	return nil
}

// LoadGatewayConfig assembles a full GatewayConfig from all active routes and backends.
func (s *ConfigStore) LoadGatewayConfig(ctx context.Context) (*domain.GatewayConfig, error) {
	routes, err := s.LoadRoutes(ctx)
	if err != nil {
		return nil, fmt.Errorf("loading routes for gateway config: %w", err)
	}

	backends, err := s.LoadBackends(ctx)
	if err != nil {
		return nil, fmt.Errorf("loading backends for gateway config: %w", err)
	}

	return &domain.GatewayConfig{
		Version:  1,
		Routes:   routes,
		Backends: backends,
		LoadedAt: time.Now(),
	}, nil
}
