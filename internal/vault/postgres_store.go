package vault

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// PostgresVaultStore implements VaultStore backed by the vault_secrets table.
// All queries use parameterized placeholders — no string interpolation.
type PostgresVaultStore struct {
	pool *pgxpool.Pool
}

// NewPostgresVaultStore constructs a PostgresVaultStore using the provided pool.
func NewPostgresVaultStore(pool *pgxpool.Pool) *PostgresVaultStore {
	return &PostgresVaultStore{pool: pool}
}

// Save inserts or updates a StoredSecret in Postgres.
// Uses ON CONFLICT (org_id, name) DO UPDATE for upsert semantics.
func (s *PostgresVaultStore) Save(ctx context.Context, secret StoredSecret) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := s.pool.Exec(ctx, `
		INSERT INTO vault_secrets (id, org_id, name, encrypted_value, nonce, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (org_id, name)
		DO UPDATE SET
			encrypted_value = EXCLUDED.encrypted_value,
			nonce           = EXCLUDED.nonce,
			updated_at      = EXCLUDED.updated_at
	`,
		secret.ID,
		secret.OrgID,
		secret.Name,
		secret.EncryptedValue,
		secret.Nonce,
		secret.CreatedAt,
		secret.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("vault: saving secret %q for org %s: %w", secret.Name, secret.OrgID, err)
	}
	return nil
}

// Load fetches a StoredSecret by (orgID, name).
// Returns domain.ErrNotFound when no row matches.
func (s *PostgresVaultStore) Load(ctx context.Context, orgID uuid.UUID, name string) (StoredSecret, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var stored StoredSecret
	err := s.pool.QueryRow(ctx, `
		SELECT id, org_id, name, encrypted_value, nonce, created_at, updated_at
		FROM vault_secrets
		WHERE org_id = $1 AND name = $2
	`, orgID, name).Scan(
		&stored.ID,
		&stored.OrgID,
		&stored.Name,
		&stored.EncryptedValue,
		&stored.Nonce,
		&stored.CreatedAt,
		&stored.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return StoredSecret{}, domain.ErrNotFound
		}
		return StoredSecret{}, fmt.Errorf("vault: loading secret %q for org %s: %w", name, orgID, err)
	}
	return stored, nil
}

// Remove hard-deletes a secret by (orgID, name).
// Returns domain.ErrNotFound if no row was deleted.
func (s *PostgresVaultStore) Remove(ctx context.Context, orgID uuid.UUID, name string) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tag, err := s.pool.Exec(ctx, `
		DELETE FROM vault_secrets
		WHERE org_id = $1 AND name = $2
	`, orgID, name)
	if err != nil {
		return fmt.Errorf("vault: removing secret %q for org %s: %w", name, orgID, err)
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// ListNames returns all secret names for an org, without values.
func (s *PostgresVaultStore) ListNames(ctx context.Context, orgID uuid.UUID) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := s.pool.Query(ctx, `
		SELECT name FROM vault_secrets
		WHERE org_id = $1
		ORDER BY name
	`, orgID)
	if err != nil {
		return nil, fmt.Errorf("vault: listing secrets for org %s: %w", orgID, err)
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, fmt.Errorf("vault: scanning secret name: %w", err)
		}
		names = append(names, n)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("vault: iterating secret names: %w", err)
	}
	return names, nil
}
