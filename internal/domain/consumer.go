package domain

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Consumer represents an API consumer with identity and metadata.
// Consumers own API keys and are attached to request context during authentication.
type Consumer struct {
	ID             uuid.UUID       `json:"id"`
	OrganizationID uuid.UUID       `json:"organization_id"`
	Name           string          `json:"name"`
	Metadata  json.RawMessage `json:"metadata,omitempty"`
	IsActive  bool            `json:"is_active"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// APIKey represents a hashed API key belonging to a consumer.
// The raw key is returned only once at creation time and never stored.
type APIKey struct {
	ID                uuid.UUID       `json:"id"`
	OrganizationID    uuid.UUID       `json:"organization_id"`
	ConsumerID        uuid.UUID       `json:"consumer_id"`
	KeyHash           string          `json:"-"`
	KeyPrefix         string          `json:"key_prefix"`
	IsActive          bool            `json:"is_active"`
	DeprecatedAt      *time.Time      `json:"deprecated_at,omitempty"`
	ExpiresAt         *time.Time      `json:"expires_at,omitempty"`
	LastUsedAt        *time.Time      `json:"last_used_at,omitempty"`
	RateLimitOverride json.RawMessage `json:"rate_limit_override,omitempty"`
	CreatedAt         time.Time       `json:"created_at"`
}
