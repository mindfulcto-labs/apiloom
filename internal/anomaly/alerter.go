package anomaly

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/sync/errgroup"
)

// dedupWindow is the minimum interval between duplicate alerts for the
// same anomaly + channel combination.
const dedupWindow = 15 * time.Minute

// AlertChannel defines the interface for a delivery channel (webhook, Slack, email).
type AlertChannel interface {
	Send(ctx context.Context, alert AlertPayload) error
	Type() string
}

// AlertPayload contains the data sent through alert channels.
type AlertPayload struct {
	AnomalyID    uuid.UUID `json:"anomaly_id"`
	Type         Kind      `json:"type"`
	Severity     Severity  `json:"severity"`
	Service      string    `json:"service"`
	Description  string    `json:"description"`
	RootCause    string    `json:"root_cause,omitempty"`
	DetectedAt   time.Time `json:"detected_at"`
	DashboardURL string    `json:"dashboard_url,omitempty"`
}

// Alerter fans out alert delivery to multiple channels with deduplication.
type Alerter struct {
	channels []AlertChannel
	recent   map[string]time.Time // dedup key: anomalyID+channelType -> last sent
	mu       sync.Mutex
	nowFunc  func() time.Time
}

// NewAlerter creates an Alerter with the given channels.
func NewAlerter(channels ...AlertChannel) *Alerter {
	return &Alerter{
		channels: channels,
		recent:   make(map[string]time.Time),
		nowFunc:  time.Now,
	}
}

// Send delivers the alert payload to all configured channels concurrently.
// Individual channel failures are logged but do not block other channels.
// Duplicate alerts (same anomaly + channel within 15 minutes) are suppressed.
func (a *Alerter) Send(ctx context.Context, payload AlertPayload) error {
	if len(a.channels) == 0 {
		return nil
	}

	g, ctx := errgroup.WithContext(ctx)

	for _, ch := range a.channels {
		ch := ch // capture loop variable

		if a.isDuplicate(payload.AnomalyID, ch.Type()) {
			continue
		}

		g.Go(func() error {
			if err := ch.Send(ctx, payload); err != nil {
				log.Printf("WARN: alert channel %s failed for anomaly %s: %v",
					ch.Type(), payload.AnomalyID, err)
			}
			// Never propagate individual channel errors.
			return nil
		})
	}

	return g.Wait()
}

// isDuplicate checks and records whether this anomaly+channel was recently sent.
func (a *Alerter) isDuplicate(anomalyID uuid.UUID, channelType string) bool {
	key := anomalyID.String() + ":" + channelType
	now := a.nowFunc()

	a.mu.Lock()
	defer a.mu.Unlock()

	if lastSent, ok := a.recent[key]; ok {
		if now.Sub(lastSent) < dedupWindow {
			return true
		}
	}

	a.recent[key] = now
	return false
}

// ---------------------------------------------------------------------------
// Webhook alert channel
// ---------------------------------------------------------------------------

// WebhookEmitter abstracts the webhook emitter for alert delivery.
// Defined in consumer package per interfaces-in-consumer rule.
type WebhookEmitter interface {
	Emit(ctx context.Context, event string, orgID uuid.UUID, data json.RawMessage)
}

// WebhookAlertChannel delivers alerts through the existing webhook infrastructure.
type WebhookAlertChannel struct {
	emitter WebhookEmitter
	orgID   uuid.UUID
}

// NewWebhookAlertChannel creates a webhook channel for the given org.
func NewWebhookAlertChannel(emitter WebhookEmitter, orgID uuid.UUID) *WebhookAlertChannel {
	return &WebhookAlertChannel{emitter: emitter, orgID: orgID}
}

// Send emits an anomaly.detected webhook event.
func (w *WebhookAlertChannel) Send(ctx context.Context, alert AlertPayload) error {
	data, err := json.Marshal(alert)
	if err != nil {
		return fmt.Errorf("marshaling alert payload: %w", err)
	}
	w.emitter.Emit(ctx, EventAnomalyDetected, w.orgID, data)
	return nil
}

// Type returns "webhook".
func (w *WebhookAlertChannel) Type() string { return "webhook" }

// ---------------------------------------------------------------------------
// Slack alert channel
// ---------------------------------------------------------------------------

// Severity-to-color mapping for Slack attachments.
var severityColors = map[Severity]string{
	SeverityCritical: "#E01E5A", // red
	SeverityHigh:     "#FF6B00", // orange
	SeverityMedium:   "#ECB22E", // yellow
	SeverityLow:      "#36C5F0", // blue
}

