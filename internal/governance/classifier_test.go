package governance

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/flexgateway/flexgateway/internal/domain"
)

func TestClassifier_TrustUntrustedAlwaysCritical(t *testing.T) {
	t.Parallel()

	c := NewActionClassifier()
	actions := []ActionType{ActionRead, ActionWrite, ActionDelete, ActionFinancial, ActionAdmin, ActionBulk}
	scopes := []ResourceScope{ScopeSingle, ScopeScoped, ScopeCrossSystem, ScopeOrgWide}

	for _, action := range actions {
		for _, scope := range scopes {
			result := c.ClassifyRequest(domain.TrustUntrusted, action, scope)
			assert.Equal(t, RiskCritical, result,
				"TrustUntrusted + %v + %v should be critical", action, scope)
		}
	}
}

func TestClassifier_AdminTrustLevel(t *testing.T) {
	t.Parallel()

	c := NewActionClassifier()

	tests := []struct {
		name   string
		action ActionType
		scope  ResourceScope
		want   RiskLevel
	}{
		{"admin+read+single=low", ActionRead, ScopeSingle, RiskLow},
		{"admin+write+single=medium", ActionWrite, ScopeSingle, RiskMedium},
		{"admin+delete+scoped=high", ActionDelete, ScopeScoped, RiskHigh},
		{"admin+financial+single=high", ActionFinancial, ScopeSingle, RiskHigh},
		{"admin+bulk+single=critical", ActionBulk, ScopeSingle, RiskCritical},
		{"admin+admin+single=critical", ActionAdmin, ScopeSingle, RiskCritical},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := c.ClassifyRequest(domain.TrustAdmin, tt.action, tt.scope)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestClassifier_ElevatedTrustLevel(t *testing.T) {
	t.Parallel()

	c := NewActionClassifier()

	tests := []struct {
		name   string
		action ActionType
		scope  ResourceScope
		want   RiskLevel
	}{
		{"elevated+write+single=medium", ActionWrite, ScopeSingle, RiskMedium},
		{"elevated+delete+single=high", ActionDelete, ScopeSingle, RiskHigh},
		{"elevated+delete+scoped=high", ActionDelete, ScopeScoped, RiskHigh},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := c.ClassifyRequest(domain.TrustElevated, tt.action, tt.scope)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestClassifier_BasicTrustLevel(t *testing.T) {
	t.Parallel()

	c := NewActionClassifier()

	tests := []struct {
		name   string
		action ActionType
		scope  ResourceScope
		want   RiskLevel
	}{
		{"basic+write+single=high", ActionWrite, ScopeSingle, RiskHigh},
		{"basic+write+scoped=high", ActionWrite, ScopeScoped, RiskHigh},
		{"basic+delete+single=critical", ActionDelete, ScopeSingle, RiskCritical},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := c.ClassifyRequest(domain.TrustBasic, tt.action, tt.scope)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestClassifier_AnyAdminActionIsCritical(t *testing.T) {
	t.Parallel()

	c := NewActionClassifier()
	trustLevels := []domain.TrustLevel{domain.TrustAdmin, domain.TrustElevated, domain.TrustBasic}

	for _, trust := range trustLevels {
		for _, scope := range []ResourceScope{ScopeSingle, ScopeScoped, ScopeCrossSystem, ScopeOrgWide} {
			result := c.ClassifyRequest(trust, ActionAdmin, scope)
			assert.Equal(t, RiskCritical, result,
				"admin action with %v trust and %v scope should be critical", trust, scope)
		}
	}
}

func TestClassifier_ClassifyFromHTTP_GET(t *testing.T) {
	t.Parallel()

	c := NewActionClassifier()
	// GET + admin trust + regular path should be low
	result := c.ClassifyFromHTTP("GET", "/api/v1/routes", domain.TrustAdmin)
	assert.Equal(t, RiskLow, result)
}

func TestClassifier_ClassifyFromHTTP_DELETE(t *testing.T) {
	t.Parallel()

	c := NewActionClassifier()
	// DELETE + admin trust = delete+single = high
	result := c.ClassifyFromHTTP("DELETE", "/api/v1/routes/123", domain.TrustAdmin)
	assert.Equal(t, RiskHigh, result)
}

func TestClassifier_ClassifyFromHTTP_AdminPath(t *testing.T) {
	t.Parallel()

	c := NewActionClassifier()
	// POST to /admin/ = write+org-wide for elevated = could be high or critical depending on trust
	result := c.ClassifyFromHTTP("POST", "/admin/users", domain.TrustElevated)
	// /admin/ path → ScopeOrgWide → elevated+write+org-wide
	assert.GreaterOrEqual(t, int(result), int(RiskHigh))
}
