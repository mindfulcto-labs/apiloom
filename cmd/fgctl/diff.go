package main

import (
	"fmt"
	"os"

	"github.com/flexgateway/flexgateway/internal/declarative"
	"github.com/spf13/cobra"
)

var diffFile string

func newDiffCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "diff",
		Short: "Show differences between a YAML manifest and the current state",
		Long: `Diff compares a declarative YAML manifest against the current control
plane state and shows what would change if the manifest were applied.

Exit codes:
  0 - No changes needed
  1 - Changes detected
  2 - Error occurred`,
		RunE: runDiff,
	}
	cmd.Flags().StringVarP(&diffFile, "file", "f", "", "Path to YAML manifest (required)")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func init() {
	rootCmd.AddCommand(newDiffCmd())
}

func runDiff(cmd *cobra.Command, _ []string) error {
	if orgID == "" {
		return fmt.Errorf("--org flag is required for diff")
	}

	manifest, err := declarative.ParseManifest(diffFile)
	if err != nil {
		return fmt.Errorf("parsing manifest: %w", err)
	}

	client := NewControlPlaneClient(apiURL, orgID)
	ctx := cmd.Context()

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

	if diff.HasChanges() {
		os.Exit(1)
	}

	return nil
}

func printDiffResult(diff *declarative.DiffResult) {
	if !diff.HasChanges() {
		fmt.Println("No changes detected.")
		return
	}

	fmt.Printf("%d change(s) detected:\n\n", len(diff.Entries))
	for _, entry := range diff.Entries {
		var prefix string
		switch entry.Action {
		case declarative.DiffCreate:
			prefix = "  + "
		case declarative.DiffUpdate:
			prefix = "  ~ "
		case declarative.DiffDelete:
			prefix = "  - "
		}
		fmt.Printf("%s%s/%s", prefix, entry.Kind, entry.Name)
		if entry.Details != "" {
			fmt.Printf("  (%s)", entry.Details)
		}
		fmt.Println()
	}
	fmt.Println()
}
