package ontology

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestViewNames_Count(t *testing.T) {
	t.Parallel()
	names := ViewNames()
	assert.Len(t, names, 10, "must have exactly 10 materialized views")
}

func TestViewNames_Prefix(t *testing.T) {
	t.Parallel()
	for _, name := range ViewNames() {
		assert.True(t, strings.HasPrefix(name, "ont_mv_"), "view %q must have ont_mv_ prefix", name)
	}
}

func TestMatViewRefresher_NilPool_NoOp(t *testing.T) {
	t.Parallel()
	r := NewMatViewRefresher(nil, WithMatViewInterval(10*time.Millisecond))
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	err := r.Run(ctx)
	assert.NoError(t, err, "nil pool should not error")
}

func TestMatViewRefresher_StopsOnCtxCancel(t *testing.T) {
	t.Parallel()
	r := NewMatViewRefresher(nil, WithMatViewInterval(50*time.Millisecond))
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() {
		done <- r.Run(ctx)
	}()

	cancel()
	require.Eventually(t, func() bool {
		select {
		case err := <-done:
			assert.NoError(t, err)
			return true
		default:
			return false
		}
	}, 200*time.Millisecond, 10*time.Millisecond, "Run must stop within 200ms of ctx cancel")
}

func TestWithMatViewInterval(t *testing.T) {
	t.Parallel()
	r := NewMatViewRefresher(nil, WithMatViewInterval(5*time.Minute))
	assert.Equal(t, 5*time.Minute, r.interval)
}

func TestMatViewRefresher_DefaultInterval(t *testing.T) {
	t.Parallel()
	r := NewMatViewRefresher(nil)
	assert.Equal(t, 30*time.Second, r.interval)
}
