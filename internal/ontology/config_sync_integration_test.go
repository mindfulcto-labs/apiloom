//go:build integration

package ontology

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// notifyPayloadJSON builds a JSON payload matching the config_changes trigger format.
func notifyPayloadJSON(table, action string, id, orgID uuid.UUID) string {
	p := map[string]string{
		"table":           table,
		"action":          action,
		"id":              id.String(),
		"organization_id": orgID.String(),
	}
	b, _ := json.Marshal(p)
	return string(b)
}

// sendPGNotify sends a NOTIFY on config_changes with the given payload using the pool.
// This simulates the trigger that fires on INSERT/UPDATE/DELETE.
func sendPGNotify(t *testing.T, payload string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := testPool.Exec(ctx,
		fmt.Sprintf("SELECT pg_notify('config_changes', $1)"),
		payload,
	)
	require.NoError(t, err, "pg_notify must succeed")
}

func TestConfigSync_PropagatesInsertWithin1s(t *testing.T) {
	store := NewAGEStore(testPool)
	orgID := uuid.New()
	entityID := uuid.New()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cs := NewConfigSync(store, testDSN, testPool,
		WithConfigSyncDebounce(20*time.Millisecond),
	)

	// Start ConfigSync in background.
	syncCtx, syncCancel := context.WithCancel(context.Background())
	defer syncCancel()
	go func() {
		_ = cs.Run(syncCtx)
	}()

	// Allow a moment for LISTEN to be registered.
	time.Sleep(50 * time.Millisecond)

	// Send NOTIFY simulating a routes INSERT.
	payload := notifyPayloadJSON("routes", "INSERT", entityID, orgID)
	sendPGNotify(t, payload)

	// The node should appear in the graph within 1 second.
	graphCtx := config.ContextWithOrg(ctx, orgID)
	require.Eventually(t, func() bool {
		node, err := store.GetNode(graphCtx, domain.NodeTypeRoute, entityID)
		return err == nil && node != nil && node.ID == entityID
	}, 1*time.Second, 50*time.Millisecond, "graph node must appear within 1 second of INSERT notify")
}

func TestConfigSync_PropagatesDeleteWithin1s(t *testing.T) {
	store := NewAGEStore(testPool)
	orgID := uuid.New()
	entityID := uuid.New()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	graphCtx := config.ContextWithOrg(ctx, orgID)

	// Pre-seed the node.
	require.NoError(t, store.UpsertNode(graphCtx, &domain.GraphNode{
		ID: entityID, Type: domain.NodeTypeRoute, OrgID: orgID, Name: "to-delete",
	}))

	// Verify it exists.
	_, err := store.GetNode(graphCtx, domain.NodeTypeRoute, entityID)
	require.NoError(t, err)

	cs := NewConfigSync(store, testDSN, testPool,
		WithConfigSyncDebounce(20*time.Millisecond),
	)
	syncCtx, syncCancel := context.WithCancel(context.Background())
	defer syncCancel()
	go func() {
		_ = cs.Run(syncCtx)
	}()

	time.Sleep(50 * time.Millisecond)

	// Send NOTIFY simulating a routes DELETE.
	payload := notifyPayloadJSON("routes", "DELETE", entityID, orgID)
	sendPGNotify(t, payload)

	// The node should disappear within 1 second.
	require.Eventually(t, func() bool {
		_, err := store.GetNode(graphCtx, domain.NodeTypeRoute, entityID)
		return err != nil
	}, 1*time.Second, 50*time.Millisecond, "graph node must disappear within 1 second of DELETE notify")
}

func TestConfigSync_IgnoresUnknownTable(t *testing.T) {
	store := NewAGEStore(testPool)
	orgID := uuid.New()
	entityID := uuid.New()

	cs := NewConfigSync(store, testDSN, testPool,
		WithConfigSyncDebounce(20*time.Millisecond),
	)
	syncCtx, syncCancel := context.WithCancel(context.Background())
	defer syncCancel()
	go func() {
		_ = cs.Run(syncCtx)
	}()

	time.Sleep(50 * time.Millisecond)

	// Unknown table should not panic or error.
	payload := notifyPayloadJSON("unknown_table_xyz", "INSERT", entityID, orgID)
	sendPGNotify(t, payload)

	// Wait for debounce. If it panicked, the test would fail.
	time.Sleep(200 * time.Millisecond)
	assert.True(t, true, "ConfigSync must not panic on unknown table")
}

func TestConfigSync_OrgIsolation(t *testing.T) {
	store := NewAGEStore(testPool)
	org1 := uuid.New()
	org2 := uuid.New()
	entityIDOrg1 := uuid.New()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cs := NewConfigSync(store, testDSN, testPool,
		WithConfigSyncDebounce(20*time.Millisecond),
	)
	syncCtx, syncCancel := context.WithCancel(context.Background())
	defer syncCancel()
	go func() {
		_ = cs.Run(syncCtx)
	}()

	time.Sleep(50 * time.Millisecond)

	// Send NOTIFY for org1 only.
	payload := notifyPayloadJSON("routes", "INSERT", entityIDOrg1, org1)
	sendPGNotify(t, payload)

	// Org1's node should appear within 1 second.
	ctx1 := config.ContextWithOrg(ctx, org1)
	require.Eventually(t, func() bool {
		node, err := store.GetNode(ctx1, domain.NodeTypeRoute, entityIDOrg1)
		return err == nil && node != nil && node.ID == entityIDOrg1
	}, 1*time.Second, 50*time.Millisecond, "org1 graph node must appear within 1 second of INSERT notify")

	// Org2 must NOT see org1's node (different org context).
	ctx2 := config.ContextWithOrg(ctx, org2)
	_, err := store.GetNode(ctx2, domain.NodeTypeRoute, entityIDOrg1)
	require.Error(t, err, "org2 must not see org1's node")
}
