package marketplace

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// ListingStatus represents the lifecycle status of a marketplace listing.
type ListingStatus string

const (
	ListingStatusDraft      ListingStatus = "draft"
	ListingStatusSubmitted  ListingStatus = "submitted"
	ListingStatusApproved   ListingStatus = "approved"
	ListingStatusPublished  ListingStatus = "published"
	ListingStatusRejected   ListingStatus = "rejected"
	ListingStatusDeprecated ListingStatus = "deprecated"
)

// PricingModel defines how an API listing is priced.
type PricingModel string

const (
	PricingFree         PricingModel = "free"
	PricingPayPerCall   PricingModel = "pay_per_call"
	PricingSubscription PricingModel = "subscription"
	PricingFreemium     PricingModel = "freemium"
)

// ValidPricingModels lists all valid pricing models.
var ValidPricingModels = []PricingModel{
	PricingFree,
	PricingPayPerCall,
	PricingSubscription,
	PricingFreemium,
}

// ListingEndpoint describes a single API endpoint within a listing.
type ListingEndpoint struct {
	Path        string `json:"path"`
	Method      string `json:"method"`
	Description string `json:"description,omitempty"`
	RateLimit   int    `json:"rate_limit,omitempty"`
}

// Listing represents an API product listing in the marketplace.
type Listing struct {
	ID           uuid.UUID       `json:"id"`
	PartnerID    uuid.UUID       `json:"partner_id"`
	Title        string          `json:"title"`
	Description  string          `json:"description"`
	Version      string          `json:"version"`
	Category     string          `json:"category"`
	PricingModel PricingModel    `json:"pricing_model"`
	Price        int64           `json:"price"`
	Status       ListingStatus   `json:"status"`
	Endpoints    json.RawMessage `json:"endpoints,omitempty"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

// validListingTransitions maps current status to allowed next statuses.
var validListingTransitions = map[ListingStatus][]ListingStatus{
	ListingStatusDraft:     {ListingStatusSubmitted},
	ListingStatusSubmitted: {ListingStatusApproved, ListingStatusRejected},
	ListingStatusApproved:  {ListingStatusPublished},
	ListingStatusPublished: {ListingStatusDeprecated},
	ListingStatusRejected:  {ListingStatusDraft},
}

// NewListing validates and creates a new listing in draft status.
func NewListing(partnerID uuid.UUID, title, description, version, category string, pricing PricingModel, price int64) (*Listing, error) {
	if title == "" {
		return nil, fmt.Errorf("creating listing: %w: title is required", ErrValidation)
	}
	if description == "" {
		return nil, fmt.Errorf("creating listing: %w: description is required", ErrValidation)
	}
	if version == "" {
		return nil, fmt.Errorf("creating listing: %w: version is required", ErrValidation)
	}
	if category == "" {
		return nil, fmt.Errorf("creating listing: %w: category is required", ErrValidation)
	}
	if !isValidPricing(pricing) {
		return nil, fmt.Errorf("creating listing: %w: invalid pricing model %q", ErrValidation, pricing)
	}

	now := time.Now().UTC()
	return &Listing{
		ID:           uuid.New(),
		PartnerID:    partnerID,
		Title:        title,
		Description:  description,
		Version:      version,
		Category:     category,
		PricingModel: pricing,
		Price:        price,
		Status:       ListingStatusDraft,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

// CanTransitionTo checks if a listing can move to the target status.
func (l *Listing) CanTransitionTo(target ListingStatus) bool {
	allowed, ok := validListingTransitions[l.Status]
	if !ok {
		return false
	}
	for _, s := range allowed {
		if s == target {
			return true
		}
	}
	return false
}

// IsEditable returns true if the listing can be modified (draft or rejected).
func (l *Listing) IsEditable() bool {
	return l.Status == ListingStatusDraft || l.Status == ListingStatusRejected
}

func isValidPricing(p PricingModel) bool {
	for _, v := range ValidPricingModels {
		if v == p {
			return true
		}
	}
	return false
}
