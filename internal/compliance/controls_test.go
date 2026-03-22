package compliance_test

import (
	"context"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/compliance"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestControlStatus_String(t *testing.T) {
	tests := []struct {
		status compliance.ControlStatus
		want   string
	}{
		{compliance.StatusPass, "pass"},
		{compliance.StatusFail, "fail"},
		{compliance.StatusPartial, "partial"},
		{compliance.StatusNotApplicable, "not_applicable"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.status.String())
		})
	}
}

func TestEvidence_HasRequiredFields(t *testing.T) {
	e := compliance.Evidence{
		Timestamp:   time.Now(),
		Source:      "unit-test",
		Description: "Test evidence",
		Automated:   true,
	}

	assert.False(t, e.Timestamp.IsZero())
	assert.NotEmpty(t, e.Source)
	assert.NotEmpty(t, e.Description)
	assert.True(t, e.Automated)
}

func TestEvaluateControls_AllPass(t *testing.T) {
	ctx := context.Background()
	set := compliance.ControlSet{
		Controls: []compliance.Control{
			{
				ID:       "TEST-01",
				Category: "TEST",
				Name:     "Always passes",
				Evaluate: func(ctx context.Context) (compliance.ControlStatus, []compliance.Evidence, error) {
					return compliance.StatusPass, []compliance.Evidence{
						{Timestamp: time.Now(), Source: "test", Description: "passed", Automated: true},
					}, nil
				},
			},
			{
				ID:       "TEST-02",
				Category: "TEST",
				Name:     "Also passes",
				Evaluate: func(ctx context.Context) (compliance.ControlStatus, []compliance.Evidence, error) {
					return compliance.StatusPass, []compliance.Evidence{
						{Timestamp: time.Now(), Source: "test", Description: "passed", Automated: true},
					}, nil
				},
			},
		},
	}

	report, err := compliance.EvaluateControls(ctx, set)
	require.NoError(t, err)
	assert.Equal(t, 100, report.ReadinessScore)
	assert.Len(t, report.Results, 2)
	for _, r := range report.Results {
		assert.Equal(t, compliance.StatusPass, r.Status)
		assert.NotEmpty(t, r.Evidence)
	}
}

func TestEvaluateControls_MixedResults(t *testing.T) {
	ctx := context.Background()
	set := compliance.ControlSet{
		Controls: []compliance.Control{
			{
				ID:       "TEST-01",
				Category: "TEST",
				Name:     "Passes",
				Evaluate: func(ctx context.Context) (compliance.ControlStatus, []compliance.Evidence, error) {
					return compliance.StatusPass, []compliance.Evidence{
						{Timestamp: time.Now(), Source: "test", Description: "ok", Automated: true},
					}, nil
				},
			},
			{
				ID:       "TEST-02",
				Category: "TEST",
				Name:     "Fails",
				Evaluate: func(ctx context.Context) (compliance.ControlStatus, []compliance.Evidence, error) {
					return compliance.StatusFail, []compliance.Evidence{
						{Timestamp: time.Now(), Source: "test", Description: "missing", Automated: true},
					}, nil
				},
			},
			{
				ID:       "TEST-03",
				Category: "TEST",
				Name:     "Not applicable",
				Evaluate: func(ctx context.Context) (compliance.ControlStatus, []compliance.Evidence, error) {
					return compliance.StatusNotApplicable, nil, nil
				},
			},
		},
	}

	report, err := compliance.EvaluateControls(ctx, set)
	require.NoError(t, err)
	// 1 pass out of 2 applicable (not_applicable excluded) = 50%
	assert.Equal(t, 50, report.ReadinessScore)
	assert.Len(t, report.Results, 3)
}

func TestEvaluateControls_EmptySet(t *testing.T) {
	ctx := context.Background()
	set := compliance.ControlSet{}

	report, err := compliance.EvaluateControls(ctx, set)
	require.NoError(t, err)
	assert.Equal(t, 0, report.ReadinessScore)
	assert.Empty(t, report.Results)
}

func TestEvaluateControls_EvaluateError(t *testing.T) {
	ctx := context.Background()
	set := compliance.ControlSet{
		Controls: []compliance.Control{
			{
				ID:       "TEST-01",
				Category: "TEST",
				Name:     "Errors",
				Evaluate: func(ctx context.Context) (compliance.ControlStatus, []compliance.Evidence, error) {
					return compliance.StatusFail, nil, assert.AnError
				},
			},
		},
	}

	report, err := compliance.EvaluateControls(ctx, set)
	require.NoError(t, err)
	// Error controls are treated as failures
	assert.Equal(t, 0, report.ReadinessScore)
	assert.Equal(t, compliance.StatusFail, report.Results[0].Status)
	assert.NotNil(t, report.Results[0].Error)
}
