package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/flexgateway/flexgateway/internal/declarative"
	"github.com/spf13/cobra"
)

var (
	driftFile string
	driftJSON bool
)

func newDriftCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "drift",
		Short: "Detect configuration drift between a manifest and live state",
		Long: `Drift compares a declarative YAML manifest against the current control
plane state and reports any configuration drift.

Exit codes:
  0 - No drift (in sync)
  1 - Drift detected
  2 - Error occurred

Use --json for machine-readable output suitable for CI pipelines.`,
		RunE: runDrift,
	}
	cmd.Flags().StringVarP(&driftFile, "file", "f", "", "Path to YAML manifest (required)")
	cmd.Flags().BoolVar(&driftJSON, "json", false, "Output drift report as JSON")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func init() {
	rootCmd.AddCommand(newDriftCmd())
}

func runDrift(cmd *cobra.Command, _ []string) error {
	if orgID == "" {
		return fmt.Errorf("--org flag is required for drift")
	}

	manifest, err := declarative.ParseManifest(driftFile)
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

	report := declarative.DetectDrift(manifest, actualRoutes, actualBackends)

	if driftJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(report); err != nil {
			return fmt.Errorf("encoding JSON: %w", err)
		}
	} else {
		fmt.Printf("Drift Report (%s)\n\n", report.Timestamp.Format("2006-01-02 15:04:05 UTC"))
		if report.HasDrift() {
			printDiffResult(&declarative.DiffResult{Entries: report.Entries})
			fmt.Println(report.Summary())
		} else {
			fmt.Println(report.Summary())
		}
	}

	if report.HasDrift() {
		os.Exit(1)
	}

	return nil
}
