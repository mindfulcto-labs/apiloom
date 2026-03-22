// Package audit provides immutable audit logging with cryptographic hash chaining.
package audit

import (
	"encoding/json"
	"fmt"
	"strings"

	sec "github.com/flexgateway/flexgateway/internal/security"
)

// FieldChange represents a single field-level change in a diff.
type FieldChange struct {
	// Field is the JSON key path of the changed field.
	Field string `json:"field"`
	// Before is the value before the change (nil if field was added).
	Before interface{} `json:"before"`
	// After is the value after the change (nil if field was removed).
	After interface{} `json:"after"`
}

// DiffResult holds the result of a before/after JSON diff with secret redaction.
type DiffResult struct {
	// Before is the raw JSON of the before-state.
	Before json.RawMessage `json:"before"`
	// After is the raw JSON of the after-state.
	After json.RawMessage `json:"after"`
	// Changes is the list of field-level changes between before and after.
	Changes []FieldChange `json:"changes"`
}

// sensitiveFieldNames contains substrings that indicate a field holds a secret.
// Matching is case-insensitive and substring-based.
var sensitiveFieldNames = []string{
	"key",
	"secret",
	"token",
	"password",
	"credential",
	"api_key",
}

// safeFieldNames are never redacted, even if they match a sensitive substring pattern.
var safeFieldNames = map[string]bool{
	"id":         true,
	"name":       true,
	"created_at": true,
	"updated_at": true,
	"org_id":     true,
	"enabled":    true,
}

// DiffComputer computes before/after JSON diffs with secret redaction.
type DiffComputer struct {
	scanner *sec.SecretScanner
}

// NewDiffComputer creates a DiffComputer with a SecretScanner for value-level detection.
func NewDiffComputer() *DiffComputer {
	return &DiffComputer{
		scanner: sec.NewSecretScanner(),
	}
}

// ComputeDiff computes a field-level diff between two JSON byte slices.
// Both are unmarshalled as map[string]interface{}. Top-level keys are diffed.
// Field values that match sensitive field name patterns or contain detected
// secrets are replaced with "[REDACTED]" in the Changes output.
// Returns an error if either input is invalid JSON.
func (d *DiffComputer) ComputeDiff(before, after []byte) (DiffResult, error) {
	var beforeMap, afterMap map[string]interface{}
	if err := json.Unmarshal(before, &beforeMap); err != nil {
		return DiffResult{}, fmt.Errorf("parsing before JSON: %w", err)
	}
	if err := json.Unmarshal(after, &afterMap); err != nil {
		return DiffResult{}, fmt.Errorf("parsing after JSON: %w", err)
	}

	var changes []FieldChange

	// Check all keys in before map.
	for key, beforeVal := range beforeMap {
		afterVal, exists := afterMap[key]
		if !exists {
			// Field removed.
			changes = append(changes, FieldChange{
				Field:  key,
				Before: d.redactValue(key, beforeVal),
				After:  nil,
			})
			continue
		}
		// Field present in both — check for change.
		if !jsonValuesEqual(beforeVal, afterVal) {
			changes = append(changes, FieldChange{
				Field:  key,
				Before: d.redactValue(key, beforeVal),
				After:  d.redactValue(key, afterVal),
			})
		}
	}

	// Check for newly added fields.
	for key, afterVal := range afterMap {
		if _, exists := beforeMap[key]; !exists {
			changes = append(changes, FieldChange{
				Field:  key,
				Before: nil,
				After:  d.redactValue(key, afterVal),
			})
		}
	}

	return DiffResult{
		Before:  json.RawMessage(before),
		After:   json.RawMessage(after),
		Changes: changes,
	}, nil
}

// isSecretFieldName returns true if the field name indicates it holds a secret.
// Safe field names are never considered secret.
func isSecretFieldName(name string) bool {
	lower := strings.ToLower(name)
	if safeFieldNames[lower] {
		return false
	}
	for _, sensitive := range sensitiveFieldNames {
		if strings.Contains(lower, sensitive) {
			return true
		}
	}
	return false
}

// redactValue returns "[REDACTED]" if the field name is sensitive or if the
// SecretScanner detects any finding in the string representation of the value.
// Returns the original value otherwise.
func (d *DiffComputer) redactValue(key string, value interface{}) interface{} {
	if value == nil {
		return nil
	}

	// Always redact sensitive field names.
	if isSecretFieldName(key) {
		return "[REDACTED]"
	}

	// Run secret scanner on string representation of value.
	valueStr := fmt.Sprintf("%v", value)
	if findings := d.scanner.Scan(valueStr); len(findings) > 0 {
		return "[REDACTED]"
	}

	return value
}

// jsonValuesEqual performs a simple equality check on JSON-unmarshalled values.
// Numbers from JSON are float64, so direct comparison works.
func jsonValuesEqual(a, b interface{}) bool {
	// Use JSON round-trip for robust equality across types.
	aBytes, err := json.Marshal(a)
	if err != nil {
		return false
	}
	bBytes, err := json.Marshal(b)
	if err != nil {
		return false
	}
	return string(aBytes) == string(bBytes)
}
