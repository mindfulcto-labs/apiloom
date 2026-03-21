package declarative

import (
	"context"
	"fmt"
)

// APIClient defines the operations needed to manage routes and backends
// on the control plane.
type APIClient interface {
	CreateRoute(ctx context.Context, route RouteManifest) error
	UpdateRoute(ctx context.Context, name string, route RouteManifest) error
	DeleteRoute(ctx context.Context, name string) error
	CreateBackend(ctx context.Context, backend BackendManifest) error
	UpdateBackend(ctx context.Context, name string, backend BackendManifest) error
	DeleteBackend(ctx context.Context, name string) error
	ListRoutes(ctx context.Context) ([]RouteManifest, error)
	ListBackends(ctx context.Context) ([]BackendManifest, error)
}

// ApplyResult summarizes what Apply did.
type ApplyResult struct {
	Created int
	Updated int
	Deleted int
	Errors  []error
}

// Apply fetches actual state from the API, computes a diff against the desired
// manifest, and executes changes. Order: create backends first (routes may
// reference them), then create/update routes, then delete routes, then delete
// backends.
func Apply(ctx context.Context, client APIClient, manifest *GatewayManifest) (*ApplyResult, error) {
	actualRoutes, err := client.ListRoutes(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing routes: %w", err)
	}

	actualBackends, err := client.ListBackends(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing backends: %w", err)
	}

	diff := Diff(manifest, actualRoutes, actualBackends)
	result := &ApplyResult{}

	if !diff.HasChanges() {
		return result, nil
	}

	// Build lookup maps for desired resources.
	routeByName := make(map[string]RouteManifest, len(manifest.Spec.Routes))
	for _, r := range manifest.Spec.Routes {
		routeByName[r.Name] = r
	}
	backendByName := make(map[string]BackendManifest, len(manifest.Spec.Backends))
	for _, b := range manifest.Spec.Backends {
		backendByName[b.Name] = b
	}

	// Phase 1: Create backends first (routes may reference them).
	for _, entry := range diff.Entries {
		if entry.Kind != "backend" || entry.Action != DiffCreate {
			continue
		}
		if err := client.CreateBackend(ctx, backendByName[entry.Name]); err != nil {
			result.Errors = append(result.Errors, fmt.Errorf("creating backend %q: %w", entry.Name, err))
			continue
		}
		result.Created++
	}

	// Phase 2: Update backends.
	for _, entry := range diff.Entries {
		if entry.Kind != "backend" || entry.Action != DiffUpdate {
			continue
		}
		if err := client.UpdateBackend(ctx, entry.Name, backendByName[entry.Name]); err != nil {
			result.Errors = append(result.Errors, fmt.Errorf("updating backend %q: %w", entry.Name, err))
			continue
		}
		result.Updated++
	}

	// Phase 3: Create and update routes.
	for _, entry := range diff.Entries {
		if entry.Kind != "route" {
			continue
		}
		switch entry.Action {
		case DiffCreate:
			if err := client.CreateRoute(ctx, routeByName[entry.Name]); err != nil {
				result.Errors = append(result.Errors, fmt.Errorf("creating route %q: %w", entry.Name, err))
				continue
			}
			result.Created++
		case DiffUpdate:
			if err := client.UpdateRoute(ctx, entry.Name, routeByName[entry.Name]); err != nil {
				result.Errors = append(result.Errors, fmt.Errorf("updating route %q: %w", entry.Name, err))
				continue
			}
			result.Updated++
		}
	}

	// Phase 4: Delete routes.
	for _, entry := range diff.Entries {
		if entry.Kind != "route" || entry.Action != DiffDelete {
			continue
		}
		if err := client.DeleteRoute(ctx, entry.Name); err != nil {
			result.Errors = append(result.Errors, fmt.Errorf("deleting route %q: %w", entry.Name, err))
			continue
		}
		result.Deleted++
	}

	// Phase 5: Delete backends (after routes that referenced them are gone).
	for _, entry := range diff.Entries {
		if entry.Kind != "backend" || entry.Action != DiffDelete {
			continue
		}
		if err := client.DeleteBackend(ctx, entry.Name); err != nil {
			result.Errors = append(result.Errors, fmt.Errorf("deleting backend %q: %w", entry.Name, err))
			continue
		}
		result.Deleted++
	}

	return result, nil
}
