package billing

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/webhook"
)

func TestStripeClient_NewStripeClient(t *testing.T) {
	t.Parallel()
	priceMap := map[string]string{"pro": "price_pro123", "business": "price_biz456"}
	sc := NewStripeClient("sk_test_key", "whsec_test", priceMap)
	require.NotNil(t, sc)
}

func TestStripeClient_CreateCheckoutSession_UnknownSlug(t *testing.T) {
	t.Parallel()
	priceMap := map[string]string{"pro": "price_pro123"}
	sc := NewStripeClient("sk_test_key", "whsec_test", priceMap)

	_, err := sc.CreateCheckoutSession(context.Background(), uuid.New(), "unknown_plan", "https://ok", "https://cancel")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown plan slug")
}

func TestStripeClient_ConstructWebhookEvent_InvalidSignature(t *testing.T) {
	t.Parallel()
	sc := NewStripeClient("sk_test_key", "whsec_test_secret", nil)

	payload := []byte(`{"type": "checkout.session.completed"}`)
	_, err := sc.ConstructWebhookEvent(payload, "invalid_signature")
	require.Error(t, err)
}

func TestStripeClient_ConstructWebhookEvent_ValidSignature(t *testing.T) {
	t.Parallel()
	secret := "whsec_test_secret"
	sc := NewStripeClient("sk_test_key", secret, nil)

	payload := []byte(`{"id":"evt_test","type":"checkout.session.completed","api_version":"` + stripe.APIVersion + `","data":{"object":{}}}`)
	signedPayload := webhook.GenerateTestSignedPayload(&webhook.UnsignedPayload{
		Payload: payload,
		Secret:  secret,
	})

	event, err := sc.ConstructWebhookEvent(signedPayload.Payload, signedPayload.Header)
	require.NoError(t, err)
	assert.Equal(t, "checkout.session.completed", string(event.Type))
}

func TestStripeClient_HandleCheckoutCompleted(t *testing.T) {
	t.Parallel()
	sc := NewStripeClient("sk_test_key", "whsec_test", nil)

	orgID := uuid.New()
	sessionObj := map[string]interface{}{
		"id":           "cs_test_123",
		"customer":     "cus_abc123",
		"subscription": "sub_xyz789",
		"metadata":     map[string]interface{}{"org_id": orgID.String()},
	}
	raw, err := json.Marshal(sessionObj)
	require.NoError(t, err)

	event := stripe.Event{
		Type: "checkout.session.completed",
		Data: &stripe.EventData{
			Raw:    raw,
			Object: sessionObj,
		},
	}

	gotOrgID, customerID, subID, err := sc.HandleCheckoutCompleted(event)
	require.NoError(t, err)
	assert.Equal(t, orgID, gotOrgID)
	assert.Equal(t, "cus_abc123", customerID)
	assert.Equal(t, "sub_xyz789", subID)
}

func TestStripeClient_HandleSubscriptionUpdated(t *testing.T) {
	t.Parallel()
	sc := NewStripeClient("sk_test_key", "whsec_test", nil)

	now := time.Now().Unix()
	subObj := map[string]interface{}{
		"id":     "sub_xyz789",
		"status": "active",
		"items": map[string]interface{}{
			"data": []interface{}{},
		},
	}
	raw, err := json.Marshal(subObj)
	require.NoError(t, err)

	_ = now
	event := stripe.Event{
		Type: "customer.subscription.updated",
		Data: &stripe.EventData{
			Raw:    raw,
			Object: subObj,
		},
	}

	subID, status, err := sc.HandleSubscriptionUpdated(event)
	require.NoError(t, err)
	assert.Equal(t, "sub_xyz789", subID)
	assert.Equal(t, "active", status)
}
