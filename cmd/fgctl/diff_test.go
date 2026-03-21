package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDiffCmd_RequiresFileFlag(t *testing.T) {
	oldOrg := orgID
	orgID = "test-org"
	defer func() { orgID = oldOrg }()

	rootCmd.SetArgs([]string{"diff"})
	err := rootCmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "required flag")
}

func TestDiffCmd_RequiresOrgFlag(t *testing.T) {
	path := writeTempManifest(t, testManifest)

	oldOrg := orgID
	orgID = ""
	defer func() { orgID = oldOrg }()

	oldFile := diffFile
	diffFile = ""
	defer func() { diffFile = oldFile }()

	rootCmd.SetArgs([]string{"diff", "-f", path, "--org", ""})
	err := rootCmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--org flag is required")
}

func TestCobraCommandTree_DiffExists(t *testing.T) {
	t.Parallel()

	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "diff" {
			found = true
		}
	}
	assert.True(t, found, "root command should have diff subcommand")
}
