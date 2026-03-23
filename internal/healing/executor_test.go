package healing_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/healing"
)

func TestDefaultExecutor_CanExecute(t *testing.T) {
	t.Parallel()
	exec := healing.NewDefaultExecutor()

	tests := []struct {
		name   string
		action healing.ActionType
		want   bool
	}{
		{"cert_rotation", healing.ActionCertRotation, true},
		{"cache_clear", healing.ActionCacheClear, true},
		{"config_revert_minor", healing.ActionConfigRevertMinor, true},
		{"scale_replica", healing.ActionScaleReplica, true},
		{"rate_limit_adjust", healing.ActionRateLimitAdjust, false},
		{"canary_rollback", healing.ActionCanaryRollback, false},
		{"api_deprecation", healing.ActionAPIDeprecation, false},
		{"consumer_suspension", healing.ActionConsumerSuspend, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := exec.CanExecute(tt.action)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDefaultExecutor_Execute_LowRisk(t *testing.T) {
	t.Parallel()
	exec := healing.NewDefaultExecutor()

	actions := []healing.ActionType{
		healing.ActionCertRotation,
		healing.ActionCacheClear,
		healing.ActionConfigRevertMinor,
		healing.ActionScaleReplica,
	}

	for _, action := range actions {
		t.Run(string(action), func(t *testing.T) {
			t.Parallel()
			e := &healing.Event{ID: uuid.New(), ActionType: action}
			err := exec.Execute(context.Background(), e)
			require.NoError(t, err)
		})
	}
}

func TestDefaultExecutor_Execute_HighRisk_ReturnsForbidden(t *testing.T) {
	t.Parallel()
	exec := healing.NewDefaultExecutor()

	e := &healing.Event{ID: uuid.New(), ActionType: healing.ActionAPIDeprecation}
	err := exec.Execute(context.Background(), e)
	require.Error(t, err)
	assert.ErrorIs(t, err, domain.ErrForbidden)
}
