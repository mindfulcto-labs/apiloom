package obs_test

import (
	"sync"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/obs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStreamBroker_Subscribe(t *testing.T) {
	t.Parallel()
	broker := obs.NewStreamBroker()
	id, ch := broker.Subscribe()
	assert.NotEmpty(t, id)
	assert.NotNil(t, ch)
}

func TestStreamBroker_Publish_NoSubscribers(t *testing.T) {
	t.Parallel()
	broker := obs.NewStreamBroker()
	// Should not block
	broker.Publish([]byte(`{"rps":100}`))
}

func TestStreamBroker_Publish_ToSubscribers(t *testing.T) {
	t.Parallel()
	broker := obs.NewStreamBroker()
	_, ch1 := broker.Subscribe()
	_, ch2 := broker.Subscribe()

	payload := []byte(`{"rps":100}`)
	broker.Publish(payload)

	select {
	case msg := <-ch1:
		assert.Equal(t, payload, msg)
	case <-time.After(100 * time.Millisecond):
		t.Fatal("ch1 did not receive message")
	}

	select {
	case msg := <-ch2:
		assert.Equal(t, payload, msg)
	case <-time.After(100 * time.Millisecond):
		t.Fatal("ch2 did not receive message")
	}
}

func TestStreamBroker_Unsubscribe(t *testing.T) {
	t.Parallel()
	broker := obs.NewStreamBroker()
	id, ch := broker.Subscribe()
	broker.Unsubscribe(id)

	// Channel should be closed after unsubscribe
	select {
	case _, ok := <-ch:
		assert.False(t, ok, "channel should be closed after unsubscribe")
	case <-time.After(100 * time.Millisecond):
		t.Fatal("channel was not closed after unsubscribe")
	}
}

func TestStreamBroker_BufferedChannel_SlowSubscriberDoesNotBlock(t *testing.T) {
	t.Parallel()
	broker := obs.NewStreamBroker()
	_, _ = broker.Subscribe() // slow subscriber — never reads

	// Publish 65 messages (1 over buffer size of 64)
	// Should NOT block because Publish drops when full
	done := make(chan struct{})
	go func() {
		for i := range 65 {
			broker.Publish([]byte{byte(i)})
		}
		close(done)
	}()

	select {
	case <-done:
		// success: Publish never blocked
	case <-time.After(500 * time.Millisecond):
		t.Fatal("Publish blocked on slow subscriber")
	}
}

func TestStreamBroker_ConcurrentSubscribersRaceFree(t *testing.T) {
	t.Parallel()
	broker := obs.NewStreamBroker()

	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			id, _ := broker.Subscribe()
			broker.Publish([]byte("hello"))
			broker.Unsubscribe(id)
		}()
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("concurrent subscribe/publish/unsubscribe timed out")
	}
}

func TestStreamBroker_MultipleSubscribeIDs_Unique(t *testing.T) {
	t.Parallel()
	broker := obs.NewStreamBroker()
	ids := make(map[string]bool)
	for range 10 {
		id, _ := broker.Subscribe()
		require.False(t, ids[id], "duplicate subscriber ID: %s", id)
		ids[id] = true
	}
}
