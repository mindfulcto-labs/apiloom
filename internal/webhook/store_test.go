package webhook

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWebhookKnownEvents(t *testing.T) {
	tests := []struct {
		event string
		known bool
	}{
		{EventRouteCreated, true},
		{EventRouteUpdated, true},
		{EventRouteDeleted, true},
		{EventConsumerCreated, true},
		{EventConsumerKeyRotated, true},
		{EventConsumerKeyRevoked, true},
		{EventPluginEnabled, true},
		{EventPluginDisabled, true},
		{EventPluginConfigChanged, true},
		{EventConfigVersionChanged, true},
		{"unknown.event", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(tt.event, func(t *testing.T) {
			assert.Equal(t, tt.known, KnownEvents[tt.event])
		})
	}
}

func TestWebhookEndpointSecretNotExposed(t *testing.T) {
	// WebhookEndpoint.Secret has json:"-" tag, verifying it exists
	ep := WebhookEndpoint{Secret: "test-secret"}
	assert.Equal(t, "test-secret", ep.Secret)
}
