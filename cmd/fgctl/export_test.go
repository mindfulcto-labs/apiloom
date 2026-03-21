package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExportCmd_RequiresOrgFlag(t *testing.T) {
	oldOrg := orgID
	orgID = ""
	defer func() { orgID = oldOrg }()

	oldOutput := exportOutput
	exportOutput = ""
	defer func() { exportOutput = oldOutput }()

	rootCmd.SetArgs([]string{"export", "--org", ""})
	err := rootCmd.Execute()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "--org flag is required")
}

func TestCobraCommandTree_ExportExists(t *testing.T) {
	t.Parallel()

	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "export" {
			found = true
		}
	}
	assert.True(t, found, "root command should have export subcommand")
}
