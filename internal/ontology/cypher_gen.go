package ontology

import (
	"context"
	"fmt"
	"strings"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
)

// sanitizeCypherEntity removes characters that could enable Cypher injection.
// AGE does not support parameterized Cypher queries — values must be string-interpolated.
// Removing single quotes and backticks prevents injection via entity names from user input.
func sanitizeCypherEntity(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\'' || r == '`' || r == '"' || r == '\\' {
			return -1
		}
		return r
	}, s)
}

// cypherPattern is a compiled pattern that maps a QueryIntent to a Cypher query.
type cypherPattern struct {
	// name identifies this pattern in logs and errors.
	name string
	// matchFn returns true if this pattern applies to the intent.
	matchFn func(intent domain.QueryIntent) bool
	// buildFn returns the Cypher query string scoped to orgID.
	buildFn func(intent domain.QueryIntent, orgID uuid.UUID) string
}

// DeterministicCypherGenerator maps QueryIntents to Cypher templates without LLM.
// It handles 80%+ of structural graph queries deterministically.
// For unrecognized patterns, it returns matched=false so the pipeline falls through
// to GraphRAGSynthesizer.
type DeterministicCypherGenerator struct {
	patterns []cypherPattern
}

// NewDeterministicCypherGenerator creates a generator with all 15 built-in patterns.
func NewDeterministicCypherGenerator() *DeterministicCypherGenerator {
	g := &DeterministicCypherGenerator{}
	g.registerPatterns()
	return g
}

// Generate attempts to match the intent to a pattern and emit Cypher.
// Returns (cypher, matched, error). If matched=false, the caller should use Graph RAG.
// All generated Cypher is validated as read-only before being returned.
func (g *DeterministicCypherGenerator) Generate(
	ctx context.Context,
	intent domain.QueryIntent,
	orgID uuid.UUID,
) (string, bool, error) {
	_ = ctx // reserved for future use (tracing, cancellation)

	for _, p := range g.patterns {
		if p.matchFn(intent) {
			cypher := p.buildFn(intent, orgID)
			if err := validateReadOnly(cypher); err != nil {
				// Safety net: generated Cypher must never be a write op.
				return "", false, fmt.Errorf("pattern %s generated write op: %w", p.name, err)
			}
			return cypher, true, nil
		}
	}
	return "", false, nil
}

