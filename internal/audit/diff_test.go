package audit_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/audit"
)

func TestComputeDiff(t *testing.T) {
	t.Parallel()

	dc := audit.NewDiffComputer()

	tests := []struct {
		name        string
		before      string
		after       string
		wantChanges int
		wantErr     bool
		checks      func(t *testing.T, result audit.DiffResult)
	}{
		{
			name:        "equal JSON returns no changes",
			before:      `{"name":"my-route","enabled":true}`,
			after:       `{"name":"my-route","enabled":true}`,
			wantChanges: 0,
		},
		{
			name:        "added field shows Before=nil After=value",
			before:      `{"name":"my-route"}`,
			after:       `{"name":"my-route","enabled":true}`,
			wantChanges: 1,
			checks: func(t *testing.T, result audit.DiffResult) {
				t.Helper()
				require.Len(t, result.Changes, 1)
				assert.Equal(t, "enabled", result.Changes[0].Field)
				assert.Nil(t, result.Changes[0].Before)
				assert.Equal(t, true, result.Changes[0].After)
			},
		},
		{
			name:        "removed field shows Before=value After=nil",
			before:      `{"name":"my-route","enabled":true}`,
			after:       `{"name":"my-route"}`,
			wantChanges: 1,
			checks: func(t *testing.T, result audit.DiffResult) {
				t.Helper()
				require.Len(t, result.Changes, 1)
				assert.Equal(t, "enabled", result.Changes[0].Field)
				assert.Equal(t, true, result.Changes[0].Before)
				assert.Nil(t, result.Changes[0].After)
			},
		},
		{
			name:        "changed non-secret field shows both values",
			before:      `{"name":"old-route","timeout":30}`,
			after:       `{"name":"new-route","timeout":60}`,
			wantChanges: 2,
			checks: func(t *testing.T, result audit.DiffResult) {
				t.Helper()
				byField := make(map[string]audit.FieldChange)
				for _, c := range result.Changes {
					byField[c.Field] = c
				}
				assert.Equal(t, "old-route", byField["name"].Before)
				assert.Equal(t, "new-route", byField["name"].After)
				assert.Equal(t, float64(30), byField["timeout"].Before)
				assert.Equal(t, float64(60), byField["timeout"].After)
			},
		},
		{
			name:        "field named api_key always redacted",
			before:      `{"api_key":"sk_live_abc123","name":"test"}`,
			after:       `{"api_key":"sk_live_xyz789","name":"test-updated"}`,
			wantChanges: 2,
			checks: func(t *testing.T, result audit.DiffResult) {
				t.Helper()
				byField := make(map[string]audit.FieldChange)
				for _, c := range result.Changes {
					byField[c.Field] = c
				}
				assert.Equal(t, "[REDACTED]", byField["api_key"].Before, "api_key before must be redacted")
				assert.Equal(t, "[REDACTED]", byField["api_key"].After, "api_key after must be redacted")
				assert.Equal(t, "test", byField["name"].Before)
				assert.Equal(t, "test-updated", byField["name"].After)
			},
		},
		{
			name:        "field named secret always redacted",
			before:      `{"secret":"my_secret_value"}`,
			after:       `{"secret":"new_secret_value"}`,
			wantChanges: 1,
			checks: func(t *testing.T, result audit.DiffResult) {
				t.Helper()
				require.Len(t, result.Changes, 1)
				assert.Equal(t, "[REDACTED]", result.Changes[0].Before)
				assert.Equal(t, "[REDACTED]", result.Changes[0].After)
			},
		},
		{
			name:        "field named token always redacted",
			before:      `{"token":"ghp_abc123token"}`,
			after:       `{"token":"ghp_xyz789token"}`,
			wantChanges: 1,
			checks: func(t *testing.T, result audit.DiffResult) {
				t.Helper()
				require.Len(t, result.Changes, 1)
				assert.Equal(t, "[REDACTED]", result.Changes[0].Before)
				assert.Equal(t, "[REDACTED]", result.Changes[0].After)
			},
		},
		{
			name:        "field named password always redacted",
			before:      `{"password":"hunter2","enabled":true}`,
			after:       `{"password":"new_pass","enabled":true}`,
			wantChanges: 1,
			checks: func(t *testing.T, result audit.DiffResult) {
				t.Helper()
				require.Len(t, result.Changes, 1)
				assert.Equal(t, "password", result.Changes[0].Field)
				assert.Equal(t, "[REDACTED]", result.Changes[0].Before)
				assert.Equal(t, "[REDACTED]", result.Changes[0].After)
			},
		},
		{
			name: "field value containing AWS key gets redacted by scanner",
			// AKIAIOSFODNN7EXAMPLE is a well-known AWS key format
			before:      `{"name":"old","config":"use AKIAIOSFODNN7EXAMPLE00000 for auth"}`,
			after:       `{"name":"new","config":"clean config"}`,
			wantChanges: 2,
			checks: func(t *testing.T, result audit.DiffResult) {
				t.Helper()
				byField := make(map[string]audit.FieldChange)
				for _, c := range result.Changes {
					byField[c.Field] = c
				}
				assert.Equal(t, "[REDACTED]", byField["config"].Before, "config containing AWS key must be redacted")
				assert.Equal(t, "clean config", byField["config"].After)
			},
		},
		{
			name:    "invalid before JSON returns error",
			before:  `{invalid`,
			after:   `{"name":"test"}`,
			wantErr: true,
		},
		{
			name:    "invalid after JSON returns error",
			before:  `{"name":"test"}`,
			after:   `{invalid`,
			wantErr: true,
		},
		{
			name:        "safe fields id name created_at not redacted",
			before:      `{"id":"uuid-123","name":"my-route","created_at":"2024-01-01"}`,
			after:       `{"id":"uuid-456","name":"new-route","created_at":"2024-01-02"}`,
			wantChanges: 3,
			checks: func(t *testing.T, result audit.DiffResult) {
				t.Helper()
				byField := make(map[string]audit.FieldChange)
				for _, c := range result.Changes {
					byField[c.Field] = c
				}
				assert.Equal(t, "uuid-123", byField["id"].Before, "id field must not be redacted")
				assert.Equal(t, "my-route", byField["name"].Before, "name field must not be redacted")
			},
		},
		{
			name:        "nil before (create) handled",
			before:      `{}`,
			after:       `{"name":"new-route","enabled":true}`,
			wantChanges: 2,
		},
		{
			name:        "nil after (delete) handled",
			before:      `{"name":"my-route","enabled":true}`,
			after:       `{}`,
			wantChanges: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result, err := dc.ComputeDiff([]byte(tt.before), []byte(tt.after))
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			if tt.wantChanges >= 0 {
				assert.Len(t, result.Changes, tt.wantChanges)
			}
			if tt.checks != nil {
				tt.checks(t, result)
			}
			// Verify Before/After raw JSON is set.
			assert.NotNil(t, result.Before)
			assert.NotNil(t, result.After)
		})
	}
}

func TestDiffResultRawJSON(t *testing.T) {
	t.Parallel()

	dc := audit.NewDiffComputer()
	result, err := dc.ComputeDiff(
		[]byte(`{"name":"before"}`),
		[]byte(`{"name":"after"}`),
	)
	require.NoError(t, err)

	// Before and After should be valid JSON.
	var beforeMap, afterMap map[string]interface{}
	require.NoError(t, json.Unmarshal(result.Before, &beforeMap))
	require.NoError(t, json.Unmarshal(result.After, &afterMap))
	assert.Equal(t, "before", beforeMap["name"])
	assert.Equal(t, "after", afterMap["name"])
}
