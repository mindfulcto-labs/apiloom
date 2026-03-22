package security

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

// MaskStrategy determines how detected PII is masked.
type MaskStrategy int

const (
	// Redact replaces PII with [REDACTED].
	Redact MaskStrategy = iota
	// Hash replaces PII with a truncated SHA-256 hash.
	Hash
	// PartialMask replaces PII showing only the last 4 characters.
	PartialMask
)

// Detection represents a single PII finding.
type Detection struct {
	Type   string `json:"type"`
	Offset int    `json:"offset"`
	Length int    `json:"length"`
}

// piiPattern defines a named PII regex with optional validation.
type piiPattern struct {
	name     string
	re       *regexp.Regexp
	validate func(string) bool
}

// Scanner detects and masks PII using compiled regex patterns.
type Scanner struct {
	patterns []piiPattern
}

// NewScanner creates a Scanner with precompiled PII detection patterns.
func NewScanner() *Scanner {
	return &Scanner{
		patterns: []piiPattern{
			{
				name: "email",
				re:   regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`),
			},
			{
				name: "ssn",
				re:   regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`),
			},
			{
				name:     "credit_card",
				re:       regexp.MustCompile(`\b(?:\d[ -]*?){13,19}\b`),
				validate: validateCreditCard,
			},
			{
				name: "phone",
				re:   regexp.MustCompile(`(?:\+?1[-.\s])?\(?\d{3}\)?[-.\s]\d{3}[-.\s]\d{4}\b`),
			},
			{
				name: "ip_address",
				re:   regexp.MustCompile(`\b(?:\d{1,3}\.){3}\d{1,3}\b`),
			},
		},
	}
}

// MaskPII scans input for PII, masks detected values, and returns the masked
// output with a detection report.
func (s *Scanner) MaskPII(input []byte, strategy MaskStrategy) ([]byte, []Detection) {
	if len(input) == 0 {
		return input, nil
	}

	str := string(input)
	var detections []Detection

	// Collect all matches with their positions.
	type match struct {
		start, end int
		ptype      string
	}
	var matches []match

	for _, p := range s.patterns {
		locs := p.re.FindAllStringIndex(str, -1)
		for _, loc := range locs {
			found := str[loc[0]:loc[1]]
			if p.validate != nil && !p.validate(found) {
				continue
			}
			matches = append(matches, match{
				start: loc[0],
				end:   loc[1],
				ptype: p.name,
			})
		}
	}

	if len(matches) == 0 {
		return input, nil
	}

	// Sort by start position for correct replacement.
	sort.Slice(matches, func(i, j int) bool {
		return matches[i].start < matches[j].start
	})

	// Remove overlapping matches (keep first/longest).
	filtered := matches[:0]
	lastEnd := 0
	for _, m := range matches {
		if m.start >= lastEnd {
			filtered = append(filtered, m)
			lastEnd = m.end
		}
	}

	// Build output with replacements.
	var out strings.Builder
	out.Grow(len(str))
	cursor := 0

	for _, m := range filtered {
		out.WriteString(str[cursor:m.start])

		original := str[m.start:m.end]
		replacement := maskValue(original, strategy)
		out.WriteString(replacement)

		detections = append(detections, Detection{
			Type:   m.ptype,
			Offset: m.start,
			Length: m.end - m.start,
		})

		cursor = m.end
	}
	out.WriteString(str[cursor:])

	return []byte(out.String()), detections
}

// maskValue applies the masking strategy to a single PII value.
func maskValue(original string, strategy MaskStrategy) string {
	switch strategy {
	case Hash:
		h := sha256.Sum256([]byte(original))
		return fmt.Sprintf("[SHA:%x]", h[:8])
	case PartialMask:
		if len(original) <= 4 {
			return "****"
		}
		return "***" + original[len(original)-4:]
	default: // Redact
		return "[REDACTED]"
	}
}

// validateCreditCard checks that a potential CC number passes Luhn validation.
func validateCreditCard(s string) bool {
	digits := extractDigits(s)
	if len(digits) < 13 || len(digits) > 19 {
		return false
	}
	return luhnValid(digits)
}

// luhnValid checks if a numeric string passes the Luhn algorithm.
func luhnValid(number string) bool {
	sum := 0
	nDigits := len(number)
	parity := nDigits % 2

	for i := 0; i < nDigits; i++ {
		digit := int(number[i] - '0')
		if digit < 0 || digit > 9 {
			return false
		}
		if i%2 == parity {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
	}

	return sum%10 == 0
}

// extractDigits removes non-digit characters from a string.
func extractDigits(s string) string {
	var b strings.Builder
	for _, c := range s {
		if c >= '0' && c <= '9' {
			b.WriteRune(c)
		}
	}
	return b.String()
}
