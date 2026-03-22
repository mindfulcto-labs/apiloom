package masking

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/google/uuid"
)

// FieldPolicy defines how a specific JSON field in a response should be masked.
type FieldPolicy struct {
	// Field is the JSON path to the field, e.g. "email" or "user.email".
	Field string
	// Strategy is one of: "redact", "hash", "synthetic", "partial_mask".
	Strategy string
	// PIIType is the expected PII type (e.g. "email", "ssn"). If empty, any
	// string value in the field is masked without PII detection.
	PIIType string
}

// MaskingPolicy holds all field policies for a single consumer.
type MaskingPolicy struct {
	ConsumerID uuid.UUID
	Fields     []FieldPolicy
}

// PolicyEngine applies per-consumer masking policies to JSON response bodies.
// Policies are stored in memory, loaded from Postgres via PolicyStore.
type PolicyEngine struct {
	mu       sync.RWMutex
	policies map[uuid.UUID]MaskingPolicy
	synth    *SyntheticReplacer
}

// NewPolicyEngine creates a PolicyEngine with the given SyntheticReplacer.
func NewPolicyEngine(synth *SyntheticReplacer) *PolicyEngine {
	return &PolicyEngine{
		policies: make(map[uuid.UUID]MaskingPolicy),
		synth:    synth,
	}
}

// SetPolicy replaces the masking policy for the given consumer.
// Thread-safe for concurrent use.
func (e *PolicyEngine) SetPolicy(consumerID uuid.UUID, policy MaskingPolicy) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.policies[consumerID] = policy
}

// SetPolicies replaces all policies atomically. Used during periodic refresh.
func (e *PolicyEngine) SetPolicies(policies map[uuid.UUID]MaskingPolicy) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.policies = policies
}

// Apply applies the consumer's masking policy to the JSON data.
//
// Returns:
//   - (masked bytes, true, nil) when one or more fields were masked.
//   - (original bytes, false, nil) when no policy exists for consumerID or no fields matched.
//   - (nil, false, err) when data is not valid JSON (caller decides whether to block).
//
// Security: raw PII values are never logged. Only pii_type and field_path are logged.
func (e *PolicyEngine) Apply(consumerID uuid.UUID, data []byte) ([]byte, bool, error) {
	e.mu.RLock()
	policy, ok := e.policies[consumerID]
	e.mu.RUnlock()

	if !ok || len(policy.Fields) == 0 {
		return data, false, nil
	}

	// Parse JSON into a generic structure for field traversal.
	var root interface{}
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, false, fmt.Errorf("masking: unmarshal response JSON: %w", err)
	}

	changed := false
	for _, fp := range policy.Fields {
		if applyFieldPolicy(root, fp, e.synth) {
			changed = true
		}
	}

	if !changed {
		return data, false, nil
	}

	out, err := json.Marshal(root)
	if err != nil {
		return nil, false, fmt.Errorf("masking: re-marshal masked response: %w", err)
	}

	return out, true, nil
}

// applyFieldPolicy traverses the JSON document and masks the target field.
// Returns true if any replacement was made.
func applyFieldPolicy(root interface{}, fp FieldPolicy, synth *SyntheticReplacer) bool {
	parts := strings.Split(fp.Field, ".")
	return traverseAndMask(root, parts, fp, synth)
}

// traverseAndMask recursively walks the JSON tree following the path parts.
// When the target field is found, its string value is masked in-place.
func traverseAndMask(node interface{}, parts []string, fp FieldPolicy, synth *SyntheticReplacer) bool {
	if len(parts) == 0 || node == nil {
		return false
	}

	obj, ok := node.(map[string]interface{})
	if !ok {
		return false
	}

	key := parts[0]
	val, exists := obj[key]
	if !exists {
		return false
	}

	if len(parts) == 1 {
		// Leaf node — apply the mask.
		str, isStr := val.(string)
		if !isStr || str == "" {
			return false
		}
		masked := applyStrategy(str, fp.Strategy, fp.PIIType, synth)
		if masked == str {
			return false
		}
		obj[key] = masked
		return true
	}

	// Recurse into nested object.
	return traverseAndMask(val, parts[1:], fp, synth)
}

// applyStrategy masks a string value using the given strategy.
// piiType is used for synthetic replacement. For other strategies the type
// is used to decide the partial-mask length via SHA or redact.
func applyStrategy(value, strategy, piiType string, synth *SyntheticReplacer) string {
	switch strategy {
	case "hash":
		h := sha256.Sum256([]byte(value))
		return fmt.Sprintf("[SHA:%x]", h[:8])
	case "synthetic":
		if piiType == "" {
			return "[SYNTHETIC]"
		}
		return synth.Replace(piiType)
	case "partial_mask":
		if len(value) <= 4 {
			return "****"
		}
		return "***" + value[len(value)-4:]
	default: // "redact" and any unknown strategy
		return "[REDACTED]"
	}
}
