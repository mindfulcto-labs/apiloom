package ontology

import (
	"context"
	"fmt"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
	pgvector "github.com/pgvector/pgvector-go"
	"github.com/jackc/pgx/v5/pgxpool"
)

// EmbeddingClient generates vector embeddings for text.
// Defined in consumer package per project interfaces-in-consumer rule.
type EmbeddingClient interface {
	// Embed returns a float32 embedding for the given text.
	// The dimension must be 1536 (text-embedding-3-small) for use with ontology_embeddings.
	Embed(ctx context.Context, text string) ([]float32, error)
}

// EmbeddingSearchResult is a single semantically similar ontology entity.
type EmbeddingSearchResult struct {
	EntityID    uuid.UUID
	EntityType  domain.NodeType
	OrgID       uuid.UUID
	TextContent string
	Similarity  float64 // cosine similarity [0, 1]
}

// EmbeddingStore stores and searches vector embeddings for ontology objects.
// Backed by the ontology_embeddings table (pgvector).
type EmbeddingStore struct {
	pool   *pgxpool.Pool
	client EmbeddingClient
}

// NewEmbeddingStore creates a new EmbeddingStore.
func NewEmbeddingStore(pool *pgxpool.Pool, client EmbeddingClient) *EmbeddingStore {
	return &EmbeddingStore{pool: pool, client: client}
}

// UpsertEmbedding generates and stores an embedding for an ontology entity.
// If an embedding already exists for (entity_id, org_id), it is overwritten.
func (s *EmbeddingStore) UpsertEmbedding(
	ctx context.Context,
	entityID uuid.UUID,
	entityType domain.NodeType,
	orgID uuid.UUID,
	text string,
) error {
	// 1. Generate embedding via LLM client.
	vec, err := s.client.Embed(ctx, text)
	if err != nil {
		return fmt.Errorf("generating embedding: %w", err)
	}

	// 2. Validate vector dimension.
	if len(vec) == 0 {
		return fmt.Errorf("embedding returned zero-length vector")
	}

	// 3. Convert to pgvector type.
	pgvec := pgvector.NewVector(vec)

	// 4. Guard against nil pool (test safety).
	if s.pool == nil {
		return fmt.Errorf("upserting embedding for %s/%s: database pool not initialized", entityType, entityID)
	}

	// 5. Upsert with 5-second DB timeout per database.md rules.
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	const query = `
		INSERT INTO ontology_embeddings
			(entity_id, entity_type, org_id, embedding, text_content, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW())
		ON CONFLICT (entity_id, org_id)
		DO UPDATE SET
			embedding    = EXCLUDED.embedding,
			text_content = EXCLUDED.text_content,
			entity_type  = EXCLUDED.entity_type,
			updated_at   = NOW()
	`

	_, err = s.pool.Exec(dbCtx, query,
		entityID, string(entityType), orgID, pgvec, text,
	)
	if err != nil {
		return fmt.Errorf("upserting embedding for %s/%s: %w", entityType, entityID, err)
	}
	return nil
}

// SemanticSearch finds the top-K ontology entities most similar to the query text.
// Returns at most `limit` results ordered by cosine similarity descending.
func (s *EmbeddingStore) SemanticSearch(
	ctx context.Context,
	queryText string,
	orgID uuid.UUID,
	limit int,
) ([]EmbeddingSearchResult, error) {
	if orgID == uuid.Nil {
		return nil, fmt.Errorf("org_id is required for semantic search")
	}
	if limit <= 0 {
		limit = 5
	}

	// 1. Generate embedding for the query text.
	vec, err := s.client.Embed(ctx, queryText)
	if err != nil {
		return nil, fmt.Errorf("generating query embedding: %w", err)
	}
	pgvec := pgvector.NewVector(vec)

	// 2. Guard against nil pool.
	if s.pool == nil {
		return nil, fmt.Errorf("semantic search: database pool not initialized")
	}

	// 3. Run cosine similarity search with 5-second DB timeout.
	dbCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// The <=> operator is pgvector cosine distance. 1 - distance = similarity.
	const query = `
		SELECT entity_id, entity_type, org_id, text_content,
		       1 - (embedding <=> $1::vector) AS similarity
		FROM ontology_embeddings
		WHERE org_id = $2
		ORDER BY embedding <=> $1::vector
		LIMIT $3
	`

	rows, err := s.pool.Query(dbCtx, query, pgvec, orgID, limit)
	if err != nil {
		return nil, fmt.Errorf("semantic search: %w", err)
	}
	defer rows.Close()

	var results []EmbeddingSearchResult
	for rows.Next() {
		var r EmbeddingSearchResult
		var entityType string
		if err := rows.Scan(&r.EntityID, &entityType, &r.OrgID, &r.TextContent, &r.Similarity); err != nil {
			return nil, fmt.Errorf("scanning semantic search row: %w", err)
		}
		r.EntityType = domain.NodeType(entityType)
		results = append(results, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating semantic search results: %w", err)
	}

	if results == nil {
		results = []EmbeddingSearchResult{}
	}
	return results, nil
}
