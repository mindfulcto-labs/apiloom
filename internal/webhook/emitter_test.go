package webhook

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEmitterEmitSendsToChannel(t *testing.T) {
	e := NewEmitter(nil, nil)
	orgID := uuid.New()
	data := json.RawMessage(`{"test":true}`)

	e.Emit(context.Background(), EventRouteCreated, orgID, data)

	require.Len(t, e.events, 1)
	msg := <-e.events
	assert.Equal(t, EventRouteCreated, msg.event)
	assert.Equal(t, orgID, msg.orgID)
	assert.JSONEq(t, `{"test":true}`, string(msg.data))
}

func TestEmitterDropsWhenChannelFull(t *testing.T) {
	e := &Emitter{
		events: make(chan eventMessage, 1), // capacity 1
	}
	orgID := uuid.New()
	data := json.RawMessage(`{}`)

	// Fill the channel
	e.Emit(context.Background(), EventRouteCreated, orgID, data)
	require.Len(t, e.events, 1)

	// Second emit should drop (not block)
	e.Emit(context.Background(), EventRouteUpdated, orgID, data)
	assert.Len(t, e.events, 1, "channel should still have capacity 1 -- second event dropped")
}

func TestEmitterStopDrainsChannel(t *testing.T) {
	e := NewEmitter(nil, nil)
	// Don't start worker, just test stop doesn't panic
	err := e.Stop()
	require.NoError(t, err)
}
