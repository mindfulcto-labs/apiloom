package ontology

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/big"
	"sync"
	"time"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultSyncDebounceInterval = 100 * time.Millisecond
	syncMaxBackoff              = 30 * time.Second
	syncListenChannel           = "config_changes"
)

// ConfigSync listens for config_changes NOTIFY events on a dedicated pgx.Conn
// (NOT from the pool) and updates the ontology graph in real-time. Config-
// declared edges always receive confidence 1.0.
type ConfigSync struct {
	writer           GraphWriter
	connString       string
	pool             *pgxpool.Pool
	logger           *slog.Logger
	debounceInterval time.Duration
}

// ConfigSyncOption configures optional ConfigSync behavior.
type ConfigSyncOption func(*ConfigSync)

// WithConfigSyncLogger sets the logger.
func WithConfigSyncLogger(l *slog.Logger) ConfigSyncOption {
	return func(cs *ConfigSync) {
		cs.logger = l
	}
}

// WithConfigSyncDebounce sets the debounce interval.
func WithConfigSyncDebounce(d time.Duration) ConfigSyncOption {
	return func(cs *ConfigSync) {
		cs.debounceInterval = d
	}
}

// NewConfigSync creates a ConfigSync that listens for config changes and
// updates the graph. connString is used for the dedicated LISTEN connection.
// pool is used to read full entity details on change.
func NewConfigSync(writer GraphWriter, connString string, pool *pgxpool.Pool, opts ...ConfigSyncOption) *ConfigSync {
	cs := &ConfigSync{
		writer:           writer,
		connString:       connString,
		pool:             pool,
		logger:           slog.Default(),
		debounceInterval: defaultSyncDebounceInterval,
	}
	for _, opt := range opts {
		opt(cs)
	}
	return cs
}

// Run starts the LISTEN/NOTIFY loop. It blocks until ctx is cancelled
// (returning nil) or an unrecoverable error occurs. On connection errors,
// it reconnects with exponential backoff using crypto/rand jitter.
func (cs *ConfigSync) Run(ctx context.Context) error {
	attempt := 0

	for {
		if ctx.Err() != nil {
			return nil
		}

		err := cs.listenLoop(ctx)
		if err == nil {
			return nil
		}

		if ctx.Err() != nil {
			return nil
		}

		delay := syncBackoff(attempt)
		cs.logger.Warn("config sync connection lost, reconnecting",
			"attempt", attempt,
			"delay", delay,
			"error", err,
		)

		select {
		case <-ctx.Done():
			return nil
		case <-time.After(delay):
		}

		attempt++
	}
}

// listenLoop opens a dedicated connection, issues LISTEN, and processes
// notifications until the connection drops or context is cancelled.
func (cs *ConfigSync) listenLoop(ctx context.Context) error {
	conn, err := pgx.Connect(ctx, cs.connString)
	if err != nil {
		return fmt.Errorf("connecting for LISTEN: %w", err)
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		conn.Close(closeCtx)
	}()

	_, err = conn.Exec(ctx, "LISTEN "+syncListenChannel)
	if err != nil {
		return fmt.Errorf("issuing LISTEN: %w", err)
	}

	cs.logger.Info("config sync listening for notifications", "channel", syncListenChannel)

	// Debounced handler collects pending payloads and processes them.
	var pendingMu sync.Mutex
	var pending []string

	d := newDebouncer(cs.debounceInterval, func() {
		pendingMu.Lock()
		payloads := pending
		pending = nil
		pendingMu.Unlock()

		for _, p := range payloads {
			handleCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			if handleErr := cs.handleNotification(handleCtx, p); handleErr != nil {
				cs.logger.Error("handling notification failed", "error", handleErr, "payload", p)
			}
			cancel()
		}
	})

	for {
		notification, err := conn.WaitForNotification(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("waiting for notification: %w", err)
		}

		cs.logger.Debug("received config notification",
			"channel", notification.Channel,
			"payload", notification.Payload,
		)

		pendingMu.Lock()
		pending = append(pending, notification.Payload)
		pendingMu.Unlock()

		d.trigger()
	}
}

// notifyPayload represents the JSON payload from config_changes NOTIFY.
type notifyPayload struct {
	Table          string `json:"table"`
	Action         string `json:"action"`
	ID             string `json:"id"`
	OrganizationID string `json:"organization_id"`
}

// parseNotifyPayloadJSON parses a NOTIFY JSON payload into a notifyPayload.
func parseNotifyPayloadJSON(payload string) (notifyPayload, error) {
	if payload == "" {
		return notifyPayload{}, fmt.Errorf("empty payload")
	}

	var p notifyPayload
	if err := json.Unmarshal([]byte(payload), &p); err != nil {
		return notifyPayload{}, fmt.Errorf("parsing notify payload: %w", err)
	}
	return p, nil
}

// handleNotification parses the JSON payload and dispatches to the
// appropriate handler based on table and action.
func (cs *ConfigSync) handleNotification(ctx context.Context, payload string) error {
	p, err := parseNotifyPayloadJSON(payload)
	if err != nil {
		return err
	}
	return cs.handleParsedNotification(ctx, p)
}

// handleParsedNotification processes a parsed notification payload.
func (cs *ConfigSync) handleParsedNotification(ctx context.Context, p notifyPayload) error {
	entityID, err := uuid.Parse(p.ID)
	if err != nil {
		return fmt.Errorf("parsing entity ID %q: %w", p.ID, err)
	}

	orgID, err := uuid.Parse(p.OrganizationID)
	if err != nil {
		return fmt.Errorf("parsing organization ID %q: %w", p.OrganizationID, err)
	}

	// Inject org into context for GraphWriter calls that need it.
	ctx = config.ContextWithOrg(ctx, orgID)

	switch p.Action {
	case "DELETE":
		return cs.handleDelete(ctx, p.Table, entityID, orgID)
	case "INSERT", "UPDATE":
		return cs.handleUpsert(ctx, p.Table, entityID, orgID)
	default:
		cs.logger.Warn("unknown action in notification", "action", p.Action)
		return nil
	}
}