// slackMessage is the Slack incoming webhook payload.
type slackMessage struct {
	Text        string            `json:"text"`
	Attachments []slackAttachment `json:"attachments"`
}

type slackAttachment struct {
	Color   string       `json:"color"`
	Title   string       `json:"title"`
	Fields  []slackField `json:"fields"`
	Actions []slackAction `json:"actions,omitempty"`
}

type slackField struct {
	Title string `json:"title"`
	Value string `json:"value"`
	Short bool   `json:"short"`
}

type slackAction struct {
	Type string `json:"type"`
	Text string `json:"text"`
	URL  string `json:"url"`
}

// SlackAlertChannel delivers alerts to a Slack incoming webhook.
type SlackAlertChannel struct {
	WebhookURL   string
	DashboardURL string
	httpPost     func(ctx context.Context, url string, body []byte) error
}

// NewSlackAlertChannel creates a Slack alert channel.
func NewSlackAlertChannel(webhookURL, dashboardURL string, poster func(ctx context.Context, url string, body []byte) error) *SlackAlertChannel {
	return &SlackAlertChannel{
		WebhookURL:   webhookURL,
		DashboardURL: dashboardURL,
		httpPost:     poster,
	}
}

// Send formats and posts the alert to Slack.
func (s *SlackAlertChannel) Send(ctx context.Context, alert AlertPayload) error {
	msg := s.formatMessage(alert)
	body, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshaling slack message: %w", err)
	}
	return s.httpPost(ctx, s.WebhookURL, body)
}

// Type returns "slack".
func (s *SlackAlertChannel) Type() string { return "slack" }

// formatMessage builds a Slack message with color-coded attachment.
func (s *SlackAlertChannel) formatMessage(alert AlertPayload) slackMessage {
	color := severityColors[alert.Severity]
	if color == "" {
		color = "#CCCCCC"
	}

	sevLabel := strings.ToUpper(string(alert.Severity))
	title := fmt.Sprintf("[%s] %s — %s", sevLabel, alert.Type, alert.Service)

	fields := []slackField{
		{Title: "Service", Value: alert.Service, Short: true},
		{Title: "Severity", Value: sevLabel, Short: true},
		{Title: "Type", Value: string(alert.Type), Short: true},
		{Title: "Detected", Value: alert.DetectedAt.UTC().Format(time.RFC3339), Short: true},
	}
	if alert.Description != "" {
		fields = append(fields, slackField{Title: "Description", Value: alert.Description})
	}
	if alert.RootCause != "" {
		fields = append(fields, slackField{Title: "Root Cause", Value: alert.RootCause})
	}

	attachment := slackAttachment{
		Color:  color,
		Title:  title,
		Fields: fields,
	}

	if s.DashboardURL != "" {
		attachment.Actions = append(attachment.Actions, slackAction{
			Type: "button",
			Text: "View in Dashboard",
			URL:  fmt.Sprintf("%s/%s", s.DashboardURL, alert.AnomalyID),
		})
	}

	return slackMessage{
		Text:        fmt.Sprintf("Anomaly detected: %s", title),
		Attachments: []slackAttachment{attachment},
	}
}

// ---------------------------------------------------------------------------
// Email alert channel
// ---------------------------------------------------------------------------

// EmailSender abstracts email delivery for testing.
type EmailSender interface {
	SendEmail(ctx context.Context, to, subject, html string) error
}

// EmailAlertChannel delivers alerts via email.
type EmailAlertChannel struct {
	sender       EmailSender
	recipients   []string
	dashboardURL string
}

// NewEmailAlertChannel creates an email alert channel.
func NewEmailAlertChannel(sender EmailSender, recipients []string, dashboardURL string) *EmailAlertChannel {
	return &EmailAlertChannel{
		sender:       sender,
		recipients:   recipients,
		dashboardURL: dashboardURL,
	}
}

// Send delivers the alert via email to all configured recipients.
func (e *EmailAlertChannel) Send(ctx context.Context, alert AlertPayload) error {
	sevLabel := strings.ToUpper(string(alert.Severity))
	subject := fmt.Sprintf("[%s] FlexGateway Anomaly: %s — %s", sevLabel, alert.Type, alert.Service)
	html := e.formatHTML(alert)

	for _, recipient := range e.recipients {
		if err := e.sender.SendEmail(ctx, recipient, subject, html); err != nil {
			return fmt.Errorf("sending alert email to %s: %w", recipient, err)
		}
	}
	return nil
}

// Type returns "email".
func (e *EmailAlertChannel) Type() string { return "email" }

