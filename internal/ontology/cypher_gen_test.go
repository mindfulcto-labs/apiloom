package ontology_test

import (
	"context"
	"strings"
	"testing"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDeterministicCypherGenerator_ConsumersDependOn(t *testing.T) {
	t.Parallel()
	g := ontology.NewDeterministicCypherGenerator()
	orgID := uuid.New()
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		RawQuestion: "which consumers depend on user-service",
		Entities:    []string{"user-service"},
	}
	cypher, matched, err := g.Generate(context.Background(), intent, orgID)
	require.NoError(t, err)
	assert.True(t, matched, "should match consumers_depend_on pattern")
	assert.Contains(t, cypher, "Consumer")
	assert.Contains(t, cypher, "user-service")
	assert.Contains(t, cypher, orgID.String())
	assert.Contains(t, cypher, "MATCH")
	assert.Contains(t, cypher, "RETURN")
}

func TestDeterministicCypherGenerator_WhatServicesDoesConsume(t *testing.T) {
	t.Parallel()
	g := ontology.NewDeterministicCypherGenerator()
	orgID := uuid.New()
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		RawQuestion: "what APIs does acme-corp use",
		Entities:    []string{"acme-corp"},
	}
	cypher, matched, err := g.Generate(context.Background(), intent, orgID)
	require.NoError(t, err)
	assert.True(t, matched, "should match what services consumer uses")
	assert.Contains(t, cypher, "acme-corp")
	assert.Contains(t, cypher, orgID.String())
}

func TestDeterministicCypherGenerator_HowManyNodes(t *testing.T) {
	t.Parallel()
	g := ontology.NewDeterministicCypherGenerator()
	orgID := uuid.New()

	tests := []struct {
		question  string
		wantLabel string
	}{
		{"how many routes are there", "Route"},
		{"how many consumers exist", "Consumer"},
		{"how many services do we have", "Service"},
		{"how many agents are there", "Agent"},
		{"how many teams are there", "Team"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.question, func(t *testing.T) {
			t.Parallel()
			intent := domain.QueryIntent{
				Type:        domain.QueryTypeGraph,
				RawQuestion: tt.question,
			}
			cypher, matched, err := g.Generate(context.Background(), intent, orgID)
			require.NoError(t, err)
			assert.True(t, matched, "should match count pattern for: %s", tt.question)
			assert.Contains(t, cypher, "COUNT")
			assert.Contains(t, cypher, orgID.String())
		})
	}
}

func TestDeterministicCypherGenerator_WhatDependsOn(t *testing.T) {
	t.Parallel()
	g := ontology.NewDeterministicCypherGenerator()
	orgID := uuid.New()
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		RawQuestion: "what depends on payment-api",
		Entities:    []string{"payment-api"},
	}
	cypher, matched, err := g.Generate(context.Background(), intent, orgID)
	require.NoError(t, err)
	assert.True(t, matched)
	assert.Contains(t, cypher, "payment-api")
	assert.Contains(t, cypher, orgID.String())
}

func TestDeterministicCypherGenerator_DependenciesOf(t *testing.T) {
	t.Parallel()
	g := ontology.NewDeterministicCypherGenerator()
	orgID := uuid.New()
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		RawQuestion: "show me the dependency graph for payment-api",
		Entities:    []string{"payment-api"},
	}
	cypher, matched, err := g.Generate(context.Background(), intent, orgID)
	require.NoError(t, err)
	assert.True(t, matched)
	assert.Contains(t, cypher, "payment-api")
	assert.Contains(t, cypher, orgID.String())
}

func TestDeterministicCypherGenerator_WhoOwns(t *testing.T) {
	t.Parallel()
	g := ontology.NewDeterministicCypherGenerator()
	orgID := uuid.New()
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		RawQuestion: "who owns checkout service",
		Entities:    []string{"checkout"},
	}
	cypher, matched, err := g.Generate(context.Background(), intent, orgID)
	require.NoError(t, err)
	assert.True(t, matched)
	assert.Contains(t, cypher, "Team")
	assert.Contains(t, cypher, orgID.String())
}

