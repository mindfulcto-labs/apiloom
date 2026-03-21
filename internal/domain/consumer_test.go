package domain

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func TestConsumerStruct(t *testing.T) {
	t.Parallel()

	t.Run("Consumer has correct fields", func(t *testing.T) {
		t.Parallel()
		now := time.Now()
		c := Consumer{
			ID:        uuid.New(),
			Name:      "test-consumer",
			Metadata:  json.RawMessage(`{"tier":"premium"}`),
			IsActive:  true,
			CreatedAt: now,
			UpdatedAt: now,
		}
		assert.NotEqual(t, uuid.Nil, c.ID)
		assert.Equal(t, "test-consumer", c.Name)
		assert.True(t, c.IsActive)
	})
}

func TestAPIKeyStruct(t *testing.T) {
	t.Parallel()

	t.Run("APIKey has correct fields with nullable timestamps", func(t *testing.T) {
		t.Parallel()
		now := time.Now()
		deprecatedAt := now.Add(-1 * time.Hour)
		expiresAt := now.Add(24 * time.Hour)

		ak := APIKey{
			ID:                uuid.New(),
			ConsumerID:        uuid.New(),
			KeyHash:           "$2a$12$hash",
			KeyPrefix:         "abcdef01",
			IsActive:          true,
			DeprecatedAt:      &deprecatedAt,
			ExpiresAt:         &expiresAt,
			LastUsedAt:        nil,
			RateLimitOverride: json.RawMessage(`{"rpm":1000}`),
			CreatedAt:         now,
		}
		assert.NotEqual(t, uuid.Nil, ak.ID)
		assert.Equal(t, "abcdef01", ak.KeyPrefix)
		assert.NotNil(t, ak.DeprecatedAt)
		assert.NotNil(t, ak.ExpiresAt)
		assert.Nil(t, ak.LastUsedAt)
	})
}
