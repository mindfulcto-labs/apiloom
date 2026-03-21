package main

import (
	"context"
	"fmt"
	"os"

	"github.com/flexgateway/flexgateway/internal/declarative"
	"github.com/spf13/cobra"
)

var (
	applyFile     string
	applyDryRun   bool
	applyAllowDel bool
)

func newApplyCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "apply",
		Short: "Apply declarative configuration from a YAML manifest",
		Long: `Apply creates, updates, and optionally deletes routes and backends
to match the desired state described in a YAML manifest file.

Use --dry-run to preview changes without applying them.
Use --delete to allow removal of resources not in the manifest.`,
		RunE: runApply,
	}
	cmd.Flags().StringVarP(&applyFile, "file", "f", "", "Path to YAML manifest (required)")
	cmd.Flags().BoolVar(&applyDryRun, "dry-run", false, "Show what would change without applying")
	cmd.Flags().BoolVar(&applyAllowDel, "delete", false, "Allow deletion of resources not in manifest")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func init() {
	rootCmd.AddCommand(newApplyCmd())
}

func runApply(cmd *cobra.Command, _ []string) error {
	if orgID == "" {
		return fmt.Errorf("--org flag is required for apply")
	}

	manifest, err := declarative.ParseManifest(applyFile)
	if err != nil {
		return fmt.Errorf("parsing manifest: %w", err)
	}

	client := NewControlPlaneClient(apiURL, orgID)
	ctx := cmd.Context()

	if applyDryRun {
		return runDryRunApply(ctx, client, manifest)
	}

	result, err := declarative.Apply(ctx, client, manifest)
	if err != nil {
		return fmt.Errorf("applying config: %w", err)
	}

	fmt.Printf("Apply complete: %d created, %d updated, %d deleted\n",
		result.Created, result.Updated, result.Deleted)

	if len(result.Errors) > 0 {
		fmt.Fprintf(os.Stderr, "\n%d error(s) during apply:\n", len(result.Errors))
		for _, e := range result.Errors {
			fmt.Fprintf(os.Stderr, "  - %s\n", e)
		}
		return fmt.Errorf("apply completed with %d error(s)", len(result.Errors))
	}

	return nil
}

func runDryRunApply(ctx context.Context, client *ControlPlaneClient, manifest *declarative.GatewayManifest) error {
	actualRoutes, err := client.ListRoutes(ctx)
	if err != nil {
		return fmt.Errorf("fetching current routes: %w", err)
	}

	actualBackends, err := client.ListBackends(ctx)
	if err != nil {
		return fmt.Errorf("fetching current backends: %w", err)
	}

	diff := declarative.Diff(manifest, actualRoutes, actualBackends)
	printDiffResult(diff)

	return nil
}