func TestDeterministicCypherGenerator_WhatBlocksApplyTo(t *testing.T) {
	t.Parallel()
	g := ontology.NewDeterministicCypherGenerator()
	orgID := uuid.New()
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		RawQuestion: "what blocks apply to payment-route",
		Entities:    []string{"payment-route"},
	}
	cypher, matched, err := g.Generate(context.Background(), intent, orgID)
	require.NoError(t, err)
	assert.True(t, matched)
	assert.Contains(t, cypher, orgID.String())
}

func TestDeterministicCypherGenerator_WhatRoutesTo(t *testing.T) {
	t.Parallel()
	g := ontology.NewDeterministicCypherGenerator()
	orgID := uuid.New()
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		RawQuestion: "what routes does payment-route route to",
		Entities:    []string{"payment-route"},
	}
	cypher, matched, err := g.Generate(context.Background(), intent, orgID)
	require.NoError(t, err)
	assert.True(t, matched)
	assert.Contains(t, cypher, "routes_to")
	assert.Contains(t, cypher, orgID.String())
}

func TestDeterministicCypherGenerator_ListAll(t *testing.T) {
	t.Parallel()
	g := ontology.NewDeterministicCypherGenerator()
	orgID := uuid.New()

	tests := []struct {
		question  string
		wantLabel string
	}{
		{"list all routes", "Route"},
		{"list all consumers", "Consumer"},
		{"list all services", "Service"},
		{"list all agents", "Agent"},
		{"list all teams", "Team"},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.question, func(t *testing.T) {
			t.Parallel()
			intent := domain.QueryIntent{
				Type:        domain.QueryTypeGraph,
				RawQuestion: tt.question,
			}
			cypher, matched, err := g.Generate(context.Background(), intent, orgID)
			require.NoError(t, err)
			assert.True(t, matched, "should match list all for: %s", tt.question)
			assert.Contains(t, cypher, "ORDER BY")
			assert.Contains(t, cypher, orgID.String())
		})
	}
}

func TestDeterministicCypherGenerator_WhatPoliciesApplyTo(t *testing.T) {
	t.Parallel()
	g := ontology.NewDeterministicCypherGenerator()
	orgID := uuid.New()
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		RawQuestion: "what policies apply to checkout-api",
		Entities:    []string{"checkout-api"},
	}
	cypher, matched, err := g.Generate(context.Background(), intent, orgID)
	require.NoError(t, err)
	assert.True(t, matched)
	assert.Contains(t, cypher, "Policy")
	assert.Contains(t, cypher, orgID.String())
}

func TestDeterministicCypherGenerator_WhatAgentsConsume(t *testing.T) {
	t.Parallel()
	g := ontology.NewDeterministicCypherGenerator()
	orgID := uuid.New()
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		RawQuestion: "what agents consume payment-tool",
		Entities:    []string{"payment-tool"},
	}
	cypher, matched, err := g.Generate(context.Background(), intent, orgID)
	require.NoError(t, err)
	assert.True(t, matched)
	assert.Contains(t, cypher, "Agent")
	assert.Contains(t, cypher, orgID.String())
}

func TestDeterministicCypherGenerator_PathBetween(t *testing.T) {
	t.Parallel()
	g := ontology.NewDeterministicCypherGenerator()
	orgID := uuid.New()
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		RawQuestion: "what is the path between service-a and service-b",
		Entities:    []string{"service-a", "service-b"},
	}
	cypher, matched, err := g.Generate(context.Background(), intent, orgID)
	require.NoError(t, err)
	assert.True(t, matched)
	assert.Contains(t, cypher, "service-a")
	assert.Contains(t, cypher, "service-b")
	assert.Contains(t, cypher, orgID.String())
}

func TestDeterministicCypherGenerator_ShowAllAgents(t *testing.T) {
	t.Parallel()
	g := ontology.NewDeterministicCypherGenerator()
	orgID := uuid.New()
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		RawQuestion: "show me all agents",
	}
	cypher, matched, err := g.Generate(context.Background(), intent, orgID)
	require.NoError(t, err)
	assert.True(t, matched)
	assert.Contains(t, cypher, "Agent")
	assert.Contains(t, cypher, orgID.String())
}

func TestDeterministicCypherGenerator_RoutesInOrg(t *testing.T) {
	t.Parallel()
	g := ontology.NewDeterministicCypherGenerator()
	orgID := uuid.New()
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		RawQuestion: "what routes are in the organization",
	}
	cypher, matched, err := g.Generate(context.Background(), intent, orgID)
	require.NoError(t, err)
	assert.True(t, matched)
	assert.Contains(t, cypher, "Route")
	assert.Contains(t, cypher, orgID.String())
}

