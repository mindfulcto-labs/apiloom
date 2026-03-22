package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/flexgateway/flexgateway/internal/importer"
	"github.com/spf13/cobra"
)

var (
	dryRun bool
	prefix string
)

var importCmd = &cobra.Command{
	Use:   "import",
	Short: "Import API configurations from external formats",
}

var importOpenapiCmd = &cobra.Command{
	Use:   "openapi <spec-file>",
	Short: "Import routes and backends from an OpenAPI 3.x specification",
	Long: `Parse an OpenAPI 3.x spec file (YAML or JSON) and generate FlexGateway
routes and backends. Each path+method becomes a route, each server URL
becomes a backend.

Use --dry-run to preview what would be created without calling the API.`,
	Args: cobra.ExactArgs(1),
	RunE: runImportOpenAPI,
}

var importPostmanCmd = &cobra.Command{
	Use:   "postman <collection-file>",
	Short: "Import routes and backends from a Postman Collection v2.1",
	Long: `Parse a Postman Collection v2.1 JSON file and generate FlexGateway
routes and backends. Each request becomes a route, the base URL becomes
a backend. Nested folders are flattened into route name prefixes.

Use --dry-run to preview what would be created without calling the API.`,
	Args: cobra.ExactArgs(1),
	RunE: runImportPostman,
}

var importKongCmd = &cobra.Command{
	Use:   "kong <config-file>",
	Short: "Import routes and backends from a Kong declarative YAML config",
	Long: `Parse a Kong declarative YAML config file (format version 2.1 or 3.0)
and generate FlexGateway routes and backends. Each service becomes a
backend, each route becomes a FlexGateway route.

Use --dry-run to preview what would be created without calling the API.`,
	Args: cobra.ExactArgs(1),
	RunE: runImportKong,
}

func init() {
	importOpenapiCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Show what would be imported without making API calls")
	importOpenapiCmd.Flags().StringVar(&prefix, "prefix", "", "Prefix for generated route names (e.g., \"payments-\")")

	importPostmanCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Show what would be imported without making API calls")
	importPostmanCmd.Flags().StringVar(&prefix, "prefix", "", "Prefix for generated route names (e.g., \"payments-\")")

	importKongCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Show what would be imported without making API calls")
	importKongCmd.Flags().StringVar(&prefix, "prefix", "", "Prefix for generated route names (e.g., \"payments-\")")

	importCmd.AddCommand(importOpenapiCmd)
	importCmd.AddCommand(importPostmanCmd)
	importCmd.AddCommand(importKongCmd)
	rootCmd.AddCommand(importCmd)
}

func runImportOpenAPI(_ *cobra.Command, args []string) error {
	specFile := args[0]

	if orgID == "" {
		return fmt.Errorf("--org flag is required for import")
	}

	result, err := importer.ParseOpenAPI(specFile)
	if err != nil {
		return fmt.Errorf("parsing spec: %w", err)
	}

	return handleImportResult(result)
}

func runImportPostman(_ *cobra.Command, args []string) error {
	collectionFile := args[0]

	if orgID == "" {
		return fmt.Errorf("--org flag is required for import")
	}

	result, err := importer.ParsePostman(collectionFile)
	if err != nil {
		return fmt.Errorf("parsing collection: %w", err)
	}

	return handleImportResult(result)
}

func runImportKong(_ *cobra.Command, args []string) error {
	configFile := args[0]

	if orgID == "" {
		return fmt.Errorf("--org flag is required for import")
	}

	result, err := importer.ParseKong(configFile)
	if err != nil {
		return fmt.Errorf("parsing kong config: %w", err)
	}

	return handleImportResult(result)
}

// handleImportResult applies prefix, prints warnings, and handles dry-run or live import.
func handleImportResult(result *importer.ImportResult) error {
	if prefix != "" {
		for i := range result.Routes {
			result.Routes[i].Name = prefix + result.Routes[i].Name
		}
	}

	for _, w := range result.Warnings {
		fmt.Printf("WARNING: %s\n", w)
	}

	if dryRun {
		printDryRun(result)
		return nil
	}

	return postToControlPlane(result)
}

func printDryRun(result *importer.ImportResult) {
	fmt.Println("=== DRY RUN ===")
	fmt.Println()
	fmt.Printf("Backends (%d):\n", len(result.Backends))
	for _, b := range result.Backends {
		fmt.Printf("  - %s\n", b.Name)
	}
	fmt.Println()
	fmt.Printf("Routes (%d):\n", len(result.Routes))
	for _, r := range result.Routes {
		var cfg map[string]interface{}
		if err := json.Unmarshal(r.Config, &cfg); err == nil {
			fmt.Printf("  - %s  %s %s\n", r.Name, cfg["method"], cfg["endpoint"])
		} else {
			fmt.Printf("  - %s\n", r.Name)
		}
	}
	fmt.Println()
	fmt.Printf("Total: %d routes, %d backends\n", len(result.Routes), len(result.Backends))
}

// apiPayload is the JSON body sent to the control plane for route/backend creation.
type apiPayload struct {
	Name     string          `json:"name"`
	Config   json.RawMessage `json:"config"`
	Metadata json.RawMessage `json:"metadata,omitempty"`
}

func postToControlPlane(result *importer.ImportResult) error {
	client := &http.Client{Timeout: 30 * time.Second}
	var created, skipped int

	// Create backends first.
	for _, b := range result.Backends {
		status, err := postResource(client, apiURL+"/api/v1/backends", b.Name, b.Config, b.Metadata)
		if err != nil {
			return fmt.Errorf("creating backend %q: %w", b.Name, err)
		}
		if status == http.StatusConflict {
			fmt.Printf("Backend %q already exists, skipping\n", b.Name)
			skipped++
		} else {
			created++
		}
	}

	// Create routes.
	for _, r := range result.Routes {
		status, err := postResource(client, apiURL+"/api/v1/routes", r.Name, r.Config, r.Metadata)
		if err != nil {
			return fmt.Errorf("creating route %q: %w", r.Name, err)
		}
		if status == http.StatusConflict {
			fmt.Printf("Route %q already exists, skipping\n", r.Name)
			skipped++
		} else {
			created++
		}
	}

	fmt.Printf("Created %d resources for org %s", created, orgID)
	if skipped > 0 {
		fmt.Printf(" (%d already existed)", skipped)
	}
	fmt.Println()

	return nil
}

func postResource(client *http.Client, url, name string, config, metadata json.RawMessage) (int, error) {
	payload := apiPayload{
		Name:     name,
		Config:   config,
		Metadata: metadata,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return 0, fmt.Errorf("marshaling payload: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Organization-ID", orgID)

	resp, err := client.Do(req)
	if err != nil {
		return 0, fmt.Errorf("sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusConflict {
		return http.StatusConflict, nil
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return resp.StatusCode, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(respBody))
	}

	return resp.StatusCode, nil
}
