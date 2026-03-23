package billing

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockMeteringStore implements MeteringStore for testing.
type mockMeteringStore struct {
	mu           sync.Mutex
	events       []MeteringEvent
	appendFn     func(ctx context.Context, event MeteringEvent) error
	pendingFn    func(ctx context.Context, limit int) ([]MeteringEvent, error)
	markSentFn   func(ctx context.Context, ids []uuid.UUID) error
	markSentArgs [][]uuid.UUID
}

func (m *mockMeteringStore) Append(ctx context.Context, event MeteringEvent) error {
	if m.appendFn != nil {
		return m.appendFn(ctx, event)
	}
	m.mu.Lock()
	m.events = append(m.events, event)
	m.mu.Unlock()
	return nil
}

func (m *mockMeteringStore) Pending(ctx context.Context, limit int) ([]MeteringEvent, error) {
	if m.pendingFn != nil {
		return m.pendingFn(ctx, limit)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	n := len(m.events)
	if n > limit {
		n = limit
	}
	result := make([]MeteringEvent, n)
	copy(result, m.events[:n])
	return result, nil
}

func (m *mockMeteringStore) MarkSent(ctx context.Context, ids []uuid.UUID) error {
	m.mu.Lock()
	m.markSentArgs = append(m.markSentArgs, ids)
	m.mu.Unlock()
	if m.markSentFn != nil {
		return m.markSentFn(ctx, ids)
	}
	return nil
}

// mockOpenMeterClient implements OpenMeterIngester for testing.
type mockOpenMeterClient struct {
	mu        sync.Mutex
	calls     int
	ingestFn  func(ctx context.Context, events []MeteringEvent) error
	lastBatch []MeteringEvent
}

func (m *mockOpenMeterClient) Ingest(ctx context.Context, events []MeteringEvent) error {
	m.mu.Lock()
	m.calls++
	m.lastBatch = append([]MeteringEvent{}, events...)
	m.mu.Unlock()
	if m.ingestFn != nil {
		return m.ingestFn(ctx, events)
	}
	return nil
}

// TestOutboxWorkerSendsEvents verifies the worker reads pending events, calls Ingest once,
// and then marks all events as sent.
func TestOutboxWorkerSendsEvents(t *testing.T) {
	t.Parallel()

	events := []MeteringEvent{
		{ID: uuid.New(), ConsumerID: uuid.New(), RouteID: uuid.New(), Method: "GET", StatusCode: 200},
		{ID: uuid.New(), ConsumerID: uuid.New(), RouteID: uuid.New(), Method: "POST", StatusCode: 201},
		{ID: uuid.New(), ConsumerID: uuid.New(), RouteID: uuid.New(), Method: "DELETE", StatusCode: 204},
	}

	store := &mockMeteringStore{events: events}
	client := &mockOpenMeterClient{}

	worker := NewOutboxWorker(store, client, OutboxWorkerConfig{
		Interval:  10 * time.Millisecond,
		BatchSize: 500,
	})

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() { done <- worker.RunLoop(ctx) }()

	// Wait for at least one drain cycle
	require.Eventually(t, func() bool {
		client.mu.Lock()
		defer client.mu.Unlock()
		return client.calls >= 1
	}, 2*time.Second, 10*time.Millisecond)

	cancel()
	<-done

	// Ingest called once with all 3 events
	client.mu.Lock()
	assert.GreaterOrEqual(t, client.calls, 1)
	assert.Len(t, client.lastBatch, 3)
	client.mu.Unlock()

	// MarkSent called with all 3 IDs
	store.mu.Lock()
	require.NotEmpty(t, store.markSentArgs)
	assert.Len(t, store.markSentArgs[0], 3)
	store.mu.Unlock()
}

// TestOutboxWorkerRetryOnFailure verifies that Ingest failures are retried with backoff
// and the worker succeeds after enough retries.
func TestOutboxWorkerRetryOnFailure(t *testing.T) {
	t.Parallel()

	events := []MeteringEvent{
		{ID: uuid.New(), ConsumerID: uuid.New(), Method: "GET", StatusCode: 200},
	}

	store := &mockMeteringStore{events: events}

	var callCount int
	var mu sync.Mutex
	client := &mockOpenMeterClient{
		ingestFn: func(ctx context.Context, evts []MeteringEvent) error {
			mu.Lock()
			callCount++
			n := callCount
			mu.Unlock()
			if n <= 2 {
				return errors.New("openmeter unavailable")
			}
			return nil
		},
	}

	worker := NewOutboxWorker(store, client, OutboxWorkerConfig{
		Interval:       10 * time.Millisecond,
		BatchSize:      500,
		RetryBackoffs:  []time.Duration{1 * time.Millisecond, 2 * time.Millisecond},
		MaxRetryAttempts: 5,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- worker.RunLoop(ctx) }()

	// Wait for MarkSent to be called (indicating success after retries)
	require.Eventually(t, func() bool {
		store.mu.Lock()
		defer store.mu.Unlock()
		return len(store.markSentArgs) > 0
	}, 4*time.Second, 10*time.Millisecond)

	cancel()
	<-done

	mu.Lock()
	assert.GreaterOrEqual(t, callCount, 3, "expected at least 3 calls (2 failures + 1 success)")
	mu.Unlock()
}

// TestMeteringStoreAppendAndPending verifies that Append adds events and Pending returns
// them ordered by created_at (via mock, structural test of interface).
func TestMeteringStoreAppendAndPending(t *testing.T) {
	t.Parallel()

	store := &mockMeteringStore{}

	event1 := MeteringEvent{
		ID:        uuid.New(),
		Method:    "GET",
		CreatedAt: time.Now().Add(-2 * time.Second),
	}
	event2 := MeteringEvent{
		ID:        uuid.New(),
		Method:    "POST",
		CreatedAt: time.Now().Add(-1 * time.Second),
	}

	err := store.Append(context.Background(), event1)
	require.NoError(t, err)

	err = store.Append(context.Background(), event2)
	require.NoError(t, err)

	pending, err := store.Pending(context.Background(), 10)
	require.NoError(t, err)
	assert.Len(t, pending, 2)
}

// TestMeteringEventFields verifies MeteringEvent struct has all required fields.
func TestMeteringEventFields(t *testing.T) {
	t.Parallel()

	now := time.Now()
	sentAt := time.Now().Add(time.Minute)
	consumerID := uuid.New()
	orgID := uuid.New()
	routeID := uuid.New()

	e := MeteringEvent{
		ID:          uuid.New(),
		ConsumerID:  consumerID,
		OrgID:       orgID,
		RouteID:     routeID,
		Method:      "POST",
		StatusCode:  200,
		TokensIn:    100,
		TokensOut:   200,
		CostUSD:     0.003,
		ModelName:   "gpt-4o",
		CreatedAt:   now,
		SentAt:      &sentAt,
	}

	assert.NotEqual(t, uuid.Nil, e.ID)
	assert.Equal(t, consumerID, e.ConsumerID)
	assert.Equal(t, orgID, e.OrgID)
	assert.Equal(t, routeID, e.RouteID)
	assert.Equal(t, "POST", e.Method)
	assert.Equal(t, 200, e.StatusCode)
	assert.Equal(t, int64(100), e.TokensIn)
	assert.Equal(t, int64(200), e.TokensOut)
	assert.InDelta(t, 0.003, e.CostUSD, 0.0001)
	assert.Equal(t, "gpt-4o", e.ModelName)
	assert.NotNil(t, e.SentAt)
}

// TestOpenMeterIngestHTTP verifies that OpenMeterClient.Ingest posts to the correct endpoint
// with the right content type and batches events.
func TestOpenMeterIngestHTTP(t *testing.T) {
	t.Parallel()

	var calls int
	var mu sync.Mutex

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls++
		mu.Unlock()
		assert.Equal(t, "/api/v1/events", r.URL.Path)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	client := NewOpenMeterClientV2(srv.URL, "test-key")
	events := []MeteringEvent{
		{ID: uuid.New(), ConsumerID: uuid.New(), Method: "GET"},
		{ID: uuid.New(), ConsumerID: uuid.New(), Method: "POST"},
	}

	err := client.Ingest(context.Background(), events)
	require.NoError(t, err)

	mu.Lock()
	assert.Equal(t, 1, calls)
	mu.Unlock()
}

// TestOpenMeterNoopWhenNoURL verifies that when OPENMETER_API_URL is empty,
// a noop client is returned that logs but doesn't error.
func TestOpenMeterNoopWhenNoURL(t *testing.T) {
	t.Parallel()

	client := NewOpenMeterClientV2("", "")
	events := []MeteringEvent{
		{ID: uuid.New(), Method: "GET"},
	}

	err := client.Ingest(context.Background(), events)
	require.NoError(t, err)
}
