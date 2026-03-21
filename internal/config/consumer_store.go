package config

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// bcryptCost is the cost factor for bcrypt hashing of API keys.
// Must be >= 12 per security rules.
const bcryptCost = 12

// CreateConsumer inserts a new consumer and returns the saved entity with generated ID.
func (s *ConfigStore) CreateConsumer(ctx context.Context, name string, metadata json.RawMessage) (*domain.Consumer, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var c domain.Consumer
	err := s.pool.QueryRow(ctx,
		`INSERT INTO consumers (name, metadata)
		 VALUES ($1, $2)
		 RETURNING id, name, metadata, is_active, created_at, updated_at`,
		name, metadata,
	).Scan(&c.ID, &c.Name, &c.Metadata, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, fmt.Errorf("consumer name %q: %w", name, domain.ErrAlreadyExists)
		}
		return nil, fmt.Errorf("inserting consumer: %w", err)
	}

	return &c, nil
}

// GetConsumer returns a consumer by ID. Returns domain.ErrNotFound if no consumer exists.
func (s *ConfigStore) GetConsumer(ctx context.Context, id uuid.UUID) (*domain.Consumer, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var c domain.Consumer
	err := s.pool.QueryRow(ctx,
		`SELECT id, name, metadata, is_active, created_at, updated_at
		 FROM consumers
		 WHERE id = $1`,
		id,
	).Scan(&c.ID, &c.Name, &c.Metadata, &c.IsActive, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("consumer %s: %w", id, domain.ErrNotFound)
		}
		return nil, fmt.Errorf("loading consumer %s: %w", id, err)
	}

	return &c, nil
}

// ListConsumers returns all active consumers ordered by name.
func (s *ConfigStore) ListConsumers(ctx context.Context) ([]domain.Consumer, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := s.pool.Query(ctx,
		`SELECT id, name, metadata, is_active, created_at, updated_at
		 FROM consumers
		 WHERE is_active = true
		 ORDER BY name`,
	)
	if err != nil {
		return nil, fmt.Errorf("querying consumers: %w", err)
	}
	defer rows.Close()

	var consumers []domain.Consumer
	for rows.Next() {
		var c domain.Consumer
		if err := rows.Scan(&c.ID, &c.Name, &c.Metadata, &c.IsActive, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning consumer: %w", err)
		}
		consumers = append(consumers, c)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating consumers: %w", err)
	}

	return consumers, nil
}

// DeleteConsumer soft-deletes a consumer by setting is_active to false.
func (s *ConfigStore) DeleteConsumer(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tag, err := s.pool.Exec(ctx,
		`UPDATE consumers SET is_active = false, updated_at = NOW() WHERE id = $1 AND is_active = true`,
		id,
	)
	if err != nil {
		return fmt.Errorf("deleting consumer %s: %w", id, err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("consumer %s: %w", id, domain.ErrNotFound)
	}

	return nil
}

// GetAPIKey returns a single API key by ID. Returns domain.ErrNotFound if not found.
func (s *ConfigStore) GetAPIKey(ctx context.Context, id uuid.UUID) (*domain.APIKey, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var ak domain.APIKey
	err := s.pool.QueryRow(ctx,
		`SELECT id, consumer_id, key_hash, key_prefix, is_active, deprecated_at, expires_at, last_used_at, rate_limit_override, created_at
		 FROM api_keys WHERE id = $1`,
		id,
	).Scan(&ak.ID, &ak.ConsumerID, &ak.KeyHash, &ak.KeyPrefix, &ak.IsActive,
		&ak.DeprecatedAt, &ak.ExpiresAt, &ak.LastUsedAt, &ak.RateLimitOverride, &ak.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("API key %s: %w", id, domain.ErrNotFound)
		}
		return nil, fmt.Errorf("loading API key %s: %w", id, err)
	}

	return &ak, nil
}

