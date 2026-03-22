package marketplace

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegisterPartner(t *testing.T) {
	tests := []struct {
		name         string
		companyName  string
		contactEmail string
		website      string
		description  string
		wantErr      bool
		errContains  string
	}{
		{
			name:         "valid partner",
			companyName:  "Acme Corp",
			contactEmail: "partner@acme.com",
			website:      "https://acme.com",
			description:  "API provider",
		},
		{
			name:         "missing company name",
			companyName:  "",
			contactEmail: "a@b.com",
			website:      "https://x.com",
			wantErr:      true,
			errContains:  "company_name is required",
		},
		{
			name:         "missing contact email",
			companyName:  "Acme",
			contactEmail: "",
			website:      "https://x.com",
			wantErr:      true,
			errContains:  "contact_email is required",
		},
		{
			name:         "invalid email",
			companyName:  "Acme",
			contactEmail: "not-an-email",
			website:      "https://x.com",
			wantErr:      true,
			errContains:  "contact_email is invalid",
		},
		{
			name:         "missing website",
			companyName:  "Acme",
			contactEmail: "a@b.com",
			website:      "",
			wantErr:      true,
			errContains:  "website is required",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			orgID := uuid.New()
			p, err := RegisterPartner(orgID, tc.companyName, tc.contactEmail, tc.website, tc.description)

			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.errContains)
				assert.Nil(t, p)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, p)
			assert.Equal(t, PartnerStatusPending, p.Status)
			assert.Equal(t, PartnerTierFree, p.TierID)
			assert.Equal(t, orgID, p.OrgID)
			assert.Equal(t, tc.companyName, p.CompanyName)
			assert.Equal(t, tc.contactEmail, p.ContactEmail)
			assert.NotEqual(t, uuid.Nil, p.ID)
			assert.False(t, p.CreatedAt.IsZero())
		})
	}
}

func TestPartnerCanTransitionTo(t *testing.T) {
	tests := []struct {
		name   string
		from   PartnerStatus
		to     PartnerStatus
		expect bool
	}{
		{"pending to approved", PartnerStatusPending, PartnerStatusApproved, true},
		{"pending to rejected", PartnerStatusPending, PartnerStatusRejected, true},
		{"pending to active", PartnerStatusPending, PartnerStatusActive, false},
		{"approved to active", PartnerStatusApproved, PartnerStatusActive, true},
		{"approved to suspended", PartnerStatusApproved, PartnerStatusSuspended, true},
		{"active to suspended", PartnerStatusActive, PartnerStatusSuspended, true},
		{"rejected to approved", PartnerStatusRejected, PartnerStatusApproved, false},
		{"active to pending", PartnerStatusActive, PartnerStatusPending, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := &Partner{Status: tc.from}
			assert.Equal(t, tc.expect, p.CanTransitionTo(tc.to))
		})
	}
}

func TestPartnerCanPublishListings(t *testing.T) {
	tests := []struct {
		status PartnerStatus
		can    bool
	}{
		{PartnerStatusPending, false},
		{PartnerStatusApproved, false},
		{PartnerStatusActive, true},
		{PartnerStatusRejected, false},
		{PartnerStatusSuspended, false},
	}

	for _, tc := range tests {
		t.Run(string(tc.status), func(t *testing.T) {
			p := &Partner{Status: tc.status}
			assert.Equal(t, tc.can, p.CanPublishListings())
		})
	}
}
