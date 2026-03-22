package masking_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/security/masking"
)

func TestSyntheticReplacer_Replace(t *testing.T) {
	t.Parallel()
	r := masking.NewSyntheticReplacer()

	tests := []struct {
		name        string
		piiType     string
		checkFn     func(t *testing.T, result string)
	}{
		{
			name:    "email returns masked email format",
			piiType: "email",
			checkFn: func(t *testing.T, result string) {
				t.Helper()
				assert.Contains(t, result, "@example-masked.com", "email must use example-masked.com domain")
				assert.True(t, strings.HasPrefix(result, "user"), "email must start with 'user'")
			},
		},
		{
			name:    "ssn returns invalid ssn with 000 prefix",
			piiType: "ssn",
			checkFn: func(t *testing.T, result string) {
				t.Helper()
				assert.True(t, strings.HasPrefix(result, "000-"), "SSN must start with 000- (reserved invalid prefix)")
				// Format: 000-XX-XXXX
				parts := strings.Split(result, "-")
				require.Len(t, parts, 3, "SSN must have format 000-XX-XXXX")
				assert.Equal(t, "000", parts[0])
				assert.Len(t, parts[1], 2)
				assert.Len(t, parts[2], 4)
			},
		},
		{
			name:    "credit_card returns luhn-invalid test card",
			piiType: "credit_card",
			checkFn: func(t *testing.T, result string) {
				t.Helper()
				assert.True(t, strings.HasPrefix(result, "4000-0000-0000-"), "credit card must use test prefix 4000-0000-0000-")
				parts := strings.Split(result, "-")
				require.Len(t, parts, 4)
				assert.Len(t, parts[3], 4)
			},
		},
		{
			name:    "phone returns 555 prefix fictional number",
			piiType: "phone",
			checkFn: func(t *testing.T, result string) {
				t.Helper()
				assert.True(t, strings.HasPrefix(result, "555-"), "phone must use 555- fictional prefix")
				parts := strings.Split(result, "-")
				require.Len(t, parts, 3)
				assert.Len(t, parts[1], 3)
				assert.Len(t, parts[2], 4)
			},
		},
		{
			name:    "name returns fictional name from list",
			piiType: "name",
			checkFn: func(t *testing.T, result string) {
				t.Helper()
				assert.NotEmpty(t, result)
				// Should contain a space (first last name format)
				assert.Contains(t, result, " ")
			},
		},
		{
			name:    "unknown piiType returns SYNTHETIC placeholder",
			piiType: "unknown_type",
			checkFn: func(t *testing.T, result string) {
				t.Helper()
				assert.Equal(t, "[SYNTHETIC]", result)
			},
		},
		{
			name:    "empty piiType returns SYNTHETIC placeholder",
			piiType: "",
			checkFn: func(t *testing.T, result string) {
				t.Helper()
				assert.Equal(t, "[SYNTHETIC]", result)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := r.Replace(tt.piiType)
			require.NotEmpty(t, result)
			tt.checkFn(t, result)
		})
	}
}

// TestSyntheticReplacer_UsesCryptoRand verifies that email values vary
// (near-certainty that crypto/rand is used, not a constant).
func TestSyntheticReplacer_EmailVaries(t *testing.T) {
	t.Parallel()
	r := masking.NewSyntheticReplacer()

	seen := make(map[string]bool)
	for i := 0; i < 20; i++ {
		seen[r.Replace("email")] = true
	}
	// With 99999 possible values, 20 draws should produce > 1 unique value
	assert.Greater(t, len(seen), 1, "email replacements should vary (crypto/rand must be used)")
}
