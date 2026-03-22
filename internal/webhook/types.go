// Package webhook provides webhook event delivery with HMAC-SHA256 signing
// and retry logic for FlexGateway config mutation notifications.
package webhook

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Event type constants for config mutations.
const (
	EventRouteCreated         = "route.created"
	EventRouteUpdated         = "route.updated"
	EventRouteDeleted         = "route.deleted"
	EventConsumerCreated      = "consumer.created"
	EventConsumerKeyRotated   = "consumer.key.rotated"
	EventConsumerKeyRevoked   = "consumer.key.revoked"
	EventPluginEnabled        = "plugin.enabled"
	EventPluginDisabled       = "plugin.disabled"
	EventPluginConfigChanged  = "plugin.config.changed"
	EventConfigVersionChanged = "config.version.changed"
	EventAnomalyDetected      = "anomaly.detected"
	EventAnomalyResolved      = "anomaly.resolved"
	EventSLOBreached          = "slo.breached"
)

// KnownEvents is the set of valid event type strings.
var KnownEvents = map[string]bool{
	EventRouteCreated:         true,
	EventRouteUpdated:         true,
	EventRouteDeleted:         true,
	EventConsumerCreated:      true,
	EventConsumerKeyRotated:   true,
	EventConsumerKeyRevoked:   true,
	EventPluginEnabled:        true,
	EventPluginDisabled:       true,
	EventPluginConfigChanged:  true,
	EventConfigVersionChanged: true,
	EventAnomalyDetected:      true,
	EventAnomalyResolved:      true,
	EventSLOBreached:          true,
}

// WebhookEndpoint represents a registered webhook target.
type WebhookEndpoint struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organization_id"`
	URL            string    `json:"url"`
	Secret         string    `json:"-"` // Never exposed in API responses
	Events         []string  `json:"events"`
	Description    string    `json:"description"`
	Active         bool      `json:"active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// WebhookDelivery records a delivery attempt for an event.
type WebhookDelivery struct {
	ID              uuid.UUID       `json:"id"`
	EndpointID      uuid.UUID       `json:"endpoint_id"`
	OrganizationID  uuid.UUID       `json:"organization_id"`
	Event           string          `json:"event"`
	Payload         json.RawMessage `json:"payload"`
	Status          string          `json:"status"` // pending, success, failed
	ResponseCode    *int            `json:"response_code,omitempty"`
	ResponseBody    *string         `json:"response_body,omitempty"`
	Attempts        int             `json:"attempts"`
	MaxAttempts     int             `json:"max_attempts"`
	LastAttemptedAt *time.Time      `json:"last_attempted_at,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
}

// WebhookPayload is the envelope sent to webhook endpoints.
type WebhookPayload struct {
	Event     string          `json:"event"`
	Timestamp time.Time       `json:"timestamp"`
	OrgID     uuid.UUID       `json:"org_id"`
	Data      json.RawMessage `json:"data"`
}
