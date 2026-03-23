//go:build !integration

package notification

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEncodeCursor_DecodeCursor_RoundTrip(t *testing.T) {
	t.Parallel()

	id := uuid.MustParse("11111111-2222-3333-4444-555555555555")
	ts := time.Date(2026, 3, 23, 10, 0, 0, 0, time.UTC)

	cursor := encodeCursor(ts, id)
	require.NotEmpty(t, cursor)

	gotTime, gotID, err := decodeCursor(cursor)
	require.NoError(t, err)
	assert.True(t, ts.Equal(gotTime), "decoded time should match encoded time")
	assert.Equal(t, id, gotID)
}

func TestDecodeCursor_InvalidBase64(t *testing.T) {
	t.Parallel()
	_, _, err := decodeCursor("not-valid-base64!!!")
	assert.Error(t, err)
}

func TestDecodeCursor_InvalidJSON(t *testing.T) {
	t.Parallel()
	import64 := "aW52YWxpZC1qc29u" // base64 of "invalid-json"
	_, _, err := decodeCursor(import64)
	assert.Error(t, err)
}

func TestNotification_JSONSerialization(t *testing.T) {
	t.Parallel()

	n := Notification{
		ID:        uuid.New(),
		OrgID:     uuid.New(),
		Type:      "anomaly_detected",
		Title:     "Latency Spike on payments-api",
		Body:      "P99 latency exceeded 4.5 sigma above baseline.",
		Severity:  "high",
		IsRead:    false,
		Metadata:  json.RawMessage(`{"anomaly_id":"abc-123"}`),
		CreatedAt: time.Now().UTC(),
	}

	b, err := json.Marshal(n)
	require.NoError(t, err)

	var out Notification
	require.NoError(t, json.Unmarshal(b, &out))

	assert.Equal(t, n.ID, out.ID)
	assert.Equal(t, n.Type, out.Type)
	assert.Equal(t, n.Title, out.Title)
	assert.Equal(t, n.Severity, out.Severity)
	assert.Equal(t, n.IsRead, out.IsRead)
}

func TestNotificationFilter_DefaultLimit(t *testing.T) {
	t.Parallel()
	// Validate that Store.List would use defaultLimit=20 when filter.Limit=0.
	// Since we don't have a real DB here, test the constant directly.
	assert.Equal(t, 20, defaultLimit)
}

func TestNewStore_ReturnsNonNil(t *testing.T) {
	t.Parallel()
	// NewStore should not panic with nil pool (Store just holds the reference).
	s := NewStore(nil)
	assert.NotNil(t, s)
}
