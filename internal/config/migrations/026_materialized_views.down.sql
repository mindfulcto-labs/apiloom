-- Migration 026 (down): Drop all ontology materialized views.
-- Uses IF EXISTS to be safe regardless of whether AGE was installed.

DROP MATERIALIZED VIEW IF EXISTS ont_mv_direct_dependencies;
DROP MATERIALIZED VIEW IF EXISTS ont_mv_org_node_counts;
DROP MATERIALIZED VIEW IF EXISTS ont_mv_high_confidence_edges;
DROP MATERIALIZED VIEW IF EXISTS ont_mv_node_degrees;
DROP MATERIALIZED VIEW IF EXISTS ont_mv_budget_agents;
DROP MATERIALIZED VIEW IF EXISTS ont_mv_policy_targets;
DROP MATERIALIZED VIEW IF EXISTS ont_mv_agent_tools;
DROP MATERIALIZED VIEW IF EXISTS ont_mv_team_ownership;
DROP MATERIALIZED VIEW IF EXISTS ont_mv_consumer_routes;
DROP MATERIALIZED VIEW IF EXISTS ont_mv_route_backends;
