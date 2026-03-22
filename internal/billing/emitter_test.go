package billing

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
)

func TestNoopEmitter(t *testing.T) {
	t.Parallel()

	t.Run("NoopEmitter returns nil", func(t *testing.T) {
		t.Parallel()
		e := &NoopEmitter{}
		err := e.Emit(context.Background(), domain.UsageEvent{
			ID:     uuid.New(),
			Method: "GET",
		})
		assert.NoError(t, err)
	})

	t.Run("NoopEmitter implements Emitter interface", func(t *testing.T) {
		t.Parallel()
		var _ Emitter = &NoopEmitter{}
	})
}

func TestOutboxEmitter(t *testing.T) {
	t.Parallel()

	t.Run("OutboxEmitter implements Emitter interface", func(t *testing.T) {
		t.Parallel()
		o := NewOutbox(nil)
		e := NewOutboxEmitter(o)
		var _ Emitter = e
		require.NotNil(t, e)
	})

	t.Run("OutboxEmitter.Emit does not return error on pool failure", func(t *testing.T) {
		t.Parallel()
		// OutboxEmitter swallows errors (fire-and-forget).
		o := NewOutbox(nil)
		e := NewOutboxEmitter(o)
		event := domain.UsageEvent{
			ID:             uuid.New(),
			OrganizationID: uuid.New(),
			Method:         "POST",
			APIID:          "test-api",
			Path:           "/test",
			CreatedAt:      time.Now(),
		}
		err := e.Emit(context.Background(), event)
		assert.NoError(t, err)
	})
}
