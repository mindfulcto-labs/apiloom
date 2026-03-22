package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDriftCmd_RequiresFileFlag(t *testing.T) {
	oldOrg := orgID
	orgID = "test-org"
	defer func() { orgID = oldOrg }()

	rootCmd.SetArgs([]string{"drift"})
	err := rootCmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "required flag")
}

func TestDriftCmd_RequiresOrgFlag(t *testing.T) {
	path := writeTempManifest(t, testManifest)

	oldOrg := orgID
	orgID = ""
	defer func() { orgID = oldOrg }()

	oldFile := driftFile
	driftFile = ""
	defer func() { driftFile = oldFile }()

	rootCmd.SetArgs([]string{"drift", "-f", path, "--org", ""})
	err := rootCmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--org flag is required")
}

func TestCobraCommandTree_DriftExists(t *testing.T) {
	t.Parallel()

	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "drift" {
			found = true
		}
	}
	assert.True(t, found, "root command should have drift subcommand")
}
