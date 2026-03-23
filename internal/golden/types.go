// Package golden provides golden path templates for creating fully configured, secure APIs.
package golden

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// TemplateBlock specifies a block to attach when applying a golden path template.
type TemplateBlock struct {
	Name           string         `json:"name"`             // e.g., "auth-jwt"
	ConfigOverride map[string]any `json:"config,omitempty"` // merged with block defaults
}

// Template defines a golden path for creating a pre-configured, secure API.
type Template struct {
	ID          uuid.UUID       `json:"id"`
	OrgID       uuid.UUID       `json:"org_id"`
	Name        string          `json:"name"`
	Slug        string          `json:"slug"`
	Description string          `json:"description"`
	Blocks      []TemplateBlock `json:"blocks"`
	Defaults    map[string]any  `json:"defaults"`
	IsBuiltin   bool            `json:"is_builtin"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// ApplyRequest specifies a new API to create from a golden path template.
type ApplyRequest struct {
	OrgID       uuid.UUID      `json:"org_id"`
	TemplateSlug string        `json:"template_slug"`
	RouteName   string         `json:"route_name"`          // the new route's name
	Endpoint    string         `json:"endpoint"`             // e.g., "/payments/v2"
	BackendURL  string         `json:"backend_url"`          // upstream URL
	Overrides   map[string]any `json:"overrides,omitempty"`  // any template default overrides
}

// ApplyResult reports what was created from a golden path apply.
type ApplyResult struct {
	RouteID     uuid.UUID `json:"route_id"`
	RouteName   string    `json:"route_name"`
	Endpoint    string    `json:"endpoint"`
	BlocksAdded []string  `json:"blocks_added"`
	AppliedAt   time.Time `json:"applied_at"`
}

// Store abstracts persistence for golden path templates.
type Store interface {
	Get(ctx context.Context, orgID uuid.UUID, slug string) (*Template, error)
	List(ctx context.Context, orgID uuid.UUID) ([]Template, error)
	Create(ctx context.Context, t *Template) error
	Delete(ctx context.Context, orgID uuid.UUID, id uuid.UUID) error
}
