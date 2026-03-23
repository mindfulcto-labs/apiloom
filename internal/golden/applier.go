package golden

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// CreatedRoute holds the result of a route creation by RouteCreator.
type CreatedRoute struct {
	ID       uuid.UUID
	Name     string
	Endpoint string
}

// RouteCreator abstracts the config store operations needed to apply a golden path.
// Defined in consumer package per interfaces-in-consumer rule.
type RouteCreator interface {
	// CreateRoute creates a new route and returns its assigned ID.
	CreateRoute(ctx context.Context, name, endpoint, backendURL string, orgID uuid.UUID, defaults map[string]any) (uuid.UUID, error)

	// AttachBlock attaches a named block with the given config to an existing route.
	AttachBlock(ctx context.Context, routeID uuid.UUID, blockName string, config map[string]any) error
}

// Applier applies golden path templates to create fully configured, secure APIs.
type Applier struct {
	store   Store
	creator RouteCreator
}

// NewApplier creates an Applier with the provided template store and route creator.
func NewApplier(store Store, creator RouteCreator) *Applier {
	return &Applier{store: store, creator: creator}
}

// Apply creates a route + all template blocks from the specified golden path template.
// Returns ErrNotFound if the template slug does not exist.
// Returns ErrInvalidConfig if the request fields fail validation.
func (a *Applier) Apply(ctx context.Context, req ApplyRequest) (*ApplyResult, error) {
	if err := validateRequest(req); err != nil {
		return nil, err
	}

	tmpl, err := a.store.Get(ctx, req.OrgID, req.TemplateSlug)
	if err != nil {
		return nil, fmt.Errorf("getting template %q: %w", req.TemplateSlug, err)
	}

	// Merge template defaults with request overrides (request wins).
	defaults := mergeDefaults(tmpl.Defaults, req.Overrides)

	routeID, err := a.creator.CreateRoute(ctx, req.RouteName, req.Endpoint, req.BackendURL, req.OrgID, defaults)
	if err != nil {
		return nil, fmt.Errorf("creating route from template %q: %w", req.TemplateSlug, err)
	}

	blocksAdded := make([]string, 0, len(tmpl.Blocks))
	for _, block := range tmpl.Blocks {
		if attachErr := a.creator.AttachBlock(ctx, routeID, block.Name, block.ConfigOverride); attachErr != nil {
			return nil, fmt.Errorf("attaching block %q to route %s: %w", block.Name, routeID, attachErr)
		}
		blocksAdded = append(blocksAdded, block.Name)
	}

	return &ApplyResult{
		RouteID:     routeID,
		RouteName:   req.RouteName,
		Endpoint:    req.Endpoint,
		BlocksAdded: blocksAdded,
		AppliedAt:   time.Now().UTC(),
	}, nil
}

// validateRequest checks the ApplyRequest fields for correctness.
func validateRequest(req ApplyRequest) error {
	if len(req.RouteName) < 3 || len(req.RouteName) > 100 {
		return fmt.Errorf("route_name must be 3-100 characters: %w", domain.ErrInvalidConfig)
	}
	if !strings.HasPrefix(req.Endpoint, "/") {
		return fmt.Errorf("endpoint must start with /: %w", domain.ErrInvalidConfig)
	}
	if req.BackendURL == "" {
		return fmt.Errorf("backend_url must not be empty: %w", domain.ErrInvalidConfig)
	}
	return nil
}

// mergeDefaults creates a new map with template defaults overlaid by request overrides.
func mergeDefaults(templateDefaults, overrides map[string]any) map[string]any {
	merged := make(map[string]any, len(templateDefaults))
	for k, v := range templateDefaults {
		merged[k] = v
	}
	for k, v := range overrides {
		merged[k] = v
	}
	return merged
}
