-- Migration 017: Install Apache AGE extension and create ontology graph schema.
--
-- AGE requires LOAD and search_path before any function calls.
-- golang-migrate executes statements sequentially within a single connection.

CREATE EXTENSION IF NOT EXISTS age;
LOAD 'age';
SET search_path TO ag_catalog, "$user", public;

-- Create the ontology graph.
SELECT create_graph('flexgateway_ontology');

-- Vertex labels (13 node types).
SELECT create_vlabel('flexgateway_ontology', 'API');
SELECT create_vlabel('flexgateway_ontology', 'Service');
SELECT create_vlabel('flexgateway_ontology', 'Route');
SELECT create_vlabel('flexgateway_ontology', 'Consumer');
SELECT create_vlabel('flexgateway_ontology', 'Team');
SELECT create_vlabel('flexgateway_ontology', 'Org');
SELECT create_vlabel('flexgateway_ontology', 'Model');
SELECT create_vlabel('flexgateway_ontology', 'Agent');
SELECT create_vlabel('flexgateway_ontology', 'Policy');
SELECT create_vlabel('flexgateway_ontology', 'Plugin');
SELECT create_vlabel('flexgateway_ontology', 'Gateway');
SELECT create_vlabel('flexgateway_ontology', 'Environment');
SELECT create_vlabel('flexgateway_ontology', 'Version');

-- Edge labels (9 edge types).
SELECT create_elabel('flexgateway_ontology', 'owns');
SELECT create_elabel('flexgateway_ontology', 'subscribes_to');
SELECT create_elabel('flexgateway_ontology', 'depends_on');
SELECT create_elabel('flexgateway_ontology', 'routes_to');
SELECT create_elabel('flexgateway_ontology', 'applies_to');
SELECT create_elabel('flexgateway_ontology', 'consumes');
SELECT create_elabel('flexgateway_ontology', 'authorizes');
SELECT create_elabel('flexgateway_ontology', 'budgets');
SELECT create_elabel('flexgateway_ontology', 'data_flows_to');

-- Property indexes on vertex label tables for fast lookup by entity_id and org_id.
-- AGE stores each vertex label as a table in the graph's schema.
CREATE INDEX IF NOT EXISTS idx_api_entity_id ON flexgateway_ontology."API" USING btree ((properties->>'entity_id'));
CREATE INDEX IF NOT EXISTS idx_api_org_id ON flexgateway_ontology."API" USING btree ((properties->>'org_id'));

CREATE INDEX IF NOT EXISTS idx_service_entity_id ON flexgateway_ontology."Service" USING btree ((properties->>'entity_id'));
CREATE INDEX IF NOT EXISTS idx_service_org_id ON flexgateway_ontology."Service" USING btree ((properties->>'org_id'));

CREATE INDEX IF NOT EXISTS idx_route_entity_id ON flexgateway_ontology."Route" USING btree ((properties->>'entity_id'));
CREATE INDEX IF NOT EXISTS idx_route_org_id ON flexgateway_ontology."Route" USING btree ((properties->>'org_id'));

CREATE INDEX IF NOT EXISTS idx_consumer_entity_id ON flexgateway_ontology."Consumer" USING btree ((properties->>'entity_id'));
CREATE INDEX IF NOT EXISTS idx_consumer_org_id ON flexgateway_ontology."Consumer" USING btree ((properties->>'org_id'));

CREATE INDEX IF NOT EXISTS idx_team_entity_id ON flexgateway_ontology."Team" USING btree ((properties->>'entity_id'));
CREATE INDEX IF NOT EXISTS idx_team_org_id ON flexgateway_ontology."Team" USING btree ((properties->>'org_id'));

CREATE INDEX IF NOT EXISTS idx_org_entity_id ON flexgateway_ontology."Org" USING btree ((properties->>'entity_id'));
CREATE INDEX IF NOT EXISTS idx_org_org_id ON flexgateway_ontology."Org" USING btree ((properties->>'org_id'));

CREATE INDEX IF NOT EXISTS idx_model_entity_id ON flexgateway_ontology."Model" USING btree ((properties->>'entity_id'));
CREATE INDEX IF NOT EXISTS idx_model_org_id ON flexgateway_ontology."Model" USING btree ((properties->>'org_id'));

CREATE INDEX IF NOT EXISTS idx_agent_entity_id ON flexgateway_ontology."Agent" USING btree ((properties->>'entity_id'));
CREATE INDEX IF NOT EXISTS idx_agent_org_id ON flexgateway_ontology."Agent" USING btree ((properties->>'org_id'));

CREATE INDEX IF NOT EXISTS idx_policy_entity_id ON flexgateway_ontology."Policy" USING btree ((properties->>'entity_id'));
CREATE INDEX IF NOT EXISTS idx_policy_org_id ON flexgateway_ontology."Policy" USING btree ((properties->>'org_id'));

CREATE INDEX IF NOT EXISTS idx_plugin_entity_id ON flexgateway_ontology."Plugin" USING btree ((properties->>'entity_id'));
CREATE INDEX IF NOT EXISTS idx_plugin_org_id ON flexgateway_ontology."Plugin" USING btree ((properties->>'org_id'));

CREATE INDEX IF NOT EXISTS idx_gateway_entity_id ON flexgateway_ontology."Gateway" USING btree ((properties->>'entity_id'));
CREATE INDEX IF NOT EXISTS idx_gateway_org_id ON flexgateway_ontology."Gateway" USING btree ((properties->>'org_id'));

CREATE INDEX IF NOT EXISTS idx_environment_entity_id ON flexgateway_ontology."Environment" USING btree ((properties->>'entity_id'));
CREATE INDEX IF NOT EXISTS idx_environment_org_id ON flexgateway_ontology."Environment" USING btree ((properties->>'org_id'));

CREATE INDEX IF NOT EXISTS idx_version_entity_id ON flexgateway_ontology."Version" USING btree ((properties->>'entity_id'));
CREATE INDEX IF NOT EXISTS idx_version_org_id ON flexgateway_ontology."Version" USING btree ((properties->>'org_id'));

-- Materialized views for top-5 query caching will be added in Plan 03
-- once traversal queries are implemented (30s refresh per CONTEXT.md).
