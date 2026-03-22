package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// RegisterCRUDTools registers the 8 CRUD tools for routes, consumers, and OpenAPI import.
func RegisterCRUDTools(reg *Registry, client *http.Client, apiBaseURL, orgID string) {
	h := &crudHelper{client: client, baseURL: strings.TrimRight(apiBaseURL, "/"), orgID: orgID}

	reg.Register(&Tool{
		Name:        "list-routes",
		Description: "List API routes with optional pagination (cursor, limit)",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"cursor":{"type":"string","description":"Pagination cursor"},"limit":{"type":"integer","description":"Max results (1-100, default 20)"}}}`),
		Handler:     h.listRoutes,
	})

	reg.Register(&Tool{
		Name:        "get-route",
		Description: "Get a single route by ID",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"id":{"type":"string","description":"Route UUID"}},"required":["id"]}`),
		Handler:     h.getRoute,
	})

	reg.Register(&Tool{
		Name:        "create-route",
		Description: "Create a new API route with name, config, and optional metadata",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"name":{"type":"string","description":"Route name"},"config":{"type":"object","description":"Lura-compatible route config"},"metadata":{"type":"object","description":"Optional metadata"}},"required":["name","config"]}`),
		Handler:     h.createRoute,
	})

	reg.Register(&Tool{
		Name:        "update-route",
		Description: "Update an existing route by ID",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"id":{"type":"string","description":"Route UUID"},"name":{"type":"string"},"config":{"type":"object"},"metadata":{"type":"object"}},"required":["id","name","config"]}`),
		Handler:     h.updateRoute,
	})

	reg.Register(&Tool{
		Name:        "delete-route",
		Description: "Delete a route by ID",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"id":{"type":"string","description":"Route UUID"}},"required":["id"]}`),
		Handler:     h.deleteRoute,
	})

	reg.Register(&Tool{
		Name:        "import-openapi",
		Description: "Import routes from an OpenAPI spec (URL or inline JSON)",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"url":{"type":"string","description":"URL to fetch OpenAPI spec from"},"spec":{"type":"object","description":"Inline OpenAPI spec JSON"}}}`),
		Handler:     h.importOpenAPI,
	})

	reg.Register(&Tool{
		Name:        "list-consumers",
		Description: "List API consumers with optional pagination",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"cursor":{"type":"string","description":"Pagination cursor"},"limit":{"type":"integer","description":"Max results (1-100, default 20)"}}}`),
		Handler:     h.listConsumers,
	})

	reg.Register(&Tool{
		Name:        "manage-consumer-keys",
		Description: "Create or revoke an API key for a consumer",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"action":{"type":"string","enum":["create","revoke"],"description":"Action to perform"},"consumer_id":{"type":"string","description":"Consumer UUID"},"key_id":{"type":"string","description":"Key UUID (required for revoke)"}},"required":["action","consumer_id"]}`),
		Handler:     h.manageConsumerKeys,
	})
}

// crudHelper provides shared HTTP client logic for CRUD tools.
type crudHelper struct {
	client  *http.Client
	baseURL string
	orgID   string
}

const requestTimeout = 30 * time.Second

// doRequest executes an HTTP request to the control plane API and returns the response body.
func (h *crudHelper) doRequest(ctx context.Context, method, path string, body any) (json.RawMessage, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encoding request body: %w", err)
		}
		bodyReader = strings.NewReader(string(data))
	}

	url := h.baseURL + path
	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if h.orgID != "" {
		req.Header.Set("X-Organization-ID", h.orgID)
	}

	resp, err := h.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20)) // 10MB limit
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("API error (HTTP %d): %s", resp.StatusCode, string(respBody))
	}

	if len(respBody) == 0 {
		return json.RawMessage(`{"status":"ok"}`), nil
	}

	return respBody, nil
}

// --- Tool handlers ---

type listArgs struct {
	Cursor string `json:"cursor"`
	Limit  int    `json:"limit"`
}

