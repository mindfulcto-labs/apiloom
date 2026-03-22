package audit

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAgentAuditEntry_Validation(t *testing.T) {
	t.Run("valid entry has all required fields", func(t *testing.T) {
		e := AgentAuditEntry{
			AgentID: uuid.New(),
			OrgID:   uuid.New(),
			Action:  "tool_call",
		}
		assert.NotEqual(t, uuid.Nil, e.AgentID)
		assert.NotEmpty(t, e.Action)
	})
}

func TestAuditListParams_EffectiveLimit(t *testing.T) {
	tests := []struct {
		name  string
		limit int
		want  int
	}{
		{"zero defaults to 20", 0, 20},
		{"negative defaults to 20", -5, 20},
		{"normal value unchanged", 50, 50},
		{"exceeds max capped to 100", 200, 100},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := AuditListParams{Limit: tt.limit}
			assert.Equal(t, tt.want, p.EffectiveLimit())
		})
	}
}

func TestAuditPage_Structure(t *testing.T) {
	t.Run("empty page", func(t *testing.T) {
		page := &AuditPage{
			Data:    []AgentAuditEntry{},
			HasMore: false,
		}
		require.Empty(t, page.Data)
		assert.False(t, page.HasMore)
		assert.Empty(t, page.NextCursor)
	})

	t.Run("page with entries", func(t *testing.T) {
		now := time.Now()
		entries := []AgentAuditEntry{
			{ID: uuid.New(), AgentID: uuid.New(), Action: "tool_call", CreatedAt: now},
			{ID: uuid.New(), AgentID: uuid.New(), Action: "config_change", CreatedAt: now.Add(-time.Minute)},
		}
		page := &AuditPage{
			Data:       entries,
			NextCursor: entries[1].ID.String(),
			HasMore:    true,
		}
		require.Len(t, page.Data, 2)
		assert.True(t, page.HasMore)
		assert.NotEmpty(t, page.NextCursor)
	})
}
