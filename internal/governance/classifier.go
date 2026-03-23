package governance

import (
	"strings"

	"github.com/flexgateway/flexgateway/internal/domain"
)

// ActionClassifier maps (trust level, action type, resource scope) to a RiskLevel.
// It uses a lookup table with conservative fallback for unmatched combinations.
type ActionClassifier struct {
	table map[classificationKey]RiskLevel
}

// NewActionClassifier creates an ActionClassifier with the default classification table.
func NewActionClassifier() *ActionClassifier {
	return &ActionClassifier{table: defaultClassificationTable}
}

// NewActionClassifierWithTable creates an ActionClassifier with a custom table for testing.
func NewActionClassifierWithTable(table map[classificationKey]RiskLevel) *ActionClassifier {
	return &ActionClassifier{table: table}
}

// ClassifyRequest maps (trust, action, scope) to a RiskLevel.
// Untrusted callers always produce RiskCritical regardless of action/scope.
// Admin action type always produces RiskCritical.
// Fallback for unmatched combinations: RiskHigh (conservative, not critical, to allow approval flow).
func (c *ActionClassifier) ClassifyRequest(trust domain.TrustLevel, action ActionType, scope ResourceScope) RiskLevel {
	// Hard rules: untrusted = always critical.
	if trust == domain.TrustUntrusted {
		return RiskCritical
	}

	// Hard rules: admin action = always critical regardless of trust.
	if action == ActionAdmin {
		return RiskCritical
	}

	key := classificationKey{Trust: trust, Action: action, Scope: scope}
	if level, ok := c.table[key]; ok {
		return level
	}

	// Conservative fallback for unmatched combinations.
	return RiskHigh
}

// ClassifyFromHTTP is a convenience method that infers ActionType and ResourceScope
// from HTTP method and path, then calls ClassifyRequest.
//
// Method mapping:
//   - GET, HEAD, OPTIONS → ActionRead
//   - DELETE → ActionDelete
//   - POST, PUT, PATCH → ActionWrite
//
// Path heuristics:
//   - Contains "/admin/" or "/bulk/" → ScopeOrgWide
//   - Otherwise → ScopeSingle
func (c *ActionClassifier) ClassifyFromHTTP(method, path string, trust domain.TrustLevel) RiskLevel {
	var action ActionType
	switch strings.ToUpper(method) {
	case "GET", "HEAD", "OPTIONS":
		action = ActionRead
	case "DELETE":
		action = ActionDelete
	default: // POST, PUT, PATCH
		action = ActionWrite
	}

	var scope ResourceScope
	lowerPath := strings.ToLower(path)
	if strings.Contains(lowerPath, "/admin/") || strings.Contains(lowerPath, "/bulk/") {
		scope = ScopeOrgWide
	} else {
		scope = ScopeSingle
	}

	return c.ClassifyRequest(trust, action, scope)
}
