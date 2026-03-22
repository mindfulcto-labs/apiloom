package billing

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// mockOutboxStore implements the outbox operations needed by DrainWorker.
type mockOutboxStore struct {
	mu             sync.Mutex
	claimFn        func(ctx context.Context, limit int) ([]*domain.UsageEvent, error)
	markSentFn     func(ctx context.Context, ids []uuid.UUID) error
	deleteOlderFn  func(ctx context.Context, age time.Duration) (int64, error)
	markSentCalls  [][]uuid.UUID
	deleteCalls    []time.Duration
}

func (m *mockOutboxStore) BatchClaim(ctx context.Context, limit int) ([]*domain.UsageEvent, error) {
	if m.claimFn != nil {
		return m.claimFn(ctx, limit)
	}
	return nil, nil
}

func (m *mockOutboxStore) MarkSent(ctx context.Context, ids []uuid.UUID) error {
	m.mu.Lock()
	m.markSentCalls = append(m.markSentCalls, ids)
	m.mu.Unlock()
	if m.markSentFn != nil {
		return m.markSentFn(ctx, ids)
	}
	return nil
}

func (m *mockOutboxStore) DeleteOlderThan(ctx context.Context, age time.Duration) (int64, error) {
	m.mu.Lock()
	m.deleteCalls = append(m.deleteCalls, age)
	m.mu.Unlock()
	if m.deleteOlderFn != nil {
		return m.deleteOlderFn(ctx, age)
	}
	return 0, nil
}

// mockSink implements MeterSink for testing.
type mockSink struct {
	mu        sync.Mutex
	ingestFn  func(ctx context.Context, events []*domain.UsageEvent) error
	calls     int
	lastBatch []*domain.UsageEvent
}

func (m *mockSink) IngestEvents(ctx context.Context, events []*domain.UsageEvent) error {
	m.mu.Lock()
	m.calls++
	m.lastBatch = events
	m.mu.Unlock()
	if m.ingestFn != nil {
		return m.ingestFn(ctx, events)
	}
	return nil
}

func TestDrain_drainOnce_Success(t *testing.T) {
	events := []*domain.UsageEvent{
		{ID: uuid.New(), OrganizationID: uuid.New(), APIID: "api-1", Method: "GET", CreatedAt: time.Now()},
		{ID: uuid.New(), OrganizationID: uuid.New(), APIID: "api-2", Method: "POST", CreatedAt: time.Now()},
	}

	outbox := &mockOutboxStore{
		claimFn: func(_ context.Context, _ int) ([]*domain.UsageEvent, error) {
			return events, nil
		},
	}
	sink := &mockSink{}

	w := NewDrainWorker(outbox, sink, DrainConfig{BatchSize: 500}, slog.Default())

	n, err := w.drainOnce(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 2, n)

	sink.mu.Lock()
	assert.Equal(t, 1, sink.calls)
	sink.mu.Unlock()

	outbox.mu.Lock()
	require.Len(t, outbox.markSentCalls, 1)
	assert.Len(t, outbox.markSentCalls[0], 2)
	outbox.mu.Unlock()
}

func TestDrain_drainOnce_SinkFailure_NoMarkSent(t *testing.T) {
	events := []*domain.UsageEvent{
		{ID: uuid.New(), OrganizationID: uuid.New(), APIID: "api-1", Method: "GET", CreatedAt: time.Now()},
	}

	outbox := &mockOutboxStore{
		claimFn: func(_ context.Context, _ int) ([]*domain.UsageEvent, error) {
			return events, nil
		},
	}
	sink := &mockSink{
		ingestFn: func(_ context.Context, _ []*domain.UsageEvent) error {
			return errors.New("openmeter down")
		},
	}

	w := NewDrainWorker(outbox, sink, DrainConfig{BatchSize: 500}, slog.Default())

	n, err := w.drainOnce(context.Background())
	require.Error(t, err)
	assert.Equal(t, 0, n)

	// Events must NOT be marked sent when sink fails
	outbox.mu.Lock()
	assert.Empty(t, outbox.markSentCalls)
	outbox.mu.Unlock()
}

func TestDrain_drainOnce_EmptyBatch(t *testing.T) {
	outbox := &mockOutboxStore{
		claimFn: func(_ context.Context, _ int) ([]*domain.UsageEvent, error) {
			return nil, nil
		},
	}
	sink := &mockSink{}

	w := NewDrainWorker(outbox, sink, DrainConfig{BatchSize: 500}, slog.Default())

	n, err := w.drainOnce(context.Background())
	require.NoError(t, err)
	assert.Equal(t, 0, n)

	sink.mu.Lock()
	assert.Equal(t, 0, sink.calls) // sink not called for empty batch
	sink.mu.Unlock()
}

func TestDrain_Run_StopsOnCancel(t *testing.T) {
	outbox := &mockOutboxStore{}
	sink := &mockSink{}

	w := NewDrainWorker(outbox, sink, DrainConfig{
		Interval:     50 * time.Millisecond,
		BatchSize:    10,
		RetentionAge: 7 * 24 * time.Hour,
		CleanupInterval: time.Hour,
	}, slog.Default())

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() { done <- w.Run(ctx) }()

	// Let it tick a couple times
	time.Sleep(150 * time.Millisecond)
	cancel()

	require.Eventually(t, func() bool {
		select {
		case err := <-done:
			assert.NoError(t, err)
			return true
		default:
			return false
		}
	}, 2*time.Second, 10*time.Millisecond)
}

func TestDrain_Cleanup_DeletesOldEvents(t *testing.T) {
	outbox := &mockOutboxStore{
		deleteOlderFn: func(_ context.Context, age time.Duration) (int64, error) {
			return 42, nil
		},
	}
	sink := &mockSink{}

	w := NewDrainWorker(outbox, sink, DrainConfig{
		Interval:        100 * time.Millisecond,
		BatchSize:       10,
		RetentionAge:    7 * 24 * time.Hour,
		CleanupInterval: 50 * time.Millisecond, // fast for testing
	}, slog.Default())

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() { done <- w.Run(ctx) }()

	// Wait for at least one cleanup cycle
	require.Eventually(t, func() bool {
		outbox.mu.Lock()
		defer outbox.mu.Unlock()
		return len(outbox.deleteCalls) > 0
	}, 2*time.Second, 10*time.Millisecond)

	cancel()
	<-done

	outbox.mu.Lock()
	assert.Equal(t, 7*24*time.Hour, outbox.deleteCalls[0])
	outbox.mu.Unlock()
}
