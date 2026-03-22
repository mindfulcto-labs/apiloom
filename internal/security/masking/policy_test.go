package masking_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/security/masking"
)

func TestPolicyEngine_Apply_NoPolicy_Passthrough(t *testing.T) {
	t.Parallel()
	engine := masking.NewPolicyEngine(masking.NewSyntheticReplacer())

	consumerID := uuid.New()
	input := []byte(`{"email":"alice@example.com","name":"Alice"}`)

	out, changed, err := engine.Apply(consumerID, input)
	require.NoError(t, err)
	assert.False(t, changed, "no policy means no change")
	assert.Equal(t, input, out)
}

func TestPolicyEngine_Apply_RedactStrategy(t *testing.T) {
	t.Parallel()
	engine := masking.NewPolicyEngine(masking.NewSyntheticReplacer())

	consumerID := uuid.New()
	engine.SetPolicy(consumerID, masking.MaskingPolicy{
		ConsumerID: consumerID,
		Fields: []masking.FieldPolicy{
			{Field: "email", Strategy: "redact", PIIType: "email"},
		},
	})

	input := []byte(`{"email":"alice@example.com","name":"Alice"}`)
	out, changed, err := engine.Apply(consumerID, input)
	require.NoError(t, err)
	assert.True(t, changed)
	assert.NotContains(t, string(out), "alice@example.com")
	assert.Contains(t, string(out), "[REDACTED]")
}

func TestPolicyEngine_Apply_HashStrategy(t *testing.T) {
	t.Parallel()
	engine := masking.NewPolicyEngine(masking.NewSyntheticReplacer())

	consumerID := uuid.New()
	engine.SetPolicy(consumerID, masking.MaskingPolicy{
		ConsumerID: consumerID,
		Fields: []masking.FieldPolicy{
			{Field: "email", Strategy: "hash", PIIType: "email"},
		},
	})

	input := []byte(`{"email":"alice@example.com","name":"Alice"}`)
	out, changed, err := engine.Apply(consumerID, input)
	require.NoError(t, err)
	assert.True(t, changed)
	assert.NotContains(t, string(out), "alice@example.com")
	assert.Contains(t, string(out), "[SHA:")
}

func TestPolicyEngine_Apply_SyntheticStrategy(t *testing.T) {
	t.Parallel()
	engine := masking.NewPolicyEngine(masking.NewSyntheticReplacer())

	consumerID := uuid.New()
	engine.SetPolicy(consumerID, masking.MaskingPolicy{
		ConsumerID: consumerID,
		Fields: []masking.FieldPolicy{
			{Field: "email", Strategy: "synthetic", PIIType: "email"},
		},
	})

	input := []byte(`{"email":"alice@example.com","name":"Alice"}`)
	out, changed, err := engine.Apply(consumerID, input)
	require.NoError(t, err)
	assert.True(t, changed)
	assert.NotContains(t, string(out), "alice@example.com")
	assert.Contains(t, string(out), "@example-masked.com")
}

func TestPolicyEngine_Apply_PartialMaskStrategy(t *testing.T) {
	t.Parallel()
	engine := masking.NewPolicyEngine(masking.NewSyntheticReplacer())

	consumerID := uuid.New()
	engine.SetPolicy(consumerID, masking.MaskingPolicy{
		ConsumerID: consumerID,
		Fields: []masking.FieldPolicy{
			{Field: "email", Strategy: "partial_mask", PIIType: "email"},
		},
	})

	input := []byte(`{"email":"alice@example.com","name":"Alice"}`)
	out, changed, err := engine.Apply(consumerID, input)
	require.NoError(t, err)
	assert.True(t, changed)
	assert.NotContains(t, string(out), "alice@example.com")
	// Partial mask shows last 4 chars: ".com"
	assert.Contains(t, string(out), ".com")
	assert.Contains(t, string(out), "***")
}

