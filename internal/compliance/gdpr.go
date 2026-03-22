package compliance

import (
	"context"
	"time"
)

// GDPRProber abstracts system state queries for GDPR compliance controls.
// Implementations probe the live system; tests use mock probers.
type GDPRProber interface {
	ResidencyRoutingConfigured(ctx context.Context) bool
	ErasureEndpointRegistered(ctx context.Context) bool
	AuditLoggingActive(ctx context.Context) bool
}

// NewGDPRControlSet returns the GDPR control set with 3 controls:
// data residency routing, right to erasure endpoint, and audit logging.
func NewGDPRControlSet(prober GDPRProber) ControlSet {
	return ControlSet{
		Controls: []Control{
			newGDPRResidency(prober),
			newGDPRErasure(prober),
			newGDPRAudit(prober),
		},
	}
}

func newGDPRResidency(p GDPRProber) Control {
	return Control{
		ID:          "GDPR-RES",
		Category:    "GDPR",
		Name:        "Data Residency Routing",
		Description: "Routes tagged as GDPR-scoped have data residency routing configured.",
		Evaluate: func(ctx context.Context) (ControlStatus, []Evidence, error) {
			configured := p.ResidencyRoutingConfigured(ctx)
			evidence := []Evidence{
				{
					Timestamp:   time.Now(),
					Source:      "gdpr-prober",
					Description: "Data residency routing configured: " + boolStr(configured),
					Automated:   true,
				},
			}
			if configured {
				return StatusPass, evidence, nil
			}
			return StatusFail, evidence, nil
		},
	}
}

func newGDPRErasure(p GDPRProber) Control {
	return Control{
		ID:          "GDPR-ERA",
		Category:    "GDPR",
		Name:        "Right to Erasure Endpoint",
		Description: "An erasure endpoint is registered and operational for GDPR data subject requests.",
		Evaluate: func(ctx context.Context) (ControlStatus, []Evidence, error) {
			registered := p.ErasureEndpointRegistered(ctx)
			evidence := []Evidence{
				{
					Timestamp:   time.Now(),
					Source:      "gdpr-prober",
					Description: "Erasure endpoint registered: " + boolStr(registered),
					Automated:   true,
				},
			}
			if registered {
				return StatusPass, evidence, nil
			}
			return StatusFail, evidence, nil
		},
	}
}

func newGDPRAudit(p GDPRProber) Control {
	return Control{
		ID:          "GDPR-AUD",
		Category:    "GDPR",
		Name:        "Audit Logging",
		Description: "Audit logging is active for all GDPR-relevant operations.",
		Evaluate: func(ctx context.Context) (ControlStatus, []Evidence, error) {
			active := p.AuditLoggingActive(ctx)
			evidence := []Evidence{
				{
					Timestamp:   time.Now(),
					Source:      "gdpr-prober",
					Description: "Audit logging active: " + boolStr(active),
					Automated:   true,
				},
			}
			if active {
				return StatusPass, evidence, nil
			}
			return StatusFail, evidence, nil
		},
	}
}
