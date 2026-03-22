package compliance

import (
	"context"
	"testing"
)

// mockGDPRProber implements GDPRProber for testing.
type mockGDPRProber struct {
	residencyConfigured bool
	erasureRegistered   bool
	auditActive         bool
}

func (m *mockGDPRProber) ResidencyRoutingConfigured(ctx context.Context) bool {
	return m.residencyConfigured
}

func (m *mockGDPRProber) ErasureEndpointRegistered(ctx context.Context) bool {
	return m.erasureRegistered
}

func (m *mockGDPRProber) AuditLoggingActive(ctx context.Context) bool {
	return m.auditActive
}

func TestGDPRChecker_AllPass(t *testing.T) {
	t.Parallel()

	prober := &mockGDPRProber{
		residencyConfigured: true,
		erasureRegistered:   true,
		auditActive:         true,
	}
	set := NewGDPRControlSet(prober)
	report, err := EvaluateControls(context.Background(), set)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if report.ReadinessScore != 100 {
		t.Errorf("expected readiness 100, got %d", report.ReadinessScore)
	}

	for _, r := range report.Results {
		if r.Status != StatusPass {
			t.Errorf("control %s: expected pass, got %s", r.ControlID, r.Status)
		}
	}
}

func TestGDPRChecker_AllFail(t *testing.T) {
	t.Parallel()

	prober := &mockGDPRProber{}
	set := NewGDPRControlSet(prober)
	report, err := EvaluateControls(context.Background(), set)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if report.ReadinessScore != 0 {
		t.Errorf("expected readiness 0, got %d", report.ReadinessScore)
	}

	for _, r := range report.Results {
		if r.Status != StatusFail {
			t.Errorf("control %s: expected fail, got %s", r.ControlID, r.Status)
		}
	}
}

func TestGDPRChecker_PartialCompliance(t *testing.T) {
	t.Parallel()

	prober := &mockGDPRProber{
		residencyConfigured: true,
		erasureRegistered:   false,
		auditActive:         true,
	}
	set := NewGDPRControlSet(prober)
	report, err := EvaluateControls(context.Background(), set)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// 2 of 3 pass = 66%
	if report.ReadinessScore != 66 {
		t.Errorf("expected readiness 66, got %d", report.ReadinessScore)
	}
}

func TestGDPRControlSet_HasExpectedControls(t *testing.T) {
	t.Parallel()

	prober := &mockGDPRProber{}
	set := NewGDPRControlSet(prober)

	if len(set.Controls) != 3 {
		t.Fatalf("expected 3 controls, got %d", len(set.Controls))
	}

	expectedIDs := map[string]bool{
		"GDPR-RES": true,
		"GDPR-ERA": true,
		"GDPR-AUD": true,
	}

	for _, ctrl := range set.Controls {
		if !expectedIDs[ctrl.ID] {
			t.Errorf("unexpected control ID: %s", ctrl.ID)
		}
	}
}