func (h *crudHelper) listRoutes(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
	var a listArgs
	if args != nil {
		_ = json.Unmarshal(args, &a)
	}

	path := "/api/v1/routes"
	params := buildPaginationQuery(a.Cursor, a.Limit)
	if params != "" {
		path += "?" + params
	}

	return h.doRequest(ctx, http.MethodGet, path, nil)
}

type idArgs struct {
	ID string `json:"id"`
}

func (h *crudHelper) getRoute(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
	var a idArgs
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}
	if a.ID == "" {
		return nil, fmt.Errorf("id is required")
	}

	return h.doRequest(ctx, http.MethodGet, "/api/v1/routes/"+a.ID, nil)
}

type createRouteArgs struct {
	Name     string          `json:"name"`
	Config   json.RawMessage `json:"config"`
	Metadata json.RawMessage `json:"metadata,omitempty"`
}

func (h *crudHelper) createRoute(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
	var a createRouteArgs
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}
	if a.Name == "" {
		return nil, fmt.Errorf("name is required")
	}

	return h.doRequest(ctx, http.MethodPost, "/api/v1/routes", a)
}

type updateRouteArgs struct {
	ID       string          `json:"id"`
	Name     string          `json:"name"`
	Config   json.RawMessage `json:"config"`
	Metadata json.RawMessage `json:"metadata,omitempty"`
}

func (h *crudHelper) updateRoute(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
	var a updateRouteArgs
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}
	if a.ID == "" {
		return nil, fmt.Errorf("id is required")
	}

	body := createRouteArgs{Name: a.Name, Config: a.Config, Metadata: a.Metadata}
	return h.doRequest(ctx, http.MethodPut, "/api/v1/routes/"+a.ID, body)
}

func (h *crudHelper) deleteRoute(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
	var a idArgs
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}
	if a.ID == "" {
		return nil, fmt.Errorf("id is required")
	}

	return h.doRequest(ctx, http.MethodDelete, "/api/v1/routes/"+a.ID, nil)
}

type importOpenAPIArgs struct {
	URL  string          `json:"url"`
	Spec json.RawMessage `json:"spec"`
}

func (h *crudHelper) importOpenAPI(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
	var a importOpenAPIArgs
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}

	body := map[string]any{}
	if a.URL != "" {
		body["url"] = a.URL
	}
	if a.Spec != nil {
		body["spec"] = a.Spec
	}

	return h.doRequest(ctx, http.MethodPost, "/api/v1/import/openapi", body)
}

func (h *crudHelper) listConsumers(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
	var a listArgs
	if args != nil {
		_ = json.Unmarshal(args, &a)
	}

	path := "/api/v1/consumers"
	params := buildPaginationQuery(a.Cursor, a.Limit)
	if params != "" {
		path += "?" + params
	}

	return h.doRequest(ctx, http.MethodGet, path, nil)
}

type manageKeysArgs struct {
	Action     string `json:"action"`
	ConsumerID string `json:"consumer_id"`
	KeyID      string `json:"key_id"`
}

func (h *crudHelper) manageConsumerKeys(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
	var a manageKeysArgs
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}
	if a.ConsumerID == "" {
		return nil, fmt.Errorf("consumer_id is required")
	}

	switch a.Action {
	case "create":
		return h.doRequest(ctx, http.MethodPost, "/api/v1/consumers/"+a.ConsumerID+"/keys", nil)
	case "revoke":
		if a.KeyID == "" {
			return nil, fmt.Errorf("key_id is required for revoke action")
		}
		return h.doRequest(ctx, http.MethodDelete, "/api/v1/consumers/"+a.ConsumerID+"/keys/"+a.KeyID, nil)
	default:
		return nil, fmt.Errorf("action must be 'create' or 'revoke', got %q", a.Action)
	}
}

// buildPaginationQuery builds query string for cursor/limit params.
func buildPaginationQuery(cursor string, limit int) string {
	var parts []string
	if cursor != "" {
		parts = append(parts, "cursor="+cursor)
	}
	if limit > 0 {
		parts = append(parts, fmt.Sprintf("limit=%d", limit))
	}
	return strings.Join(parts, "&")
}
