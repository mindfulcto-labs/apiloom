package audit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ActorType represents who performed an audited action.
type ActorType string

const (
	// ActorUser is a human user.
	ActorUser ActorType = "user"
	// ActorAgent is an AI agent.
	ActorAgent ActorType = "agent"
	// ActorSystem is the system itself.
	ActorSystem ActorType = "system"
)

// validActorTypes is the set of allowed actor types.
var validActorTypes = map[ActorType]bool{
	ActorUser:   true,
	ActorAgent:  true,
	ActorSystem: true,
}

// ImmutableAuditEntry represents a single entry in the immutable audit log.
type ImmutableAuditEntry struct {
	ID           uuid.UUID       `json:"id"`
	OrgID        uuid.UUID       `json:"org_id"`
	ActorType    ActorType       `json:"actor_type"`
	ActorID      string          `json:"actor_id"`
	Action       string          `json:"action"`
	ResourceType string          `json:"resource_type,omitempty"`
	ResourceID   string          `json:"resource_id,omitempty"`
	Details      json.RawMessage `json:"details,omitempty"`
	IP           string          `json:"ip,omitempty"`
	PrevHash     string          `json:"prev_hash"`
	CreatedAt    time.Time       `json:"created_at"`
}

// ImmutableLogger provides append-only immutable audit logging backed by Postgres
// with cryptographic hash chaining for tamper detection.
type ImmutableLogger struct {
	pool *pgxpool.Pool
}

// NewImmutableLogger creates a new immutable audit logger.
func NewImmutableLogger(pool *pgxpool.Pool) *ImmutableLogger {
	return &ImmutableLogger{pool: pool}
}

// genesisHash returns the SHA-256 hash of "genesis", used as the seed for the
// first entry in each org's audit chain.
func genesisHash() string {
	h := sha256.Sum256([]byte("genesis"))
	return hex.EncodeToString(h[:])
}

// ComputeHash computes the SHA-256 hash for an audit entry from its fields
// and the previous entry's hash, producing a deterministic chain link.
func ComputeHash(id, action, details, prevHash string) string {
	data := id + "|" + action + "|" + details + "|" + prevHash
	h := sha256.Sum256([]byte(data))
	return hex.EncodeToString(h[:])
}

// validateImmutableEntry checks that required fields are present and valid.
func validateImmutableEntry(entry ImmutableAuditEntry) error {
	if entry.OrgID == uuid.Nil {
		return fmt.Errorf("org_id is required for immutable audit entry")
	}
	if entry.ActorType == "" {
		return fmt.Errorf("actor_type is required for immutable audit entry")
	}
	if !validActorTypes[entry.ActorType] {
		return fmt.Errorf("invalid actor_type %q: must be user, agent, or system", entry.ActorType)
	}
	if entry.ActorID == "" {
		return fmt.Errorf("actor_id is required for immutable audit entry")
	}
	if entry.Action == "" {
		return fmt.Errorf("action is required for immutable audit entry")
	}
	return nil
}

// Append validates the entry, computes its hash chain link, and inserts it into
// the immutable_audit_log table. The UUID is generated in Go so the hash can be
// computed before INSERT, preserving the append-only DB trigger constraint.
//
// A transaction with SELECT FOR UPDATE serializes concurrent appends within the
// same org to maintain chain integrity.
func (l *ImmutableLogger) Append(ctx context.Context, entry ImmutableAuditEntry) (*ImmutableAuditEntry, error) {
	if err := validateImmutableEntry(entry); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := l.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, fmt.Errorf("beginning immutable audit tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Fetch the latest hash for this org, locking the row to serialize concurrent appends.
	var prevHash string
	err = tx.QueryRow(ctx,
		`SELECT prev_hash FROM immutable_audit_log
		 WHERE org_id = $1
		 ORDER BY created_at DESC, id DESC
		 LIMIT 1
		 FOR UPDATE`,
		entry.OrgID,
	).Scan(&prevHash)
	if err == pgx.ErrNoRows {
		prevHash = genesisHash()
	} else if err != nil {
		return nil, fmt.Errorf("fetching latest audit hash: %w", err)
	}

	// Generate ID in Go so we can compute the hash before INSERT.
	newID := uuid.New()

	detailsStr := string(entry.Details)
	if detailsStr == "" {
		detailsStr = "null"
	}
	hash := ComputeHash(newID.String(), entry.Action, detailsStr, prevHash)

	// Single INSERT with the final hash — no UPDATE needed.
	var createdAt time.Time
	err = tx.QueryRow(ctx,
		`INSERT INTO immutable_audit_log
		 (id, org_id, actor_type, actor_id, action, resource_type, resource_id, details, ip, prev_hash)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		 RETURNING created_at`,
		newID, entry.OrgID, entry.ActorType, entry.ActorID, entry.Action,
		entry.ResourceType, entry.ResourceID, entry.Details, entry.IP, hash,
	).Scan(&createdAt)
	if err != nil {
		return nil, fmt.Errorf("inserting immutable audit entry: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing immutable audit entry: %w", err)
	}

	entry.ID = newID
	entry.PrevHash = hash
	entry.CreatedAt = createdAt
	return &entry, nil
}
