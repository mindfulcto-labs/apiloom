// Package declarative provides YAML-based declarative configuration management
// for FlexGateway. It supports diffing desired vs actual state, and applying
// changes to bring the control plane into the desired state.
package declarative

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// GatewayManifest is the top-level declarative config document.
type GatewayManifest struct {
	APIVersion string           `yaml:"apiVersion" json:"apiVersion"`
	Kind       string           `yaml:"kind" json:"kind"`
	Metadata   ManifestMetadata `yaml:"metadata" json:"metadata"`
	Spec       ManifestSpec     `yaml:"spec" json:"spec"`
}

// ManifestMetadata holds manifest-level metadata.
type ManifestMetadata struct {
	Organization string `yaml:"organization" json:"organization"`
}

// ManifestSpec holds the desired routes and backends.
type ManifestSpec struct {
	Routes   []RouteManifest   `yaml:"routes" json:"routes"`
	Backends []BackendManifest `yaml:"backends" json:"backends"`
}

// RouteManifest represents a single route in declarative config.
type RouteManifest struct {
	Name     string      `yaml:"name" json:"name"`
	Config   interface{} `yaml:"config" json:"config"`
	Metadata interface{} `yaml:"metadata,omitempty" json:"metadata,omitempty"`
}

// BackendManifest represents a single backend in declarative config.
type BackendManifest struct {
	Name     string      `yaml:"name" json:"name"`
	Config   interface{} `yaml:"config" json:"config"`
	Metadata interface{} `yaml:"metadata,omitempty" json:"metadata,omitempty"`
}

// ParseManifest reads and parses a YAML manifest file.
func ParseManifest(filePath string) (*GatewayManifest, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("reading manifest %s: %w", filePath, err)
	}

	return ParseManifestBytes(data)
}

// ParseManifestBytes parses a YAML manifest from raw bytes.
func ParseManifestBytes(data []byte) (*GatewayManifest, error) {
	var m GatewayManifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("parsing manifest YAML: %w", err)
	}

	return &m, nil
}

// WriteManifest marshals a manifest to YAML and writes it to a file.
func WriteManifest(filePath string, manifest *GatewayManifest) error {
	data, err := yaml.Marshal(manifest)
	if err != nil {
		return fmt.Errorf("marshaling manifest: %w", err)
	}

	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("writing manifest %s: %w", filePath, err)
	}

	return nil
}

// MarshalManifest marshals a manifest to YAML bytes.
func MarshalManifest(manifest *GatewayManifest) ([]byte, error) {
	data, err := yaml.Marshal(manifest)
	if err != nil {
		return nil, fmt.Errorf("marshaling manifest: %w", err)
	}

	return data, nil
}
