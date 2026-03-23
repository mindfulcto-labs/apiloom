package anomaly

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildRouteChecks_Count(t *testing.T) {
	t.Parallel()
	checks := BuildRouteChecks("r1", "payments")
	assert.Len(t, checks, 3, "expected exactly 3 checks for a route")
}

func TestBuildRouteChecks_AnomalyTypes(t *testing.T) {
	t.Parallel()
	checks := BuildRouteChecks("r1", "payments")
	require.Len(t, checks, 3)
	assert.Equal(t, KindLatencySpike, checks[0].anomalyType)
	assert.Equal(t, KindErrorRateJump, checks[1].anomalyType)
	assert.Equal(t, KindThroughputDrop, checks[2].anomalyType)
}

func TestBuildRouteChecks_PromQLContainsRouteID(t *testing.T) {
	t.Parallel()
	routeID := "route-abc-123"
	checks := BuildRouteChecks(routeID, "payments")
	for _, chk := range checks {
		assert.Contains(t, chk.instantQL, routeID, "instantQL should contain routeID")
		assert.Contains(t, chk.statsQL, routeID, "statsQL should contain routeID")
	}
}

func TestBuildRouteChecks_NodeType(t *testing.T) {
	t.Parallel()
	checks := BuildRouteChecks("r1", "payments-api")
	for _, chk := range checks {
		assert.Equal(t, "Route", chk.nodeType)
		assert.Equal(t, "r1", chk.nodeID)
		assert.Equal(t, "payments-api", chk.nodeLabel)
	}
}

func TestBuildRouteChecks_PromQLLabelFormat(t *testing.T) {
	t.Parallel()
	// Ensure %q encoding is applied — routeID should appear as a quoted string
	// in PromQL, e.g., route_id="r1" (not route_id=r1).
	checks := BuildRouteChecks("r1", "payments")
	latencyCheck := checks[0]
	assert.True(t,
		strings.Contains(latencyCheck.instantQL, `route_id="r1"`),
		"expected route_id label with quoted value in PromQL, got: %s", latencyCheck.instantQL,
	)
}

func TestBuildConsumerChecks_Count(t *testing.T) {
	t.Parallel()
	checks := BuildConsumerChecks("c1", "acme")
	assert.Len(t, checks, 1, "expected exactly 1 check for a consumer")
}

func TestBuildConsumerChecks_AnomalyType(t *testing.T) {
	t.Parallel()
	checks := BuildConsumerChecks("c1", "acme")
	require.Len(t, checks, 1)
	assert.Equal(t, KindCostSpike, checks[0].anomalyType)
}

func TestBuildConsumerChecks_PromQLContainsConsumerID(t *testing.T) {
	t.Parallel()
	consumerID := "consumer-xyz-456"
	checks := BuildConsumerChecks(consumerID, "acme-corp")
	require.Len(t, checks, 1)
	assert.Contains(t, checks[0].instantQL, consumerID, "instantQL should contain consumerID")
	assert.Contains(t, checks[0].statsQL, consumerID, "statsQL should contain consumerID")
}

func TestBuildConsumerChecks_NodeType(t *testing.T) {
	t.Parallel()
	checks := BuildConsumerChecks("c1", "acme-corp")
	require.Len(t, checks, 1)
	assert.Equal(t, "Consumer", checks[0].nodeType)
	assert.Equal(t, "c1", checks[0].nodeID)
	assert.Equal(t, "acme-corp", checks[0].nodeLabel)
}

func TestBuildConsumerChecks_PromQLLabelFormat(t *testing.T) {
	t.Parallel()
	checks := BuildConsumerChecks("c1", "acme")
	require.Len(t, checks, 1)
	assert.True(t,
		strings.Contains(checks[0].instantQL, `consumer_id="c1"`),
		"expected consumer_id label with quoted value in PromQL, got: %s", checks[0].instantQL,
	)
}
