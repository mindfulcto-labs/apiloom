// Package ontology provides FingerprintBody for computing SHA-256 structural
// fingerprints of JSON request bodies, and SchemaFingerprintStore for persisting
// and drift-detecting those fingerprints per (org, method, path) endpoint.
package ontology

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// FingerprintBody computes a SHA-256 fingerprint of a JSON body's structure.
// Only key paths matter — values are ignored. Adding or removing a field changes
// the fingerprint; changing a value does not.
//
// Returns (fingerprint, sortedKeyPaths, nil) on success.
// Returns ("", nil, err) if body is not valid JSON.
// Returns a valid fingerprint for empty JSON objects ("{}") with empty key paths.
func FingerprintBody(body []byte) (string, []string, error) {
	var data interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		return "", nil, fmt.Errorf("parsing JSON body: %w", err)
	}

	paths := extractKeyPaths(data, "")
	if paths == nil {
		paths = []string{}
	}
	sort.Strings(paths)

	h := sha256.Sum256([]byte(strings.Join(paths, "\n")))
	return hex.EncodeToString(h[:]), paths, nil
}

// extractKeyPaths recursively extracts all JSON key paths from parsed data.
// Objects use dot notation (parent.child).
// Arrays use bracket notation (parent[].field or parent[] for scalar arrays).
func extractKeyPaths(data interface{}, prefix string) []string {
	var paths []string
	switch v := data.(type) {
	case map[string]interface{}:
		for key, val := range v {
			full := key
			if prefix != "" {
				full = prefix + "." + key
			}
			sub := extractKeyPaths(val, full)
			if len(sub) == 0 {
				paths = append(paths, full)
			} else {
				paths = append(paths, sub...)
			}
		}
	case []interface{}:
		arrKey := prefix + "[]"
		if len(v) > 0 {
			sub := extractKeyPaths(v[0], arrKey)
			if len(sub) == 0 {
				paths = append(paths, arrKey)
			} else {
				paths = append(paths, sub...)
			}
		} else {
			paths = append(paths, arrKey)
		}
	default:
		if prefix != "" {
			paths = append(paths, prefix)
		}
	}
	return paths
}

// DriftAlert is emitted when SchemaFingerprintStore.UpsertAndDetect detects
// that the JSON structure of an endpoint has changed since last observation.
type DriftAlert struct {
	OrgID          uuid.UUID
	Method         string
	Path           string
	OldFingerprint string
	NewFingerprint string
	OldKeyPaths    []string
	NewKeyPaths    []string
	DetectedAt     time.Time
}

// SchemaFingerprintStore persists endpoint fingerprints to the schema_fingerprints
// table and detects structural drift when the fingerprint changes.
type SchemaFingerprintStore struct {
	pool *pgxpool.Pool
}

// NewSchemaFingerprintStore creates a SchemaFingerprintStore backed by pool.
func NewSchemaFingerprintStore(pool *pgxpool.Pool) *SchemaFingerprintStore {
	return &SchemaFingerprintStore{pool: pool}
}

// UpsertAndDetect persists a fingerprint observation and returns a DriftAlert
// if the fingerprint for (orgID, method, path) has changed since last observation.
//
//   - Returns (nil, nil) on first observation (no prior fingerprint to compare).
//   - Returns (nil, nil) if fingerprint matches stored value (no drift).
//   - Returns (*DriftAlert, nil) if fingerprint differs from stored value (drift detected).
func (s *SchemaFingerprintStore) UpsertAndDetect(
	ctx context.Context,
	orgID uuid.UUID,
	method, path, fingerprint string,
	keyPaths []string,
) (*DriftAlert, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Fetch existing fingerprint first.
	var prevFingerprint string
	var prevKeyPaths []string
	err := s.pool.QueryRow(ctx,
		`SELECT fingerprint, key_paths FROM schema_fingerprints
		 WHERE org_id = $1 AND method = $2 AND path = $3`,
		orgID, method, path,
	).Scan(&prevFingerprint, &prevKeyPaths)

	isFirstObservation := false
	if err != nil {
		// No existing row — first observation.
		isFirstObservation = true
	}

	if isFirstObservation {
		// Insert new row.
		_, err = s.pool.Exec(ctx,
			`INSERT INTO schema_fingerprints
			 (org_id, method, path, fingerprint, key_paths, first_seen, last_seen, observation_count)
			 VALUES ($1, $2, $3, $4, $5, NOW(), NOW(), 1)`,
			orgID, method, path, fingerprint, keyPaths,
		)
		if err != nil {
			return nil, fmt.Errorf("inserting schema fingerprint: %w", err)
		}
		return nil, nil
	}

	// Existing row found.
	if prevFingerprint == fingerprint {
		// No drift — just increment observation_count and update last_seen.
		_, err = s.pool.Exec(ctx,
			`UPDATE schema_fingerprints
			 SET last_seen = NOW(), observation_count = observation_count + 1
			 WHERE org_id = $1 AND method = $2 AND path = $3`,
			orgID, method, path,
		)
		if err != nil {
			return nil, fmt.Errorf("updating schema fingerprint: %w", err)
		}
		return nil, nil
	}

	// Drift detected — update fingerprint and key_paths.
	_, err = s.pool.Exec(ctx,
		`UPDATE schema_fingerprints
		 SET fingerprint = $4, key_paths = $5, last_seen = NOW(), observation_count = observation_count + 1
		 WHERE org_id = $1 AND method = $2 AND path = $3`,
		orgID, method, path, fingerprint, keyPaths,
	)
	if err != nil {
		return nil, fmt.Errorf("updating drifted schema fingerprint: %w", err)
	}

	return &DriftAlert{
		OrgID:          orgID,
		Method:         method,
		Path:           path,
		OldFingerprint: prevFingerprint,
		NewFingerprint: fingerprint,
		OldKeyPaths:    prevKeyPaths,
		NewKeyPaths:    keyPaths,
		DetectedAt:     time.Now(),
	}, nil
}