// formatHTML builds an HTML email body with anomaly details.
func (e *EmailAlertChannel) formatHTML(alert AlertPayload) string {
	dashboardLink := ""
	if e.dashboardURL != "" {
		dashboardLink = fmt.Sprintf(
			`<p><a href="%s/%s" style="color:#0066cc;">View in Dashboard</a></p>`,
			e.dashboardURL, alert.AnomalyID,
		)
	}

	rootCauseRow := ""
	if alert.RootCause != "" {
		rootCauseRow = fmt.Sprintf(`<tr><td style="padding:8px;font-weight:bold;">Root Cause</td><td style="padding:8px;">%s</td></tr>`, alert.RootCause)
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<body style="font-family:sans-serif;color:#333;">
<h2 style="color:#E01E5A;">FlexGateway Anomaly Alert</h2>
<table style="border-collapse:collapse;width:100%%;">
<tr><td style="padding:8px;font-weight:bold;">Service</td><td style="padding:8px;">%s</td></tr>
<tr><td style="padding:8px;font-weight:bold;">Type</td><td style="padding:8px;">%s</td></tr>
<tr><td style="padding:8px;font-weight:bold;">Severity</td><td style="padding:8px;">%s</td></tr>
<tr><td style="padding:8px;font-weight:bold;">Description</td><td style="padding:8px;">%s</td></tr>
%s
<tr><td style="padding:8px;font-weight:bold;">Detected At</td><td style="padding:8px;">%s</td></tr>
</table>
%s
</body>
</html>`,
		alert.Service,
		alert.Type,
		strings.ToUpper(string(alert.Severity)),
		alert.Description,
		rootCauseRow,
		alert.DetectedAt.UTC().Format(time.RFC3339),
		dashboardLink,
	)
}

// ---------------------------------------------------------------------------
// In-App alert channel
// ---------------------------------------------------------------------------

// NotificationCreate holds the fields needed to create an in-app notification.
// Defined in the anomaly package so that notification.Store can implement
// NotifWriter without a circular import.
type NotificationCreate struct {
	OrgID    uuid.UUID
	Type     string
	Title    string
	Body     string
	Severity string
	Metadata json.RawMessage
}

// NotifWriter creates in-app notifications. Implemented by notification.Store.
// Defined in consumer package (anomaly) per interfaces-in-consumer rule.
type NotifWriter interface {
	Create(ctx context.Context, n NotificationCreate) error
}

// InAppAlertChannel delivers alerts by persisting them as in-app notifications.
type InAppAlertChannel struct {
	writer NotifWriter
	orgID  uuid.UUID
}

// NewInAppAlertChannel creates an in-app alert channel for the given org.
func NewInAppAlertChannel(writer NotifWriter, orgID uuid.UUID) *InAppAlertChannel {
	return &InAppAlertChannel{writer: writer, orgID: orgID}
}

// Type returns "in_app".
func (c *InAppAlertChannel) Type() string { return "in_app" }

// Send converts the alert payload to an in-app notification and persists it.
func (c *InAppAlertChannel) Send(ctx context.Context, alert AlertPayload) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	title := fmt.Sprintf("[%s] %s on %s",
		strings.ToUpper(string(alert.Severity)),
		alert.Type,
		alert.Service,
	)

	body := alert.Description
	if body == "" {
		body = "Anomaly detected"
	}

	type metadataPayload struct {
		AnomalyID    uuid.UUID `json:"anomaly_id"`
		DashboardURL string    `json:"dashboard_url,omitempty"`
		RootCause    string    `json:"root_cause,omitempty"`
	}
	meta, err := json.Marshal(metadataPayload{
		AnomalyID:    alert.AnomalyID,
		DashboardURL: alert.DashboardURL,
		RootCause:    alert.RootCause,
	})
	if err != nil {
		return fmt.Errorf("marshaling in-app notification metadata: %w", err)
	}

	return c.writer.Create(ctx, NotificationCreate{
		OrgID:    c.orgID,
		Type:     "anomaly_detected",
		Title:    title,
		Body:     body,
		Severity: string(alert.Severity),
		Metadata: meta,
	})
}

// ---------------------------------------------------------------------------
// Anomaly event type constants
// ---------------------------------------------------------------------------

const (
	// EventAnomalyDetected is the webhook event type for new anomalies.
	EventAnomalyDetected = "anomaly.detected"

	// EventAnomalyResolved is the webhook event type for resolved anomalies.
	EventAnomalyResolved = "anomaly.resolved"

	// EventSLOBreached is the webhook event type for SLO breaches.
	EventSLOBreached = "slo.breached"
)