// CreateAPIKey generates a new API key for the given consumer using crypto/rand.
// Returns the raw key (hex-encoded, 64 chars) exactly once and the saved APIKey entity.
// The raw key is never stored -- only its bcrypt hash is persisted.
func (s *ConfigStore) CreateAPIKey(ctx context.Context, consumerID uuid.UUID) (string, *domain.APIKey, error) {
	rawKey, keyHash, keyPrefix, err := generateAPIKey()
	if err != nil {
		return "", nil, fmt.Errorf("generating API key: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var ak domain.APIKey
	err = s.pool.QueryRow(ctx,
		`INSERT INTO api_keys (consumer_id, key_hash, key_prefix)
		 VALUES ($1, $2, $3)
		 RETURNING id, consumer_id, key_hash, key_prefix, is_active, deprecated_at, expires_at, last_used_at, rate_limit_override, created_at`,
		consumerID, keyHash, keyPrefix,
	).Scan(&ak.ID, &ak.ConsumerID, &ak.KeyHash, &ak.KeyPrefix, &ak.IsActive,
		&ak.DeprecatedAt, &ak.ExpiresAt, &ak.LastUsedAt, &ak.RateLimitOverride, &ak.CreatedAt)
	if err != nil {
		return "", nil, fmt.Errorf("inserting API key: %w", err)
	}

	return rawKey, &ak, nil
}

// GetAPIKeysByPrefix returns active API keys matching the given prefix for bcrypt comparison.
func (s *ConfigStore) GetAPIKeysByPrefix(ctx context.Context, prefix string) ([]domain.APIKey, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := s.pool.Query(ctx,
		`SELECT id, consumer_id, key_hash, key_prefix, is_active, deprecated_at, expires_at, last_used_at, rate_limit_override, created_at
		 FROM api_keys
		 WHERE key_prefix = $1 AND is_active = true`,
		prefix,
	)
	if err != nil {
		return nil, fmt.Errorf("querying API keys by prefix: %w", err)
	}
	defer rows.Close()

	var keys []domain.APIKey
	for rows.Next() {
		var ak domain.APIKey
		if err := rows.Scan(&ak.ID, &ak.ConsumerID, &ak.KeyHash, &ak.KeyPrefix, &ak.IsActive,
			&ak.DeprecatedAt, &ak.ExpiresAt, &ak.LastUsedAt, &ak.RateLimitOverride, &ak.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning API key: %w", err)
		}
		keys = append(keys, ak)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating API keys: %w", err)
	}

	return keys, nil
}

// RevokeAPIKey immediately invalidates an API key by setting is_active=false.
func (s *ConfigStore) RevokeAPIKey(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tag, err := s.pool.Exec(ctx,
		`UPDATE api_keys SET is_active = false WHERE id = $1`,
		id,
	)
	if err != nil {
		return fmt.Errorf("revoking API key %s: %w", id, err)
	}

	if tag.RowsAffected() == 0 {
		return fmt.Errorf("API key %s: %w", id, domain.ErrNotFound)
	}

	return nil
}

// UpdateAPIKeyLastUsed updates the last_used_at timestamp for an API key.
func (s *ConfigStore) UpdateAPIKeyLastUsed(ctx context.Context, id uuid.UUID) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	_, err := s.pool.Exec(ctx,
		`UPDATE api_keys SET last_used_at = NOW() WHERE id = $1`,
		id,
	)
	if err != nil {
		return fmt.Errorf("updating last used for API key %s: %w", id, err)
	}

	return nil
}

// RotateAPIKey atomically creates a new key for the same consumer and marks the old key
// as deprecated. The old key remains active (is_active=true) with deprecated_at set.
// The auth block checks deprecated_at + gracePeriod to determine if the old key is still valid.
func (s *ConfigStore) RotateAPIKey(ctx context.Context, oldKeyID uuid.UUID, gracePeriod time.Duration) (string, *domain.APIKey, error) {
	_ = gracePeriod // Stored for documentation; auth block enforces the grace period check.

	rawKey, keyHash, keyPrefix, err := generateAPIKey()
	if err != nil {
		return "", nil, fmt.Errorf("generating new API key for rotation: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return "", nil, fmt.Errorf("beginning rotation tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// Step 1: Get old key to find consumer_id and verify it's active.
	var consumerID uuid.UUID
	var oldIsActive bool
	err = tx.QueryRow(ctx,
		`SELECT consumer_id, is_active FROM api_keys WHERE id = $1`,
		oldKeyID,
	).Scan(&consumerID, &oldIsActive)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil, fmt.Errorf("old API key %s: %w", oldKeyID, domain.ErrNotFound)
		}
		return "", nil, fmt.Errorf("loading old API key %s: %w", oldKeyID, err)
	}
	if !oldIsActive {
		return "", nil, fmt.Errorf("old API key %s is not active: %w", oldKeyID, domain.ErrNotFound)
	}

	// Step 2: Deprecate old key.
	_, err = tx.Exec(ctx,
		`UPDATE api_keys SET deprecated_at = NOW() WHERE id = $1`,
		oldKeyID,
	)
	if err != nil {
		return "", nil, fmt.Errorf("deprecating old API key %s: %w", oldKeyID, err)
	}

	// Step 3: Insert new key for same consumer.
	var newKey domain.APIKey
	err = tx.QueryRow(ctx,
		`INSERT INTO api_keys (consumer_id, key_hash, key_prefix)
		 VALUES ($1, $2, $3)
		 RETURNING id, consumer_id, key_hash, key_prefix, is_active, deprecated_at, expires_at, last_used_at, rate_limit_override, created_at`,
		consumerID, keyHash, keyPrefix,
	).Scan(&newKey.ID, &newKey.ConsumerID, &newKey.KeyHash, &newKey.KeyPrefix, &newKey.IsActive,
		&newKey.DeprecatedAt, &newKey.ExpiresAt, &newKey.LastUsedAt, &newKey.RateLimitOverride, &newKey.CreatedAt)
	if err != nil {
		return "", nil, fmt.Errorf("inserting rotated API key: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return "", nil, fmt.Errorf("committing rotation tx: %w", err)
	}

	return rawKey, &newKey, nil
}

// generateAPIKey creates a new random API key using crypto/rand.
// Returns the raw hex key (64 chars), its bcrypt hash, and the prefix (first 8 chars).
func generateAPIKey() (rawKey, keyHash, keyPrefix string, err error) {
	keyBytes := make([]byte, 32)
	if _, err := rand.Read(keyBytes); err != nil {
		return "", "", "", fmt.Errorf("reading crypto/rand: %w", err)
	}

	rawKey = hex.EncodeToString(keyBytes)
	keyPrefix = rawKey[:8]

	hash, err := bcrypt.GenerateFromPassword([]byte(rawKey), bcryptCost)
	if err != nil {
		return "", "", "", fmt.Errorf("hashing API key: %w", err)
	}
	keyHash = string(hash)

	return rawKey, keyHash, keyPrefix, nil
}
