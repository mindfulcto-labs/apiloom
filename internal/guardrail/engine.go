package guardrail

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// Engine evaluates route configurations against active guardrails.
type Engine struct {
	store Store
}

// NewEngine creates an Engine backed by the provided Store.
func NewEngine(store Store) *Engine {
	return &Engine{store: store}
}

// Check evaluates a route configuration against all active guardrails for the org
// (including system-level guardrails from the zero UUID org).
// Returns all violations found; an empty slice means the route is compliant.
func (e *Engine) Check(ctx context.Context, route RouteConfig) ([]Violation, error) {
	guardrails, err := e.store.ListEnabled(ctx, route.OrgID)
	if err != nil {
		return nil, fmt.Errorf("loading guardrails for org %s: %w", route.OrgID, err)
	}

	var violations []Violation
	for _, g := range guardrails {
		v := evaluateRule(g, route)
		if v != nil {
			violations = append(violations, *v)
		}
	}
	return violations, nil
}

// evaluateRule checks a single guardrail against a route config.
// Returns a Violation if the rule is breached, nil if compliant.
func evaluateRule(g Guardrail, route RouteConfig) *Violation {
	switch g.RuleType {
	case RuleRequiredBlock:
		if !containsBlock(route.BlockNames, g.RuleValue) {
			return &Violation{
				GuardrailID:   g.ID,
				GuardrailName: g.Name,
				RuleType:      g.RuleType,
				RuleValue:     g.RuleValue,
				Detail:        fmt.Sprintf("required block %q is missing from route %s", g.RuleValue, route.Endpoint),
			}
		}
	case RuleForbiddenBlock:
		if containsBlock(route.BlockNames, g.RuleValue) {
			return &Violation{
				GuardrailID:   g.ID,
				GuardrailName: g.Name,
				RuleType:      g.RuleType,
				RuleValue:     g.RuleValue,
				Detail:        fmt.Sprintf("forbidden block %q is attached to route %s", g.RuleValue, route.Endpoint),
			}
		}
	case RuleRequiredTag:
		if !hasTag(route.Tags, g.RuleValue) {
			return &Violation{
				GuardrailID:   g.ID,
				GuardrailName: g.Name,
				RuleType:      g.RuleType,
				RuleValue:     g.RuleValue,
				Detail:        fmt.Sprintf("required tag %q is missing from route %s", g.RuleValue, route.Endpoint),
			}
		}
	case RuleMaxTimeoutMS:
		maxMS, err := strconv.Atoi(g.RuleValue)
		if err == nil && route.TimeoutMS > maxMS {
			return &Violation{
				GuardrailID:   g.ID,
				GuardrailName: g.Name,
				RuleType:      g.RuleType,
				RuleValue:     g.RuleValue,
				Detail:        fmt.Sprintf("route timeout %dms exceeds maximum allowed %dms", route.TimeoutMS, maxMS),
			}
		}
	}
	return nil
}

// containsBlock returns true if blockName is in the list.
func containsBlock(blocks []string, blockName string) bool {
	for _, b := range blocks {
		if b == blockName {
			return true
		}
	}
	return false
}

// hasTag checks if a "key=value" tag pair exists in the route's tag map.
func hasTag(tags map[string]string, ruleValue string) bool {
	parts := strings.SplitN(ruleValue, "=", 2)
	if len(parts) != 2 {
		return false
	}
	v, ok := tags[parts[0]]
	return ok && v == parts[1]
}
