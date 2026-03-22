package audit

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestComputeHash(t *testing.T) {
	tests := []struct {
		name     string
		id       string
		action   string
		details  string
		prevHash string
	}{
		{
			name:     "genesis entry uses genesis seed",
			id:       uuid.New().String(),
			action:   "user.login",
			details:  `{"ip":"1.2.3.4"}`,
			prevHash: genesisHash(),
		},
		{
			name:     "chained entry uses previous hash",
			id:       uuid.New().String(),
			action:   "config.update",
			details:  `{"key":"value"}`,
			prevHash: "abc123def456",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hash := ComputeHash(tt.id, tt.action, tt.details, tt.prevHash)
			require.NotEmpty(t, hash)

			// Verify it's a valid hex-encoded SHA-256 (64 chars).
			assert.Len(t, hash, 64)
			_, err := hex.DecodeString(hash)
			require.NoError(t, err)

			// Deterministic: same inputs produce same hash.
			hash2 := ComputeHash(tt.id, tt.action, tt.details, tt.prevHash)
			assert.Equal(t, hash, hash2)

			// Different inputs produce different hash.
			hash3 := ComputeHash(tt.id, "different.action", tt.details, tt.prevHash)
			assert.NotEqual(t, hash, hash3)
		})
	}
}

func TestGenesisHash(t *testing.T) {
	h := genesisHash()
	require.NotEmpty(t, h)
	assert.Len(t, h, 64)

	// Must equal SHA-256("genesis").
	expected := sha256.Sum256([]byte("genesis"))
	assert.Equal(t, hex.EncodeToString(expected[:]), h)
}

func TestImmutableAuditEntry_Fields(t *testing.T) {
	entry := ImmutableAuditEntry{
		ID:           uuid.New(),
		OrgID:        uuid.New(),
		ActorType:    ActorUser,
		ActorID:      uuid.New().String(),
		Action:       "resource.create",
		ResourceType: "gateway",
		ResourceID:   "gw-123",
		Details:      json.RawMessage(`{"name":"test"}`),
		IP:           "10.0.0.1",
		PrevHash:     "abc",
	}

	assert.NotEqual(t, uuid.Nil, entry.ID)
	assert.NotEqual(t, uuid.Nil, entry.OrgID)
	assert.Equal(t, ActorUser, entry.ActorType)
	assert.NotEmpty(t, entry.ActorID)
	assert.Equal(t, "resource.create", entry.Action)
	assert.Equal(t, "gateway", entry.ResourceType)
	assert.Equal(t, "gw-123", entry.ResourceID)
	assert.Equal(t, "10.0.0.1", entry.IP)
	assert.Equal(t, "abc", entry.PrevHash)
}

func TestActorTypeValues(t *testing.T) {
	assert.Equal(t, ActorType("user"), ActorUser)
	assert.Equal(t, ActorType("agent"), ActorAgent)
	assert.Equal(t, ActorType("system"), ActorSystem)
}

func TestValidateImmutableEntry(t *testing.T) {
	validEntry := ImmutableAuditEntry{
		OrgID:     uuid.New(),
		ActorType: ActorUser,
		ActorID:   uuid.New().String(),
		Action:    "test.action",
	}

	tests := []struct {
		name    string
		modify  func(ImmutableAuditEntry) ImmutableAuditEntry
		wantErr bool
	}{
		{"valid entry", func(e ImmutableAuditEntry) ImmutableAuditEntry { return e }, false},
		{"missing org_id", func(e ImmutableAuditEntry) ImmutableAuditEntry { e.OrgID = uuid.Nil; return e }, true},
		{"missing actor_type", func(e ImmutableAuditEntry) ImmutableAuditEntry { e.ActorType = ""; return e }, true},
		{"missing actor_id", func(e ImmutableAuditEntry) ImmutableAuditEntry { e.ActorID = ""; return e }, true},
		{"missing action", func(e ImmutableAuditEntry) ImmutableAuditEntry { e.Action = ""; return e }, true},
		{"invalid actor_type", func(e ImmutableAuditEntry) ImmutableAuditEntry { e.ActorType = "robot"; return e }, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry := tt.modify(validEntry)
			err := validateImmutableEntry(entry)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
