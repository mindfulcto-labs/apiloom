package declarative

import (
	"encoding/json"
	"fmt"
	"reflect"
)

// DiffAction describes the type of change needed.
type DiffAction string

const (
	// DiffCreate indicates a resource needs to be created.
	DiffCreate DiffAction = "create"
	// DiffUpdate indicates a resource needs to be updated.
	DiffUpdate DiffAction = "update"
	// DiffDelete indicates a resource needs to be deleted.
	DiffDelete DiffAction = "delete"
)

// DiffEntry describes a single change between desired and actual state.
type DiffEntry struct {
	Kind    string     `json:"kind"`
	Name    string     `json:"name"`
	Action  DiffAction `json:"action"`
	Details string     `json:"details,omitempty"`
}

// DiffResult holds all changes needed to reach desired state.
type DiffResult struct {
	Entries []DiffEntry `json:"entries"`
}

// HasChanges returns true if there are any pending changes.
func (d *DiffResult) HasChanges() bool {
	return len(d.Entries) > 0
}

// Diff compares desired (from manifest) vs actual (from API) and returns changes needed.
func Diff(desired *GatewayManifest, actualRoutes []RouteManifest, actualBackends []BackendManifest) *DiffResult {
	result := &DiffResult{}

	diffResources(result, "route", toNamedConfigs(desired.Spec.Routes), toNamedConfigs(actualRoutes))
	diffResources(result, "backend", toNamedBackendConfigs(desired.Spec.Backends), toNamedBackendConfigs(actualBackends))

	return result
}

type namedConfig struct {
	name   string
	config interface{}
}

func toNamedConfigs(routes []RouteManifest) []namedConfig {
	out := make([]namedConfig, len(routes))
	for i, r := range routes {
		out[i] = namedConfig{name: r.Name, config: r.Config}
	}
	return out
}

func toNamedBackendConfigs(backends []BackendManifest) []namedConfig {
	out := make([]namedConfig, len(backends))
	for i, b := range backends {
		out[i] = namedConfig{name: b.Name, config: b.Config}
	}
	return out
}

func diffResources(result *DiffResult, kind string, desired, actual []namedConfig) {
	actualByName := make(map[string]interface{}, len(actual))
	for _, a := range actual {
		actualByName[a.name] = a.config
	}

	desiredNames := make(map[string]bool, len(desired))
	for _, d := range desired {
		desiredNames[d.name] = true
		actualCfg, exists := actualByName[d.name]
		if !exists {
			result.Entries = append(result.Entries, DiffEntry{
				Kind:    kind,
				Name:    d.name,
				Action:  DiffCreate,
				Details: fmt.Sprintf("new %s", kind),
			})
			continue
		}

		if !configsEqual(d.config, actualCfg) {
			result.Entries = append(result.Entries, DiffEntry{
				Kind:    kind,
				Name:    d.name,
				Action:  DiffUpdate,
				Details: fmt.Sprintf("%s config changed", kind),
			})
		}
	}

	for _, a := range actual {
		if !desiredNames[a.name] {
			result.Entries = append(result.Entries, DiffEntry{
				Kind:    kind,
				Name:    a.name,
				Action:  DiffDelete,
				Details: fmt.Sprintf("%s not in desired state", kind),
			})
		}
	}
}

// configsEqual compares two config values by normalizing through JSON.
// This handles cases where map key ordering or type differences (e.g.,
// int vs float from different YAML/JSON parsers) would cause false mismatches.
func configsEqual(a, b interface{}) bool {
	aNorm := normalizeConfig(a)
	bNorm := normalizeConfig(b)
	return reflect.DeepEqual(aNorm, bNorm)
}

// normalizeConfig round-trips a value through JSON to get consistent types.
func normalizeConfig(v interface{}) interface{} {
	data, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var normalized interface{}
	if err := json.Unmarshal(data, &normalized); err != nil {
		return v
	}
	return normalized
}
