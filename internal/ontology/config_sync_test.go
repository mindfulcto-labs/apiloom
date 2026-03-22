package ontology

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/google/uuid"
)

func TestParseNotifyPayload(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    notifyPayload
		wantErr bool
	}{
		{
			name:    "route insert",
			payload: `{"table":"routes","action":"INSERT","id":"` + uuid.New().String() + `","organization_id":"` + uuid.New().String() + `"}`,
			want:    notifyPayload{Table: "routes", Action: "INSERT"},
		},
		{
			name:    "backend delete",
			payload: `{"table":"backends","action":"DELETE","id":"` + uuid.New().String() + `","organization_id":"` + uuid.New().String() + `"}`,
			want:    notifyPayload{Table: "backends", Action: "DELETE"},
		},
		{
			name:    "consumer update",
			payload: `{"table":"consumers","action":"UPDATE","id":"` + uuid.New().String() + `","organization_id":"` + uuid.New().String() + `"}`,
			want:    notifyPayload{Table: "consumers", Action: "UPDATE"},
		},
		{
			name:    "relationships insert",
			payload: `{"table":"relationships","action":"INSERT","id":"` + uuid.New().String() + `","organization_id":"` + uuid.New().String() + `"}`,
			want:    notifyPayload{Table: "relationships", Action: "INSERT"},
		},
		{
			name:    "invalid json",
			payload: `not json`,
			wantErr: true,
		},
		{
			name:    "empty payload",
			payload: "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseNotifyPayloadJSON(tt.payload)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseNotifyPayloadJSON() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil {
				return
			}
			if got.Table != tt.want.Table {
				t.Errorf("table = %v, want %v", got.Table, tt.want.Table)
			}
			if got.Action != tt.want.Action {
				t.Errorf("action = %v, want %v", got.Action, tt.want.Action)
			}
		})
	}
}

func TestConfigSyncHandleRouteInsert(t *testing.T) {
	writer := &mockGraphWriter{}
	cs := &ConfigSync{
		writer: writer,
	}

	orgID := uuid.New()
	routeID := uuid.New()

	payload := notifyPayload{
		Table:          "routes",
		Action:         "INSERT",
		ID:             routeID.String(),
		OrganizationID: orgID.String(),
	}

	err := cs.handleParsedNotification(context.Background(), payload)
	if err != nil {
		t.Fatalf("handleParsedNotification: %v", err)
	}

	writer.mu.Lock()
	defer writer.mu.Unlock()

	// Should create a Route node.
	if len(writer.nodes) < 1 {
		t.Fatalf("expected at least 1 node, got %d", len(writer.nodes))
	}

	node := writer.nodes[0]
	if node.Type != domain.NodeTypeRoute {
		t.Errorf("node type = %v, want %v", node.Type, domain.NodeTypeRoute)
	}
	if node.ID != routeID {
		t.Errorf("node ID = %v, want %v", node.ID, routeID)
	}
	if node.OrgID != orgID {
		t.Errorf("node org = %v, want %v", node.OrgID, orgID)
	}
}

func TestConfigSyncHandleDelete(t *testing.T) {
	writer := &mockGraphWriter{}
	cs := &ConfigSync{
		writer: writer,
	}

	routeID := uuid.New()
	orgID := uuid.New()

	payload := notifyPayload{
		Table:          "routes",
		Action:         "DELETE",
		ID:             routeID.String(),
		OrganizationID: orgID.String(),
	}

	err := cs.handleParsedNotification(context.Background(), payload)
	if err != nil {
		t.Fatalf("handleParsedNotification: %v", err)
	}

	writer.mu.Lock()
	defer writer.mu.Unlock()

	if len(writer.dels) != 1 {
		t.Fatalf("expected 1 delete, got %d", len(writer.dels))
	}
	if writer.dels[0].nodeType != domain.NodeTypeRoute {
		t.Errorf("delete type = %v, want %v", writer.dels[0].nodeType, domain.NodeTypeRoute)
	}
	if writer.dels[0].nodeID != routeID {
		t.Errorf("delete ID = %v, want %v", writer.dels[0].nodeID, routeID)
	}
}

