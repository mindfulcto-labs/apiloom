-- Migration 032 down: remove ontology embeddings table and indexes.
-- Do NOT drop the vector extension: other tables may use it.

DROP INDEX IF EXISTS idx_ontology_embeddings_vector;
DROP INDEX IF EXISTS idx_ontology_embeddings_type;
DROP INDEX IF EXISTS idx_ontology_embeddings_org;
DROP INDEX IF EXISTS uq_ontology_embeddings_entity;
DROP TABLE IF EXISTS ontology_embeddings;
