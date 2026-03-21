package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/flexgateway/flexgateway/internal/declarative"
)

// ControlPlaneClient implements declarative.APIClient against the control plane REST API.
type ControlPlaneClient struct {
	baseURL string
	orgID   string
	http    *http.Client
}

// NewControlPlaneClient creates a client targeting the given base URL and org.
func NewControlPlaneClient(baseURL, orgID string) *ControlPlaneClient {
	return &ControlPlaneClient{
		baseURL: baseURL,
		orgID:   orgID,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

// apiResource is the JSON structure for route/backend API payloads.
type apiResource struct {
	Name     string      `json:"name"`
	Config   interface{} `json:"config"`
	Metadata interface{} `json:"metadata,omitempty"`
}

// listResponse is the paginated list response from the control plane.
type listResponse struct {
	Items   []json.RawMessage `json:"items"`
	HasMore bool              `json:"has_more"`
	Cursor  string            `json:"next_cursor"`
}

func (c *ControlPlaneClient) doRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshaling request body: %w", err)
		}
		reader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Organization-ID", c.orgID)

	return c.http.Do(req)
}

func (c *ControlPlaneClient) checkResponse(resp *http.Response) error {
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
	return fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
}

func (c *ControlPlaneClient) listAll(ctx context.Context, path string) ([]json.RawMessage, error) {
	var all []json.RawMessage
	cursor := ""

	for {
		url := path
		if cursor != "" {
			url += "?cursor=" + cursor
		}

		resp, err := c.doRequest(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}

		var lr listResponse
		if err := json.NewDecoder(resp.Body).Decode(&lr); err != nil {
			resp.Body.Close()
			return nil, fmt.Errorf("decoding list response: %w", err)
		}
		resp.Body.Close()

		all = append(all, lr.Items...)

		if !lr.HasMore {
			break
		}
		cursor = lr.Cursor
	}

	return all, nil
}

// ListRoutes fetches all routes from the control plane.
func (c *ControlPlaneClient) ListRoutes(ctx context.Context) ([]declarative.RouteManifest, error) {
	items, err := c.listAll(ctx, "/api/v1/routes")
	if err != nil {
		return nil, fmt.Errorf("listing routes: %w", err)
	}

	routes := make([]declarative.RouteManifest, 0, len(items))
	for _, item := range items {
		var r declarative.RouteManifest
		if err := json.Unmarshal(item, &r); err != nil {
			return nil, fmt.Errorf("unmarshaling route: %w", err)
		}
		routes = append(routes, r)
	}
	return routes, nil
}

// ListBackends fetches all backends from the control plane.
func (c *ControlPlaneClient) ListBackends(ctx context.Context) ([]declarative.BackendManifest, error) {
	items, err := c.listAll(ctx, "/api/v1/backends")
	if err != nil {
		return nil, fmt.Errorf("listing backends: %w", err)
	}

	backends := make([]declarative.BackendManifest, 0, len(items))
	for _, item := range items {
		var b declarative.BackendManifest
		if err := json.Unmarshal(item, &b); err != nil {
			return nil, fmt.Errorf("unmarshaling backend: %w", err)
		}
		backends = append(backends, b)
	}
	return backends, nil
}

// CreateRoute creates a new route.
func (c *ControlPlaneClient) CreateRoute(ctx context.Context, route declarative.RouteManifest) error {
	payload := apiResource{Name: route.Name, Config: route.Config, Metadata: route.Metadata}
	resp, err := c.doRequest(ctx, http.MethodPost, "/api/v1/routes", payload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return c.checkResponse(resp)
}

// UpdateRoute updates an existing route by name.
func (c *ControlPlaneClient) UpdateRoute(ctx context.Context, name string, route declarative.RouteManifest) error {
	payload := apiResource{Name: route.Name, Config: route.Config, Metadata: route.Metadata}
	resp, err := c.doRequest(ctx, http.MethodPut, "/api/v1/routes/"+name, payload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return c.checkResponse(resp)
}

// DeleteRoute deletes a route by name.
func (c *ControlPlaneClient) DeleteRoute(ctx context.Context, name string) error {
	resp, err := c.doRequest(ctx, http.MethodDelete, "/api/v1/routes/"+name, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return c.checkResponse(resp)
}

// CreateBackend creates a new backend.
func (c *ControlPlaneClient) CreateBackend(ctx context.Context, backend declarative.BackendManifest) error {
	payload := apiResource{Name: backend.Name, Config: backend.Config, Metadata: backend.Metadata}
	resp, err := c.doRequest(ctx, http.MethodPost, "/api/v1/backends", payload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return c.checkResponse(resp)
}

// UpdateBackend updates an existing backend by name.
func (c *ControlPlaneClient) UpdateBackend(ctx context.Context, name string, backend declarative.BackendManifest) error {
	payload := apiResource{Name: backend.Name, Config: backend.Config, Metadata: backend.Metadata}
	resp, err := c.doRequest(ctx, http.MethodPut, "/api/v1/backends/"+name, payload)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return c.checkResponse(resp)
}

// DeleteBackend deletes a backend by name.
func (c *ControlPlaneClient) DeleteBackend(ctx context.Context, name string) error {
	resp, err := c.doRequest(ctx, http.MethodDelete, "/api/v1/backends/"+name, nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return c.checkResponse(resp)
}

// Compile-time interface check.
var _ declarative.APIClient = (*ControlPlaneClient)(nil)