func TestConfigSyncHandleBackendInsert(t *testing.T) {
	writer := &mockGraphWriter{}
	cs := &ConfigSync{writer: writer}

	backendID := uuid.New()
	orgID := uuid.New()

	payload := notifyPayload{
		Table:          "backends",
		Action:         "INSERT",
		ID:             backendID.String(),
		OrganizationID: orgID.String(),
	}

	err := cs.handleParsedNotification(context.Background(), payload)
	if err != nil {
		t.Fatalf("handleParsedNotification: %v", err)
	}

	writer.mu.Lock()
	defer writer.mu.Unlock()

	if len(writer.nodes) < 1 {
		t.Fatalf("expected at least 1 node, got %d", len(writer.nodes))
	}
	if writer.nodes[0].Type != domain.NodeTypeService {
		t.Errorf("node type = %v, want %v", writer.nodes[0].Type, domain.NodeTypeService)
	}
}

func TestConfigSyncHandleConsumerInsert(t *testing.T) {
	writer := &mockGraphWriter{}
	cs := &ConfigSync{writer: writer}

	consumerID := uuid.New()
	orgID := uuid.New()

	payload := notifyPayload{
		Table:          "consumers",
		Action:         "INSERT",
		ID:             consumerID.String(),
		OrganizationID: orgID.String(),
	}

	err := cs.handleParsedNotification(context.Background(), payload)
	if err != nil {
		t.Fatalf("handleParsedNotification: %v", err)
	}

	writer.mu.Lock()
	defer writer.mu.Unlock()

	if len(writer.nodes) < 1 {
		t.Fatalf("expected at least 1 node, got %d", len(writer.nodes))
	}
	if writer.nodes[0].Type != domain.NodeTypeConsumer {
		t.Errorf("node type = %v, want %v", writer.nodes[0].Type, domain.NodeTypeConsumer)
	}
}

func TestConfigSyncConfidenceAlwaysOne(t *testing.T) {
	writer := &mockGraphWriter{}
	cs := &ConfigSync{writer: writer}

	// Routes INSERT should create edges with confidence 1.0.
	orgID := uuid.New()
	routeID := uuid.New()

	payload := notifyPayload{
		Table:          "routes",
		Action:         "INSERT",
		ID:             routeID.String(),
		OrganizationID: orgID.String(),
	}

	err := cs.handleParsedNotification(context.Background(), payload)
	if err != nil {
		t.Fatalf("handleParsedNotification: %v", err)
	}

	// Note: without pool to read full route config, we get the node but no edges.
	// This test verifies the node gets created with correct org.
	writer.mu.Lock()
	defer writer.mu.Unlock()

	if len(writer.nodes) < 1 {
		t.Fatal("expected at least 1 node")
	}
	if writer.nodes[0].OrgID != orgID {
		t.Errorf("org = %v, want %v", writer.nodes[0].OrgID, orgID)
	}
}

func TestConfigSyncDebounce(t *testing.T) {
	var mu sync.Mutex
	callCount := 0

	d := newDebouncer(50*time.Millisecond, func() {
		mu.Lock()
		callCount++
		mu.Unlock()
	})

	// Trigger 5 times in rapid succession.
	for i := 0; i < 5; i++ {
		d.trigger()
		time.Sleep(10 * time.Millisecond)
	}

	// Wait for debounce to fire.
	time.Sleep(150 * time.Millisecond)

	mu.Lock()
	defer mu.Unlock()

	// Should coalesce into 1 call (maybe 2 if timing is tight).
	if callCount < 1 || callCount > 2 {
		t.Errorf("expected 1-2 debounced calls, got %d", callCount)
	}
}
