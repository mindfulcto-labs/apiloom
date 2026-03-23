// Package notification provides a Postgres-backed store for in-app notifications
// and a dispatcher that fans alerts to multiple channels with preference filtering.
package notification

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Notification represents a persisted in-app notification for an organization.
type Notification struct {
	ID        uuid.UUID       `json:"id"`
	OrgID     uuid.UUID       `json:"org_id"`
	Type      string          `json:"type"`
	Title     string          `json:"title"`
	Body      string          `json:"body"`
	Severity  string          `json:"severity"`
	IsRead    bool            `json:"is_read"`
	Metadata  json.RawMessage `json:"metadata,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

// NotificationFilter restricts which notifications are returned by Store.List.
type NotificationFilter struct {
	OrgID  uuid.UUID
	IsRead *bool  // nil = all; true = read-only; false = unread-only
	Type   string // empty = all types
	Cursor string // opaque cursor for pagination
	Limit  int    // 0 = default (20)
}
