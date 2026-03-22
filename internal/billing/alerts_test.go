package billing

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/domain"
)

func TestCheckWithValues_At85Pct(t *testing.T) {
	t.Parallel()

	// 85% of 10000 = 8500 — should trigger 80% threshold only.
	triggered := CheckWithValues(8500, 10000)

	require.Len(t, triggered, 1)
	assert.Equal(t, 80, triggered[0])
}

func TestCheckWithValues_At95Pct(t *testing.T) {
	t.Parallel()

	// 95% of 10000 = 9500 — should trigger 80% and 90%.
	triggered := CheckWithValues(9500, 10000)

	require.Len(t, triggered, 2)
	assert.Equal(t, 80, triggered[0])
	assert.Equal(t, 90, triggered[1])
}

func TestCheckWithValues_At100Pct(t *testing.T) {
	t.Parallel()

	// 100% should trigger all three thresholds.
	triggered := CheckWithValues(10000, 10000)

	require.Len(t, triggered, 3)
	assert.Equal(t, 80, triggered[0])
	assert.Equal(t, 90, triggered[1])
	assert.Equal(t, 100, triggered[2])
}

func TestCheckWithValues_Below80Pct(t *testing.T) {
	t.Parallel()

	// 50% — no thresholds.
	triggered := CheckWithValues(5000, 10000)
	assert.Empty(t, triggered)
}

func TestCheckWithValues_ZeroLimit(t *testing.T) {
	t.Parallel()

	// Zero limit (unlimited) — no alerts.
	triggered := CheckWithValues(5000, 0)
	assert.Empty(t, triggered)
}

func TestFilterNewAlerts_DuplicateSuppression(t *testing.T) {
	t.Parallel()

	// Already have 80% alert — only 90% should be new.
	existing := []domain.BudgetAlert{
		{ID: uuid.New(), Threshold: 80},
	}
	triggered := []int{80, 90}

	newThresholds := FilterNewAlerts(triggered, existing)

	require.Len(t, newThresholds, 1)
	assert.Equal(t, 90, newThresholds[0])
}

func TestFilterNewAlerts_AllExist(t *testing.T) {
	t.Parallel()

	existing := []domain.BudgetAlert{
		{ID: uuid.New(), Threshold: 80},
		{ID: uuid.New(), Threshold: 90},
	}
	triggered := []int{80, 90}

	newThresholds := FilterNewAlerts(triggered, existing)
	assert.Empty(t, newThresholds)
}

func TestFilterNewAlerts_NoneExist(t *testing.T) {
	t.Parallel()

	var existing []domain.BudgetAlert
	triggered := []int{80, 90, 100}

	newThresholds := FilterNewAlerts(triggered, existing)

	require.Len(t, newThresholds, 3)
	assert.Equal(t, []int{80, 90, 100}, newThresholds)
}

func TestAlertExistsInList(t *testing.T) {
	t.Parallel()

	alerts := []domain.BudgetAlert{
		{ID: uuid.New(), Threshold: 80},
		{ID: uuid.New(), Threshold: 90},
	}

	assert.True(t, AlertExistsInList(alerts, 80))
	assert.True(t, AlertExistsInList(alerts, 90))
	assert.False(t, AlertExistsInList(alerts, 100))
}

func TestToAlertResponses(t *testing.T) {
	t.Parallel()

	alerts := []domain.BudgetAlert{
		{ID: uuid.New(), Threshold: 80},
		{ID: uuid.New(), Threshold: 90},
	}

	resp := ToAlertResponses(alerts)

	require.Len(t, resp, 2)
	assert.Equal(t, 80, resp[0].Threshold)
	assert.Equal(t, 90, resp[1].Threshold)
}
