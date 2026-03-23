package mcp

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRecursion_SimpleDetected(t *testing.T) {
	d := NewRecursionDetector(10)
	chain := []string{"agent-A", "agent-B"}

	recursive, path := d.CheckRecursion("agent-A", chain)
	assert.True(t, recursive)
	assert.Equal(t, []string{"agent-A", "agent-B", "agent-A"}, path)
}

func TestRecursion_IndirectDetected(t *testing.T) {
	d := NewRecursionDetector(10)
	chain := []string{"agent-A", "agent-B", "agent-C"}

	recursive, path := d.CheckRecursion("agent-A", chain)
	assert.True(t, recursive)
	assert.Equal(t, []string{"agent-A", "agent-B", "agent-C", "agent-A"}, path)
}

func TestRecursion_NonRecursiveChain(t *testing.T) {
	d := NewRecursionDetector(10)
	chain := []string{"agent-A", "agent-B"}

	recursive, path := d.CheckRecursion("agent-C", chain)
	assert.False(t, recursive)
	assert.Nil(t, path)
}

func TestRecursion_MaxDepthExceeded(t *testing.T) {
	d := NewRecursionDetector(3)
	chain := []string{"agent-A", "agent-B", "agent-C"}

	recursive, path := d.CheckRecursion("agent-D", chain)
	assert.True(t, recursive)
	assert.Equal(t, []string{"max depth exceeded"}, path)
}

func TestRecursion_EmptyChain(t *testing.T) {
	d := NewRecursionDetector(10)

	recursive, path := d.CheckRecursion("agent-A", nil)
	assert.False(t, recursive)
	assert.Nil(t, path)
}

func TestRecursion_SingleElementChain(t *testing.T) {
	d := NewRecursionDetector(10)
	chain := []string{"agent-A"}

	recursive, path := d.CheckRecursion("agent-A", chain)
	assert.True(t, recursive)
	assert.Equal(t, []string{"agent-A", "agent-A"}, path)
}

func TestRecursion_ParseCallChainHeader(t *testing.T) {
	tests := []struct {
		name     string
		header   string
		expected []string
	}{
		{"empty", "", nil},
		{"single", "agent-A", []string{"agent-A"}},
		{"multiple", "agent-A,agent-B,agent-C", []string{"agent-A", "agent-B", "agent-C"}},
		{"with spaces", " agent-A , agent-B ", []string{"agent-A", "agent-B"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ParseCallChainHeader(tt.header)
			assert.Equal(t, tt.expected, got)
		})
	}
}

func TestRecursion_BuildCallChainHeader(t *testing.T) {
	chain := []string{"agent-A", "agent-B"}
	got := BuildCallChainHeader(chain, "agent-C")
	assert.Equal(t, "agent-A,agent-B,agent-C", got)
}

func TestRecursion_DefaultMaxDepth(t *testing.T) {
	d := NewRecursionDetector(0) // 0 should use default
	assert.Equal(t, defaultMaxCallDepth, d.maxDepth)
}

// AGT-07: X-Request-Depth header enforcement tests.

func TestRecursion_CheckDepth(t *testing.T) {
	t.Parallel()

	d := NewRecursionDetector(10)

	tests := []struct {
		name         string
		currentDepth int
		maxDepth     int
		wantDenied   bool
	}{
		{"depth 0 allowed", 0, 10, false},
		{"depth 9 allowed (below max)", 9, 10, false},
		{"depth 10 denied (at max)", 10, 10, true},
		{"depth 15 denied (exceeded)", 15, 10, true},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.wantDenied, d.CheckDepth(tt.currentDepth, tt.maxDepth))
		})
	}
}

func TestRecursion_ParseRequestDepthHeader(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		header    string
		wantDepth int
		wantErr   bool
	}{
		{"valid 3", "3", 3, false},
		{"empty returns 0 (root call)", "", 0, false},
		{"non-integer returns error", "abc", 0, true},
		{"negative returns error", "-1", 0, true},
		{"zero is valid", "0", 0, false},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			depth, err := ParseRequestDepthHeader(tt.header)
			if tt.wantErr {
				require.Error(t, err)
				assert.Equal(t, 0, depth)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.wantDepth, depth)
			}
		})
	}
}

func TestRecursion_BuildRequestDepthHeader(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		currentDepth int
		want         string
	}{
		{"increments 0 to 1", 0, "1"},
		{"increments 3 to 4", 3, "4"},
		{"increments 9 to 10", 9, "10"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, BuildRequestDepthHeader(tt.currentDepth))
		})
	}
}
