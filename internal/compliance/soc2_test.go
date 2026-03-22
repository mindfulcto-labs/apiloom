package compliance_test

import (
	"context"
	"testing"

	"github.com/flexgateway/flexgateway/internal/compliance"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockProber implements SystemProber for testing.
type mockProber struct {
	authEnabled          bool
	jwtConfigured        bool
	rbacActive           bool
	otelConfigured       bool
	anomalyActive        bool
	configVersioning     bool
	auditLogEnabled      bool
}

func (m *mockProber) AuthBlockEnabled(_ context.Context) bool          { return m.authEnabled }
func (m *mockProber) JWTOrAPIKeyConfigured(_ context.Context) bool     { return m.jwtConfigured }
func (m *mockProber) RBACActive(_ context.Context) bool                { return m.rbacActive }
func (m *mockProber) OTelExportersConfigured(_ context.Context) bool   { return m.otelConfigured }
func (m *mockProber) AnomalyDetectionActive(_ context.Context) bool    { return m.anomalyActive }
func (m *mockProber) ConfigVersioningEnabled(_ context.Context) bool   { return m.configVersioning }
func (m *mockProber) AuditLogForConfigChanges(_ context.Context) bool  { return m.auditLogEnabled }

func TestSOC2Controls_AllPass(t *testing.T) {
	prober := &mockProber{
		authEnabled:      true,
		jwtConfigured:    true,
		rbacActive:       true,
		otelConfigured:   true,
		anomalyActive:    true,
		configVersioning: true,
		auditLogEnabled:  true,
	}

	set := compliance.NewSOC2ControlSet(prober)
	assert.Len(t, set.Controls, 7)

	report, err := compliance.EvaluateControls(context.Background(), set)
	require.NoError(t, err)
	assert.Equal(t, 100, report.ReadinessScore)

	for _, r := range report.Results {
		assert.Equal(t, compliance.StatusPass, r.Status, "control %s should pass", r.ControlID)
		assert.NotEmpty(t, r.Evidence, "control %s should have evidence", r.ControlID)
		for _, e := range r.Evidence {
			assert.True(t, e.Automated, "evidence for %s should be automated", r.ControlID)
		}
	}
}

func TestSOC2Controls_AllFail(t *testing.T) {
	prober := &mockProber{} // all false

	set := compliance.NewSOC2ControlSet(prober)
	report, err := compliance.EvaluateControls(context.Background(), set)
	require.NoError(t, err)
	assert.Equal(t, 0, report.ReadinessScore)

	for _, r := range report.Results {
		assert.Equal(t, compliance.StatusFail, r.Status, "control %s should fail", r.ControlID)
	}
}

func TestSOC2Controls_PartialCompliance(t *testing.T) {
	prober := &mockProber{
		authEnabled:   true,
		jwtConfigured: true,
		rbacActive:    true,
		// rest disabled
	}

	set := compliance.NewSOC2ControlSet(prober)
	report, err := compliance.EvaluateControls(context.Background(), set)
	require.NoError(t, err)
	// 3 pass out of 7 = 42%
	assert.Equal(t, 42, report.ReadinessScore)
}

func TestSOC2Controls_Categories(t *testing.T) {
	prober := &mockProber{}
	set := compliance.NewSOC2ControlSet(prober)

	categories := make(map[string]int)
	for _, c := range set.Controls {
		categories[c.Category]++
	}

	assert.Equal(t, 3, categories["CC6"], "CC6 Logical Access should have 3 controls")
	assert.Equal(t, 3, categories["CC7"], "CC7 System Operations should have 3 controls")
	assert.Equal(t, 1, categories["CC8"], "CC8 Change Management should have 1 control")
}

func TestSOC2Controls_ControlIDs(t *testing.T) {
	prober := &mockProber{}
	set := compliance.NewSOC2ControlSet(prober)

	expectedIDs := []string{"CC6.1", "CC6.2", "CC6.3", "CC7.1", "CC7.2", "CC7.3", "CC8.1"}
	ids := make([]string, len(set.Controls))
	for i, c := range set.Controls {
		ids[i] = c.ID
	}
	assert.Equal(t, expectedIDs, ids)
}

func TestSOC2Controls_EvidenceHasTimestamps(t *testing.T) {
	prober := &mockProber{authEnabled: true}
	set := compliance.NewSOC2ControlSet(prober)

	// Evaluate just the first control
	status, evidence, err := set.Controls[0].Evaluate(context.Background())
	require.NoError(t, err)
	assert.Equal(t, compliance.StatusPass, status)
	require.NotEmpty(t, evidence)
	assert.False(t, evidence[0].Timestamp.IsZero())
	assert.NotEmpty(t, evidence[0].Source)
}
