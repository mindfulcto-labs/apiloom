package governance_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/governance"
)

func TestDetectNamingStyle(t *testing.T) {
	t.Parallel()
	tests := []struct {
		input string
		want  governance.NamingStyle
	}{
		{"userId", governance.CamelCase},
		{"userName", governance.CamelCase},
		{"myFieldName", governance.CamelCase},
		{"user_id", governance.SnakeCase},
		{"user_name", governance.SnakeCase},
		{"created_at", governance.SnakeCase},
		{"UserID", governance.PascalCase},
		{"UserName", governance.PascalCase},
		{"CreatedAt", governance.PascalCase},
		{"user-id", governance.KebabCase},
		{"user-name", governance.KebabCase},
		{"id", governance.Unknown},  // single word lowercase, no style
		{"ID", governance.PascalCase}, // matches PascalCase pattern (starts uppercase)
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			t.Parallel()
			got := governance.DetectNamingStyle(tc.input)
			assert.Equal(t, tc.want, got, "DetectNamingStyle(%q)", tc.input)
		})
	}
}

func TestNormalizeFieldName(t *testing.T) {
	t.Parallel()
	tests := []struct {
		input string
		want  string
	}{
		{"userId", "userid"},
		{"user_id", "userid"},
		{"UserID", "userid"},
		{"user-id", "userid"},
		{"created_at", "createdat"},
		{"createdAt", "createdat"},
		{"CreatedAt", "createdat"},
		{"created-at", "createdat"},
	}

	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			t.Parallel()
			got := governance.NormalizeFieldName(tc.input)
			assert.Equal(t, tc.want, got, "NormalizeFieldName(%q)", tc.input)
		})
	}
}

func TestAnalyzeInconsistencies(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		usages    []governance.NamingUsage
		wantCount int
		wantConcept string
	}{
		{
			name: "userId vs user_id across 2 APIs is flagged",
			usages: []governance.NamingUsage{
				{APIID: "api-1", FieldName: "userId", Style: governance.CamelCase, Context: "body"},
				{APIID: "api-1", FieldName: "userId", Style: governance.CamelCase, Context: "body"},
				{APIID: "api-2", FieldName: "user_id", Style: governance.SnakeCase, Context: "body"},
			},
			wantCount:   1,
			wantConcept: "userid",
		},
		{
			name: "only 1 API not flagged",
			usages: []governance.NamingUsage{
				{APIID: "api-1", FieldName: "userId", Style: governance.CamelCase, Context: "body"},
				{APIID: "api-1", FieldName: "user_id", Style: governance.SnakeCase, Context: "body"},
				{APIID: "api-1", FieldName: "UserID", Style: governance.PascalCase, Context: "body"},
			},
			wantCount: 0,
		},
		{
			name: "fewer than 3 total usages not flagged",
			usages: []governance.NamingUsage{
				{APIID: "api-1", FieldName: "userId", Style: governance.CamelCase, Context: "body"},
				{APIID: "api-2", FieldName: "user_id", Style: governance.SnakeCase, Context: "body"},
			},
			wantCount: 0,
		},
		{
			name: "consistent naming across 2+ APIs not flagged",
			usages: []governance.NamingUsage{
				{APIID: "api-1", FieldName: "user_id", Style: governance.SnakeCase, Context: "body"},
				{APIID: "api-2", FieldName: "user_id", Style: governance.SnakeCase, Context: "body"},
				{APIID: "api-3", FieldName: "user_id", Style: governance.SnakeCase, Context: "body"},
			},
			wantCount: 0,
		},
		{
			name: "3 usages, 2 APIs, 2 distinct styles flagged",
			usages: []governance.NamingUsage{
				{APIID: "api-1", FieldName: "userId", Style: governance.CamelCase, Context: "body"},
				{APIID: "api-1", FieldName: "userId", Style: governance.CamelCase, Context: "query"},
				{APIID: "api-2", FieldName: "user_id", Style: governance.SnakeCase, Context: "body"},
			},
			wantCount:   1,
			wantConcept: "userid",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := governance.AnalyzeInconsistencies(tc.usages)
			require.Len(t, got, tc.wantCount)
			if tc.wantCount > 0 {
				assert.Equal(t, tc.wantConcept, got[0].Concept)
				assert.GreaterOrEqual(t, len(got[0].Styles), 2, "should have 2+ distinct styles")
			}
		})
	}
}

func TestNamingAnalyzerFromSchema(t *testing.T) {
	t.Parallel()
	// Test the schema-based field extraction
	schemaJSON := `{
		"properties": {
			"userId": {"type": "string"},
			"createdAt": {"type": "string"}
		}
	}`
	fields := governance.ExtractFieldsFromSchema([]byte(schemaJSON))
	assert.Contains(t, fields, "userId")
	assert.Contains(t, fields, "createdAt")
}
