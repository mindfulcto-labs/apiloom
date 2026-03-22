-- Migration 032: pgvector extension + ontology embeddings table
-- Purpose: Stores vector representations of ontology objects for semantic
-- similarity search in the Graph RAG retrieval step (INT-03, INT-04).

-- Enable pgvector extension
CREATE EXTENSION IF NOT EXISTS vector;

-- Embeddings table: stores vector representations of ontology objects.
-- Dimension 1536 matches text-embedding-3-small (OpenAI default embedding model).
CREATE TABLE IF NOT EXISTS ontology_embeddings (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    entity_id     UUID        NOT NULL,
    entity_type   TEXT        NOT NULL CHECK (entity_type IN (
                                  'api', 'service', 'route', 'consumer', 'team', 'org',
                                  'model', 'agent', 'policy', 'plugin', 'gateway',
                                  'environment', 'version'
                              )),
    org_id        UUID        NOT NULL,
    embedding     vector(1536) NOT NULL,
    text_content  TEXT        NOT NULL,  -- the text that was embedded (for debugging and re-embed)
    model_name    TEXT        NOT NULL DEFAULT 'text-embedding-3-small',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Unique: one embedding per entity per org (upsert on re-embed)
CREATE UNIQUE INDEX IF NOT EXISTS uq_ontology_embeddings_entity
    ON ontology_embeddings (entity_id, org_id);

-- Org-scoped lookups (WHERE org_id = $1 in semantic search)
CREATE INDEX IF NOT EXISTS idx_ontology_embeddings_org
    ON ontology_embeddings (org_id);

-- Entity type filter (WHERE entity_type = $1)
CREATE INDEX IF NOT EXISTS idx_ontology_embeddings_type
    ON ontology_embeddings (entity_type);

-- IVFFlat ANN index for approximate nearest neighbor cosine search.
-- lists=100 is appropriate for up to ~1M vectors; tune higher at 10M+ scale.
-- NOTE: This index requires at least 1 row before it can be used.
-- The index will be populated as embeddings are inserted via UpsertEmbedding.
CREATE INDEX IF NOT EXISTS idx_ontology_embeddings_vector
    ON ontology_embeddings USING ivfflat (embedding vector_cosine_ops)
    WITH (lists = 100);
