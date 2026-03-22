package tracecollector_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/block/tracecollector"
	"github.com/flexgateway/flexgateway/internal/domain"
)

// makeTrace returns a RequestTrace with all required fields set.
func makeTrace(orgID uuid.UUID) domain.RequestTrace {
	return domain.RequestTrace{
		OrgID:     orgID,
		RouteID:   uuid.New(),
		Method:    "GET",
		Path:      "/test",
		Status:    200,
		LatencyMs: 12.5,
		TracedAt:  time.Now().UTC(),
	}
}

func TestTraceWriter_CleanShutdownEmptyChannel(t *testing.T) {
	t.Parallel()

	ch := make(chan domain.RequestTrace, 10)
	// nil pool is acceptable for unit test when channel is empty on shutdown
	w := tracecollector.NewTraceWriter(nil, ch,
		tracecollector.WithFlushInterval(50*time.Millisecond),
		tracecollector.WithBatchSize(500),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	err := w.Run(ctx)
	assert.NoError(t, err, "Run should return nil on clean shutdown")
}

func TestTraceWriter_FlushOnBatchSize(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	ch := make(chan domain.RequestTrace, 100)

	// Use a small batch size and a very long interval to isolate batch trigger.
	flushCh := make(chan []domain.RequestTrace, 10)
	w := tracecollector.NewTraceWriter(nil, ch,
		tracecollector.WithFlushInterval(10*time.Second), // only flush on batch size
		tracecollector.WithBatchSize(2),
		tracecollector.WithFlushFunc(func(traces []domain.RequestTrace) error {
			// Copy slice to avoid mutation after return.
			cp := make([]domain.RequestTrace, len(traces))
			copy(cp, traces)
			flushCh <- cp
			return nil
		}),
	)

	// Send 5 traces: expect 2 full flushes (batches of 2 each = 4 traces),
	// remaining 1 flushed on ctx cancel.
	for i := 0; i < 5; i++ {
		ch <- makeTrace(orgID)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- w.Run(ctx) }()

	// Collect flushes until context done.
	<-done

	totalFlushed := 0
	close(flushCh)
	for batch := range flushCh {
		totalFlushed += len(batch)
	}
	assert.Equal(t, 5, totalFlushed, "all 5 traces should be flushed")
}

func TestTraceWriter_FlushOnTicker(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	ch := make(chan domain.RequestTrace, 100)

	flushCh := make(chan []domain.RequestTrace, 10)
	w := tracecollector.NewTraceWriter(nil, ch,
		tracecollector.WithFlushInterval(20*time.Millisecond), // fast ticker
		tracecollector.WithBatchSize(1000),                    // batch won't fill
		tracecollector.WithFlushFunc(func(traces []domain.RequestTrace) error {
			cp := make([]domain.RequestTrace, len(traces))
			copy(cp, traces)
			flushCh <- cp
			return nil
		}),
	)

	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	// Send 3 traces before starting.
	for i := 0; i < 3; i++ {
		ch <- makeTrace(orgID)
	}

	done := make(chan error, 1)
	go func() { done <- w.Run(ctx) }()
	<-done

	totalFlushed := 0
	close(flushCh)
	for batch := range flushCh {
		totalFlushed += len(batch)
	}
	assert.Equal(t, 3, totalFlushed, "all 3 traces should be flushed by ticker")
}

func TestTraceWriter_ShutdownDrainsChannel(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	ch := make(chan domain.RequestTrace, 100)

	flushed := make([]domain.RequestTrace, 0, 20)
	flushCh := make(chan []domain.RequestTrace, 20)
	w := tracecollector.NewTraceWriter(nil, ch,
		tracecollector.WithFlushInterval(10*time.Second), // no ticker flush
		tracecollector.WithBatchSize(1000),               // no batch flush
		tracecollector.WithFlushFunc(func(traces []domain.RequestTrace) error {
			cp := make([]domain.RequestTrace, len(traces))
			copy(cp, traces)
			flushCh <- cp
			return nil
		}),
	)

	// Pre-fill channel with 5 traces.
	for i := 0; i < 5; i++ {
		ch <- makeTrace(orgID)
	}

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() { done <- w.Run(ctx) }()

	// Cancel immediately — drain should still flush 5 traces.
	cancel()
	err := <-done
	require.NoError(t, err)

	close(flushCh)
	for batch := range flushCh {
		flushed = append(flushed, batch...)
	}
	assert.Equal(t, 5, len(flushed), "all 5 traces should be drained on shutdown")
}

func TestTraceWriter_WriteErrorDoesNotCrash(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	ch := make(chan domain.RequestTrace, 10)

	callCount := 0
	w := tracecollector.NewTraceWriter(nil, ch,
		tracecollector.WithFlushInterval(10*time.Millisecond),
		tracecollector.WithBatchSize(1),
		tracecollector.WithFlushFunc(func(_ []domain.RequestTrace) error {
			callCount++
			return assert.AnError // always error
		}),
	)

	ch <- makeTrace(orgID)

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	err := w.Run(ctx)
	// Run must return nil (clean shutdown), not the flush error.
	assert.NoError(t, err)
	assert.Greater(t, callCount, 0, "flush should have been called at least once")
}
