package billing

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCostForecast_HalfwayThroughPeriod(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	periodStart := now.AddDate(0, 0, -15)
	periodEnd := now.AddDate(0, 0, 15)

	f := CostForecast(periodStart, periodEnd, 5000, 10000)

	require.NotNil(t, f)
	// ~14-15 days remaining depending on hour-of-day rounding.
	assert.InDelta(t, 15, f.DaysRemaining, 1)
	// 5000 requests in ~15 days => ~333/day.
	assert.InDelta(t, 333.0, f.DailyRate, 25.0)
	// Estimated total should be roughly 2x current usage.
	assert.InDelta(t, 10000, f.EstimatedTotal, 500)
	assert.Equal(t, int64(10000), f.Limit)
}

func TestCostForecast_WillExceedLimit(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	periodStart := now.AddDate(0, 0, -10)
	periodEnd := now.AddDate(0, 0, 20)

	// 8000 in 10 days = 800/day, ~20 days left => 8000 + ~16000 = ~24000 > 10000
	f := CostForecast(periodStart, periodEnd, 8000, 10000)

	require.NotNil(t, f)
	assert.True(t, f.WillExceedLimit)
	assert.Equal(t, int64(10000), f.Limit)
}

func TestCostForecast_WontExceedLimit(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	periodStart := now.AddDate(0, 0, -25)
	periodEnd := now.AddDate(0, 0, 5)

	// 1000 in 25 days = 40/day, ~5 remaining => 1000 + ~200 = ~1200 < 500000
	f := CostForecast(periodStart, periodEnd, 1000, 500000)

	require.NotNil(t, f)
	assert.False(t, f.WillExceedLimit)
}

func TestCostForecast_ZeroLimit(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	periodStart := now.AddDate(0, 0, -10)
	periodEnd := now.AddDate(0, 0, 20)

	f := CostForecast(periodStart, periodEnd, 5000, 0)

	require.NotNil(t, f)
	// Zero limit means unlimited — should never exceed.
	assert.False(t, f.WillExceedLimit)
}

func TestCostForecast_PeriodAlmostOver(t *testing.T) {
	t.Parallel()

	now := time.Now().UTC()
	periodStart := now.AddDate(0, 0, -29)
	periodEnd := now.AddDate(0, 0, 1)

	f := CostForecast(periodStart, periodEnd, 9000, 10000)

	require.NotNil(t, f)
	// 0 or 1 day remaining depending on hour-of-day.
	assert.InDelta(t, 1, f.DaysRemaining, 1)
	// ~310 requests/day over 29 days.
	assert.InDelta(t, 310.0, f.DailyRate, 15.0)
}