// registerPatterns registers all 15 built-in structural query patterns.
func (g *DeterministicCypherGenerator) registerPatterns() {
	// Pattern 1: "which consumers depend on X" / "what consumers subscribe to X"
	g.patterns = append(g.patterns, cypherPattern{
		name: "consumers_depend_on",
		matchFn: func(intent domain.QueryIntent) bool {
			q := strings.ToLower(intent.RawQuestion)
			hasConsumerWord := strings.Contains(q, "consumer") || strings.Contains(q, "subscriber")
			hasDependWord := strings.Contains(q, "depend") || strings.Contains(q, "subscrib") || strings.Contains(q, "use")
			return hasConsumerWord && hasDependWord && len(intent.Entities) > 0
		},
		buildFn: func(intent domain.QueryIntent, orgID uuid.UUID) string {
			name := sanitizeCypherEntity(intent.Entities[0])
			return fmt.Sprintf(
				`MATCH (c:Consumer)-[:subscribes_to|depends_on*1..3]->(n {name: '%s'}) `+
					`WHERE c.org_id = '%s' RETURN DISTINCT c LIMIT 100`,
				name, orgID,
			)
		},
	})

	// Pattern 2: "what services does X consume" / "what APIs does X use"
	g.patterns = append(g.patterns, cypherPattern{
		name: "consumer_uses_services",
		matchFn: func(intent domain.QueryIntent) bool {
			q := strings.ToLower(intent.RawQuestion)
			hasServiceWord := strings.Contains(q, "service") || strings.Contains(q, "api") || strings.Contains(q, "apis")
			hasConsumeWord := strings.Contains(q, "use") || strings.Contains(q, "consum")
			hasSubject := len(intent.Entities) > 0
			return hasServiceWord && hasConsumeWord && hasSubject &&
				!strings.Contains(q, "depend") // avoid clash with pattern 1
		},
		buildFn: func(intent domain.QueryIntent, orgID uuid.UUID) string {
			name := sanitizeCypherEntity(intent.Entities[0])
			return fmt.Sprintf(
				`MATCH (c:Consumer {name: '%s'})-[:subscribes_to]->(r:Route)-[:routes_to]->(s) `+
					`WHERE c.org_id = '%s' RETURN DISTINCT s LIMIT 100`,
				name, orgID,
			)
		},
	})

	// Pattern 3: "how many [routes|consumers|services|agents|teams]"
	g.patterns = append(g.patterns, cypherPattern{
		name: "count_nodes",
		matchFn: func(intent domain.QueryIntent) bool {
			q := strings.ToLower(intent.RawQuestion)
			return strings.Contains(q, "how many") || strings.Contains(q, "count") || strings.Contains(q, "number of")
		},
		buildFn: func(intent domain.QueryIntent, orgID uuid.UUID) string {
			label := detectNodeLabel(intent.RawQuestion)
			return fmt.Sprintf(
				`MATCH (n:%s) WHERE n.org_id = '%s' RETURN COUNT(n) AS count`,
				label, orgID,
			)
		},
	})

	// Pattern 4: "what depends on X" / "what is downstream of X"
	g.patterns = append(g.patterns, cypherPattern{
		name: "what_depends_on",
		matchFn: func(intent domain.QueryIntent) bool {
			q := strings.ToLower(intent.RawQuestion)
			hasDependsWord := strings.Contains(q, "depends on") || strings.Contains(q, "downstream of") ||
				strings.Contains(q, "what depends on") || strings.Contains(q, "who depends on")
			return hasDependsWord && len(intent.Entities) > 0
		},
		buildFn: func(intent domain.QueryIntent, orgID uuid.UUID) string {
			name := sanitizeCypherEntity(intent.Entities[0])
			return fmt.Sprintf(
				`MATCH (n)-[:depends_on|routes_to*1..3]->(t {name: '%s'}) `+
					`WHERE n.org_id = '%s' RETURN DISTINCT n LIMIT 100`,
				name, orgID,
			)
		},
	})

	// Pattern 5: "show me the dependency graph for X" / "dependencies of X"
	g.patterns = append(g.patterns, cypherPattern{
		name: "dependency_graph_for",
		matchFn: func(intent domain.QueryIntent) bool {
			q := strings.ToLower(intent.RawQuestion)
			return (strings.Contains(q, "dependency graph") || strings.Contains(q, "dependencies of") ||
				strings.Contains(q, "dependency") || strings.Contains(q, "dependencies")) &&
				len(intent.Entities) > 0
		},
		buildFn: func(intent domain.QueryIntent, orgID uuid.UUID) string {
			name := sanitizeCypherEntity(intent.Entities[0])
			return fmt.Sprintf(
				`MATCH (n {name: '%s'})-[:depends_on|routes_to*1..3]->(d) `+
					`WHERE n.org_id = '%s' RETURN n, d LIMIT 100`,
				name, orgID,
			)
		},
	})

	// Pattern 6: "who owns X" / "which team owns X"
	g.patterns = append(g.patterns, cypherPattern{
		name: "who_owns",
		matchFn: func(intent domain.QueryIntent) bool {
			q := strings.ToLower(intent.RawQuestion)
			return (strings.Contains(q, "who owns") || strings.Contains(q, "which team owns") ||
				strings.Contains(q, "team owns") || strings.Contains(q, "owns")) &&
				len(intent.Entities) > 0
		},
		buildFn: func(intent domain.QueryIntent, orgID uuid.UUID) string {
			name := sanitizeCypherEntity(intent.Entities[0])
			return fmt.Sprintf(
				`MATCH (t:Team)-[:owns]->(n {name: '%s'}) `+
					`WHERE t.org_id = '%s' RETURN t`,
				name, orgID,
			)
		},
	})

	// Pattern 7: "what blocks apply to X" / "what middleware is on X"
	g.patterns = append(g.patterns, cypherPattern{
		name: "blocks_apply_to",
		matchFn: func(intent domain.QueryIntent) bool {
			q := strings.ToLower(intent.RawQuestion)
			return (strings.Contains(q, "block") || strings.Contains(q, "middleware")) &&
				(strings.Contains(q, "apply") || strings.Contains(q, "on") || strings.Contains(q, "for")) &&
				len(intent.Entities) > 0
		},
		buildFn: func(intent domain.QueryIntent, orgID uuid.UUID) string {
			name := sanitizeCypherEntity(intent.Entities[0])
			return fmt.Sprintf(
				`MATCH (b:Block)-[:applies_to]->(r:Route {name: '%s'}) `+
					`WHERE b.org_id = '%s' RETURN b`,
				name, orgID,
			)
		},
	})

	// Pattern 8: "what routes does X route to" / "what backends does X use"
	g.patterns = append(g.patterns, cypherPattern{
		name: "routes_to",
		matchFn: func(intent domain.QueryIntent) bool {
			q := strings.ToLower(intent.RawQuestion)
			return (strings.Contains(q, "route to") || strings.Contains(q, "routes to") ||
				strings.Contains(q, "backend")) &&
				len(intent.Entities) > 0
		},
		buildFn: func(intent domain.QueryIntent, orgID uuid.UUID) string {
			name := sanitizeCypherEntity(intent.Entities[0])
			return fmt.Sprintf(
				`MATCH (r:Route {name: '%s'})-[:routes_to]->(b) `+
					`WHERE r.org_id = '%s' RETURN b LIMIT 100`,
				name, orgID,
			)
		},
	})

	// Pattern 9: "list all [routes|consumers|services|agents|teams]"
	g.patterns = append(g.patterns, cypherPattern{
		name: "list_all",
		matchFn: func(intent domain.QueryIntent) bool {
			q := strings.ToLower(intent.RawQuestion)
			return strings.Contains(q, "list all") || strings.Contains(q, "list every") ||
				strings.Contains(q, "show all") || strings.Contains(q, "get all") ||
				strings.Contains(q, "find all")
		},
		buildFn: func(intent domain.QueryIntent, orgID uuid.UUID) string {
			label := detectNodeLabel(intent.RawQuestion)
			return fmt.Sprintf(
				`MATCH (n:%s) WHERE n.org_id = '%s' RETURN n ORDER BY n.name LIMIT 100`,
				label, orgID,
			)
		},
	})

	// Pattern 10: "what policies apply to X" / "which policies govern X"
	g.patterns = append(g.patterns, cypherPattern{
		name: "policies_apply_to",
		matchFn: func(intent domain.QueryIntent) bool {
			q := strings.ToLower(intent.RawQuestion)
			return strings.Contains(q, "polic") &&
				(strings.Contains(q, "apply") || strings.Contains(q, "govern") ||
					strings.Contains(q, "for") || strings.Contains(q, "on")) &&
				len(intent.Entities) > 0
		},
		buildFn: func(intent domain.QueryIntent, orgID uuid.UUID) string {
			name := sanitizeCypherEntity(intent.Entities[0])
			return fmt.Sprintf(
				`MATCH (p:Policy)-[:authorizes]->(n {name: '%s'}) `+
					`WHERE p.org_id = '%s' RETURN p`,
				name, orgID,
			)
		},
	})

	// Pattern 11: "what agents consume X" / "which agents use X tool"
	g.patterns = append(g.patterns, cypherPattern{
		name: "agents_consume",
		matchFn: func(intent domain.QueryIntent) bool {
			q := strings.ToLower(intent.RawQuestion)
			return strings.Contains(q, "agent") &&
				(strings.Contains(q, "consum") || strings.Contains(q, "use")) &&
				len(intent.Entities) > 0
		},
		buildFn: func(intent domain.QueryIntent, orgID uuid.UUID) string {
			name := sanitizeCypherEntity(intent.Entities[0])
			return fmt.Sprintf(
				`MATCH (a:Agent)-[:consumes]->(t {name: '%s'}) `+
					`WHERE a.org_id = '%s' RETURN a LIMIT 100`,
				name, orgID,
			)
		},
	})

	// Pattern 12: "what is the path between X and Y" / "how are X and Y connected"
	g.patterns = append(g.patterns, cypherPattern{
		name: "path_between",
		matchFn: func(intent domain.QueryIntent) bool {
			q := strings.ToLower(intent.RawQuestion)
			return (strings.Contains(q, "path between") || strings.Contains(q, "connected") ||
				strings.Contains(q, "how are") || strings.Contains(q, "how is")) &&
				len(intent.Entities) >= 2
		},
		buildFn: func(intent domain.QueryIntent, orgID uuid.UUID) string {
			name1 := sanitizeCypherEntity(intent.Entities[0])
			name2 := sanitizeCypherEntity(intent.Entities[1])
			return fmt.Sprintf(
				`MATCH path = shortestPath((a {name: '%s'})-[*1..5]-(b {name: '%s'})) `+
					`WHERE a.org_id = '%s' RETURN path`,
				name1, name2, orgID,
			)
		},
	})

	// Pattern 13: "show me all agents" / "list agents"
	g.patterns = append(g.patterns, cypherPattern{
		name: "list_agents",
		matchFn: func(intent domain.QueryIntent) bool {
			q := strings.ToLower(intent.RawQuestion)
			return strings.Contains(q, "agent") &&
				(strings.Contains(q, "show") || strings.Contains(q, "list") || strings.Contains(q, "all")) &&
				!strings.Contains(q, "consum") // avoid clash with pattern 11
		},
		buildFn: func(intent domain.QueryIntent, orgID uuid.UUID) string {
			return fmt.Sprintf(
				`MATCH (a:Agent) WHERE a.org_id = '%s' RETURN a ORDER BY a.name`,
				orgID,
			)
		},
	})

	// Pattern 14: "what routes are in the [org|environment]"
	g.patterns = append(g.patterns, cypherPattern{
		name: "routes_in_org",
		matchFn: func(intent domain.QueryIntent) bool {
			q := strings.ToLower(intent.RawQuestion)
			return strings.Contains(q, "route") &&
				(strings.Contains(q, "in the") || strings.Contains(q, "in our") ||
					strings.Contains(q, "environment") || strings.Contains(q, "organization"))
		},
		buildFn: func(intent domain.QueryIntent, orgID uuid.UUID) string {
			return fmt.Sprintf(
				`MATCH (r:Route) WHERE r.org_id = '%s' RETURN r ORDER BY r.name LIMIT 100`,
				orgID,
			)
		},
	})

	// Pattern 15: "which consumers are near their budget" / "budget utilization"
	g.patterns = append(g.patterns, cypherPattern{
		name: "budget_utilization",
		matchFn: func(intent domain.QueryIntent) bool {
			q := strings.ToLower(intent.RawQuestion)
			return (strings.Contains(q, "near their budget") || strings.Contains(q, "budget utilization") ||
				strings.Contains(q, "near budget") || strings.Contains(q, "budget limit") ||
				strings.Contains(q, "budget") && strings.Contains(q, "consumer"))
		},
		buildFn: func(intent domain.QueryIntent, orgID uuid.UUID) string {
			return fmt.Sprintf(
				`MATCH (b:TokenBudget)-[:budgets]->(c:Consumer) `+
					`WHERE b.org_id = '%s' RETURN c, b LIMIT 100`,
				orgID,
			)
		},
	})
}

// detectNodeLabel infers the AGE vertex label from the question text.
// Falls back to "Route" if no specific node type is detected.
func detectNodeLabel(question string) string {
	q := strings.ToLower(question)
	switch {
	case strings.Contains(q, "consumer"):
		return "Consumer"
	case strings.Contains(q, "service"):
		return "Service"
	case strings.Contains(q, "agent"):
		return "Agent"
	case strings.Contains(q, "team"):
		return "Team"
	case strings.Contains(q, "api"):
		return "API"
	case strings.Contains(q, "policy"):
		return "Policy"
	case strings.Contains(q, "plugin"):
		return "Plugin"
	case strings.Contains(q, "gateway"):
		return "Gateway"
	case strings.Contains(q, "model"):
		return "Model"
	case strings.Contains(q, "environment"):
		return "Environment"
	case strings.Contains(q, "version"):
		return "Version"
	default:
		return "Route"
	}
}
