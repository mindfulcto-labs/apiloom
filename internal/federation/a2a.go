package federation

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/time/rate"
)

const (
	defaultA2ARateLimit = 100 // messages per minute per agent pair
	defaultMessageTTL   = 24 * time.Hour
)

// A2AMessageType represents the kind of agent-to-agent message.
type A2AMessageType int

const (
	// A2ARequest is a request message expecting a response.
	A2ARequest A2AMessageType = iota
	// A2AResponse is a response to a prior request.
	A2AResponse
	// A2ANotification is a fire-and-forget notification.
	A2ANotification
	// A2AError is an error response.
	A2AError
)

// String returns the string representation of the message type.
func (t A2AMessageType) String() string {
	switch t {
	case A2ARequest:
		return "request"
	case A2AResponse:
		return "response"
	case A2ANotification:
		return "notification"
	case A2AError:
		return "error"
	default:
		return "unknown"
	}
}

// A2AMessage represents a message exchanged between agents.
type A2AMessage struct {
	ID              uuid.UUID       `json:"id"`
	SenderAgentID   uuid.UUID       `json:"sender_agent_id"`
	ReceiverAgentID uuid.UUID       `json:"receiver_agent_id"`
	MessageType     A2AMessageType  `json:"message_type"`
	Payload         json.RawMessage `json:"payload"`
	CorrelationID   string          `json:"correlation_id,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	ExpiresAt       time.Time       `json:"expires_at"`
}

// AgentStore validates agent existence for A2A operations.
type AgentStore interface {
	AgentExists(ctx context.Context, id uuid.UUID) (bool, error)
}

// A2AOption configures optional A2AHandler behavior.
type A2AOption func(*A2AHandler)

// WithA2ARateLimit sets the per-agent-pair rate limit in messages per minute.
func WithA2ARateLimit(perMinute int) A2AOption {
	return func(h *A2AHandler) {
		h.rateLimitPerMin = perMinute
	}
}

// WithA2AMessageTTL sets the message time-to-live duration.
func WithA2AMessageTTL(ttl time.Duration) A2AOption {
	return func(h *A2AHandler) {
		h.messageTTL = ttl
	}
}

// A2AHandler routes messages between agents with auth validation and rate limiting.
type A2AHandler struct {
	agents          AgentStore
	rateLimitPerMin int
	messageTTL      time.Duration

	mu          sync.RWMutex
	messages    map[uuid.UUID]*A2AMessage           // by message ID
	byReceiver  map[uuid.UUID][]*A2AMessage          // receiver agent ID -> ordered messages
	limiters    map[string]*rate.Limiter             // "sender:receiver" -> limiter
	subscribers map[uuid.UUID][]chan<- A2AMessage     // receiver agent ID -> SSE channels
}

// NewA2AHandler creates a new A2A protocol handler.
func NewA2AHandler(agents AgentStore, opts ...A2AOption) *A2AHandler {
	h := &A2AHandler{
		agents:          agents,
		rateLimitPerMin: defaultA2ARateLimit,
		messageTTL:      defaultMessageTTL,
		messages:        make(map[uuid.UUID]*A2AMessage),
		byReceiver:      make(map[uuid.UUID][]*A2AMessage),
		limiters:        make(map[string]*rate.Limiter),
		subscribers:     make(map[uuid.UUID][]chan<- A2AMessage),
	}
	for _, opt := range opts {
		opt(h)
	}
	return h
}

// Send validates, stores, and delivers an A2A message.
func (h *A2AHandler) Send(ctx context.Context, msg *A2AMessage) (*A2AMessage, error) {
	if err := h.validateMessage(msg); err != nil {
		return nil, err
	}

	// Validate sender agent exists.
	exists, err := h.agents.AgentExists(ctx, msg.SenderAgentID)
	if err != nil {
		return nil, fmt.Errorf("checking sender agent: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("sender agent %s: not found", msg.SenderAgentID)
	}

	// Validate receiver agent exists.
	exists, err = h.agents.AgentExists(ctx, msg.ReceiverAgentID)
	if err != nil {
		return nil, fmt.Errorf("checking receiver agent: %w", err)
	}
	if !exists {
		return nil, fmt.Errorf("receiver agent %s: not found", msg.ReceiverAgentID)
	}

	// Check rate limit for this agent pair.
	if err := h.checkRateLimit(msg.SenderAgentID, msg.ReceiverAgentID); err != nil {
		return nil, err
	}

	now := time.Now()
	stored := &A2AMessage{
		ID:              uuid.New(),
		SenderAgentID:   msg.SenderAgentID,
		ReceiverAgentID: msg.ReceiverAgentID,
		MessageType:     msg.MessageType,
		Payload:         msg.Payload,
		CorrelationID:   msg.CorrelationID,
		CreatedAt:       now,
		ExpiresAt:       now.Add(h.messageTTL),
	}

	h.mu.Lock()
	h.messages[stored.ID] = stored
	h.byReceiver[stored.ReceiverAgentID] = append(h.byReceiver[stored.ReceiverAgentID], stored)

	// Deliver to SSE subscribers.
	subs := h.subscribers[stored.ReceiverAgentID]
	h.mu.Unlock()

	// Non-blocking send to all subscribers.
	for _, ch := range subs {
		select {
		case ch <- *stored:
		default:
			// Subscriber channel full; message stored for polling.
		}
	}

	out := *stored
	return &out, nil
}

// Messages returns messages for a receiver agent, with cursor-based pagination.
// Returns (messages, next_cursor, error). Pass empty cursor for first page.
func (h *A2AHandler) Messages(_ context.Context, receiverID uuid.UUID, cursor string, limit int) ([]A2AMessage, string, error) {
	h.mu.RLock()
	all := h.byReceiver[receiverID]
	h.mu.RUnlock()

	if limit <= 0 {
		limit = 50
	}

	now := time.Now()
	var filtered []*A2AMessage
	for _, m := range all {
		if m.ExpiresAt.Before(now) {
			continue
		}
		filtered = append(filtered, m)
	}

	// Sort by creation time.
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].CreatedAt.Before(filtered[j].CreatedAt)
	})

	// Apply cursor (cursor is a message ID — skip until after it).
	startIdx := 0
	if cursor != "" {
		cursorID, err := uuid.Parse(cursor)
		if err == nil {
			for i, m := range filtered {
				if m.ID == cursorID {
					startIdx = i + 1
					break
				}
			}
		}
	}

	// Slice page.
	end := startIdx + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	page := filtered[startIdx:end]

	result := make([]A2AMessage, len(page))
	for i, m := range page {
		result[i] = *m
	}

	var nextCursor string
	if end < len(filtered) && len(page) > 0 {
		nextCursor = page[len(page)-1].ID.String()
	}

	return result, nextCursor, nil
}

// Subscribe returns a channel that receives real-time messages for the agent.
// The channel is closed when the context is cancelled.
func (h *A2AHandler) Subscribe(ctx context.Context, agentID uuid.UUID) <-chan A2AMessage {
	ch := make(chan A2AMessage, 64) // Buffered per concurrency.md

	h.mu.Lock()
	h.subscribers[agentID] = append(h.subscribers[agentID], ch)
	h.mu.Unlock()

	go func() {
		<-ctx.Done()
		h.mu.Lock()
		subs := h.subscribers[agentID]
		for i, s := range subs {
			if s == ch {
				h.subscribers[agentID] = append(subs[:i], subs[i+1:]...)
				break
			}
		}
		h.mu.Unlock()
		close(ch)
	}()

	return ch
}

// validateMessage checks required fields on an A2A message.
func (h *A2AHandler) validateMessage(msg *A2AMessage) error {
	if msg.SenderAgentID == uuid.Nil {
		return fmt.Errorf("sending A2A message: sender agent ID is required")
	}
	if msg.ReceiverAgentID == uuid.Nil {
		return fmt.Errorf("sending A2A message: receiver agent ID is required")
	}
	if msg.Payload == nil {
		return fmt.Errorf("sending A2A message: payload is required")
	}
	if msg.SenderAgentID == msg.ReceiverAgentID {
		return fmt.Errorf("sending A2A message: cannot send message to self")
	}
	return nil
}

// checkRateLimit enforces per-agent-pair rate limiting using token bucket.
func (h *A2AHandler) checkRateLimit(sender, receiver uuid.UUID) error {
	key := sender.String() + ":" + receiver.String()

	h.mu.Lock()
	lim, ok := h.limiters[key]
	if !ok {
		// Rate per second = rateLimitPerMin / 60.
		rps := rate.Limit(float64(h.rateLimitPerMin) / 60.0)
		lim = rate.NewLimiter(rps, h.rateLimitPerMin)
		h.limiters[key] = lim
	}
	h.mu.Unlock()

	if !lim.Allow() {
		return fmt.Errorf("A2A rate limit exceeded for agent pair %s -> %s", sender, receiver)
	}
	return nil
}
