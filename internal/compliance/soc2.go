package compliance

import (
	"context"
	"time"
)

// SystemProber abstracts system state queries so SOC 2 controls
// can be tested with mock probers instead of requiring live infrastructure.
type SystemProber interface {
	AuthBlockEnabled(ctx context.Context) bool
	JWTOrAPIKeyConfigured(ctx context.Context) bool
	RBACActive(ctx context.Context) bool
	OTelExportersConfigured(ctx context.Context) bool
	AnomalyDetectionActive(ctx context.Context) bool
	ConfigVersioningEnabled(ctx context.Context) bool
	AuditLogForConfigChanges(ctx context.Context) bool
}

// NewSOC2ControlSet returns the SOC 2 Type I control set with 7 controls
// mapped to Trust Service Criteria CC6, CC7, and CC8.
func NewSOC2ControlSet(prober SystemProber) ControlSet {
	return ControlSet{
		Controls: []Control{
			newCC61(prober),
			newCC62(prober),
			newCC63(prober),
			newCC71(prober),
			newCC72(prober),
			newCC73(prober),
			newCC81(prober),
		},
	}
}

func newCC61(p SystemProber) Control {
	return Control{
		ID:          "CC6.1",
		Category:    "CC6",
		Name:        "Logical Access Controls",
		Description: "The entity implements logical access security measures to protect against unauthorized access.",
		Evaluate: func(ctx context.Context) (ControlStatus, []Evidence, error) {
			enabled := p.AuthBlockEnabled(ctx)
			evidence := []Evidence{
				{
					Timestamp:   time.Now(),
					Source:      "system-prober",
					Description: "Auth block enabled on protected routes: " + boolStr(enabled),
					Automated:   true,
				},
			}
			if enabled {
				return StatusPass, evidence, nil
			}
			return StatusFail, evidence, nil
		},
	}
}

func newCC62(p SystemProber) Control {
	return Control{
		ID:          "CC6.2",
		Category:    "CC6",
		Name:        "Authentication Mechanisms",
		Description: "The entity requires authentication before granting access to system resources.",
		Evaluate: func(ctx context.Context) (ControlStatus, []Evidence, error) {
			configured := p.JWTOrAPIKeyConfigured(ctx)
			evidence := []Evidence{
				{
					Timestamp:   time.Now(),
					Source:      "system-prober",
					Description: "JWT or API key authentication configured: " + boolStr(configured),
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

func newCC63(p SystemProber) Control {
	return Control{
		ID:          "CC6.3",
		Category:    "CC6",
		Name:        "Authorization Controls",
		Description: "The entity restricts logical access based on roles and scope definitions.",
		Evaluate: func(ctx context.Context) (ControlStatus, []Evidence, error) {
			active := p.RBACActive(ctx)
			evidence := []Evidence{
				{
					Timestamp:   time.Now(),
					Source:      "system-prober",
					Description: "RBAC/scope restrictions active: " + boolStr(active),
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

func newCC71(p SystemProber) Control {
	return Control{
		ID:          "CC7.1",
		Category:    "CC7",
		Name:        "Infrastructure Monitoring",
		Description: "The entity uses monitoring tools to detect anomalies in infrastructure components.",
		Evaluate: func(ctx context.Context) (ControlStatus, []Evidence, error) {
			configured := p.OTelExportersConfigured(ctx)
			evidence := []Evidence{
				{
					Timestamp:   time.Now(),
					Source:      "system-prober",
					Description: "OpenTelemetry exporters configured: " + boolStr(configured),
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

func newCC72(p SystemProber) Control {
	return Control{
		ID:          "CC7.2",
		Category:    "CC7",
		Name:        "Incident Detection",
		Description: "The entity monitors system components for anomalies indicative of security incidents.",
		Evaluate: func(ctx context.Context) (ControlStatus, []Evidence, error) {
			active := p.AnomalyDetectionActive(ctx)
			evidence := []Evidence{
				{
					Timestamp:   time.Now(),
					Source:      "system-prober",
					Description: "Anomaly detection active: " + boolStr(active),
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

func newCC73(p SystemProber) Control {
	return Control{
		ID:          "CC7.3",
		Category:    "CC7",
		Name:        "Change Management Monitoring",
		Description: "The entity monitors configuration changes and maintains version history.",
		Evaluate: func(ctx context.Context) (ControlStatus, []Evidence, error) {
			enabled := p.ConfigVersioningEnabled(ctx)
			evidence := []Evidence{
				{
					Timestamp:   time.Now(),
					Source:      "system-prober",
					Description: "Config versioning enabled: " + boolStr(enabled),
					Automated:   true,
				},
			}
			if enabled {
				return StatusPass, evidence, nil
			}
			return StatusFail, evidence, nil
		},
	}
}

func newCC81(p SystemProber) Control {
	return Control{
		ID:          "CC8.1",
		Category:    "CC8",
		Name:        "Change Authorization",
		Description: "The entity authorizes, designs, develops, and implements changes to infrastructure and software.",
		Evaluate: func(ctx context.Context) (ControlStatus, []Evidence, error) {
			enabled := p.AuditLogForConfigChanges(ctx)
			evidence := []Evidence{
				{
					Timestamp:   time.Now(),
					Source:      "system-prober",
					Description: "Audit log for config changes enabled: " + boolStr(enabled),
					Automated:   true,
				},
			}
			if enabled {
				return StatusPass, evidence, nil
			}
			return StatusFail, evidence, nil
		},
	}
}

func boolStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
