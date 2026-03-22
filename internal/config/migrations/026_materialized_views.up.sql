-- Migration 026: Materialized views for ontology graph query acceleration.
-- Skips gracefully if AGE extension is not installed (matches migration 017 pattern).
-- These views pre-compute the most common graph query patterns for sub-millisecond reads.
-- 30-second staleness is acceptable for admin-time intelligence queries.

DO $$
BEGIN
  IF EXISTS (SELECT 1 FROM pg_available_extensions WHERE name = 'age') THEN
    LOAD 'age';
    SET search_path TO ag_catalog, "$user", public;

    -- View 1: Route nodes with their directly connected Backend/Service nodes via routes_to edges.
    CREATE MATERIALIZED VIEW IF NOT EXISTS ont_mv_route_backends AS
    SELECT
      v.id AS route_vertex_id,
      v.properties->>'entity_id' AS route_id,
      v.properties->>'org_id' AS org_id,
      v.properties->>'name' AS route_name,
      e.id AS edge_id,
      e.label AS edge_type,
      e.end_id AS backend_vertex_id,
      tv.properties->>'entity_id' AS backend_id,
      tv.label AS backend_type,
      tv.properties->>'name' AS backend_name
    FROM ag_catalog.ag_vertex v
    JOIN ag_catalog.ag_edge e ON e.start_id = v.id AND e.label = 'routes_to'
    JOIN ag_catalog.ag_vertex tv ON tv.id = e.end_id
    WHERE v.graph_oid = (SELECT graph_oid FROM ag_catalog.ag_graph WHERE name = 'flexgateway_ontology')
      AND e.graph_oid = v.graph_oid
      AND tv.graph_oid = v.graph_oid
      AND v.label = 'Route'
    WITH DATA;

    -- View 2: Consumer nodes with subscribed/consuming routes.
    CREATE MATERIALIZED VIEW IF NOT EXISTS ont_mv_consumer_routes AS
    SELECT
      v.id AS consumer_vertex_id,
      v.properties->>'entity_id' AS consumer_id,
      v.properties->>'org_id' AS org_id,
      v.properties->>'name' AS consumer_name,
      e.id AS edge_id,
      e.label AS edge_type,
      e.end_id AS route_vertex_id,
      rv.properties->>'entity_id' AS route_id,
      rv.properties->>'name' AS route_name
    FROM ag_catalog.ag_vertex v
    JOIN ag_catalog.ag_edge e ON e.start_id = v.id AND e.label IN ('subscribes_to', 'consumes')
    JOIN ag_catalog.ag_vertex rv ON rv.id = e.end_id AND rv.label = 'Route'
    WHERE v.graph_oid = (SELECT graph_oid FROM ag_catalog.ag_graph WHERE name = 'flexgateway_ontology')
      AND e.graph_oid = v.graph_oid
      AND rv.graph_oid = v.graph_oid
      AND v.label = 'Consumer'
    WITH DATA;

    -- View 3: Team to owned entities (routes, agents, API products).
    CREATE MATERIALIZED VIEW IF NOT EXISTS ont_mv_team_ownership AS
    SELECT
      v.id AS team_vertex_id,
      v.properties->>'entity_id' AS team_id,
      v.properties->>'org_id' AS org_id,
      v.properties->>'name' AS team_name,
      e.id AS edge_id,
      e.end_id AS owned_vertex_id,
      ov.properties->>'entity_id' AS owned_entity_id,
      ov.label AS owned_type,
      ov.properties->>'name' AS owned_name
    FROM ag_catalog.ag_vertex v
    JOIN ag_catalog.ag_edge e ON e.start_id = v.id AND e.label = 'owns'
    JOIN ag_catalog.ag_vertex ov ON ov.id = e.end_id
    WHERE v.graph_oid = (SELECT graph_oid FROM ag_catalog.ag_graph WHERE name = 'flexgateway_ontology')
      AND e.graph_oid = v.graph_oid
      AND ov.graph_oid = v.graph_oid
      AND v.label = 'Team'
    WITH DATA;

    -- View 4: Agent nodes with tool/consumes edges.
    CREATE MATERIALIZED VIEW IF NOT EXISTS ont_mv_agent_tools AS
    SELECT
      v.id AS agent_vertex_id,
      v.properties->>'entity_id' AS agent_id,
      v.properties->>'org_id' AS org_id,
      v.properties->>'name' AS agent_name,
      e.id AS edge_id,
      e.label AS edge_type,
      e.end_id AS tool_vertex_id,
      tv.properties->>'entity_id' AS tool_id,
      tv.label AS tool_type,
      tv.properties->>'name' AS tool_name
    FROM ag_catalog.ag_vertex v
    JOIN ag_catalog.ag_edge e ON e.start_id = v.id AND e.label = 'consumes'
    JOIN ag_catalog.ag_vertex tv ON tv.id = e.end_id
    WHERE v.graph_oid = (SELECT graph_oid FROM ag_catalog.ag_graph WHERE name = 'flexgateway_ontology')
      AND e.graph_oid = v.graph_oid
      AND tv.graph_oid = v.graph_oid
      AND v.label = 'Agent'
    WITH DATA;

    -- View 5: Policy nodes with authorizes edges to consumers/agents.
    CREATE MATERIALIZED VIEW IF NOT EXISTS ont_mv_policy_targets AS
    SELECT
      v.id AS policy_vertex_id,
      v.properties->>'entity_id' AS policy_id,
      v.properties->>'org_id' AS org_id,
      v.properties->>'name' AS policy_name,
      e.id AS edge_id,
      e.end_id AS target_vertex_id,
      tv.properties->>'entity_id' AS target_id,
      tv.label AS target_type,
      tv.properties->>'name' AS target_name
    FROM ag_catalog.ag_vertex v
    JOIN ag_catalog.ag_edge e ON e.start_id = v.id AND e.label = 'authorizes'
    JOIN ag_catalog.ag_vertex tv ON tv.id = e.end_id
    WHERE v.graph_oid = (SELECT graph_oid FROM ag_catalog.ag_graph WHERE name = 'flexgateway_ontology')
      AND e.graph_oid = v.graph_oid
      AND tv.graph_oid = v.graph_oid
      AND v.label = 'Policy'
    WITH DATA;

    -- View 6: TokenBudget to Agent budget edges.
    CREATE MATERIALIZED VIEW IF NOT EXISTS ont_mv_budget_agents AS
    SELECT
      v.id AS budget_vertex_id,
      v.properties->>'entity_id' AS budget_id,
      v.properties->>'org_id' AS org_id,
      v.properties->>'name' AS budget_name,
      e.id AS edge_id,
      e.end_id AS agent_vertex_id,
      av.properties->>'entity_id' AS agent_id,
      av.properties->>'name' AS agent_name,
      (e.properties->>'confidence')::float AS confidence
    FROM ag_catalog.ag_vertex v
    JOIN ag_catalog.ag_edge e ON e.start_id = v.id AND e.label = 'budgets'
    JOIN ag_catalog.ag_vertex av ON av.id = e.end_id AND av.label = 'Agent'
    WHERE v.graph_oid = (SELECT graph_oid FROM ag_catalog.ag_graph WHERE name = 'flexgateway_ontology')
      AND e.graph_oid = v.graph_oid
      AND av.graph_oid = v.graph_oid
    WITH DATA;

    -- View 7: Per-node in-degree and out-degree counts (used for impact scoring).
    -- Refresh this before high_confidence_edges since impact queries depend on degree counts.
    CREATE MATERIALIZED VIEW IF NOT EXISTS ont_mv_node_degrees AS
    SELECT
      v.id AS vertex_id,
      v.properties->>'entity_id' AS entity_id,
      v.properties->>'org_id' AS org_id,
      v.label AS node_type,
      COUNT(DISTINCT e_out.id) AS out_degree,
      COUNT(DISTINCT e_in.id) AS in_degree
    FROM ag_catalog.ag_vertex v
    LEFT JOIN ag_catalog.ag_edge e_out ON e_out.start_id = v.id
      AND e_out.graph_oid = v.graph_oid
    LEFT JOIN ag_catalog.ag_edge e_in ON e_in.end_id = v.id
      AND e_in.graph_oid = v.graph_oid
    WHERE v.graph_oid = (SELECT graph_oid FROM ag_catalog.ag_graph WHERE name = 'flexgateway_ontology')
    GROUP BY v.id, v.properties, v.label
    WITH DATA;

    -- View 8: Edges with confidence >= 0.8 (pre-filtered for critical path queries).
    CREATE MATERIALIZED VIEW IF NOT EXISTS ont_mv_high_confidence_edges AS
    SELECT
      e.id AS edge_id,
      e.start_id,
      e.end_id,
      e.label AS edge_type,
      (e.properties->>'confidence')::float AS confidence,
      e.properties->>'org_id' AS org_id,
      e.properties->>'source_id' AS source_id,
      e.properties->>'target_id' AS target_id
    FROM ag_catalog.ag_edge e
    WHERE e.graph_oid = (SELECT graph_oid FROM ag_catalog.ag_graph WHERE name = 'flexgateway_ontology')
      AND (e.properties->>'confidence')::float >= 0.8
    WITH DATA;

    -- View 9: Per-org node counts by type (used for admin dashboard).
    CREATE MATERIALIZED VIEW IF NOT EXISTS ont_mv_org_node_counts AS
    SELECT
      v.properties->>'org_id' AS org_id,
      v.label AS node_type,
      COUNT(*) AS node_count
    FROM ag_catalog.ag_vertex v
    WHERE v.graph_oid = (SELECT graph_oid FROM ag_catalog.ag_graph WHERE name = 'flexgateway_ontology')
      AND v.properties->>'org_id' IS NOT NULL
    GROUP BY v.properties->>'org_id', v.label
    WITH DATA;

    -- View 10: 1-hop dependency pairs for fast neighbor lookups.
    CREATE MATERIALIZED VIEW IF NOT EXISTS ont_mv_direct_dependencies AS
    SELECT
      sv.properties->>'entity_id' AS source_id,
      sv.label AS source_type,
      sv.properties->>'org_id' AS org_id,
      e.id AS edge_id,
      e.label AS edge_type,
      (e.properties->>'confidence')::float AS confidence,
      tv.properties->>'entity_id' AS target_id,
      tv.label AS target_type
    FROM ag_catalog.ag_vertex sv
    JOIN ag_catalog.ag_edge e ON e.start_id = sv.id
    JOIN ag_catalog.ag_vertex tv ON tv.id = e.end_id
    WHERE sv.graph_oid = (SELECT graph_oid FROM ag_catalog.ag_graph WHERE name = 'flexgateway_ontology')
      AND e.graph_oid = sv.graph_oid
      AND tv.graph_oid = sv.graph_oid
    WITH DATA;

    -- Indexes for fast lookups on the most-queried columns.
    CREATE INDEX IF NOT EXISTS idx_ont_mv_high_confidence_edges_org ON ont_mv_high_confidence_edges (org_id);
    CREATE INDEX IF NOT EXISTS idx_ont_mv_node_degrees_entity ON ont_mv_node_degrees (entity_id);
    CREATE INDEX IF NOT EXISTS idx_ont_mv_node_degrees_org_type ON ont_mv_node_degrees (org_id, node_type);
    CREATE INDEX IF NOT EXISTS idx_ont_mv_direct_deps_source ON ont_mv_direct_dependencies (source_id, org_id);
    CREATE INDEX IF NOT EXISTS idx_ont_mv_direct_deps_target ON ont_mv_direct_dependencies (target_id, org_id);
    CREATE INDEX IF NOT EXISTS idx_ont_mv_org_node_counts_org ON ont_mv_org_node_counts (org_id);
    CREATE INDEX IF NOT EXISTS idx_ont_mv_route_backends_org ON ont_mv_route_backends (org_id);
    CREATE INDEX IF NOT EXISTS idx_ont_mv_consumer_routes_consumer ON ont_mv_consumer_routes (consumer_id, org_id);

    RAISE NOTICE 'Ontology materialized views created (10 views)';
  ELSE
    RAISE NOTICE 'AGE not available -- skipping materialized views';
  END IF;
END
$$;
