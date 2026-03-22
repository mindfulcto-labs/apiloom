package marketplace

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewListing(t *testing.T) {
	partnerID := uuid.New()

	tests := []struct {
		name        string
		title       string
		description string
		version     string
		category    string
		pricing     PricingModel
		price       int64
		wantErr     bool
		errContains string
	}{
		{
			name:        "valid listing",
			title:       "Weather API",
			description: "Real-time weather data",
			version:     "1.0.0",
			category:    "weather",
			pricing:     PricingFree,
			price:       0,
		},
		{
			name:        "missing title",
			title:       "",
			description: "desc",
			version:     "1.0",
			category:    "cat",
			pricing:     PricingFree,
			wantErr:     true,
			errContains: "title is required",
		},
		{
			name:        "missing description",
			title:       "API",
			description: "",
			version:     "1.0",
			category:    "cat",
			pricing:     PricingFree,
			wantErr:     true,
			errContains: "description is required",
		},
		{
			name:        "missing version",
			title:       "API",
			description: "desc",
			version:     "",
			category:    "cat",
			pricing:     PricingFree,
			wantErr:     true,
			errContains: "version is required",
		},
		{
			name:        "missing category",
			title:       "API",
			description: "desc",
			version:     "1.0",
			category:    "",
			pricing:     PricingFree,
			wantErr:     true,
			errContains: "category is required",
		},
		{
			name:        "invalid pricing model",
			title:       "API",
			description: "desc",
			version:     "1.0",
			category:    "cat",
			pricing:     PricingModel("invalid"),
			wantErr:     true,
			errContains: "invalid pricing model",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l, err := NewListing(partnerID, tc.title, tc.description, tc.version, tc.category, tc.pricing, tc.price)

			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.errContains)
				assert.Nil(t, l)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, l)
			assert.Equal(t, ListingStatusDraft, l.Status)
			assert.Equal(t, partnerID, l.PartnerID)
			assert.Equal(t, tc.title, l.Title)
			assert.NotEqual(t, uuid.Nil, l.ID)
		})
	}
}

func TestListingCanTransitionTo(t *testing.T) {
	tests := []struct {
		name   string
		from   ListingStatus
		to     ListingStatus
		expect bool
	}{
		{"draft to submitted", ListingStatusDraft, ListingStatusSubmitted, true},
		{"draft to approved", ListingStatusDraft, ListingStatusApproved, false},
		{"submitted to approved", ListingStatusSubmitted, ListingStatusApproved, true},
		{"submitted to rejected", ListingStatusSubmitted, ListingStatusRejected, true},
		{"approved to published", ListingStatusApproved, ListingStatusPublished, true},
		{"published to deprecated", ListingStatusPublished, ListingStatusDeprecated, true},
		{"rejected to draft", ListingStatusRejected, ListingStatusDraft, true},
		{"rejected to published", ListingStatusRejected, ListingStatusPublished, false},
		{"published to draft", ListingStatusPublished, ListingStatusDraft, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := &Listing{Status: tc.from}
			assert.Equal(t, tc.expect, l.CanTransitionTo(tc.to))
		})
	}
}

func TestListingIsEditable(t *testing.T) {
	tests := []struct {
		status   ListingStatus
		editable bool
	}{
		{ListingStatusDraft, true},
		{ListingStatusRejected, true},
		{ListingStatusSubmitted, false},
		{ListingStatusApproved, false},
		{ListingStatusPublished, false},
		{ListingStatusDeprecated, false},
	}

	for _, tc := range tests {
		t.Run(string(tc.status), func(t *testing.T) {
			l := &Listing{Status: tc.status}
			assert.Equal(t, tc.editable, l.IsEditable())
		})
	}
}
