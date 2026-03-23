package webhook

import "time"

const (
	blockName    = "webhook"
	blockVersion = "1.0.0"
	channelCap   = 4_096
	maxRetries   = 3
	baseDelay    = time.Second
)

// EventType identifies which gateway events trigger delivery.
type EventType string

const (
	EventRequest  EventType = "request"
	EventResponse EventType = "response"
	EventError    EventType = "error"
)

// Config configures the webhook delivery block.
type Config struct {
	// URL is the HTTPS endpoint to POST events to. Required.
	URL string `json:"url"`

	// Secret is used to compute HMAC-SHA256 signatures.
	// Receiver verifies: X-Apiloom-Signature header.
	//   mac := hmac.New(sha256.New, []byte(secret))
	//   mac.Write(body)
	//   expected := hex.EncodeToString(mac.Sum(nil))
	//   ok := hmac.Equal([]byte(expected), []byte(r.Header.Get("X-Apiloom-Signature")))
	Secret string `json:"secret,omitempty"`

	// Events controls which events trigger delivery (default: response).
	Events []EventType `json:"events,omitempty"`

	// TimeoutSeconds for each delivery attempt (default 10s).
	TimeoutSeconds int `json:"timeout_seconds,omitempty"`

	// IncludeBody includes request/response body in the webhook payload.
	IncludeBody bool `json:"include_body,omitempty"`
}
