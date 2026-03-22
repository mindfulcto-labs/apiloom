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

func TestOutboxNewOutbox(t *testing.T) {
	t.Parallel()

	t.Run("NewOutbox returns non-nil with nil pool", func(t *testing.T) {
		t.Parallel()
		o := NewOutbox(nil)
		require.NotNil(t, o)
	})
}

func TestOutboxInsertValidation(t *testing.T) {
	t.Parallel()

	t.Run("Insert returns error on nil pool", func(t *testing.T) {
		t.Parallel()
		o := NewOutbox(nil)
		event := &domain.UsageEvent{
			ID:             uuid.New(),
			OrganizationID: uuid.New(),
			Method:         "GET",
			APIID:          "test-api",
			Path:           "/test",
			CreatedAt:      time.Now(),
		}
		err := o.Insert(context.Background(), event)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "pool is nil")
	})

	t.Run("Insert generates UUID if zero", func(t *testing.T) {
		t.Parallel()
		o := NewOutbox(nil)
		event := &domain.UsageEvent{
			OrganizationID: uuid.New(),
			Method:         "GET",
			APIID:          "test-api",
		}
		// Will error on nil pool, but UUID should be set
		_ = o.Insert(context.Background(), event)
		assert.NotEqual(t, uuid.Nil, event.ID)
	})
}

func TestOutboxMethodsCompile(t *testing.T) {
	t.Parallel()

	// Compile-time verification that all methods exist with correct signatures.
	o := NewOutbox(nil)
	var _ func(context.Context, *domain.UsageEvent) error = o.Insert
	var _ func(context.Context, int) ([]*domain.UsageEvent, error) = o.BatchClaim
	var _ func(context.Context, []uuid.UUID) error = o.MarkSent
	var _ func(context.Context, time.Duration) (int64, error) = o.DeleteOlderThan
	var _ func(context.Context) (int64, error) = o.CountPending
}
