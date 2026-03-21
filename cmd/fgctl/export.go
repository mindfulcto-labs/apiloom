package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/flexgateway/flexgateway/internal/declarative"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var (
	exportOutput string
	exportFormat string
)

func newExportCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export current configuration to a YAML or JSON manifest",
		Long: `Export fetches all routes and backends for the specified organization
and writes them as a declarative manifest file. The output can be fed
back into 'fgctl apply' without modification.`,
		RunE: runExport,
	}
	cmd.Flags().StringVarP(&exportOutput, "output", "o", "", "Output file path (default: stdout)")
	cmd.Flags().StringVar(&exportFormat, "format", "yaml", "Output format: yaml or json")
	return cmd
}

func init() {
	rootCmd.AddCommand(newExportCmd())
}

func runExport(cmd *cobra.Command, _ []string) error {
	if orgID == "" {
		return fmt.Errorf("--org flag is required for export")
	}

	client := NewControlPlaneClient(apiURL, orgID)
	ctx := cmd.Context()

	routes, err := client.ListRoutes(ctx)
	if err != nil {
		return fmt.Errorf("fetching routes: %w", err)
	}

	backends, err := client.ListBackends(ctx)
	if err != nil {
		return fmt.Errorf("fetching backends: %w", err)
	}

	manifest := &declarative.GatewayManifest{
		APIVersion: "flexgateway/v1",
		Kind:       "GatewayConfig",
		Metadata: declarative.ManifestMetadata{
			Organization: orgID,
		},
		Spec: declarative.ManifestSpec{
			Routes:   routes,
			Backends: backends,
		},
	}

	var data []byte
	switch exportFormat {
	case "json":
		data, err = json.MarshalIndent(manifest, "", "  ")
		if err != nil {
			return fmt.Errorf("marshaling JSON: %w", err)
		}
		data = append(data, '\n')
	case "yaml":
		data, err = yaml.Marshal(manifest)
		if err != nil {
			return fmt.Errorf("marshaling YAML: %w", err)
		}
	default:
		return fmt.Errorf("unsupported format %q (use yaml or json)", exportFormat)
	}

	if exportOutput == "" {
		_, err = os.Stdout.Write(data)
		return err
	}

	if err := os.WriteFile(exportOutput, data, 0644); err != nil {
		return fmt.Errorf("writing output file: %w", err)
	}

	fmt.Fprintf(os.Stderr, "Exported %d routes and %d backends to %s\n",
		len(routes), len(backends), exportOutput)
	return nil
}
