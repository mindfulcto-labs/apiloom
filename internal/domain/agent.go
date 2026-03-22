package domain

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// TrustLevel represents the trust level assigned to an AI agent.
type TrustLevel string

const (
	TrustUntrusted TrustLevel = "untrusted"
	TrustBasic     TrustLevel = "basic"
	TrustElevated  TrustLevel = "elevated"
	TrustAdmin     TrustLevel = "admin"
)

// validTrustLevels enumerates all valid trust levels for validation.
var validTrustLevels = map[TrustLevel]bool{
	TrustUntrusted: true,
	TrustBasic:     true,
	TrustElevated:  true,
	TrustAdmin:     true,
}

// ValidTrustLevels returns the set of valid trust levels for external validation.
func ValidTrustLevels() map[TrustLevel]bool {
	return validTrustLevels
}

// AgentStatus represents the lifecycle status of an AI agent.
type AgentStatus string

const (
	AgentActive    AgentStatus = "active"
	AgentSuspended AgentStatus = "suspended"
	AgentRevoked   AgentStatus = "revoked"
)

// Agent represents an AI agent registered with FlexGateway.
// Each agent has a unique identity with trust level, capabilities, and lifecycle status.
type Agent struct {
	ID           uuid.UUID       `json:"id"`
	OrgID        uuid.UUID       `json:"org_id"`
	Name         string          `json:"name"`
	Description  string          `json:"description,omitempty"`
	OwnerID      uuid.UUID       `json:"owner_id"`
	Capabilities []string        `json:"capabilities"`
	TrustLevel   TrustLevel      `json:"trust_level"`
	Status       AgentStatus     `json:"status"`
	APIKeyHash   string          `json:"-"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// Validate checks that the agent has valid required fields.
func (a *Agent) Validate() error {
	if a.Name == "" {
		return fmt.Errorf("agent name is required")
	}
	if len(a.Name) > 255 {
		return fmt.Errorf("agent name must be 255 characters or fewer")
	}
	if !validTrustLevels[a.TrustLevel] {
		return fmt.Errorf("invalid trust level %q: must be one of untrusted, basic, elevated, admin", a.TrustLevel)
	}
	if a.Capabilities == nil {
		return fmt.Errorf("capabilities must not be nil")
	}
	return nil
}
