package ontology

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFingerprintBody(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		body          []byte
		wantErr       bool
		wantKeyPaths  []string
		sameAs        []byte // if set, fingerprint must equal sameAs fingerprint
		differentFrom []byte // if set, fingerprint must differ from differentFrom fingerprint
	}{
		{
			name:         "same structure different values produces same fingerprint",
			body:         []byte(`{"name":"alice","age":30}`),
			sameAs:       []byte(`{"name":"bob","age":99}`),
			wantKeyPaths: []string{"age", "name"},
		},
		{
			name:          "different structure produces different fingerprint",
			body:          []byte(`{"name":"alice"}`),
			differentFrom: []byte(`{"name":"alice","email":"x"}`),
			wantKeyPaths:  []string{"name"},
		},
		{
			name:         "nested object dot notation",
			body:         []byte(`{"a":{"b":1}}`),
			wantKeyPaths: []string{"a.b"},
		},
		{
			name:         "array of objects bracket notation",
			body:         []byte(`{"items":[{"price":10,"qty":1}]}`),
			wantKeyPaths: []string{"items[].price", "items[].qty"},
		},
		{
			name:         "array of scalars",
			body:         []byte(`{"x":[1,2,3]}`),
			wantKeyPaths: []string{"x[]"},
		},
		{
			name:         "invalid JSON returns error",
			body:         []byte(`not json`),
			wantErr:      true,
		},
		{
			name:         "empty JSON object returns empty fingerprint and empty paths",
			body:         []byte(`{}`),
			wantKeyPaths: []string{},
		},
		{
			name:         "empty array field",
			body:         []byte(`{"tags":[]}`),
			wantKeyPaths: []string{"tags[]"},
		},
		{
			name:         "deeply nested structure",
			body:         []byte(`{"a":{"b":{"c":"deep"}}}`),
			wantKeyPaths: []string{"a.b.c"},
		},
		{
			name:         "multiple top-level fields sorted",
			body:         []byte(`{"z":1,"a":2,"m":3}`),
			wantKeyPaths: []string{"a", "m", "z"},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fp, paths, err := FingerprintBody(tt.body)

			if tt.wantErr {
				require.Error(t, err)
				assert.Empty(t, fp)
				return
			}

			require.NoError(t, err)

			if tt.wantKeyPaths != nil {
				assert.Equal(t, tt.wantKeyPaths, paths, "key paths mismatch")
			}

			if tt.sameAs != nil {
				otherFP, _, err := FingerprintBody(tt.sameAs)
				require.NoError(t, err)
				assert.Equal(t, otherFP, fp, "expected same fingerprint for same structure")
			}

			if tt.differentFrom != nil {
				otherFP, _, err := FingerprintBody(tt.differentFrom)
				require.NoError(t, err)
				assert.NotEqual(t, otherFP, fp, "expected different fingerprint for different structure")
			}
		})
	}
}

// TestFingerprintBodyDeterminism verifies that the fingerprint is stable
// across multiple calls with the same input.
func TestFingerprintBodyDeterminism(t *testing.T) {
	t.Parallel()

	body := []byte(`{"z":"last","a":"first","m":"middle"}`)
	fp1, paths1, err1 := FingerprintBody(body)
	fp2, paths2, err2 := FingerprintBody(body)

	require.NoError(t, err1)
	require.NoError(t, err2)
	assert.Equal(t, fp1, fp2, "fingerprint must be deterministic")
	assert.Equal(t, paths1, paths2, "key paths must be deterministic")
}

// TestFingerprintBodyEmptyObject verifies that an empty JSON object produces
// an empty fingerprint and empty key paths (not an error).
func TestFingerprintBodyEmptyObject(t *testing.T) {
	t.Parallel()

	fp, paths, err := FingerprintBody([]byte(`{}`))
	require.NoError(t, err)
	assert.Empty(t, paths)

	// Empty fingerprint: sha256 of empty string joined paths.
	h := sha256.Sum256([]byte(strings.Join([]string{}, "\n")))
	expected := hex.EncodeToString(h[:])
	assert.Equal(t, expected, fp)
}

// TestDriftAlertStruct verifies that DriftAlert fields are accessible
// (compile-time check that the struct exists with expected fields).
func TestDriftAlertStruct(t *testing.T) {
	t.Parallel()

	d := DriftAlert{
		Method:         "POST",
		Path:           "/api/users",
		OldFingerprint: "abc",
		NewFingerprint: "def",
		OldKeyPaths:    []string{"name"},
		NewKeyPaths:    []string{"name", "email"},
	}
	assert.Equal(t, "POST", d.Method)
	assert.Equal(t, "/api/users", d.Path)
	assert.Equal(t, "abc", d.OldFingerprint)
	assert.Equal(t, "def", d.NewFingerprint)
}
