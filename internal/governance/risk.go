// Package governance provides the progressive autonomy engine for AI agent actions.
// It classifies agent actions by risk level, decides whether to auto-execute
// or queue for human approval, and manages the approval workflow.
package governance

import (
	"github.com/flexgateway/flexgateway/internal/domain"
)

// RiskLevel is an ordered integer type representing the risk of an agent action.
// Low < Medium < High < Critical.
type RiskLevel int

const (
	// RiskLow actions are read-only with no state change and bounded cost.
	RiskLow RiskLevel = 1
	// RiskMedium actions mutate state within a bounded scope.
	RiskMedium RiskLevel = 2
	// RiskHigh actions involve financial impact, data deletion, or cross-system effects.
	RiskHigh RiskLevel = 3
	// RiskCritical actions affect auth systems, bulk operations, or cross-cluster state.
	RiskCritical RiskLevel = 4
)

// String returns the human-readable name of the risk level.
func (r RiskLevel) String() string {
	switch r {
	case RiskLow:
		return "low"
	case RiskMedium:
		return "medium"
	case RiskHigh:
		return "high"
	case RiskCritical:
		return "critical"
	default:
		return "unknown"
	}
}

// ActionType classifies the category of an agent action.
type ActionType string

const (
	// ActionRead is a read-only operation with no state change.
	ActionRead ActionType = "read"
	// ActionWrite creates or updates state.
	ActionWrite ActionType = "write"
	// ActionDelete removes state permanently.
	ActionDelete ActionType = "delete"
	// ActionFinancial involves monetary operations (payments, subscriptions).
	ActionFinancial ActionType = "financial"
	// ActionAdmin modifies authentication, authorization, or system configuration.
	ActionAdmin ActionType = "admin"
	// ActionBulk applies operations across many resources simultaneously.
	ActionBulk ActionType = "bulk"
)

// ResourceScope classifies the blast radius of an agent action.
type ResourceScope string

const (
	// ScopeSingle affects a single resource instance.
	ScopeSingle ResourceScope = "single"
	// ScopeScoped affects a bounded set of resources.
	ScopeScoped ResourceScope = "scoped"
	// ScopeCrossSystem affects resources across multiple systems or services.
	ScopeCrossSystem ResourceScope = "cross-system"
	// ScopeOrgWide affects all resources within an organization.
	ScopeOrgWide ResourceScope = "org-wide"
)

// classificationKey is the lookup key for the classification table.
type classificationKey struct {
	Trust  domain.TrustLevel
	Action ActionType
	Scope  ResourceScope
}

