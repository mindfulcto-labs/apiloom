package security

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScanner_MaskPII(t *testing.T) {
	t.Parallel()
	scanner := NewScanner()

	tests := []struct {
		name       string
		input      string
		strategy   MaskStrategy
		wantTypes  []string
		wantMasked []string // substrings that should appear in output
		wantGone   []string // substrings that should NOT appear in output
	}{
		{
			name:       "email detection and redaction",
			input:      `{"email": "alice@example.com", "name": "Alice"}`,
			strategy:   Redact,
			wantTypes:  []string{"email"},
			wantGone:   []string{"alice@example.com"},
			wantMasked: []string{"[REDACTED]"},
		},
		{
			name:       "SSN detection and redaction",
			input:      `SSN: 123-45-6789 is private`,
			strategy:   Redact,
			wantTypes:  []string{"ssn"},
			wantGone:   []string{"123-45-6789"},
			wantMasked: []string{"[REDACTED]"},
		},
		{
			name:       "credit card with valid Luhn",
			input:      `card: 4532015112830366`,
			strategy:   Redact,
			wantTypes:  []string{"credit_card"},
			wantGone:   []string{"4532015112830366"},
			wantMasked: []string{"[REDACTED]"},
		},
		{
			name:      "credit card with invalid Luhn is not detected",
			input:     `card: 4532015112830367`,
			strategy:  Redact,
			wantTypes: nil,
		},
		{
			name:       "phone number detection",
			input:      `Call me at +1-555-123-4567 please`,
			strategy:   Redact,
			wantTypes:  []string{"phone"},
			wantGone:   []string{"+1-555-123-4567"},
			wantMasked: []string{"[REDACTED]"},
		},
		{
			name:       "IP address detection",
			input:      `Server at 10.0.0.1 responded`,
			strategy:   Redact,
			wantTypes:  []string{"ip_address"},
			wantGone:   []string{"10.0.0.1"},
			wantMasked: []string{"[REDACTED]"},
		},
		{
			name:       "partial mask strategy shows last 4",
			input:      `SSN: 123-45-6789`,
			strategy:   PartialMask,
			wantTypes:  []string{"ssn"},
			wantMasked: []string{"***6789"},
		},
		{
			name:       "hash strategy replaces with hash prefix",
			input:      `email: alice@example.com`,
			strategy:   Hash,
			wantTypes:  []string{"email"},
			wantGone:   []string{"alice@example.com"},
			wantMasked: []string{"[SHA:"},
		},
		{
			name:       "multiple PII types in one input",
			input:      `Email: bob@test.com, SSN: 987-65-4320, Card: 4532015112830366`,
			strategy:   Redact,
			wantTypes:  []string{"email", "ssn", "credit_card"},
			wantGone:   []string{"bob@test.com", "987-65-4320", "4532015112830366"},
			wantMasked: []string{"[REDACTED]"},
		},
		{
			name:      "empty input returns empty",
			input:     "",
			strategy:  Redact,
			wantTypes: nil,
		},
		{
			name:      "no PII in clean input",
			input:     `{"status": "ok", "count": 42}`,
			strategy:  Redact,
			wantTypes: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			masked, detections := scanner.MaskPII([]byte(tt.input), tt.strategy)

			require.Len(t, detections, len(tt.wantTypes))

			for i, wantType := range tt.wantTypes {
				assert.Equal(t, wantType, detections[i].Type)
				assert.Greater(t, detections[i].Length, 0)
			}

			for _, gone := range tt.wantGone {
				assert.NotContains(t, string(masked), gone)
			}
			for _, present := range tt.wantMasked {
				assert.Contains(t, string(masked), present)
			}
		})
	}
}

func TestLuhnValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		number string
		valid  bool
	}{
		{"4532015112830366", true},
		{"4532015112830367", false},
		{"5425233430109903", true},
		{"4111111111111111", true},
		{"4111111111111112", false},
		{"378282246310005", true},  // AMEX
		{"6011111111111117", true}, // Discover
		{"0000000000000000", true}, // edge: all zeros passes Luhn
		{"1234567890", false},
	}

	for _, tt := range tests {
		t.Run(tt.number, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.valid, luhnValid(tt.number))
		})
	}
}
