package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

// RegisterSearchTools registers the search tool.
func RegisterSearchTools(reg *Registry, client *http.Client, apiBaseURL, orgID string) {
	h := &crudHelper{client: client, baseURL: strings.TrimRight(apiBaseURL, "/"), orgID: orgID}

	reg.Register(&Tool{
		Name:        "search",
		Description: "Search across routes (by name/path), backends (by host), and consumers (by name). Returns combined results grouped by type.",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"query":{"type":"string","description":"Search keyword"},"type":{"type":"string","enum":["routes","backends","consumers","all"],"description":"Resource type to search (default: all)"}},"required":["query"]}`),
		Handler:     h.search,
	})
}

type searchArgs struct {
	Query string `json:"query"`
	Type  string `json:"type"`
}

type searchResults struct {
	Query     string          `json:"query"`
	Routes    json.RawMessage `json:"routes,omitempty"`
	Backends  json.RawMessage `json:"backends,omitempty"`
	Consumers json.RawMessage `json:"consumers,omitempty"`
}

func (h *crudHelper) search(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
	var a searchArgs
	if err := json.Unmarshal(args, &a); err != nil {
		return nil, fmt.Errorf("invalid arguments: %w", err)
	}
	if a.Query == "" {
		return nil, fmt.Errorf("query is required")
	}
	if a.Type == "" {
		a.Type = "all"
	}

	results := searchResults{Query: a.Query}
	var mu sync.Mutex
	var wg sync.WaitGroup
	var firstErr error

	fetch := func(resourceType, path string, assign func(json.RawMessage)) {
		defer wg.Done()

		data, err := h.doRequest(ctx, http.MethodGet, path, nil)
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("fetching %s: %w", resourceType, err)
			}
			return
		}

		// Filter results client-side by keyword match.
		filtered := filterByKeyword(data, a.Query)
		assign(filtered)
	}

	if a.Type == "all" || a.Type == "routes" {
		wg.Add(1)
		go fetch("routes", "/api/v1/routes?limit=100", func(d json.RawMessage) { results.Routes = d })
	}
	if a.Type == "all" || a.Type == "backends" {
		wg.Add(1)
		go fetch("backends", "/api/v1/backends?limit=100", func(d json.RawMessage) { results.Backends = d })
	}
	if a.Type == "all" || a.Type == "consumers" {
		wg.Add(1)
		go fetch("consumers", "/api/v1/consumers?limit=100", func(d json.RawMessage) { results.Consumers = d })
	}

	wg.Wait()

	if firstErr != nil {
		return nil, firstErr
	}

	return json.Marshal(results)
}

// filterByKeyword filters a JSON response's "data" array by keyword match on string fields.
func filterByKeyword(data json.RawMessage, query string) json.RawMessage {
	query = strings.ToLower(query)

	// Try to parse as paged response with data array.
	var paged struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(data, &paged); err != nil {
		return data // return as-is if not parseable
	}

	var matched []json.RawMessage
	for _, item := range paged.Data {
		if containsKeyword(item, query) {
			matched = append(matched, item)
		}
	}

	if matched == nil {
		matched = []json.RawMessage{}
	}

	result, _ := json.Marshal(matched)
	return result
}

// containsKeyword checks if any string value in a JSON object contains the query.
func containsKeyword(data json.RawMessage, query string) bool {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(data, &obj); err != nil {
		return false
	}

	for _, v := range obj {
		var s string
		if err := json.Unmarshal(v, &s); err == nil {
			if strings.Contains(strings.ToLower(s), query) {
				return true
			}
		}
	}
	return false
}
