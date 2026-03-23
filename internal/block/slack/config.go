package slack

import "time"

const (
	blockName       = "slack-notify"
	blockVersion    = "1.0.0"
	defaultCooldown = 5 * time.Minute
)

// AlertThresholds defines conditions that trigger a Slack alert.
type AlertThresholds struct {
	// ErrorRatePercent: alert if error rate exceeds this % over the window.
	// 0 = disabled.
	ErrorRatePercent float64 `json:"error_rate_percent,omitempty"`

	// LatencyP99Ms: alert if observed latency exceeds this ms.
	// 0 = disabled.
	LatencyP99Ms int `json:"latency_p99_ms,omitempty"`

	// WindowSeconds is the rolling window for rate calculations (default 60s).
	WindowSeconds int `json:"window_seconds,omitempty"`
}

// Config configures the Slack notification block.
type Config struct {
	// WebhookURL is the Slack Incoming Webhook URL. Required.
	// Create at: https://api.slack.com/apps -> Incoming Webhooks
	WebhookURL string `json:"webhook_url"`

	// Channel overrides the webhook's default channel (optional).
	// Format: "#channel-name"
	Channel string `json:"channel,omitempty"`

	// Username overrides the bot display name (default: Apiloom Gateway).
	Username string `json:"username,omitempty"`

	// Thresholds defines conditions for alert firing.
	Thresholds AlertThresholds `json:"thresholds"`

	// CooldownMinutes between repeated alerts for the same route (default 5).
	CooldownMinutes int `json:"cooldown_minutes,omitempty"`
}
