package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/flexgateway/flexgateway/internal/declarative"
	"github.com/spf13/cobra"
)

var (
	planFile        string
	planAutoApprove bool
	planDryRun      bool
	planAllowDel    bool
)

// planConfirmFn is the confirmation function used by plan. It defaults to
// reading from stdin, but tests can replace it to avoid blocking.
var planConfirmFn = func() bool {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Apply these changes? (yes/no): ")
	answer, _ := reader.ReadString('\n')
	return strings.TrimSpace(answer) == "yes"
}

func newPlanCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "plan",
		Short: "Preview and apply declarative configuration changes",
		Long: `Plan shows what changes would be made to match a YAML manifest,
then optionally applies them after confirmation. Similar to terraform plan.

Use --dry-run to preview changes without applying.
Use --auto-approve to skip the confirmation prompt.
Use --delete to allow removal of resources not in the manifest.`,
		RunE: runPlan,
	}
	cmd.Flags().StringVarP(&planFile, "file", "f", "", "Path to YAML manifest (required)")
	cmd.Flags().BoolVar(&planAutoApprove, "auto-approve", false, "Skip confirmation prompt")
	cmd.Flags().BoolVar(&planDryRun, "dry-run", false, "Show plan only, do not apply")
	cmd.Flags().BoolVar(&planAllowDel, "delete", false, "Allow deletion of resources not in manifest")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func init() {
	rootCmd.AddCommand(newPlanCmd())
}

func runPlan(cmd *cobra.Command, _ []string) error {
	if orgID == "" {
		return fmt.Errorf("--org flag is required for plan")
	}

	manifest, err := declarative.ParseManifest(planFile)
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

	if !diff.HasChanges() {
		fmt.Println("No changes. Infrastructure is up-to-date.")
		return nil
	}

	printDiffResult(diff)
	printPlanSummary(diff)

	if planDryRun {
		return nil
	}

	if !planAutoApprove {
		if !planConfirmFn() {
			fmt.Println("Aborted.")
			return nil
		}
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

func printPlanSummary(diff *declarative.DiffResult) {
	var creates, updates, deletes int
	for _, e := range diff.Entries {
		switch e.Action {
		case declarative.DiffCreate:
			creates++
		case declarative.DiffUpdate:
			updates++
		case declarative.DiffDelete:
			deletes++
		}
	}
	fmt.Printf("Plan: %d to create, %d to update, %d to delete.\n\n", creates, updates, deletes)
}
