package compliance_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/compliance"
)

// --- Fake Querier ---

type fakeQuerier struct {
	failedAuth         int64
	routesTotal        int64
	routesWithoutBlock int64
	unprocessedErasure int64
	oidcMFA            bool
	tlsVersion         string
	queryErr           error
}

func (f *fakeQuerier) CountFailedAuthLast24h(_ context.Context) (int64, error) {
	return f.failedAuth, f.queryErr
}

func (f *fakeQuerier) CountRoutesWithoutBlock(_ context.Context, _ string) (int64, error) {
	return f.routesWithoutBlock, f.queryErr
}

func (f *fakeQuerier) CountUnprocessedErasureRequests(_ context.Context, _ time.Duration) (int64, error) {
	return f.unprocessedErasure, f.queryErr
}

func (f *fakeQuerier) GetOIDCConfig(_ context.Context) (compliance.OIDCConfig, error) {
	return compliance.OIDCConfig{MFARequired: f.oidcMFA}, f.queryErr
}

func (f *fakeQuerier) CountRoutesTotal(_ context.Context) (int64, error) {
	return f.routesTotal, f.queryErr
}

func (f *fakeQuerier) GetTLSMinVersion(_ context.Context) (string, error) {
	return f.tlsVersion, f.queryErr
}

// --- Fake Evidence Persister ---

type fakeEvidencePersister struct {
	evidence []compliance.EngineControlResult
	scores   map[compliance.Framework]float64
}

func (f *fakeEvidencePersister) PersistEvidence(_ context.Context, result compliance.EngineControlResult) error {
	f.evidence = append(f.evidence, result)
	return nil
}

func (f *fakeEvidencePersister) UpsertScore(_ context.Context, fw compliance.Framework, score float64) error {
	if f.scores == nil {
		f.scores = make(map[compliance.Framework]float64)
	}
	f.scores[fw] = score
	return nil
}

func (f *fakeEvidencePersister) GetScores(_ context.Context) (map[compliance.Framework]float64, error) {
	if f.scores == nil {
		return map[compliance.Framework]float64{}, nil
	}
	return f.scores, nil
}

// --- Tests ---

func TestComplianceEngine_Evaluate_ReturnsReport(t *testing.T) {
	t.Parallel()
	q := &fakeQuerier{
		failedAuth:  50,
		routesTotal: 10,
		tlsVersion:  "TLS1.3",
	}
	p := &fakeEvidencePersister{}

	engine := compliance.NewComplianceEngine(q, p)
	report, err := engine.Evaluate(context.Background(), compliance.SOC2)
	require.NoError(t, err)

	assert.Equal(t, compliance.SOC2, report.Framework)
	assert.NotEmpty(t, report.Controls)
	assert.GreaterOrEqual(t, report.ReadinessScore, 0.0)
	assert.LessOrEqual(t, report.ReadinessScore, 1.0)
	assert.False(t, report.GeneratedAt.IsZero())
}

func TestComplianceEngine_Evaluate_FailedAuthAboveThreshold_Fails(t *testing.T) {
	t.Parallel()
	q := &fakeQuerier{
		failedAuth:  200, // above threshold of 100
		routesTotal: 10,
		tlsVersion:  "TLS1.2",
	}
	p := &fakeEvidencePersister{}

	engine := compliance.NewComplianceEngine(q, p)
	report, err := engine.Evaluate(context.Background(), compliance.SOC2)
	require.NoError(t, err)

	// Find CC6.1 result
	var cc61 *compliance.EngineControlResult
	for i, c := range report.Controls {
		if c.ControlID == "SOC2-CC6.1" {
			cc61 = &report.Controls[i]
			break
		}
	}
	require.NotNil(t, cc61, "SOC2-CC6.1 control must be present")
	assert.Equal(t, compliance.EngineStatusFailing, cc61.Status)
}

