package domain

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAgent_Validate(t *testing.T) {
	validAgent := func() *Agent {
		return &Agent{
			ID:           uuid.New(),
			OrgID:        uuid.New(),
			Name:         "test-agent",
			OwnerID:      uuid.New(),
			Capabilities: []string{"tool_call"},
			TrustLevel:   TrustBasic,
			Status:       AgentActive,
		}
	}

	tests := []struct {
		name    string
		modify  func(a *Agent)
		wantErr string
	}{
		{
			name:   "valid agent passes validation",
			modify: func(a *Agent) {},
		},
		{
			name:   "valid agent with empty capabilities slice",
			modify: func(a *Agent) { a.Capabilities = []string{} },
		},
		{
			name:    "empty name rejected",
			modify:  func(a *Agent) { a.Name = "" },
			wantErr: "agent name is required",
		},
		{
			name:    "name over 255 chars rejected",
			modify:  func(a *Agent) { a.Name = string(make([]byte, 256)) },
			wantErr: "agent name must be 255 characters or fewer",
		},
		{
			name:    "invalid trust level rejected",
			modify:  func(a *Agent) { a.TrustLevel = "superadmin" },
			wantErr: "invalid trust level",
		},
		{
			name:    "empty string trust level rejected",
			modify:  func(a *Agent) { a.TrustLevel = "" },
			wantErr: "invalid trust level",
		},
		{
			name:    "nil capabilities rejected",
			modify:  func(a *Agent) { a.Capabilities = nil },
			wantErr: "capabilities must not be nil",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := validAgent()
			tt.modify(a)
			err := a.Validate()
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestTrustLevel_Constants(t *testing.T) {
	assert.Equal(t, TrustLevel("untrusted"), TrustUntrusted)
	assert.Equal(t, TrustLevel("basic"), TrustBasic)
	assert.Equal(t, TrustLevel("elevated"), TrustElevated)
	assert.Equal(t, TrustLevel("admin"), TrustAdmin)
}

func TestAgentStatus_Constants(t *testing.T) {
	assert.Equal(t, AgentStatus("active"), AgentActive)
	assert.Equal(t, AgentStatus("suspended"), AgentSuspended)
	assert.Equal(t, AgentStatus("revoked"), AgentRevoked)
}
