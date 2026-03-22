package anomaly

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Mock alert channel
// ---------------------------------------------------------------------------

type mockAlertChannel struct {
	mu       sync.Mutex
	typ      string
	payloads []AlertPayload
	err      error
}

func (m *mockAlertChannel) Send(_ context.Context, p AlertPayload) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.payloads = append(m.payloads, p)
	return m.err
}

func (m *mockAlertChannel) Type() string { return m.typ }

func (m *mockAlertChannel) sent() []AlertPayload {
	m.mu.Lock()
	defer m.mu.Unlock()
	dst := make([]AlertPayload, len(m.payloads))
	copy(dst, m.payloads)
	return dst
}

// ---------------------------------------------------------------------------
// Alerter tests
// ---------------------------------------------------------------------------

func TestAlerter_Send_AllChannels(t *testing.T) {
	ch1 := &mockAlertChannel{typ: "webhook"}
	ch2 := &mockAlertChannel{typ: "slack"}
	ch3 := &mockAlertChannel{typ: "email"}

	alerter := NewAlerter(ch1, ch2, ch3)

	payload := AlertPayload{
		AnomalyID:   uuid.New(),
		Type:        KindLatencySpike,
		Severity:    SeverityCritical,
		Service:     "api-gateway",
		Description: "p99 latency exceeded threshold",
		RootCause:   "upstream-db slow",
		DetectedAt:  time.Now(),
	}

	err := alerter.Send(context.Background(), payload)
	require.NoError(t, err)

	assert.Len(t, ch1.sent(), 1)
	assert.Len(t, ch2.sent(), 1)
	assert.Len(t, ch3.sent(), 1)
	assert.Equal(t, payload.AnomalyID, ch1.sent()[0].AnomalyID)
}

func TestAlerter_Send_ChannelFailureDoesNotBlock(t *testing.T) {
	failing := &mockAlertChannel{typ: "slack", err: fmt.Errorf("slack unavailable")}
	working := &mockAlertChannel{typ: "email"}

	alerter := NewAlerter(failing, working)

	payload := AlertPayload{
		AnomalyID:  uuid.New(),
		Type:       KindErrorRateJump,
		Severity:   SeverityHigh,
		Service:    "auth-svc",
		DetectedAt: time.Now(),
	}

	// Send should not return error — individual failures are logged, not propagated.
	err := alerter.Send(context.Background(), payload)
	require.NoError(t, err)

	// The working channel should still receive the alert.
	assert.Len(t, working.sent(), 1)
}

func TestAlerter_DuplicateSuppression(t *testing.T) {
	ch := &mockAlertChannel{typ: "webhook"}
	alerter := NewAlerter(ch)
	alerter.nowFunc = func() time.Time {
		return time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	}

	payload := AlertPayload{
		AnomalyID:  uuid.New(),
		Type:       KindLatencySpike,
		Severity:   SeverityMedium,
		Service:    "api-gw",
		DetectedAt: time.Now(),
	}

	// First send — should deliver.
	err := alerter.Send(context.Background(), payload)
	require.NoError(t, err)
	assert.Len(t, ch.sent(), 1)

	// Second send within 15 minutes — should be suppressed.
	err = alerter.Send(context.Background(), payload)
	require.NoError(t, err)
	assert.Len(t, ch.sent(), 1, "duplicate should be suppressed")

	// Advance past dedup window.
	alerter.nowFunc = func() time.Time {
		return time.Date(2026, 1, 1, 12, 16, 0, 0, time.UTC)
	}

	err = alerter.Send(context.Background(), payload)
	require.NoError(t, err)
	assert.Len(t, ch.sent(), 2, "should deliver after dedup window expires")
}

func TestAlerter_NoChannels(t *testing.T) {
	alerter := NewAlerter()

	err := alerter.Send(context.Background(), AlertPayload{
		AnomalyID: uuid.New(),
	})
	require.NoError(t, err)
}

// ---------------------------------------------------------------------------
// Slack channel tests
// ---------------------------------------------------------------------------

func TestSlackChannel_FormatMessage(t *testing.T) {
	tests := []struct {
		name     string
		severity Severity
		color    string
	}{
		{"critical severity", SeverityCritical, "#E01E5A"},
		{"high severity", SeverityHigh, "#FF6B00"},
		{"medium severity", SeverityMedium, "#ECB22E"},
		{"low severity", SeverityLow, "#36C5F0"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ch := &SlackAlertChannel{
				WebhookURL:   "https://hooks.slack.com/test",
				DashboardURL: "https://portal.flexgw.io/anomalies",
				httpPost:     func(_ context.Context, _ string, _ []byte) error { return nil },
			}

			msg := ch.formatMessage(AlertPayload{
				AnomalyID:   uuid.New(),
				Type:        KindLatencySpike,
				Severity:    tc.severity,
				Service:     "api-gw",
				Description: "p99 latency spike",
				RootCause:   "upstream-db slow",
				DetectedAt:  time.Now(),
			})

			assert.Len(t, msg.Attachments, 1)
			assert.Equal(t, tc.color, msg.Attachments[0].Color)
		})
	}
}

