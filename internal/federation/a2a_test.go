package federation

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestA2AMessageType_String(t *testing.T) {
	tests := []struct {
		mt   A2AMessageType
		want string
	}{
		{A2ARequest, "request"},
		{A2AResponse, "response"},
		{A2ANotification, "notification"},
		{A2AError, "error"},
		{A2AMessageType(99), "unknown"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, tt.mt.String())
	}
}

func TestA2AHandler_Send(t *testing.T) {
	sender := uuid.New()
	receiver := uuid.New()

	store := newStubAgentStore(sender, receiver)
	handler := NewA2AHandler(store, WithA2ARateLimit(100))

	msg := &A2AMessage{
		SenderAgentID:   sender,
		ReceiverAgentID: receiver,
		MessageType:     A2ARequest,
		Payload:         json.RawMessage(`{"action":"hello"}`),
		CorrelationID:   "corr-123",
	}

	sent, err := handler.Send(context.Background(), msg)
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, sent.ID)
	assert.Equal(t, sender, sent.SenderAgentID)
	assert.Equal(t, receiver, sent.ReceiverAgentID)
	assert.Equal(t, A2ARequest, sent.MessageType)
	assert.Equal(t, "corr-123", sent.CorrelationID)
	assert.False(t, sent.CreatedAt.IsZero())
	assert.False(t, sent.ExpiresAt.IsZero())
	assert.True(t, sent.ExpiresAt.After(sent.CreatedAt))
}

func TestA2AHandler_Send_InvalidSender(t *testing.T) {
	store := newStubAgentStore()
	handler := NewA2AHandler(store)

	msg := &A2AMessage{
		SenderAgentID:   uuid.New(),
		ReceiverAgentID: uuid.New(),
		MessageType:     A2ARequest,
		Payload:         json.RawMessage(`{}`),
	}

	_, err := handler.Send(context.Background(), msg)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "sender agent")
}

func TestA2AHandler_Send_InvalidReceiver(t *testing.T) {
	sender := uuid.New()
	store := newStubAgentStore(sender) // Only sender is valid.
	handler := NewA2AHandler(store)

	msg := &A2AMessage{
		SenderAgentID:   sender,
		ReceiverAgentID: uuid.New(),
		MessageType:     A2ARequest,
		Payload:         json.RawMessage(`{}`),
	}

	_, err := handler.Send(context.Background(), msg)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "receiver agent")
}

func TestA2AHandler_Send_Validation(t *testing.T) {
	sender := uuid.New()
	receiver := uuid.New()
	store := newStubAgentStore(sender, receiver)
	handler := NewA2AHandler(store)

	tests := []struct {
		name    string
		msg     *A2AMessage
		wantErr string
	}{
		{
			"nil sender",
			&A2AMessage{ReceiverAgentID: receiver, MessageType: A2ARequest, Payload: json.RawMessage(`{}`)},
			"sender agent ID is required",
		},
		{
			"nil receiver",
			&A2AMessage{SenderAgentID: sender, MessageType: A2ARequest, Payload: json.RawMessage(`{}`)},
			"receiver agent ID is required",
		},
		{
			"nil payload",
			&A2AMessage{SenderAgentID: sender, ReceiverAgentID: receiver, MessageType: A2ARequest},
			"payload is required",
		},
		{
			"same sender and receiver",
			&A2AMessage{SenderAgentID: sender, ReceiverAgentID: sender, MessageType: A2ARequest, Payload: json.RawMessage(`{}`)},
			"cannot send message to self",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := handler.Send(context.Background(), tt.msg)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.wantErr)
		})
	}
}

func TestA2AHandler_Send_RateLimited(t *testing.T) {
	sender := uuid.New()
	receiver := uuid.New()
	store := newStubAgentStore(sender, receiver)
	handler := NewA2AHandler(store, WithA2ARateLimit(2)) // 2 msg/min

	msg := &A2AMessage{
		SenderAgentID:   sender,
		ReceiverAgentID: receiver,
		MessageType:     A2ARequest,
		Payload:         json.RawMessage(`{}`),
	}

	// First two should succeed.
	_, err := handler.Send(context.Background(), msg)
	require.NoError(t, err)
	_, err = handler.Send(context.Background(), msg)
	require.NoError(t, err)

	// Third should be rate limited.
	_, err = handler.Send(context.Background(), msg)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "rate limit")
}

