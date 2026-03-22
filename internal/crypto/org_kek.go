package crypto

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrInvalidKEKConfig indicates an invalid OrgKEKStoreConfig.
var ErrInvalidKEKConfig = errors.New("invalid org KEK store config")

// OrgKEKStoreConfig configures the OrgKEKStore.
type OrgKEKStoreConfig struct {
	// RootKEK is the platform-level key used to wrap per-org KEKs.
	// Must be exactly 32 bytes. In production, load from env var or secret manager.
	RootKEK []byte

	// CacheTTL is how long per-org KEKProviders are cached in memory.
	// Default: 5 minutes.
	CacheTTL time.Duration
}

// cachedKEK holds a cached KEKProvider and its expiry time.
type cachedKEK struct {
	provider  KEKProvider
	expiresAt time.Time
}

// OrgKEKStore manages per-org Key Encryption Keys.
// KEKs are stored in Postgres (wrapped by the platform root KEK) when a pool is available.
// In-memory cache with TTL reduces DB round-trips on hot paths.
// If pool is nil, keys are generated in-memory (for testing without Postgres).
type OrgKEKStore struct {
	pool    *pgxpool.Pool
	cfg     OrgKEKStoreConfig
	rootEnc *EnvelopeEncryptor // wraps per-org KEKs with platform root key
	mu      sync.RWMutex
	cache   map[uuid.UUID]cachedKEK
}

// NewOrgKEKStore validates the config and creates an OrgKEKStore.
// Returns ErrInvalidKEKConfig if RootKEK is not exactly 32 bytes.
func NewOrgKEKStore(pool *pgxpool.Pool, cfg OrgKEKStoreConfig) (*OrgKEKStore, error) {
	if len(cfg.RootKEK) != 32 {
		return nil, fmt.Errorf("creating org KEK store: RootKEK must be exactly 32 bytes, got %d: %w",
			len(cfg.RootKEK), ErrInvalidKEKConfig)
	}
	if cfg.CacheTTL == 0 {
		cfg.CacheTTL = 5 * time.Minute
	}

	rootProvider := NewLocalKEKProvider(cfg.RootKEK)
	rootEnc := NewEnvelopeEncryptor(rootProvider)

	return &OrgKEKStore{
		pool:    pool,
		cfg:     cfg,
		rootEnc: rootEnc,
		cache:   make(map[uuid.UUID]cachedKEK),
	}, nil
}

// GetOrCreate returns the KEKProvider for orgID.
// If no KEK exists for the org:
//   - Generates a new random 32-byte per-org KEK
//   - Wraps it with the platform root KEK (EnvelopeEncryptor)
//   - Persists to org_kek table (if pool is non-nil)
//   - Returns the KEKProvider
//
// Uses ON CONFLICT DO NOTHING to handle concurrent first-use races.
// Result is cached for CacheTTL.
func (s *OrgKEKStore) GetOrCreate(ctx context.Context, orgID uuid.UUID) (KEKProvider, error) {
	if orgID == uuid.Nil {
		return nil, fmt.Errorf("getting org KEK: orgID must not be nil: %w", ErrInvalidKEKConfig)
	}

	// Fast path: check cache.
	s.mu.RLock()
	if cached, ok := s.cache[orgID]; ok && time.Now().Before(cached.expiresAt) {
		s.mu.RUnlock()
		return cached.provider, nil
	}
	s.mu.RUnlock()

	// Try to load from DB if pool is available.
	if s.pool != nil {
		provider, err := s.loadFromDB(ctx, orgID)
		if err == nil {
			s.cacheProvider(orgID, provider)
			return provider, nil
		}
		// If not found (no row yet), fall through to generation.
		if !errors.Is(err, errKEKNotFound) {
			return nil, fmt.Errorf("getting org KEK for %s: %w", orgID, err)
		}
	}

	// Generate a new per-org KEK.
	provider, wrappedBlob, err := s.generateOrgKEK()
	if err != nil {
		return nil, fmt.Errorf("generating org KEK for %s: %w", orgID, err)
	}

	// Persist to DB if pool is available.
	if s.pool != nil {
		if err := s.persistOrgKEK(ctx, orgID, wrappedBlob); err != nil {
			return nil, fmt.Errorf("persisting org KEK for %s: %w", orgID, err)
		}
	}

	s.cacheProvider(orgID, provider)
	return provider, nil
}

// errKEKNotFound is a sentinel for "no row in org_kek for this org".
var errKEKNotFound = errors.New("org KEK not found")

// loadFromDB loads and unwraps the org KEK from Postgres.
func (s *OrgKEKStore) loadFromDB(ctx context.Context, orgID uuid.UUID) (KEKProvider, error) {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	row := s.pool.QueryRow(dbCtx,
		`SELECT wrapped_kek FROM org_kek WHERE org_id = $1`,
		orgID,
	)

	var wrappedBlobJSON []byte
	if err := row.Scan(&wrappedBlobJSON); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errKEKNotFound
		}
		return nil, fmt.Errorf("querying org_kek: %w", err)
	}

	var blob EncryptedBlob
	if err := json.Unmarshal(wrappedBlobJSON, &blob); err != nil {
		return nil, fmt.Errorf("unmarshaling wrapped KEK blob: %w", err)
	}

	// Decrypt the per-org KEK using the root encryptor.
	orgKEKBytes, err := s.rootEnc.Decrypt(&blob)
	if err != nil {
		return nil, fmt.Errorf("decrypting org KEK: %w", err)
	}

	return NewLocalKEKProvider(orgKEKBytes), nil
}

// persistOrgKEK writes the wrapped KEK to Postgres using ON CONFLICT DO NOTHING.
func (s *OrgKEKStore) persistOrgKEK(ctx context.Context, orgID uuid.UUID, wrappedBlob []byte) error {
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// key_id is a hex prefix of the wrapped blob for identification.
	keyID := fmt.Sprintf("%x", wrappedBlob[:8])

	_, err := s.pool.Exec(dbCtx,
		`INSERT INTO org_kek (org_id, wrapped_kek, key_id)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (org_id) DO NOTHING`,
		orgID, wrappedBlob, keyID,
	)
	if err != nil {
		return fmt.Errorf("inserting org_kek: %w", err)
	}
	return nil
}

// generateOrgKEK generates a new random 32-byte per-org KEK and wraps it.
// Returns the KEKProvider and the JSON-marshaled wrapped blob for persistence.
func (s *OrgKEKStore) generateOrgKEK() (KEKProvider, []byte, error) {
	// Generate random 32-byte per-org KEK using crypto/rand (per security.md).
	orgKEK := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, orgKEK); err != nil {
		return nil, nil, fmt.Errorf("generating random org KEK: %w", err)
	}

	// Wrap the org KEK with the root encryptor.
	blob, err := s.rootEnc.Encrypt(orgKEK)
	if err != nil {
		return nil, nil, fmt.Errorf("wrapping org KEK: %w", err)
	}

	blobJSON, err := json.Marshal(blob)
	if err != nil {
		return nil, nil, fmt.Errorf("marshaling wrapped KEK blob: %w", err)
	}

	provider := NewLocalKEKProvider(orgKEK)
	return provider, blobJSON, nil
}

// cacheProvider stores the KEKProvider in the in-memory cache.
func (s *OrgKEKStore) cacheProvider(orgID uuid.UUID, provider KEKProvider) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache[orgID] = cachedKEK{
		provider:  provider,
		expiresAt: time.Now().Add(s.cfg.CacheTTL),
	}
}