func TestSlackChannel_Send(t *testing.T) {
	var capturedBody []byte
	ch := &SlackAlertChannel{
		WebhookURL:   "https://hooks.slack.com/test",
		DashboardURL: "https://portal.flexgw.io/anomalies",
		httpPost: func(_ context.Context, _ string, body []byte) error {
			capturedBody = body
			return nil
		},
	}

	err := ch.Send(context.Background(), AlertPayload{
		AnomalyID:   uuid.New(),
		Type:        KindErrorRateJump,
		Severity:    SeverityCritical,
		Service:     "payment-svc",
		Description: "error rate jump",
		RootCause:   "downstream timeout",
		DetectedAt:  time.Now(),
	})
	require.NoError(t, err)
	require.NotNil(t, capturedBody)

	var msg slackMessage
	require.NoError(t, json.Unmarshal(capturedBody, &msg))
	assert.Contains(t, msg.Attachments[0].Fields[0].Value, "payment-svc")
}

// ---------------------------------------------------------------------------
// Webhook channel tests
// ---------------------------------------------------------------------------

type mockWebhookEmitter struct {
	mu     sync.Mutex
	events []struct {
		event string
		orgID uuid.UUID
		data  json.RawMessage
	}
}

func (m *mockWebhookEmitter) Emit(_ context.Context, event string, orgID uuid.UUID, data json.RawMessage) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, struct {
		event string
		orgID uuid.UUID
		data  json.RawMessage
	}{event, orgID, data})
}

func TestWebhookChannel_Send(t *testing.T) {
	emitter := &mockWebhookEmitter{}
	orgID := uuid.New()
	ch := NewWebhookAlertChannel(emitter, orgID)

	payload := AlertPayload{
		AnomalyID:   uuid.New(),
		Type:        KindLatencySpike,
		Severity:    SeverityCritical,
		Service:     "api-gw",
		Description: "latency spike",
		DetectedAt:  time.Now(),
	}

	err := ch.Send(context.Background(), payload)
	require.NoError(t, err)

	emitter.mu.Lock()
	defer emitter.mu.Unlock()
	require.Len(t, emitter.events, 1)
	assert.Equal(t, "anomaly.detected", emitter.events[0].event)
	assert.Equal(t, orgID, emitter.events[0].orgID)
}

func TestWebhookChannel_Type(t *testing.T) {
	ch := NewWebhookAlertChannel(&mockWebhookEmitter{}, uuid.New())
	assert.Equal(t, "webhook", ch.Type())
}

// ---------------------------------------------------------------------------
// Email channel tests
// ---------------------------------------------------------------------------

type mockEmailSender struct {
	mu      sync.Mutex
	sent    []emailMessage
	sendErr error
}

type emailMessage struct {
	to      string
	subject string
	html    string
}

func (m *mockEmailSender) SendEmail(_ context.Context, to, subject, html string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sent = append(m.sent, emailMessage{to, subject, html})
	return m.sendErr
}

func TestEmailChannel_Send(t *testing.T) {
	sender := &mockEmailSender{}
	ch := NewEmailAlertChannel(sender, []string{"ops@example.com"}, "https://portal.flexgw.io/anomalies")

	payload := AlertPayload{
		AnomalyID:   uuid.New(),
		Type:        KindCostSpike,
		Severity:    SeverityHigh,
		Service:     "ai-proxy",
		Description: "LLM cost spike detected",
		RootCause:   "GPT-4 usage increase",
		DetectedAt:  time.Now(),
	}

	err := ch.Send(context.Background(), payload)
	require.NoError(t, err)

	sender.mu.Lock()
	defer sender.mu.Unlock()
	require.Len(t, sender.sent, 1)
	assert.Equal(t, "ops@example.com", sender.sent[0].to)
	assert.Contains(t, sender.sent[0].subject, "HIGH")
	assert.Contains(t, sender.sent[0].html, "ai-proxy")
}

func TestEmailChannel_Type(t *testing.T) {
	ch := NewEmailAlertChannel(&mockEmailSender{}, nil, "")
	assert.Equal(t, "email", ch.Type())
}
