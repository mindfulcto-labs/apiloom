package importer

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// postmanCollection represents a Postman Collection v2.1 document.
type postmanCollection struct {
	Info     postmanInfo      `json:"info"`
	Variable []postmanVar     `json:"variable"`
	Item     []postmanItem    `json:"item"`
}

// postmanInfo holds collection metadata.
type postmanInfo struct {
	Name   string `json:"name"`
	Schema string `json:"schema"`
}

// postmanVar is a collection-level variable.
type postmanVar struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// postmanItem is either a request or a folder containing sub-items.
type postmanItem struct {
	Name    string         `json:"name"`
	Request *postmanReq    `json:"request,omitempty"`
	Item    []postmanItem  `json:"item,omitempty"`
}

// postmanReq describes a Postman request.
type postmanReq struct {
	Method string          `json:"method"`
	URL    json.RawMessage `json:"url"`
	Auth   *postmanAuth    `json:"auth,omitempty"`
}

// postmanAuth describes auth settings on a request.
type postmanAuth struct {
	Type string `json:"type"`
}

// postmanURL can be a string or a structured URL object.
type postmanURL struct {
	Raw      string   `json:"raw"`
	Protocol string   `json:"protocol"`
	Host     []string `json:"host"`
	Port     string   `json:"port"`
	Path     []string `json:"path"`
}

// ParsePostman parses a Postman Collection v2.1 JSON file and returns routes and backends.
// Returns an error for v1.0 collections.
func ParsePostman(filePath string) (*ImportResult, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("reading collection file: %w", err)
	}

	// Detect v1.0 collection (has "requests" array, no "info.schema").
	if isPostmanV1(data) {
		return nil, fmt.Errorf("Postman Collection v1 is not supported; export as Collection v2.1 from Postman")
	}

	var col postmanCollection
	if err := json.Unmarshal(data, &col); err != nil {
		return nil, fmt.Errorf("parsing postman collection: %w", err)
	}

	result := &ImportResult{}

	// Extract baseUrl from collection variables or first request URL.
	baseURL := extractBaseURL(col.Variable)

	// Walk item tree to collect routes.
	walkItems(col.Item, nil, result, &baseURL)

	// If no baseURL was found from variables, try first request URL.
	if baseURL == "" {
		baseURL = "http://localhost"
	}

	// Create backend from baseURL.
	bCfg, err := json.Marshal(backendCfg{
		URL:            baseURL,
		ConnectTimeout: "5s",
		ReadTimeout:    "30s",
	})
	if err != nil {
		return nil, fmt.Errorf("marshaling backend config: %w", err)
	}

	result.Backends = append(result.Backends, BackendSpec{
		Name:   hostToName(baseURL),
		Config: bCfg,
	})

	return result, nil
}

// isPostmanV1 detects Postman Collection v1.0 format.
func isPostmanV1(data []byte) bool {
	var probe struct {
		Requests json.RawMessage `json:"requests"`
		Info     *struct{}       `json:"info"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return false
	}
	// v1 has "requests" array and no "info" object.
	return probe.Requests != nil && probe.Info == nil
}

// extractBaseURL pulls {{baseUrl}} from collection variables.
func extractBaseURL(vars []postmanVar) string {
	for _, v := range vars {
		if v.Key == "baseUrl" {
			return v.Value
		}
	}
	return ""
}

// walkItems recursively processes Postman items, building routes.
// prefix tracks the folder hierarchy for route naming.
func walkItems(items []postmanItem, prefix []string, result *ImportResult, baseURL *string) {
	for _, item := range items {
		if item.Item != nil {
			// Folder — recurse with name added to prefix.
			walkItems(item.Item, append(prefix, item.Name), result, baseURL)
			continue
		}

		if item.Request == nil {
			continue
		}

		// Build route name from folder prefix + item name.
		parts := append(append([]string{}, prefix...), item.Name)
		routeName := sanitizeName(strings.Join(parts, "-"))

		method := strings.ToUpper(item.Request.Method)
		if method == "" {
			method = "GET"
		}

		endpoint := extractEndpoint(item.Request.URL)

		// If no baseURL from variables, try to extract from first request.
		if *baseURL == "" {
			*baseURL = extractHostFromURL(item.Request.URL)
		}

		hosts := []string{*baseURL}
		if *baseURL == "" {
			hosts = []string{"http://localhost"}
		}

		rCfg, _ := json.Marshal(routeConfig{
			Endpoint: endpoint,
			Method:   method,
			Backend: []backendRef{
				{Host: hosts, URLPattern: endpoint},
			},
			InputQueryStrings: []string{"*"},
			InputHeaders:      []string{"*"},
		})

		meta, _ := json.Marshal(routeMetadata{
			SourceFile: "postman",
		})

		result.Routes = append(result.Routes, RouteSpec{
			Name:     routeName,
			Config:   rCfg,
			Metadata: meta,
		})

		// Auth warnings.
		if item.Request.Auth != nil && item.Request.Auth.Type != "" {
			result.Warnings = append(result.Warnings,
				fmt.Sprintf("Route %q has auth configured (%s) — configure FlexGateway auth block separately",
					routeName, item.Request.Auth.Type))
		}
	}
}

// extractEndpoint parses the URL field (string or object) to get the path.
func extractEndpoint(raw json.RawMessage) string {
	if len(raw) == 0 {
		return "/"
	}

	// Try string first.
	var s string
	if err := json.Unmarshal(raw, &s); err == nil {
		return pathFromRawURL(s)
	}

	// Try structured URL object.
	var u postmanURL
	if err := json.Unmarshal(raw, &u); err == nil && len(u.Path) > 0 {
		return "/" + strings.Join(u.Path, "/")
	}

	return "/"
}

// extractHostFromURL extracts protocol://host:port from a structured URL.
func extractHostFromURL(raw json.RawMessage) string {
	if len(raw) == 0 {
		return ""
	}

	var u postmanURL
	if err := json.Unmarshal(raw, &u); err != nil {
		return ""
	}

	protocol := u.Protocol
	if protocol == "" {
		protocol = "http"
	}

	host := strings.Join(u.Host, ".")
	if host == "" {
		return ""
	}

	if u.Port != "" {
		return fmt.Sprintf("%s://%s:%s", protocol, host, u.Port)
	}
	return fmt.Sprintf("%s://%s", protocol, host)
}

// pathFromRawURL extracts the path portion from a raw URL string.
func pathFromRawURL(raw string) string {
	// Remove variable references like {{baseUrl}}.
	if idx := strings.Index(raw, "}}"); idx >= 0 {
		raw = raw[idx+2:]
	}

	// Remove protocol://host if present.
	if idx := strings.Index(raw, "://"); idx >= 0 {
		rest := raw[idx+3:]
		if slashIdx := strings.Index(rest, "/"); slashIdx >= 0 {
			raw = rest[slashIdx:]
		} else {
			return "/"
		}
	}

	if raw == "" || raw[0] != '/' {
		raw = "/" + raw
	}

	return raw
}