func TestDeterministicCypherGenerator_BudgetUtilization(t *testing.T) {
	t.Parallel()
	g := ontology.NewDeterministicCypherGenerator()
	orgID := uuid.New()
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		RawQuestion: "which consumers are near their budget",
	}
	cypher, matched, err := g.Generate(context.Background(), intent, orgID)
	require.NoError(t, err)
	assert.True(t, matched)
	assert.Contains(t, cypher, orgID.String())
}

func TestDeterministicCypherGenerator_NoMatch(t *testing.T) {
	t.Parallel()
	g := ontology.NewDeterministicCypherGenerator()
	orgID := uuid.New()
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		RawQuestion: "purple monkey dishwasher",
		NeedsRAG:    true,
	}
	cypher, matched, err := g.Generate(context.Background(), intent, orgID)
	require.NoError(t, err)
	assert.False(t, matched, "unrecognized patterns should return matched=false")
	assert.Empty(t, cypher)
}

func TestDeterministicCypherGenerator_AllQueriesPassReadOnly(t *testing.T) {
	t.Parallel()
	g := ontology.NewDeterministicCypherGenerator()
	orgID := uuid.New()

	testCases := []domain.QueryIntent{
		{Type: domain.QueryTypeGraph, RawQuestion: "which consumers depend on user-service", Entities: []string{"user-service"}},
		{Type: domain.QueryTypeGraph, RawQuestion: "how many routes are there"},
		{Type: domain.QueryTypeGraph, RawQuestion: "list all routes"},
		{Type: domain.QueryTypeGraph, RawQuestion: "who owns checkout", Entities: []string{"checkout"}},
	}

	for _, intent := range testCases {
		cypher, matched, err := g.Generate(context.Background(), intent, orgID)
		if matched {
			require.NoError(t, err)
			// Verify it doesn't contain write operations
			assert.NotContains(t, strings.ToUpper(cypher), " CREATE ")
			assert.NotContains(t, strings.ToUpper(cypher), " DELETE ")
			assert.NotContains(t, strings.ToUpper(cypher), " MERGE ")
			assert.NotContains(t, strings.ToUpper(cypher), " SET ")
		}
	}
}

func TestDeterministicCypherGenerator_CypherInjection(t *testing.T) {
	t.Parallel()
	g := ontology.NewDeterministicCypherGenerator()
	orgID := uuid.New()

	// Entity name containing a single quote — should be sanitized
	intent := domain.QueryIntent{
		Type:        domain.QueryTypeGraph,
		RawQuestion: "which consumers depend on user'-service",
		Entities:    []string{"user'-service"},
	}
	cypher, matched, err := g.Generate(context.Background(), intent, orgID)
	require.NoError(t, err)
	if matched {
		// Single quotes in entity names must be stripped
		assert.NotContains(t, cypher, "user'-service", "single quote should be stripped from entity name")
	}
}

func TestDeterministicCypherGenerator_AllQueriesContainOrgID(t *testing.T) {
	t.Parallel()
	g := ontology.NewDeterministicCypherGenerator()
	orgID := uuid.New()

	// All generated queries must contain the orgID for tenant isolation
	intents := []domain.QueryIntent{
		{Type: domain.QueryTypeGraph, RawQuestion: "which consumers depend on x", Entities: []string{"x"}},
		{Type: domain.QueryTypeGraph, RawQuestion: "how many routes are there"},
		{Type: domain.QueryTypeGraph, RawQuestion: "list all routes"},
		{Type: domain.QueryTypeGraph, RawQuestion: "who owns checkout", Entities: []string{"checkout"}},
		{Type: domain.QueryTypeGraph, RawQuestion: "show me all agents"},
		{Type: domain.QueryTypeGraph, RawQuestion: "what routes are in the organization"},
		{Type: domain.QueryTypeGraph, RawQuestion: "which consumers are near their budget"},
	}

	for _, intent := range intents {
		cypher, matched, err := g.Generate(context.Background(), intent, orgID)
		require.NoError(t, err)
		if matched {
			assert.Contains(t, cypher, orgID.String(), "Cypher for %q must contain orgID", intent.RawQuestion)
		}
	}
}
