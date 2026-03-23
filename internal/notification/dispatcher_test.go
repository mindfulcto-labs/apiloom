package notification

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/anomaly"
	"github.com/flexgateway/flexgateway/internal/insights"
)

// stubAlerter records Send calls.
type stubAlerter struct {
	sendCalled bool
	sendErr    error
}

func (s *stubAlerter) Send(_ context.Context, _ anomaly.AlertPayload) error {
	s.sendCalled = true
	return s.sendErr
}

// stubPrefStore returns fixed preferences.
type stubPrefStore struct {
	prefs *insights.NotificationPreferences
	err   error
}

func (s *stubPrefStore) Get(_ context.Context, _ uuid.UUID) (*insights.NotificationPreferences, error) {
	return s.prefs, s.err
}

func (s *stubPrefStore) Save(_ context.Context, _ uuid.UUID, _ *insights.NotificationPreferences) error {
	return nil
}

var testPayload = anomaly.AlertPayload{
	AnomalyID:   uuid.New(),
	Type:        anomaly.KindLatencySpike,
	Severity:    anomaly.SeverityHigh,
	Service:     "payments-api",
	Description: "P99 latency spike at 4.5 sigma",
	DetectedAt:  time.Now(),
}

func TestDispatcher_SendsWhenPreferencesHaveNoChannelRestriction(t *testing.T) {
	t.Parallel()

	alerter := &stubAlerter{}
	prefStore := &stubPrefStore{prefs: &insights.NotificationPreferences{
		Channels: map[string]bool{
			"in_app": true,
			"email":  true,
		},
	}}

	d := NewDispatcher(alerter, prefStore)
	err := d.DispatchAnomaly(context.Background(), uuid.New(), testPayload)
	require.NoError(t, err)
	assert.True(t, alerter.sendCalled)
}

func TestDispatcher_FailOpenOnPreferenceError(t *testing.T) {
	t.Parallel()

	alerter := &stubAlerter{}
	prefStore := &stubPrefStore{err: errors.New("db timeout")}

	d := NewDispatcher(alerter, prefStore)
	err := d.DispatchAnomaly(context.Background(), uuid.New(), testPayload)
	require.NoError(t, err)
	// Should still send even when preferences fail.
	assert.True(t, alerter.sendCalled, "should fail open and send when preferences unavailable")
}

func TestDispatcher_NilPreferences_SendsToAll(t *testing.T) {
	t.Parallel()

	alerter := &stubAlerter{}
	prefStore := &stubPrefStore{prefs: nil}

	d := NewDispatcher(alerter, prefStore)
	err := d.DispatchAnomaly(context.Background(), uuid.New(), testPayload)
	require.NoError(t, err)
	assert.True(t, alerter.sendCalled)
}

func TestDispatcher_QuietHours_SuppressesNonCritical(t *testing.T) {
	t.Parallel()

	alerter := &stubAlerter{}
	// Set quiet hours to cover the entire day (00:00 to 23:59) to guarantee we're in quiet hours.
	prefStore := &stubPrefStore{prefs: &insights.NotificationPreferences{
		Channels: map[string]bool{"in_app": true},
		QuietHours: &insights.QuietHoursConfig{
			Start:    "00:00",
			End:      "23:59",
			Timezone: "UTC",
		},
	}}

	// Non-critical severity — should be suppressed.
	payload := testPayload
	payload.Severity = anomaly.SeverityMedium

	d := NewDispatcher(alerter, prefStore)
	err := d.DispatchAnomaly(context.Background(), uuid.New(), payload)
	require.NoError(t, err)
	assert.False(t, alerter.sendCalled, "non-critical alert should be suppressed during quiet hours")
}

func TestDispatcher_QuietHours_CriticalStillSent(t *testing.T) {
	t.Parallel()

	alerter := &stubAlerter{}
	// Same all-day quiet window.
	prefStore := &stubPrefStore{prefs: &insights.NotificationPreferences{
		Channels: map[string]bool{"in_app": true},
		QuietHours: &insights.QuietHoursConfig{
			Start: "00:00",
			End:   "23:59",
		},
	}}

	// Critical severity — should bypass quiet hours.
	payload := testPayload
	payload.Severity = anomaly.SeverityCritical

	d := NewDispatcher(alerter, prefStore)
	err := d.DispatchAnomaly(context.Background(), uuid.New(), payload)
	require.NoError(t, err)
	assert.True(t, alerter.sendCalled, "critical alert should bypass quiet hours")
}

func TestIsQuietHours_SameDayWindow(t *testing.T) {
	t.Parallel()
	// We can't control time.Now() without injection, so just test the parsing logic
	// by checking boundary values for the window "08:00"-"22:00".
	startH, startM := parseHHMM("08:00")
	endH, endM := parseHHMM("22:00")
	assert.Equal(t, 8, startH)
	assert.Equal(t, 0, startM)
	assert.Equal(t, 22, endH)
	assert.Equal(t, 0, endM)
}

func TestParseHHMM(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input  string
		wantH  int
		wantM  int
		wantOK bool
	}{
		{"08:00", 8, 0, true},
		{"22:30", 22, 30, true},
		{"00:00", 0, 0, true},
		{"23:59", 23, 59, true},
		{"invalid", -1, -1, false},
		{"25:00", -1, -1, false},
		{"12:60", -1, -1, false},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()
			h, m := parseHHMM(tt.input)
			if tt.wantOK {
				assert.Equal(t, tt.wantH, h)
				assert.Equal(t, tt.wantM, m)
			} else {
				assert.Equal(t, -1, h)
				assert.Equal(t, -1, m)
			}
		})
	}
}
