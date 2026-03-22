package main

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlanCmd_RequiresFileFlag(t *testing.T) {
	oldOrg := orgID
	orgID = "test-org"
	defer func() { orgID = oldOrg }()

	rootCmd.SetArgs([]string{"plan"})
	err := rootCmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "required flag")
}

func TestPlanCmd_RequiresOrgFlag(t *testing.T) {
	path := writeTempManifest(t, testManifest)

	oldOrg := orgID
	orgID = ""
	defer func() { orgID = oldOrg }()

	oldFile := planFile
	planFile = ""
	defer func() { planFile = oldFile }()

	rootCmd.SetArgs([]string{"plan", "-f", path, "--org", ""})
	err := rootCmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--org flag is required")
}

func TestCobraCommandTree_PlanExists(t *testing.T) {
	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "plan" {
			found = true
		}
	}
	assert.True(t, found, "root command should have plan subcommand")
}

func TestPlanCmd_FlagsRegistered(t *testing.T) {
	var planCmd *cobra.Command
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "plan" {
			planCmd = cmd
			break
		}
	}
	require.NotNil(t, planCmd, "plan command must exist")

	f := planCmd.Flags()
	assert.NotNil(t, f.Lookup("file"), "should have --file flag")
	assert.NotNil(t, f.Lookup("auto-approve"), "should have --auto-approve flag")
	assert.NotNil(t, f.Lookup("dry-run"), "should have --dry-run flag")
	assert.NotNil(t, f.Lookup("delete"), "should have --delete flag")
}
