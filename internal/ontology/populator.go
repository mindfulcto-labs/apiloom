package ontology

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

const defaultPopulatorInterval = 1 * time.Minute

// TrafficPopulator batch-reads relationship observations from the relationships
// table and upserts corresponding graph nodes and edges. It runs on a
// configurable ticker interval (default 1 minute) and tracks a watermark to
// avoid re-processing rows.
type TrafficPopulator struct {
	writer   GraphWriter
	pool     *pgxpool.Pool
	interval time.Duration
	lastID   uuid.UUID // watermark: last processed relationship ID
	logger   *slog.Logger
}

// PopulatorOption configures optional TrafficPopulator behavior.
type PopulatorOption func(*TrafficPopulator)

// WithPopulatorInterval sets the tick interval for batch syncs.
func WithPopulatorInterval(d time.Duration) PopulatorOption {
	return func(p *TrafficPopulator) {
		p.interval = d
	}
}

// WithPopulatorLogger sets the logger for the populator.
func WithPopulatorLogger(l *slog.Logger) PopulatorOption {
	return func(p *TrafficPopulator) {
		p.logger = l
	}
}

// NewTrafficPopulator creates a new TrafficPopulator that reads from the
// relationships table and writes to the graph via the GraphWriter interface.
func NewTrafficPopulator(writer GraphWriter, pool *pgxpool.Pool, opts ...PopulatorOption) *TrafficPopulator {
	p := &TrafficPopulator{
		writer:   writer,
		pool:     pool,
		interval: defaultPopulatorInterval,
		logger:   slog.Default(),
	}
	for _, opt := range opts {
		opt(p)
	}
	return p
}

// Run starts the periodic batch sync loop. It blocks until ctx is cancelled,
// returning nil on clean shutdown. Uses a ticker (no bare goroutines).
func (p *TrafficPopulator) Run(ctx context.Context) error {
	ticker := time.NewTicker(p.interval)
	defer ticker.Stop()

	p.logger.Info("traffic populator started", "interval", p.interval)

	for {
		select {
		case <-ctx.Done():
			p.logger.Info("traffic populator stopping")
			return nil
		case <-ticker.C:
			if err := p.syncBatch(ctx); err != nil {
				if ctx.Err() != nil {
					return nil
				}
				p.logger.Error("sync batch failed", "error", err)
			}
		}
	}
}

// syncBatch queries the relationships table for rows with ID greater than the
// last watermark and processes each into graph nodes and edges.
func (p *TrafficPopulator) syncBatch(ctx context.Context) error {
	if p.pool == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	rows, err := p.pool.Query(ctx,
		`SELECT id, organization_id, source_type, source_id, relationship, target_type, target_id, metadata
		 FROM relationships
		 WHERE id > $1
		 ORDER BY id`,
		p.lastID,
	)
	if err != nil {
		return fmt.Errorf("querying relationships: %w", err)
	}
	defer rows.Close()

	var count int
	var maxID uuid.UUID

	for rows.Next() {
		var rel domain.Relationship
		if err := rows.Scan(
			&rel.ID,
			&rel.OrganizationID,
			&rel.SourceType,
			&rel.SourceID,
			&rel.Relationship,
			&rel.TargetType,
			&rel.TargetID,
			&rel.Metadata,
		); err != nil {
			return fmt.Errorf("scanning relationship row: %w", err)
		}

		if err := p.processRelationship(ctx, rel); err != nil {
			p.logger.Error("processing relationship failed",
				"relationship_id", rel.ID,
				"error", err,
			)
			continue
		}

		maxID = rel.ID
		count++
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterating relationships: %w", err)
	}

	if count > 0 {
		p.lastID = maxID
		p.logger.Info("synced relationships to graph", "count", count)
	}

	return nil
}

// processRelationship converts a single relationship row into graph nodes and
// an edge, upserting them via the GraphWriter.
func (p *TrafficPopulator) processRelationship(ctx context.Context, rel domain.Relationship) error {
	sourceNode := &domain.GraphNode{
		ID:    rel.SourceID,
		Type:  domain.NodeType(rel.SourceType),
		OrgID: rel.OrganizationID,
		Name:  fmt.Sprintf("%s/%s", rel.SourceType, rel.SourceID),
	}
	if err := p.writer.UpsertNode(ctx, sourceNode); err != nil {
		return fmt.Errorf("upserting source node: %w", err)
	}

	targetNode := &domain.GraphNode{
		ID:    rel.TargetID,
		Type:  domain.NodeType(rel.TargetType),
		OrgID: rel.OrganizationID,
		Name:  fmt.Sprintf("%s/%s", rel.TargetType, rel.TargetID),
	}
	if err := p.writer.UpsertNode(ctx, targetNode); err != nil {
		return fmt.Errorf("upserting target node: %w", err)
	}

	obsCount := observationCountFromMetadata(rel.Metadata)

	edge := &domain.GraphEdge{
		ID:         rel.ID,
		SourceID:   rel.SourceID,
		TargetID:   rel.TargetID,
		Type:       domain.EdgeType(rel.Relationship),
		OrgID:      rel.OrganizationID,
		Confidence: confidenceFromCount(obsCount),
	}
	if err := p.writer.UpsertEdge(ctx, edge); err != nil {
		return fmt.Errorf("upserting edge: %w", err)
	}

	return nil
}

// confidenceFromCount maps observation count to a confidence score.
//
//	0 or negative: 0.5 (floor)
//	1-5:           0.5
//	6-20:          0.7
//	21+:           0.9
func confidenceFromCount(count int) float64 {
	switch {
	case count <= 5:
		return 0.5
	case count <= 20:
		return 0.7
	default:
		return 0.9
	}
}

// observationCountFromMetadata extracts the observation_count field from
// relationship metadata JSON. Returns 0 if missing or unparseable.
func observationCountFromMetadata(metadata json.RawMessage) int {
	if len(metadata) == 0 {
		return 0
	}

	var m map[string]interface{}
	if err := json.Unmarshal(metadata, &m); err != nil {
		return 0
	}

	count, ok := m["observation_count"].(float64)
	if !ok {
		return 0
	}
	return int(count)
}
