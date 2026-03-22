package security

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSecretScanner_Scan(t *testing.T) {
	t.Parallel()
	scanner := NewSecretScanner()

	tests := []struct {
		name      string
		input     string
		wantTypes []string
		wantCount int
	}{
		{
			name:      "AWS access key",
			input:     `aws_key = "AKIAIOSFODNN7EXAMPLE"`,
			wantTypes: []string{"aws_access_key"},
			wantCount: 1,
		},
		{
			name:      "GitHub personal access token",
			input:     `token: ghp_ABCDEFGHIJKLMNOPQRSTUVWXYZabcde12345`,
			wantTypes: []string{"github_token"},
			wantCount: 1,
		},
		{
			name:      "GitHub OAuth token",
			input:     `token: gho_ABCDEFGHIJKLMNOPQRSTUVWXYZabcde12345`,
			wantTypes: []string{"github_token"},
			wantCount: 1,
		},
		{
			name:      "Stripe live secret key",
			input:     `STRIPE_KEY=sk_live_ABCDEFGHIJKLMNOPQRSTUVWXYZab`,
			wantTypes: []string{"stripe_key"},
			wantCount: 1,
		},
		{
			name:      "Stripe live publishable key",
			input:     `PK=pk_live_ABCDEFGHIJKLMNOPQRSTUVWXYZab`,
			wantTypes: []string{"stripe_key"},
			wantCount: 1,
		},
		{
			name:      "high entropy base64 string",
			input:     `secret = "dGhpcyBpcyBhIHNlY3JldCB0b2tlbiB3aXRoIGhpZ2ggZW50cm9weQ=="`,
			wantTypes: []string{"high_entropy"},
			wantCount: 1,
		},
		{
			name:      "multiple secrets",
			input:     `AKIAIOSFODNN7EXAMPLE and ghp_ABCDEFGHIJKLMNOPQRSTUVWXYZabcde12345`,
			wantTypes: []string{"aws_access_key", "github_token"},
			wantCount: 2,
		},
		{
			name:      "no secrets in clean input",
			input:     `{"status": "ok", "message": "hello world"}`,
			wantCount: 0,
		},
		{
			name:      "empty input",
			input:     "",
			wantCount: 0,
		},
		{
			name:      "normal base64 below threshold is not flagged",
			input:     `data = "aGVsbG8gd29ybGQ="`,
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			findings := scanner.Scan(tt.input)

			require.Len(t, findings, tt.wantCount)
			for i, wantType := range tt.wantTypes {
				assert.Equal(t, wantType, findings[i].Type)
				// Redacted output should not contain the full secret.
				assert.NotContains(t, findings[i].Redacted, tt.input)
				assert.Greater(t, len(findings[i].Redacted), 0)
			}
		})
	}
}

func TestSecretScanner_Scan_RedactedFormat(t *testing.T) {
	t.Parallel()
	scanner := NewSecretScanner()

	findings := scanner.Scan(`key=AKIAIOSFODNN7EXAMPLE`)
	require.Len(t, findings, 1)
	// Redacted should show partial key with mask.
	assert.True(t, strings.Contains(findings[0].Redacted, "AKIA") || strings.Contains(findings[0].Redacted, "***"),
		"redacted should contain prefix or mask indicator")
}
