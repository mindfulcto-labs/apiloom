package audit

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func makeChainEntries(n int) []ImmutableAuditEntry {
	orgID := uuid.New()
	entries := make([]ImmutableAuditEntry, 0, n)

	prevHash := genesisHash()
	for i := 0; i < n; i++ {
		id := uuid.New()
		action := "test.action"
		details := json.RawMessage(`{"i":` + string(rune('0'+i)) + `}`)
		hash := ComputeHash(id.String(), action, string(details), prevHash)

		entries = append(entries, ImmutableAuditEntry{
			ID:        id,
			OrgID:     orgID,
			ActorType: ActorSystem,
			ActorID:   "system",
			Action:    action,
			Details:   details,
			PrevHash:  hash,
			CreatedAt: time.Now().Add(time.Duration(i) * time.Second),
		})
		prevHash = hash
	}
	return entries
}

func TestVerifyChain_ValidChain(t *testing.T) {
	entries := makeChainEntries(5)
	valid, brokenAt := VerifyChain(entries)
	assert.True(t, valid)
	assert.Equal(t, -1, brokenAt)
}

func TestVerifyChain_EmptyChain(t *testing.T) {
	valid, brokenAt := VerifyChain(nil)
	assert.True(t, valid)
	assert.Equal(t, -1, brokenAt)
}

func TestVerifyChain_SingleEntry(t *testing.T) {
	entries := makeChainEntries(1)
	valid, brokenAt := VerifyChain(entries)
	assert.True(t, valid)
	assert.Equal(t, -1, brokenAt)
}

func TestVerifyChain_TamperedEntry(t *testing.T) {
	entries := makeChainEntries(5)

	// Tamper with entry at index 2: change the action.
	entries[2].Action = "tampered.action"

	valid, brokenAt := VerifyChain(entries)
	assert.False(t, valid)
	assert.Equal(t, 2, brokenAt)
}

func TestVerifyChain_TamperedFirstEntry(t *testing.T) {
	entries := makeChainEntries(3)

	// Tamper with genesis entry.
	entries[0].Action = "tampered"

	valid, brokenAt := VerifyChain(entries)
	assert.False(t, valid)
	assert.Equal(t, 0, brokenAt)
}

func TestVerifyChain_TamperedLastEntry(t *testing.T) {
	entries := makeChainEntries(4)

	// Tamper with last entry.
	entries[3].Details = json.RawMessage(`{"tampered":true}`)

	valid, brokenAt := VerifyChain(entries)
	assert.False(t, valid)
	assert.Equal(t, 3, brokenAt)
}

func TestVerifyChain_TamperedHash(t *testing.T) {
	entries := makeChainEntries(3)

	// Directly change the stored hash of entry 1.
	entries[1].PrevHash = "0000000000000000000000000000000000000000000000000000000000000000"

	valid, brokenAt := VerifyChain(entries)
	assert.False(t, valid)
	assert.Equal(t, 1, brokenAt)
}

func TestImmutableAuditListParams_EffectiveLimit(t *testing.T) {
	tests := []struct {
		name  string
		limit int
		want  int
	}{
		{"zero defaults to 20", 0, 20},
		{"negative defaults to 20", -5, 20},
		{"normal value", 50, 50},
		{"exceeds max capped to 100", 200, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := ImmutableAuditListParams{Limit: tt.limit}
			assert.Equal(t, tt.want, p.EffectiveLimit())
		})
	}
}

func TestImmutableAuditPage_Structure(t *testing.T) {
	t.Run("empty page", func(t *testing.T) {
		page := &ImmutableAuditPage{
			Data:    []ImmutableAuditEntry{},
			HasMore: false,
		}
		require.Empty(t, page.Data)
		assert.False(t, page.HasMore)
		assert.Empty(t, page.NextCursor)
	})

	t.Run("page with entries", func(t *testing.T) {
		entries := makeChainEntries(2)
		page := &ImmutableAuditPage{
			Data:       entries,
			NextCursor: entries[1].ID.String(),
			HasMore:    true,
		}
		require.Len(t, page.Data, 2)
		assert.True(t, page.HasMore)
		assert.NotEmpty(t, page.NextCursor)
	})
}
