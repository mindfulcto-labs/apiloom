package exfiltration

import (
	"errors"
	"fmt"
)

// ErrInvalidConfig indicates an invalid ExfiltrationConfig.
var ErrInvalidConfig = errors.New("invalid exfiltration config")

// ExfiltrationAction is the response to a finding.
type ExfiltrationAction string

const (
	// ActionLog detects, logs, and passes the response through unchanged.
	ActionLog ExfiltrationAction = "log"
	// ActionBlock detects and returns 502. The original response is never forwarded.
	ActionBlock ExfiltrationAction = "block"
	// ActionRedact detects, masks secrets and PII in-place, and passes through.
	ActionRedact ExfiltrationAction = "redact"
)

// defaultMaxBodyBytes is the default body size limit for scanning (64KB).
const defaultMaxBodyBytes = 64 * 1024

// defaultSkipContentTypes are content type prefixes that are not scannable.
var defaultSkipContentTypes = []string{
	"image/",
	"audio/",
	"video/",
	"application/octet-stream",
}

// ExfiltrationConfig configures the ExfiltrationBlock.
type ExfiltrationConfig struct {
	// Action is required: log | block | redact.
	Action ExfiltrationAction

	// MaxBodyBytes is the maximum response body bytes to scan.
	// Responses larger than this are not scanned. Defaults to 64KB.
	MaxBodyBytes int64

	// SkipContentTypes lists Content-Type prefixes to skip scanning.
	// Defaults to: image/, audio/, video/, application/octet-stream.
	SkipContentTypes []string
}

// validate checks that the config is valid.
func (c *ExfiltrationConfig) validate() error {
	switch c.Action {
	case ActionLog, ActionBlock, ActionRedact:
		// valid
	case "":
		return fmt.Errorf("Action is required: %w", ErrInvalidConfig)
	default:
		return fmt.Errorf("Action %q is not valid (must be log, block, or redact): %w", c.Action, ErrInvalidConfig)
	}
	return nil
}

// applyDefaults fills in zero-value fields with safe defaults.
func (c *ExfiltrationConfig) applyDefaults() {
	if c.MaxBodyBytes == 0 {
		c.MaxBodyBytes = defaultMaxBodyBytes
	}
	if len(c.SkipContentTypes) == 0 {
		c.SkipContentTypes = defaultSkipContentTypes
	}
}