func TestComplianceEngine_Evaluate_PersistsEvidence(t *testing.T) {
	t.Parallel()
	q := &fakeQuerier{routesTotal: 5, tlsVersion: "TLS1.2"}
	p := &fakeEvidencePersister{}

	engine := compliance.NewComplianceEngine(q, p)
	_, err := engine.Evaluate(context.Background(), compliance.GDPR)
	require.NoError(t, err)

	// Evidence should have been persisted for each control
	assert.NotEmpty(t, p.evidence)
	// Score should have been upserted
	assert.Contains(t, p.scores, compliance.GDPR)
}

func TestComplianceEngine_GetReadiness_ReturnsCachedScores(t *testing.T) {
	t.Parallel()
	q := &fakeQuerier{routesTotal: 5, tlsVersion: "TLS1.2"}
	p := &fakeEvidencePersister{
		scores: map[compliance.Framework]float64{
			compliance.SOC2: 0.85,
			compliance.GDPR: 0.70,
		},
	}

	engine := compliance.NewComplianceEngine(q, p)
	scores, err := engine.GetReadiness(context.Background())
	require.NoError(t, err)

	assert.Equal(t, 0.85, scores[compliance.SOC2])
	assert.Equal(t, 0.70, scores[compliance.GDPR])
}

func TestComplianceEngine_AllFrameworks_Registered(t *testing.T) {
	t.Parallel()
	all := compliance.AllFrameworks()
	assert.Len(t, all, 5)

	// Every framework should evaluate without panic.
	// Each subtest gets its own querier+persister to avoid data races.
	for _, fw := range all {
		fw := fw
		t.Run(string(fw), func(t *testing.T) {
			t.Parallel()
			q := &fakeQuerier{routesTotal: 5, tlsVersion: "TLS1.2"}
			p := &fakeEvidencePersister{}
			engine := compliance.NewComplianceEngine(q, p)
			report, err := engine.Evaluate(context.Background(), fw)
			require.NoError(t, err)
			assert.GreaterOrEqual(t, len(report.Controls), 8,
				"framework %s must have at least 8 controls", fw)
		})
	}
}

func TestComplianceEngine_ControlError_StatusIsError(t *testing.T) {
	t.Parallel()
	// Querier returns errors — controls that fail to query should record error status
	q := &fakeQuerier{queryErr: assert.AnError}
	p := &fakeEvidencePersister{}

	engine := compliance.NewComplianceEngine(q, p)
	report, err := engine.Evaluate(context.Background(), compliance.SOC2)
	require.NoError(t, err) // engine itself doesn't error

	// At least some controls should be error status when querier fails
	hasError := false
	for _, c := range report.Controls {
		if c.Status == compliance.EngineStatusError {
			hasError = true
			assert.NotEmpty(t, c.Error)
			break
		}
	}
	assert.True(t, hasError, "expected at least one control with error status when querier fails")
}

func TestComplianceEngine_ReadinessScore_PassingOverTotal(t *testing.T) {
	t.Parallel()
	// All good: low failed auth, MFA required, enough routes
	q := &fakeQuerier{
		failedAuth:         10,
		routesTotal:        20,
		routesWithoutBlock: 0,
		unprocessedErasure: 0,
		oidcMFA:            true,
		tlsVersion:         "TLS1.3",
	}
	p := &fakeEvidencePersister{}

	engine := compliance.NewComplianceEngine(q, p)
	report, err := engine.Evaluate(context.Background(), compliance.SOC2)
	require.NoError(t, err)

	// Count passing controls
	var passing int
	for _, c := range report.Controls {
		if c.Status == compliance.EngineStatusPassing {
			passing++
		}
	}
	total := len(report.Controls)
	expected := float64(passing) / float64(total)
	assert.InDelta(t, expected, report.ReadinessScore, 0.001)
}

func TestRegisteredControls_Count(t *testing.T) {
	t.Parallel()
	controls := compliance.RegisteredControls()
	assert.GreaterOrEqual(t, len(controls), 40,
		"must have at least 40 controls across all frameworks")
}