func TestA2AHandler_Messages(t *testing.T) {
	sender := uuid.New()
	receiver := uuid.New()
	store := newStubAgentStore(sender, receiver)
	handler := NewA2AHandler(store, WithA2ARateLimit(100))

	// Send 3 messages.
	for i := 0; i < 3; i++ {
		_, err := handler.Send(context.Background(), &A2AMessage{
			SenderAgentID:   sender,
			ReceiverAgentID: receiver,
			MessageType:     A2ARequest,
			Payload:         json.RawMessage(`{}`),
		})
		require.NoError(t, err)
	}

	// Receiver polls messages.
	msgs, cursor, err := handler.Messages(context.Background(), receiver, "", 10)
	require.NoError(t, err)
	assert.Len(t, msgs, 3)
	assert.Empty(t, cursor, "no next page when all results fit")
}

func TestA2AHandler_Messages_Pagination(t *testing.T) {
	sender := uuid.New()
	receiver := uuid.New()
	store := newStubAgentStore(sender, receiver)
	handler := NewA2AHandler(store, WithA2ARateLimit(100))

	for i := 0; i < 5; i++ {
		_, err := handler.Send(context.Background(), &A2AMessage{
			SenderAgentID:   sender,
			ReceiverAgentID: receiver,
			MessageType:     A2ARequest,
			Payload:         json.RawMessage(`{}`),
		})
		require.NoError(t, err)
	}

	// First page.
	msgs1, cursor1, err := handler.Messages(context.Background(), receiver, "", 3)
	require.NoError(t, err)
	assert.Len(t, msgs1, 3)
	assert.NotEmpty(t, cursor1)

	// Second page.
	msgs2, cursor2, err := handler.Messages(context.Background(), receiver, cursor1, 3)
	require.NoError(t, err)
	assert.Len(t, msgs2, 2)
	_ = cursor2

	// No overlap.
	ids := make(map[uuid.UUID]bool)
	for _, m := range msgs1 {
		ids[m.ID] = true
	}
	for _, m := range msgs2 {
		assert.False(t, ids[m.ID], "message %s appeared in both pages", m.ID)
	}
}

func TestA2AHandler_Messages_Expired(t *testing.T) {
	sender := uuid.New()
	receiver := uuid.New()
	store := newStubAgentStore(sender, receiver)
	handler := NewA2AHandler(store, WithA2ARateLimit(100), WithA2AMessageTTL(time.Millisecond))

	_, err := handler.Send(context.Background(), &A2AMessage{
		SenderAgentID:   sender,
		ReceiverAgentID: receiver,
		MessageType:     A2ARequest,
		Payload:         json.RawMessage(`{}`),
	})
	require.NoError(t, err)

	// Wait for expiry.
	time.Sleep(5 * time.Millisecond)

	msgs, _, err := handler.Messages(context.Background(), receiver, "", 10)
	require.NoError(t, err)
	assert.Empty(t, msgs)
}

func TestA2AHandler_Subscribe(t *testing.T) {
	sender := uuid.New()
	receiver := uuid.New()
	store := newStubAgentStore(sender, receiver)
	handler := NewA2AHandler(store, WithA2ARateLimit(100))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ch := handler.Subscribe(ctx, receiver)

	// Send a message after subscribing.
	_, err := handler.Send(context.Background(), &A2AMessage{
		SenderAgentID:   sender,
		ReceiverAgentID: receiver,
		MessageType:     A2ANotification,
		Payload:         json.RawMessage(`{"event":"test"}`),
	})
	require.NoError(t, err)

	select {
	case msg := <-ch:
		assert.Equal(t, sender, msg.SenderAgentID)
		assert.Equal(t, A2ANotification, msg.MessageType)
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for SSE message")
	}

	// Cancel should close channel.
	cancel()
	_, ok := <-ch
	assert.False(t, ok, "channel should be closed after cancel")
}

// stubAgentStore validates agent IDs for testing.
type stubAgentStore struct {
	validAgents map[uuid.UUID]bool
}

func newStubAgentStore(ids ...uuid.UUID) *stubAgentStore {
	s := &stubAgentStore{validAgents: make(map[uuid.UUID]bool)}
	for _, id := range ids {
		s.validAgents[id] = true
	}
	return s
}

func (s *stubAgentStore) AgentExists(_ context.Context, id uuid.UUID) (bool, error) {
	return s.validAgents[id], nil
}
