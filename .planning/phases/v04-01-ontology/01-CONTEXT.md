# Phase 1: Ontology Knowledge Graph (v0.4.0)

<domain>
Apache AGE integration on Postgres. Graph schema with node types (API, Service, Route, Consumer, Team, Org, Model, Agent, Policy, Plugin, Gateway, Environment, Version) and edge types (owns, subscribes_to, depends_on, routes_to, applies_to, consumes, authorizes, budgets, data_flows_to). Confidence scores on edges. Auto-population from relationship observations captured since v0.2.0. Auto-population from config changes. GraphStore interface. Impact analysis and dependency graph queries.
</domain>

<decisions>
- AGE as Postgres extension (no separate DB)
- GraphStore interface abstracts over AGE (escape hatch to Neo4j/FalkorDB)
- Batch population from traffic observations (1-min cadence, NOT per-request)
- Config-driven edges are synchronous (LISTEN/NOTIFY)
- Confidence: config-declared=1.0, traffic-inferred=0.5-0.9
- Target: <250ms for 3-hop filtered queries at 50K nodes
- Materialized views for top 5 common queries (30s refresh)
- Migration: install AGE extension, create graph, seed from existing relationships table
</decisions>
