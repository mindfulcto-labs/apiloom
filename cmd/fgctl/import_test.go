package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func writeTempSpec(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "spec.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

const testSpec = `
openapi: "3.0.3"
info:
  title: Test API
  version: "1.0"
servers:
  - url: http://api.example.com
paths:
  /health:
    get:
      operationId: getHealth
      responses:
        "200":
          description: OK
  /users:
    get:
      operationId: listUsers
      responses:
        "200":
          description: OK
    post:
      operationId: createUser
      responses:
        "201":
          description: Created
`

func TestCobraCommandTree(t *testing.T) {
	t.Parallel()

	// rootCmd should have "import" as a subcommand.
	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "import" {
			found = true
			// import should have "openapi" subcommand.
			openapiFound := false
			for _, sub := range cmd.Commands() {
				if sub.Name() == "openapi" {
					openapiFound = true
				}
			}
			assert.True(t, openapiFound, "import command should have openapi subcommand")
		}
	}
	assert.True(t, found, "root command should have import subcommand")
}

func TestCobraCommandTree_VersionExists(t *testing.T) {
	t.Parallel()

	found := false
	for _, cmd := range rootCmd.Commands() {
		if cmd.Name() == "version" {
			found = true
		}
	}
	assert.True(t, found, "root command should have version subcommand")
}

func TestImportOpenAPI_RequiresOrgFlag(t *testing.T) {
	specFile := writeTempSpec(t, testSpec)

	// Reset org flag to empty.
	oldOrg := orgID
	orgID = ""
	defer func() { orgID = oldOrg }()

	rootCmd.SetArgs([]string{"import", "openapi", specFile})
	err := rootCmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "--org flag is required")
}

func TestImportOpenAPI_DryRun(t *testing.T) {
	specFile := writeTempSpec(t, testSpec)

	// Set org flag.
	oldOrg := orgID
	orgID = "test-org"
	defer func() { orgID = oldOrg }()

	// Reset dry-run flag after test.
	oldDryRun := dryRun
	dryRun = false
	defer func() { dryRun = oldDryRun }()

	rootCmd.SetArgs([]string{"import", "openapi", specFile, "--dry-run", "--org", "test-org"})
	err := rootCmd.Execute()
	require.NoError(t, err)
}

func TestImportOpenAPI_MissingFile(t *testing.T) {
	oldOrg := orgID
	orgID = "test-org"
	defer func() { orgID = oldOrg }()

	rootCmd.SetArgs([]string{"import", "openapi", "/nonexistent/spec.yaml", "--org", "test-org"})
	err := rootCmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "parsing spec")
}

func TestImportOpenAPI_ExactArgsRequired(t *testing.T) {
	rootCmd.SetArgs([]string{"import", "openapi"})
	err := rootCmd.Execute()
	require.Error(t, err)
}