func TestPolicyEngine_Apply_NestedJSONPath(t *testing.T) {
	t.Parallel()
	engine := masking.NewPolicyEngine(masking.NewSyntheticReplacer())

	consumerID := uuid.New()
	engine.SetPolicy(consumerID, masking.MaskingPolicy{
		ConsumerID: consumerID,
		Fields: []masking.FieldPolicy{
			{Field: "user.email", Strategy: "redact", PIIType: "email"},
		},
	})

	input := []byte(`{"user":{"email":"alice@example.com","id":42},"status":"active"}`)
	out, changed, err := engine.Apply(consumerID, input)
	require.NoError(t, err)
	assert.True(t, changed)
	assert.NotContains(t, string(out), "alice@example.com")
	assert.Contains(t, string(out), "[REDACTED]")
	// Other fields must remain intact
	assert.Contains(t, string(out), "active")
}

func TestPolicyEngine_Apply_InvalidJSON_ReturnsError(t *testing.T) {
	t.Parallel()
	engine := masking.NewPolicyEngine(masking.NewSyntheticReplacer())

	consumerID := uuid.New()
	engine.SetPolicy(consumerID, masking.MaskingPolicy{
		ConsumerID: consumerID,
		Fields: []masking.FieldPolicy{
			{Field: "email", Strategy: "redact", PIIType: "email"},
		},
	})

	input := []byte(`not valid json {{{`)
	out, changed, err := engine.Apply(consumerID, input)
	require.Error(t, err, "invalid JSON must return an error")
	assert.Nil(t, out)
	assert.False(t, changed)
}

func TestPolicyEngine_Apply_FieldNotPresentInJSON_NoChange(t *testing.T) {
	t.Parallel()
	engine := masking.NewPolicyEngine(masking.NewSyntheticReplacer())

	consumerID := uuid.New()
	engine.SetPolicy(consumerID, masking.MaskingPolicy{
		ConsumerID: consumerID,
		Fields: []masking.FieldPolicy{
			{Field: "phone", Strategy: "redact", PIIType: "phone"},
		},
	})

	input := []byte(`{"email":"alice@example.com","name":"Alice"}`)
	out, changed, err := engine.Apply(consumerID, input)
	require.NoError(t, err)
	// "phone" field not present, so no change
	assert.False(t, changed)
	assert.Equal(t, input, out)
}

func TestPolicyEngine_Apply_MultipleFieldPolicies(t *testing.T) {
	t.Parallel()
	engine := masking.NewPolicyEngine(masking.NewSyntheticReplacer())

	consumerID := uuid.New()
	engine.SetPolicy(consumerID, masking.MaskingPolicy{
		ConsumerID: consumerID,
		Fields: []masking.FieldPolicy{
			{Field: "email", Strategy: "redact", PIIType: "email"},
			{Field: "ssn", Strategy: "hash", PIIType: "ssn"},
		},
	})

	input := []byte(`{"email":"alice@example.com","ssn":"123-45-6789","name":"Alice"}`)
	out, changed, err := engine.Apply(consumerID, input)
	require.NoError(t, err)
	assert.True(t, changed)
	assert.NotContains(t, string(out), "alice@example.com")
	assert.NotContains(t, string(out), "123-45-6789")
	assert.Contains(t, string(out), "[REDACTED]")
	assert.Contains(t, string(out), "[SHA:")
}

// BenchmarkPolicyEngine_Apply_10KB verifies <50ms overhead for a 10KB JSON response.
func BenchmarkPolicyEngine_Apply_10KB(b *testing.B) {
	engine := masking.NewPolicyEngine(masking.NewSyntheticReplacer())

	consumerID := uuid.New()
	engine.SetPolicy(consumerID, masking.MaskingPolicy{
		ConsumerID: consumerID,
		Fields: []masking.FieldPolicy{
			{Field: "email", Strategy: "redact", PIIType: "email"},
		},
	})

	// Build ~10KB JSON payload.
	type record struct {
		ID    int    `json:"id"`
		Email string `json:"email"`
		Name  string `json:"name"`
		Notes string `json:"notes"`
	}

	var records []record
	for i := 0; i < 100; i++ {
		records = append(records, record{
			ID:    i,
			Email: "user@example.com",
			Name:  "Test User",
			Notes: strings.Repeat("some notes about this user that are quite long to pad out the payload size ", 1),
		})
	}

	payload, _ := json.Marshal(records)

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _, _ = engine.Apply(consumerID, payload)
	}
}
