package remediation

// Registry holds the catalog of automatable remediation actions.
// It is read-only in Phase 9; Phase 10 adds the execution engine.
type Registry struct {
	actions []Action
	byID    map[string]Action
}

// NewRegistry creates a Registry pre-populated with the 5 built-in actions.
func NewRegistry() *Registry {
	actions := builtinActions()
	byID := make(map[string]Action, len(actions))
	for _, a := range actions {
		byID[a.ID] = a
	}
	return &Registry{actions: actions, byID: byID}
}

// List returns all actions matching the given filter.
// An empty filter returns all actions.
func (r *Registry) List(filter ActionFilter) []Action {
	var out []Action
	for _, a := range r.actions {
		if filter.RiskLevel != "" && string(a.RiskLevel) != filter.RiskLevel {
			continue
		}
		if filter.TargetType != "" && !containsString(a.TargetTypes, filter.TargetType) {
			continue
		}
		out = append(out, a)
	}
	if out == nil {
		return []Action{}
	}
	return out
}

// Get returns an action by its slug ID. Returns (nil, false) if not found.
func (r *Registry) Get(id string) (*Action, bool) {
	a, ok := r.byID[id]
	if !ok {
		return nil, false
	}
	return &a, true
}

// containsString reports whether slice contains target.
func containsString(slice []string, target string) bool {
	for _, s := range slice {
		if s == target {
			return true
		}
	}
	return false
}

// requiresApproval returns true if the risk level mandates human approval.
func requiresApproval(level RiskLevel) bool {
	return level == RiskHigh || level == RiskCritical
}

// builtinActions returns the 5 platform-defined remediation actions.
func builtinActions() []Action {
	return []Action{
		{
			ID:          "config_revert",
			Name:        "Revert Config Version",
			Description: "Revert the gateway configuration to a previous version, restoring the prior state.",
			RiskLevel:   RiskLow,
			TargetTypes: []string{"Gateway"},
			Reversible:  true,
			Params: []ActionParam{
				{Name: "target_version", Type: "int", Required: true, Description: "The config version number to revert to."},
			},
			RequiresApproval: requiresApproval(RiskLow),
		},
		{
			ID:          "cache_clear",
			Name:        "Clear Cache",
			Description: "Clear the JWKS or route-level cache to force a fresh fetch on the next request.",
			RiskLevel:   RiskLow,
			TargetTypes: []string{"Route", "Block"},
			Reversible:  false,
			Params: []ActionParam{
				{Name: "cache_type", Type: "string", Required: true, Description: "Cache type to clear: 'jwks' or 'route'."},
			},
			RequiresApproval: requiresApproval(RiskLow),
		},
		{
			ID:          "rate_limit_adjust",
			Name:        "Adjust Rate Limit",
			Description: "Temporarily raise or lower a route's request rate limit for a specified duration.",
			RiskLevel:   RiskMedium,
			TargetTypes: []string{"Route"},
			Reversible:  true,
			Params: []ActionParam{
				{Name: "route_id", Type: "uuid", Required: true, Description: "ID of the route to adjust."},
				{Name: "new_limit", Type: "int", Required: true, Description: "New rate limit (requests per minute)."},
				{Name: "duration_minutes", Type: "int", Required: true, Description: "How long to apply the new limit before reverting."},
			},
			RequiresApproval: requiresApproval(RiskMedium),
		},
		{
			ID:          "consumer_suspend",
			Name:        "Suspend Consumer",
			Description: "Temporarily suspend a consumer's API access. All requests from this consumer return 403.",
			RiskLevel:   RiskHigh,
			TargetTypes: []string{"Consumer"},
			Reversible:  true,
			Params: []ActionParam{
				{Name: "consumer_id", Type: "uuid", Required: true, Description: "ID of the consumer to suspend."},
				{Name: "reason", Type: "string", Required: false, Description: "Human-readable reason for suspension."},
			},
			RequiresApproval: requiresApproval(RiskHigh),
		},
		{
			ID:          "cert_rotation",
			Name:        "Rotate TLS Certificate",
			Description: "Trigger rotation of a TLS certificate for the gateway or a specific route.",
			RiskLevel:   RiskLow,
			TargetTypes: []string{"Gateway", "Route"},
			Reversible:  false,
			Params: []ActionParam{
				{Name: "cert_id", Type: "uuid", Required: true, Description: "ID of the certificate to rotate."},
			},
			RequiresApproval: requiresApproval(RiskLow),
		},
	}
}
