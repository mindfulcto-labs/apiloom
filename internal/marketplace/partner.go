// Package marketplace provides domain types and business logic for the
// API marketplace: partner registration, onboarding, and product listings.
package marketplace

import (
	"fmt"
	"net/mail"
	"time"

	"github.com/google/uuid"
)

// PartnerStatus represents the lifecycle status of a marketplace partner.
type PartnerStatus string

const (
	PartnerStatusPending   PartnerStatus = "pending"
	PartnerStatusApproved  PartnerStatus = "approved"
	PartnerStatusActive    PartnerStatus = "active"
	PartnerStatusRejected  PartnerStatus = "rejected"
	PartnerStatusSuspended PartnerStatus = "suspended"
)

// ValidPartnerStatuses lists all valid partner statuses.
var ValidPartnerStatuses = []PartnerStatus{
	PartnerStatusPending,
	PartnerStatusApproved,
	PartnerStatusActive,
	PartnerStatusRejected,
	PartnerStatusSuspended,
}

// PartnerTier defines the partner tier affecting revenue share and listing limits.
type PartnerTier string

const (
	PartnerTierFree   PartnerTier = "free"
	PartnerTierSilver PartnerTier = "silver"
	PartnerTierGold   PartnerTier = "gold"
)

// Partner represents a marketplace partner (API provider).
type Partner struct {
	ID           uuid.UUID     `json:"id"`
	OrgID        uuid.UUID     `json:"org_id"`
	CompanyName  string        `json:"company_name"`
	ContactEmail string        `json:"contact_email"`
	Website      string        `json:"website"`
	Description  string        `json:"description,omitempty"`
	Status       PartnerStatus `json:"status"`
	TierID       PartnerTier   `json:"tier_id"`
	CreatedAt    time.Time     `json:"created_at"`
	UpdatedAt    time.Time     `json:"updated_at"`
}

// validPartnerTransitions maps current status to allowed next statuses.
var validPartnerTransitions = map[PartnerStatus][]PartnerStatus{
	PartnerStatusPending:  {PartnerStatusApproved, PartnerStatusRejected},
	PartnerStatusApproved: {PartnerStatusActive, PartnerStatusSuspended},
	PartnerStatusActive:   {PartnerStatusSuspended},
}

// RegisterPartner validates required fields and returns a new Partner in pending status.
func RegisterPartner(orgID uuid.UUID, companyName, contactEmail, website, description string) (*Partner, error) {
	if companyName == "" {
		return nil, fmt.Errorf("registering partner: %w: company_name is required", ErrValidation)
	}
	if contactEmail == "" {
		return nil, fmt.Errorf("registering partner: %w: contact_email is required", ErrValidation)
	}
	if _, err := mail.ParseAddress(contactEmail); err != nil {
		return nil, fmt.Errorf("registering partner: %w: contact_email is invalid", ErrValidation)
	}
	if website == "" {
		return nil, fmt.Errorf("registering partner: %w: website is required", ErrValidation)
	}

	now := time.Now().UTC()
	return &Partner{
		ID:           uuid.New(),
		OrgID:        orgID,
		CompanyName:  companyName,
		ContactEmail: contactEmail,
		Website:      website,
		Description:  description,
		Status:       PartnerStatusPending,
		TierID:       PartnerTierFree,
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

// CanTransitionTo checks if a partner can move from current to target status.
func (p *Partner) CanTransitionTo(target PartnerStatus) bool {
	allowed, ok := validPartnerTransitions[p.Status]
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

// CanPublishListings returns true if the partner is in a status that allows publishing.
func (p *Partner) CanPublishListings() bool {
	return p.Status == PartnerStatusActive
}
