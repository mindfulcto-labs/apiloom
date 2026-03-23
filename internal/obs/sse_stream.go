package obs

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
)

// StreamBroker is a pub/sub broker for SSE metric events.
// All methods are goroutine-safe. Publish is non-blocking (buffered channels).
type StreamBroker struct {
	mu          sync.RWMutex
	subscribers map[string]chan []byte
}

// NewStreamBroker returns a new StreamBroker.
func NewStreamBroker() *StreamBroker {
	return &StreamBroker{
		subscribers: make(map[string]chan []byte),
	}
}

// Subscribe registers a new subscriber and returns its ID and receive channel.
// The channel is buffered at 64 to absorb bursts without blocking Publish.
func (b *StreamBroker) Subscribe() (id string, ch <-chan []byte) {
	idBytes := make([]byte, 8)
	if _, err := rand.Read(idBytes); err != nil {
		// Fallback: use a simple counter-based ID (should not happen in practice)
		idBytes = []byte("fallback")
	}
	id = hex.EncodeToString(idBytes)

	sub := make(chan []byte, 64)
	b.mu.Lock()
	b.subscribers[id] = sub
	b.mu.Unlock()

	return id, sub
}

// Unsubscribe removes the subscriber and closes its channel.
func (b *StreamBroker) Unsubscribe(id string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if ch, ok := b.subscribers[id]; ok {
		delete(b.subscribers, id)
		close(ch)
	}
}

// Publish sends payload to all subscribers. Non-blocking: drops if buffer full.
func (b *StreamBroker) Publish(payload []byte) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for _, ch := range b.subscribers {
		select {
		case ch <- payload:
		default:
			// Drop the message if subscriber is too slow
		}
	}
}
