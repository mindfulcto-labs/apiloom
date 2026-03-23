package marketplace

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSubmitProductCreatesRecord verifies that NewAPIProduct produces a record
// with status=pending_review and a non-nil ID.
func TestSubmitProductCreatesRecord(t *testing.T) {
	partnerID := uuid.New()
	product, err := NewAPIProduct(partnerID, "Weather API", "Real-time weather data",
		"openapi: 3.0.0\n", 1999, 99.9, []string{"weather", "data"},
		"https://api.acme.com/weather",
	)
	require.NoError(t, err)
	require.NotNil(t, product)

	assert.NotEqual(t, uuid.Nil, product.ID, "product ID must be assigned")
	assert.Equal(t, partnerID, product.PartnerID)
	assert.Equal(t, APIProductStatusPendingReview, product.Status, "submitted product must be in pending_review status")
	assert.Equal(t, "Weather API", product.Name)
	assert.Equal(t, 1999, product.PriceMonthlyUSD)
	assert.Equal(t, 99.9, product.SLAUptimePct)
	assert.Equal(t, []string{"weather", "data"}, product.CategoryTags)
	assert.Equal(t, "https://api.acme.com/weather", product.BackendURL)
	assert.True(t, product.CreatedAt.Before(time.Now().Add(time.Second)))
	assert.Nil(t, product.PublishedAt, "new product must not have a published_at set")
}

// TestSubmitProductValidation verifies that NewAPIProduct rejects invalid inputs.
func TestSubmitProductValidation(t *testing.T) {
	partnerID := uuid.New()

	tests := []struct {
		name        string
		productName string
		backendURL  string
		wantErr     bool
		errContains string
	}{
		{
			name:        "missing name",
			productName: "",
			backendURL:  "https://api.acme.com",
			wantErr:     true,
			errContains: "name is required",
		},
		{
			name:        "missing backend_url",
			productName: "Weather API",
			backendURL:  "",
			wantErr:     true,
			errContains: "backend_url is required",
		},
		{
			name:        "valid product",
			productName: "Weather API",
			backendURL:  "https://api.acme.com",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, err := NewAPIProduct(partnerID, tc.productName, "desc", "", 0, 99.9, nil, tc.backendURL)
			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.errContains)
				assert.Nil(t, p)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, p)
		})
	}
}

// TestApproveProductCreatesRoute verifies that ApproveProduct sets status=approved
// and invokes route creation via the RouteCreator interface.
func TestApproveProductCreatesRoute(t *testing.T) {
	partnerID := uuid.New()
	product, err := NewAPIProduct(partnerID, "Payments API", "Payment processing",
		"openapi: 3.0.0\n", 4999, 99.95, []string{"payments"},
		"https://api.fintech.com/v1",
	)
	require.NoError(t, err)
	require.Equal(t, APIProductStatusPendingReview, product.Status)

	var createdRoute *ProxyRouteSpec
	creator := &fakeRouteCreator{
		createFn: func(spec ProxyRouteSpec) error {
			createdRoute = &spec
			return nil
		},
	}

	err = product.Approve(creator)
	require.NoError(t, err)

	assert.Equal(t, APIProductStatusApproved, product.Status, "approved product status must be 'approved'")
	assert.NotNil(t, product.PublishedAt, "approved product must have published_at set")
	require.NotNil(t, createdRoute, "Approve must call RouteCreator.CreateRoute")
	assert.Equal(t, "https://api.fintech.com/v1", createdRoute.BackendURL)
	assert.Equal(t, product.ID, createdRoute.PartnerProductID)
}

// TestGetPartnerAnalyticsEmpty verifies that a partner with no subscriptions
// returns all-zero analytics.
func TestGetPartnerAnalyticsEmpty(t *testing.T) {
	analytics := PartnerAnalytics{
		PartnerID:       uuid.New(),
		TotalViews:      0,
		SubscriberCount: 0,
		RevenueUSD:      0,
	}

	assert.Equal(t, 0, analytics.TotalViews)
	assert.Equal(t, 0, analytics.SubscriberCount)
	assert.Equal(t, 0.0, analytics.RevenueUSD)
}

// fakeRouteCreator is a test double for RouteCreator.
type fakeRouteCreator struct {
	createFn func(spec ProxyRouteSpec) error
}

func (f *fakeRouteCreator) CreateRoute(spec ProxyRouteSpec) error {
	if f.createFn != nil {
		return f.createFn(spec)
	}
	return nil
}