// handleDelete removes a node (with DETACH DELETE) from the graph.
func (cs *ConfigSync) handleDelete(ctx context.Context, table string, entityID, orgID uuid.UUID) error {
	nodeType := tableToNodeType(table)
	if nodeType == "" {
		return fmt.Errorf("unknown table %q for delete", table)
	}
	return cs.writer.DeleteNode(ctx, nodeType, entityID)
}

// handleUpsert creates or updates a graph node for the changed entity.
// For config-declared entities, edges get confidence 1.0.
func (cs *ConfigSync) handleUpsert(ctx context.Context, table string, entityID, orgID uuid.UUID) error {
	nodeType := tableToNodeType(table)
	if nodeType == "" {
		return fmt.Errorf("unknown table %q for upsert", table)
	}

	node := &domain.GraphNode{
		ID:    entityID,
		Type:  nodeType,
		OrgID: orgID,
		Name:  fmt.Sprintf("%s/%s", nodeType, entityID),
	}

	// If we have a pool, try to read the entity name from the database.
	if cs.pool != nil {
		if name, readErr := cs.readEntityName(ctx, table, entityID, orgID); readErr == nil && name != "" {
			node.Name = name
		}
	}

	if err := cs.writer.UpsertNode(ctx, node); err != nil {
		return fmt.Errorf("upserting %s node: %w", nodeType, err)
	}

	// For relationships table, also create the edge.
	if table == "relationships" && cs.pool != nil {
		return cs.syncRelationshipEdge(ctx, entityID, orgID)
	}

	return nil
}

// syncRelationshipEdge reads a relationship row and creates the corresponding
// graph edge with confidence 1.0 (config-declared).
func (cs *ConfigSync) syncRelationshipEdge(ctx context.Context, relID, orgID uuid.UUID) error {
	if cs.pool == nil {
		return nil
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var rel domain.Relationship
	err := cs.pool.QueryRow(ctx,
		`SELECT id, organization_id, source_type, source_id, relationship, target_type, target_id, metadata
		 FROM relationships WHERE id = $1`,
		relID,
	).Scan(
		&rel.ID, &rel.OrganizationID, &rel.SourceType, &rel.SourceID,
		&rel.Relationship, &rel.TargetType, &rel.TargetID, &rel.Metadata,
	)
	if err != nil {
		return fmt.Errorf("reading relationship %s: %w", relID, err)
	}

	// Upsert source and target nodes.
	srcNode := &domain.GraphNode{
		ID:    rel.SourceID,
		Type:  domain.NodeType(rel.SourceType),
		OrgID: orgID,
		Name:  fmt.Sprintf("%s/%s", rel.SourceType, rel.SourceID),
	}
	if err := cs.writer.UpsertNode(ctx, srcNode); err != nil {
		return fmt.Errorf("upserting source node: %w", err)
	}

	tgtNode := &domain.GraphNode{
		ID:    rel.TargetID,
		Type:  domain.NodeType(rel.TargetType),
		OrgID: orgID,
		Name:  fmt.Sprintf("%s/%s", rel.TargetType, rel.TargetID),
	}
	if err := cs.writer.UpsertNode(ctx, tgtNode); err != nil {
		return fmt.Errorf("upserting target node: %w", err)
	}

	edge := &domain.GraphEdge{
		ID:         rel.ID,
		SourceID:   rel.SourceID,
		TargetID:   rel.TargetID,
		Type:       domain.EdgeType(rel.Relationship),
		OrgID:      orgID,
		Confidence: 1.0, // Config-declared edges always get 1.0.
	}
	if err := cs.writer.UpsertEdge(ctx, edge); err != nil {
		return fmt.Errorf("upserting relationship edge: %w", err)
	}

	return nil
}

// readEntityName attempts to read the name of an entity from the database.
func (cs *ConfigSync) readEntityName(ctx context.Context, table string, entityID, orgID uuid.UUID) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	var name string
	err := cs.pool.QueryRow(ctx,
		fmt.Sprintf("SELECT name FROM %s WHERE id = $1", sanitizeTableName(table)),
		entityID,
	).Scan(&name)
	if err != nil {
		return "", err
	}
	return name, nil
}

// sanitizeTableName validates the table name against a known allowlist.
func sanitizeTableName(table string) string {
	switch table {
	case "routes", "backends", "consumers", "relationships":
		return table
	default:
		return "routes" // safe fallback
	}
}

// tableToNodeType maps a database table name to the corresponding domain.NodeType.
func tableToNodeType(table string) domain.NodeType {
	switch table {
	case "routes":
		return domain.NodeTypeRoute
	case "backends":
		return domain.NodeTypeService
	case "consumers":
		return domain.NodeTypeConsumer
	case "relationships":
		// Relationships don't map to a single node type; handled separately.
		return ""
	default:
		return ""
	}
}

// syncBackoff returns exponential backoff with crypto/rand jitter.
func syncBackoff(attempt int) time.Duration {
	base := time.Duration(1) << uint(attempt) * time.Second
	if base > syncMaxBackoff {
		base = syncMaxBackoff
	}

	jitterMax := int64(time.Second)
	n, err := rand.Int(rand.Reader, big.NewInt(jitterMax))
	if err != nil {
		return base
	}
	return base + time.Duration(n.Int64())
}

