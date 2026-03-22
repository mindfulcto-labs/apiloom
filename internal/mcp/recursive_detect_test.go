package mcp

import (
	"testing"

	"github.com/stretchr/testify/assert"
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
