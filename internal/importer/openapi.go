// Package importer provides tools to import API configurations from external formats.
package importer

import (
	"encoding/json"
)

// ImportResult holds the routes and backends generated from an import operation.
type ImportResult struct {
	Routes   []RouteSpec   `json:"routes"`
	Backends []BackendSpec `json:"backends"`
	Warnings []string      `json:"warnings,omitempty"`
}

// RouteSpec describes a route to be created via the control plane API.
type RouteSpec struct {
	Name     string          `json:"name"`
	Config   json.RawMessage `json:"config"`
	Metadata json.RawMessage `json:"metadata,omitempty"`
}

// BackendSpec describes a backend to be created via the control plane API.
type BackendSpec struct {
	Name     string          `json:"name"`
	Config   json.RawMessage `json:"config"`
	Metadata json.RawMessage `json:"metadata,omitempty"`
}

// ParseOpenAPI parses an OpenAPI 3.x specification file and returns routes and backends.
func ParseOpenAPI(_ string) (*ImportResult, error) {
	// Stub: will be implemented in GREEN phase.
	return nil, nil
}
