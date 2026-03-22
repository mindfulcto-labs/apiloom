package marketplace

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Store tests require a real Postgres connection (integration tests).
// Unit tests here verify the domain-level logic that Store methods delegate to.

func TestPartnerFilterDefaults(t *testing.T) {
	f := PartnerFilter{}
	assert.Nil(t, f.Status)
	assert.Nil(t, f.OrgID)
	assert.Equal(t, 0, f.Limit) // Store uses 20 as default when 0
}

func TestListingFilterDefaults(t *testing.T) {
	f := ListingFilter{}
	assert.Equal(t, "", f.Query)
	assert.Equal(t, "", f.Category)
	assert.Nil(t, f.PartnerID)
	assert.Nil(t, f.PricingModel)
}
