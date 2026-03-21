package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testManifest = `apiVersion: flexgateway/v1
kind: GatewayConfig
metadata:
  organization: test-org
spec:
  routes:
    - name: get-users
      config:
        endpoint: /users
        method: GET
  backends:
    - name: users-api
      config:
        host: https://api.example.com
`

func writeTempManifest(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "manifest.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

func TestApplyCmd_RequiresFileFlag(t *testing.T) {
	// Reset flags.
	oldOrg := orgID
	orgID = "test-org"
	defer func() { orgID = oldOrg }()

	rootCmd.SetArgs([]string{"apply"})
	err := rootCmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "required flag")
}

func TestApplyCmd_RequiresOrgFlag(t *testing.T) {
	path := writeTempManifest(t, testManifest)

	oldOrg := orgID
	orgID = ""
	defer func() { orgID = oldOrg }()

	// Reset file flag.
	oldFile := applyFile
	applyFile = ""
	defer func() { applyFile = oldFile }()

	rootCmd.SetArgs([]string{"apply", "-f", path, "--org", ""})
	err := rootCmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--org flag is required")
}

func TestApplyCmd_ParsesManifest(t *testing.T) {
	path := writeTempManifest(t, testManifest)

	oldOrg := orgID
	orgID = "test-org"
	defer func() { orgID = oldOrg }()

	oldFile := applyFile
	defer func() { applyFile = oldFile }()

	oldDryRun := applyDryRun
	defer func() { applyDryRun = oldDryRun }()

	// Apply with dry-run against a non-existent server will fail at HTTP level,
	// but the manifest parsing should succeed. We verify the flag is accepted.
	rootCmd.SetArgs([]string{"apply", "-f", path, "--org", "test-org", "--dry-run"})
	err := rootCmd.Execute()
	// Will fail because no server is running, but should fail with a connection error,
	// not a parsing error.
	if err != nil {
		assert.NotContains(t, err.Error(), "parsing manifest")
	}
}

func TestCobraCommandTree_ApplyExists(t *testing.T) {
	t.Parallel()

	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "apply" {
			found = true
		}
	}
	assert.True(t, found, "root command should have apply subcommand")
}