// defaultClassificationTable maps (trust, action, scope) → RiskLevel.
// Entries follow the principle: higher blast radius and lower trust = higher risk.
// Missing entries fall back to conservative classification.
var defaultClassificationTable = map[classificationKey]RiskLevel{
	// Admin trust level.
	{domain.TrustAdmin, ActionRead, ScopeSingle}:       RiskLow,
	{domain.TrustAdmin, ActionRead, ScopeScoped}:       RiskLow,
	{domain.TrustAdmin, ActionRead, ScopeCrossSystem}:  RiskLow,
	{domain.TrustAdmin, ActionRead, ScopeOrgWide}:      RiskLow,
	{domain.TrustAdmin, ActionWrite, ScopeSingle}:      RiskMedium,
	{domain.TrustAdmin, ActionWrite, ScopeScoped}:      RiskMedium,
	{domain.TrustAdmin, ActionWrite, ScopeCrossSystem}: RiskHigh,
	{domain.TrustAdmin, ActionWrite, ScopeOrgWide}:     RiskHigh,
	{domain.TrustAdmin, ActionDelete, ScopeSingle}:     RiskHigh,
	{domain.TrustAdmin, ActionDelete, ScopeScoped}:     RiskHigh,
	{domain.TrustAdmin, ActionDelete, ScopeCrossSystem}: RiskCritical,
	{domain.TrustAdmin, ActionDelete, ScopeOrgWide}:    RiskCritical,
	{domain.TrustAdmin, ActionFinancial, ScopeSingle}:  RiskHigh,
	{domain.TrustAdmin, ActionFinancial, ScopeScoped}:  RiskHigh,
	{domain.TrustAdmin, ActionFinancial, ScopeCrossSystem}: RiskHigh,
	{domain.TrustAdmin, ActionFinancial, ScopeOrgWide}: RiskHigh,
	{domain.TrustAdmin, ActionBulk, ScopeSingle}:       RiskCritical,
	{domain.TrustAdmin, ActionBulk, ScopeScoped}:       RiskCritical,
	{domain.TrustAdmin, ActionBulk, ScopeCrossSystem}:  RiskCritical,
	{domain.TrustAdmin, ActionBulk, ScopeOrgWide}:      RiskCritical,
	{domain.TrustAdmin, ActionAdmin, ScopeSingle}:      RiskCritical,
	{domain.TrustAdmin, ActionAdmin, ScopeScoped}:      RiskCritical,
	{domain.TrustAdmin, ActionAdmin, ScopeCrossSystem}: RiskCritical,
	{domain.TrustAdmin, ActionAdmin, ScopeOrgWide}:     RiskCritical,

	// Elevated trust level.
	{domain.TrustElevated, ActionRead, ScopeSingle}:       RiskLow,
	{domain.TrustElevated, ActionRead, ScopeScoped}:       RiskLow,
	{domain.TrustElevated, ActionRead, ScopeCrossSystem}:  RiskMedium,
	{domain.TrustElevated, ActionRead, ScopeOrgWide}:      RiskMedium,
	{domain.TrustElevated, ActionWrite, ScopeSingle}:      RiskMedium,
	{domain.TrustElevated, ActionWrite, ScopeScoped}:      RiskMedium,
	{domain.TrustElevated, ActionWrite, ScopeCrossSystem}: RiskHigh,
	{domain.TrustElevated, ActionWrite, ScopeOrgWide}:     RiskHigh,
	{domain.TrustElevated, ActionDelete, ScopeSingle}:     RiskHigh,
	{domain.TrustElevated, ActionDelete, ScopeScoped}:     RiskHigh,
	{domain.TrustElevated, ActionDelete, ScopeCrossSystem}: RiskCritical,
	{domain.TrustElevated, ActionDelete, ScopeOrgWide}:    RiskCritical,
	{domain.TrustElevated, ActionFinancial, ScopeSingle}:  RiskHigh,
	{domain.TrustElevated, ActionFinancial, ScopeScoped}:  RiskHigh,
	{domain.TrustElevated, ActionFinancial, ScopeCrossSystem}: RiskCritical,
	{domain.TrustElevated, ActionFinancial, ScopeOrgWide}: RiskCritical,
	{domain.TrustElevated, ActionBulk, ScopeSingle}:       RiskCritical,
	{domain.TrustElevated, ActionBulk, ScopeScoped}:       RiskCritical,
	{domain.TrustElevated, ActionBulk, ScopeCrossSystem}:  RiskCritical,
	{domain.TrustElevated, ActionBulk, ScopeOrgWide}:      RiskCritical,
	{domain.TrustElevated, ActionAdmin, ScopeSingle}:      RiskCritical,
	{domain.TrustElevated, ActionAdmin, ScopeScoped}:      RiskCritical,
	{domain.TrustElevated, ActionAdmin, ScopeCrossSystem}: RiskCritical,
	{domain.TrustElevated, ActionAdmin, ScopeOrgWide}:     RiskCritical,

	// Basic trust level.
	{domain.TrustBasic, ActionRead, ScopeSingle}:       RiskMedium,
	{domain.TrustBasic, ActionRead, ScopeScoped}:       RiskMedium,
	{domain.TrustBasic, ActionRead, ScopeCrossSystem}:  RiskHigh,
	{domain.TrustBasic, ActionRead, ScopeOrgWide}:      RiskHigh,
	{domain.TrustBasic, ActionWrite, ScopeSingle}:      RiskHigh,
	{domain.TrustBasic, ActionWrite, ScopeScoped}:      RiskHigh,
	{domain.TrustBasic, ActionWrite, ScopeCrossSystem}: RiskCritical,
	{domain.TrustBasic, ActionWrite, ScopeOrgWide}:     RiskCritical,
	{domain.TrustBasic, ActionDelete, ScopeSingle}:     RiskCritical,
	{domain.TrustBasic, ActionDelete, ScopeScoped}:     RiskCritical,
	{domain.TrustBasic, ActionDelete, ScopeCrossSystem}: RiskCritical,
	{domain.TrustBasic, ActionDelete, ScopeOrgWide}:    RiskCritical,
	{domain.TrustBasic, ActionFinancial, ScopeSingle}:  RiskCritical,
	{domain.TrustBasic, ActionFinancial, ScopeScoped}:  RiskCritical,
	{domain.TrustBasic, ActionFinancial, ScopeCrossSystem}: RiskCritical,
	{domain.TrustBasic, ActionFinancial, ScopeOrgWide}: RiskCritical,
	{domain.TrustBasic, ActionBulk, ScopeSingle}:       RiskCritical,
	{domain.TrustBasic, ActionBulk, ScopeScoped}:       RiskCritical,
	{domain.TrustBasic, ActionBulk, ScopeCrossSystem}:  RiskCritical,
	{domain.TrustBasic, ActionBulk, ScopeOrgWide}:      RiskCritical,
	{domain.TrustBasic, ActionAdmin, ScopeSingle}:      RiskCritical,
	{domain.TrustBasic, ActionAdmin, ScopeScoped}:      RiskCritical,
	{domain.TrustBasic, ActionAdmin, ScopeCrossSystem}: RiskCritical,
	{domain.TrustBasic, ActionAdmin, ScopeOrgWide}:     RiskCritical,
}
