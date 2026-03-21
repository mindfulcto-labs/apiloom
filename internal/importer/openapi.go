// Package importer provides tools to import API configurations from external formats.
package importer

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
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

// routeConfig is the JSON structure stored in RouteSpec.Config,
// matching Lura's endpoint configuration expectations.
type routeConfig struct {
	Endpoint          string           `json:"endpoint"`
	Method            string           `json:"method"`
	Backend           []backendRef     `json:"backend"`
	InputQueryStrings []string         `json:"input_query_strings"`
	InputHeaders      []string         `json:"input_headers"`
}

// backendRef is a reference to a backend host within a route config.
type backendRef struct {
	Host       []string `json:"host"`
	URLPattern string   `json:"url_pattern"`
}

// backendCfg is the JSON structure stored in BackendSpec.Config.
type backendCfg struct {
	URL            string `json:"url"`
	ConnectTimeout string `json:"connect_timeout"`
	ReadTimeout    string `json:"read_timeout"`
}

// routeMetadata is the JSON structure stored in RouteSpec.Metadata.
type routeMetadata struct {
	SourceFile    string   `json:"source_file"`
	OpenapiPath   string   `json:"openapi_path"`
	OpenapiMethod string   `json:"openapi_method"`
	Tags          []string `json:"tags,omitempty"`
}

var nonAlphaNum = regexp.MustCompile(`[^a-zA-Z0-9]+`)

// ParseOpenAPI parses an OpenAPI 3.x specification file and returns routes and backends.
// Supports both YAML and JSON formats. Returns an error for OpenAPI 2.x (Swagger) specs.
func ParseOpenAPI(filePath string) (*ImportResult, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("reading spec file: %w", err)
	}

	// Detect Swagger 2.x before attempting OpenAPI 3.x parse.
	if isSwagger2(data) {
		return nil, fmt.Errorf("OpenAPI 2.x (Swagger) is not supported; convert to OpenAPI 3.x first (see https://converter.swagger.io)")
	}

	loader := openapi3.NewLoader()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	doc, err := loader.LoadFromData(data)
	if err != nil {
		return nil, fmt.Errorf("parsing OpenAPI spec: %w", err)
	}

	if err := doc.Validate(ctx); err != nil {
		return nil, fmt.Errorf("validating OpenAPI spec: %w", err)
	}

	result := &ImportResult{}

	// Parse servers into backends.
	serverURLs := parseServers(doc)
	for _, sURL := range serverURLs {
		bCfg, marshalErr := json.Marshal(backendCfg{
			URL:            sURL,
			ConnectTimeout: "5s",
			ReadTimeout:    "30s",
		})
		if marshalErr != nil {
			return nil, fmt.Errorf("marshaling backend config: %w", marshalErr)
		}
		result.Backends = append(result.Backends, BackendSpec{
			Name:   hostToName(sURL),
			Config: bCfg,
		})
	}

	// Parse paths into routes.
	for path, pathItem := range doc.Paths.Map() {
		for method, op := range pathItem.Operations() {
			name := deriveRouteName(method, path, op)

			hosts := make([]string, len(serverURLs))
			copy(hosts, serverURLs)

			rCfg, marshalErr := json.Marshal(routeConfig{
				Endpoint: path,
				Method:   strings.ToUpper(method),
				Backend: []backendRef{
					{Host: hosts, URLPattern: path},
				},
				InputQueryStrings: []string{"*"},
				InputHeaders:      []string{"*"},
			})
			if marshalErr != nil {
				return nil, fmt.Errorf("marshaling route config: %w", marshalErr)
			}

			var tags []string
			if op != nil {
				tags = op.Tags
			}

			meta, marshalErr := json.Marshal(routeMetadata{
				SourceFile:    filePath,
				OpenapiPath:   path,
				OpenapiMethod: strings.ToUpper(method),
				Tags:          tags,
			})
			if marshalErr != nil {
				return nil, fmt.Errorf("marshaling route metadata: %w", marshalErr)
			}

			result.Routes = append(result.Routes, RouteSpec{
				Name:     name,
				Config:   rCfg,
				Metadata: meta,
			})
		}
	}

	return result, nil
}

// isSwagger2 checks if the raw spec data looks like a Swagger 2.x document.
func isSwagger2(data []byte) bool {
	// Quick check for swagger: "2.0" in the first 500 bytes.
	prefix := string(data)
	if len(prefix) > 500 {
		prefix = prefix[:500]
	}
	return strings.Contains(prefix, "swagger:") || strings.Contains(prefix, `"swagger"`)
}

// parseServers extracts server URLs from the OpenAPI document.
func parseServers(doc *openapi3.T) []string {
	var urls []string
	if doc.Servers == nil {
		return []string{"http://localhost"}
	}
	for _, s := range doc.Servers {
		u := strings.TrimRight(s.URL, "/")
		if u != "" {
			urls = append(urls, u)
		}
	}
	if len(urls) == 0 {
		return []string{"http://localhost"}
	}
	return urls
}

// hostToName converts a server URL to a sanitized backend name.
// e.g., "http://api.example.com" -> "api-example-com"
func hostToName(serverURL string) string {
	parsed, err := url.Parse(serverURL)
	if err != nil {
		// Fallback: sanitize the whole URL.
		return sanitizeName(serverURL)
	}
	host := parsed.Hostname()
	if host == "" {
		return sanitizeName(serverURL)
	}
	return sanitizeName(host)
}

// deriveRouteName produces a route name from the operation.
// Uses operationId if present, otherwise derives from method+path.
func deriveRouteName(method, path string, op *openapi3.Operation) string {
	if op != nil && op.OperationID != "" {
		return op.OperationID
	}
	// Remove leading slash, replace path params braces.
	clean := strings.TrimPrefix(path, "/")
	clean = strings.ReplaceAll(clean, "{", "")
	clean = strings.ReplaceAll(clean, "}", "")
	return sanitizeName(strings.ToLower(method) + "-" + clean)
}

// sanitizeName replaces non-alphanumeric characters with hyphens and trims.
func sanitizeName(s string) string {
	result := nonAlphaNum.ReplaceAllString(s, "-")
	result = strings.Trim(result, "-")
	// Collapse multiple hyphens.
	for strings.Contains(result, "--") {
		result = strings.ReplaceAll(result, "--", "-")
	}
	return result
}
