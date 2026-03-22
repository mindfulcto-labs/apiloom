package security

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

// SecretFinding represents a detected secret.
type SecretFinding struct {
	Type     string `json:"type"`
	Offset   int    `json:"offset"`
	Redacted string `json:"redacted"`
}

// secretPattern defines a named pattern for known secret types.
type secretPattern struct {
	name string
	re   *regexp.Regexp
}

// SecretScanner detects secrets using known prefixes and entropy analysis.
type SecretScanner struct {
	patterns         []secretPattern
	entropyThreshold float64
	entropyMinLen    int
	entropyRe        *regexp.Regexp
}

// NewSecretScanner creates a SecretScanner with precompiled patterns.
func NewSecretScanner() *SecretScanner {
	return &SecretScanner{
		patterns: []secretPattern{
			{name: "aws_access_key", re: regexp.MustCompile(`AKIA[0-9A-Z]{16}`)},
			{name: "github_token", re: regexp.MustCompile(`(?:ghp|gho|ghs|ghr)_[A-Za-z0-9]{36,}`)},
			{name: "stripe_key", re: regexp.MustCompile(`(?:sk|pk)_live_[A-Za-z0-9]{20,}`)},
		},
		entropyThreshold: 4.5,
		entropyMinLen:    40,
		entropyRe:        regexp.MustCompile(`[A-Za-z0-9+/=]{40,}`),
	}
}

// Scan searches input for secret patterns and high-entropy strings.
func (s *SecretScanner) Scan(input string) []SecretFinding {
	if input == "" {
		return nil
	}

	var findings []SecretFinding
	seen := make(map[int]bool)

	// Check known patterns first.
	for _, p := range s.patterns {
		locs := p.re.FindAllStringIndex(input, -1)
		for _, loc := range locs {
			if seen[loc[0]] {
				continue
			}
			seen[loc[0]] = true
			secret := input[loc[0]:loc[1]]
			findings = append(findings, SecretFinding{
				Type:     p.name,
				Offset:   loc[0],
				Redacted: redactSecret(secret),
			})
		}
	}

	// Check high-entropy strings.
	locs := s.entropyRe.FindAllStringIndex(input, -1)
	for _, loc := range locs {
		if seen[loc[0]] {
			continue
		}
		candidate := input[loc[0]:loc[1]]
		if len(candidate) < s.entropyMinLen {
			continue
		}
		if shannonEntropy(candidate) >= s.entropyThreshold {
			seen[loc[0]] = true
			findings = append(findings, SecretFinding{
				Type:     "high_entropy",
				Offset:   loc[0],
				Redacted: redactSecret(candidate),
			})
		}
	}

	return findings
}

// shannonEntropy calculates Shannon entropy of a string.
func shannonEntropy(s string) float64 {
	if len(s) == 0 {
		return 0
	}
	freq := make(map[rune]float64)
	for _, c := range s {
		freq[c]++
	}
	length := float64(len(s))
	entropy := 0.0
	for _, count := range freq {
		p := count / length
		if p > 0 {
			entropy -= p * math.Log2(p)
		}
	}
	return entropy
}

// redactSecret shows the first 4 chars and masks the rest.
func redactSecret(s string) string {
	if len(s) <= 4 {
		return strings.Repeat("*", len(s))
	}
	return fmt.Sprintf("%s***", s[:4])
}
