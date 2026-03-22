package billing

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	stripe "github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/webhook"
)

// StripeClient wraps Stripe API interactions for checkout sessions, webhook
// event parsing, and billing portal sessions.
type StripeClient struct {
	secretKey     string
	webhookSecret string
	priceLookup   map[string]string // planSlug -> Stripe price ID
}

// NewStripeClient creates a StripeClient with the given credentials and price
// mapping. The priceMap maps plan slugs (e.g. "pro") to Stripe price IDs.
func NewStripeClient(secretKey, webhookSecret string, priceMap map[string]string) *StripeClient {
	return &StripeClient{
		secretKey:     secretKey,
		webhookSecret: webhookSecret,
		priceLookup:   priceMap,
	}
}

// CreateCheckoutSession creates a Stripe Checkout Session for a subscription
// and returns the session URL. The caller redirects the user to this URL.
func (c *StripeClient) CreateCheckoutSession(
	ctx context.Context,
	orgID uuid.UUID,
	planSlug, successURL, cancelURL string,
) (string, error) {
	priceID, ok := c.priceLookup[planSlug]
	if !ok {
		return "", fmt.Errorf("unknown plan slug %q: no Stripe price configured", planSlug)
	}

	sc := stripe.NewClient(c.secretKey)
	session, err := sc.V1CheckoutSessions.Create(ctx, &stripe.CheckoutSessionCreateParams{
		Mode:       stripe.String(string(stripe.CheckoutSessionModeSubscription)),
		SuccessURL: stripe.String(successURL),
		CancelURL:  stripe.String(cancelURL),
		LineItems: []*stripe.CheckoutSessionCreateLineItemParams{
			{
				Price:    stripe.String(priceID),
				Quantity: stripe.Int64(1),
			},
		},
		Metadata: map[string]string{
			"org_id": orgID.String(),
		},
	})
	if err != nil {
		return "", fmt.Errorf("creating checkout session: %w", err)
	}
	return session.URL, nil
}

// ConstructWebhookEvent validates a webhook payload against its signature and
// returns the parsed event.
func (c *StripeClient) ConstructWebhookEvent(payload []byte, sigHeader string) (stripe.Event, error) {
	return webhook.ConstructEventWithOptions(payload, sigHeader, c.webhookSecret, webhook.ConstructEventOptions{
		IgnoreAPIVersionMismatch: true,
	})
}

// CreatePortalSession creates a Stripe Billing Portal session for the given
// customer and returns the portal URL.
func (c *StripeClient) CreatePortalSession(
	ctx context.Context,
	customerID, returnURL string,
) (string, error) {
	sc := stripe.NewClient(c.secretKey)
	session, err := sc.V1BillingPortalSessions.Create(ctx, &stripe.BillingPortalSessionCreateParams{
		Customer:  stripe.String(customerID),
		ReturnURL: stripe.String(returnURL),
	})
	if err != nil {
		return "", fmt.Errorf("creating portal session: %w", err)
	}
	return session.URL, nil
}

// HandleCheckoutCompleted parses a checkout.session.completed event and
// extracts the organization ID, Stripe customer ID, and subscription ID.
func (c *StripeClient) HandleCheckoutCompleted(event stripe.Event) (orgID uuid.UUID, stripeCustomerID, stripeSubID string, err error) {
	var data map[string]interface{}
	if err = json.Unmarshal(event.Data.Raw, &data); err != nil {
		return uuid.Nil, "", "", fmt.Errorf("parsing checkout session: %w", err)
	}

	metadata, _ := data["metadata"].(map[string]interface{})
	orgIDStr, _ := metadata["org_id"].(string)
	if orgIDStr == "" {
		return uuid.Nil, "", "", fmt.Errorf("checkout session missing org_id metadata")
	}
	orgID, err = uuid.Parse(orgIDStr)
	if err != nil {
		return uuid.Nil, "", "", fmt.Errorf("parsing org_id %q: %w", orgIDStr, err)
	}

	stripeCustomerID, _ = data["customer"].(string)
	stripeSubID, _ = data["subscription"].(string)

	return orgID, stripeCustomerID, stripeSubID, nil
}

// HandleSubscriptionUpdated parses a customer.subscription.updated or deleted
// event and extracts the subscription ID and status.
func (c *StripeClient) HandleSubscriptionUpdated(event stripe.Event) (stripeSubID, status string, err error) {
	var data map[string]interface{}
	if err = json.Unmarshal(event.Data.Raw, &data); err != nil {
		return "", "", fmt.Errorf("parsing subscription event: %w", err)
	}

	stripeSubID, _ = data["id"].(string)
	status, _ = data["status"].(string)
	if stripeSubID == "" {
		return "", "", fmt.Errorf("subscription event missing id")
	}

	return stripeSubID, status, nil
}
