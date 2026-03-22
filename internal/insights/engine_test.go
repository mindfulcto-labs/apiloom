package insights

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Mock InsightStore ---

type mockInsightStore struct {
	mu       sync.Mutex
	insights []Insight
	orgs     []uuid.UUID
}

func (m *mockInsightStore) Save(ctx context.Context, insight Insight) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.insights = append(m.insights, insight)
	return nil
}

func (m *mockInsightStore) FindRecent(ctx context.Context, orgID uuid.UUID, insightType, nodeID string, since time.Time) ([]Insight, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var result []Insight
	for _, ins := range m.insights {
		if ins.OrgID == orgID && ins.Type == insightType && ins.NodeID == nodeID && ins.CreatedAt.After(since) {
			result = append(result, ins)
		}
	}
	return result, nil
}

func (m *mockInsightStore) ListOrgs(ctx context.Context) ([]uuid.UUID, error) {
	return m.orgs, nil
}

func (m *mockInsightStore) List(ctx context.Context, orgID uuid.UUID, filter InsightFilter) ([]Insight, string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var result []Insight
	for _, ins := range m.insights {
		if ins.OrgID != orgID {
			continue
		}
		if filter.Status == "active" && ins.DismissedAt != nil {
			continue
		}
		if filter.Status == "dismissed" && ins.DismissedAt == nil {
			continue
		}
		if filter.Type != "" && ins.Type != filter.Type {
			continue
		}
		if filter.Severity != "" && ins.Severity != filter.Severity {
			continue
		}
		result = append(result, ins)
	}
	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	if len(result) > limit {
		result = result[:limit]
	}
	return result, "", nil
}

func (m *mockInsightStore) Dismiss(ctx context.Context, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	for i := range m.insights {
		if m.insights[i].ID == id {
			m.insights[i].DismissedAt = &now
			return nil
		}
	}
	return nil
}

func (m *mockInsightStore) Summary(ctx context.Context, orgID uuid.UUID) (map[string]int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	counts := map[string]int{}
	for _, ins := range m.insights {
		if ins.OrgID == orgID && ins.DismissedAt == nil {
			counts[ins.Severity]++
		}
	}
	return counts, nil
}

func (m *mockInsightStore) savedInsights() []Insight {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := make([]Insight, len(m.insights))
	copy(cp, m.insights)
	return cp
}

// --- Mock Alerter ---

type mockAlerter struct {
	mu       sync.Mutex
	messages []string
}

func (m *mockAlerter) SendInsight(ctx context.Context, orgID uuid.UUID, insight Insight) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.messages = append(m.messages, insight.Title)
	return nil
}

func (m *mockAlerter) sentCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.messages)
}

// --- Mock NotifPrefStore ---

type mockNotifPrefStore struct {
	prefs map[uuid.UUID]*NotificationPreferences
}

func (m *mockNotifPrefStore) Get(ctx context.Context, orgID uuid.UUID) (*NotificationPreferences, error) {
	if p, ok := m.prefs[orgID]; ok {
		return p, nil
	}
	return defaultNotificationPreferences(), nil
}

func (m *mockNotifPrefStore) Save(ctx context.Context, orgID uuid.UUID, prefs *NotificationPreferences) error {
	if m.prefs == nil {
		m.prefs = make(map[uuid.UUID]*NotificationPreferences)
	}
	m.prefs[orgID] = prefs
	return nil
}

// --- Stub rule for testing ---

type stubRule struct {
	name     string
	insights []Insight
	err      error
}

func (s *stubRule) Name() string { return s.name }
func (s *stubRule) Evaluate(ctx context.Context, orgID uuid.UUID) ([]Insight, error) {
	if s.err != nil {
		return nil, s.err
	}
	// Stamp orgID on returned insights
	result := make([]Insight, len(s.insights))
	for i, ins := range s.insights {
		ins.OrgID = orgID
		if ins.ID == uuid.Nil {
			ins.ID = uuid.New()
		}
		if ins.CreatedAt.IsZero() {
			ins.CreatedAt = time.Now()
		}
		result[i] = ins
	}
	return result, nil
}

// --- Tests ---

func TestInsightEngine_RunEvaluatesRules(t *testing.T) {
	orgID := uuid.New()
	store := &mockInsightStore{orgs: []uuid.UUID{orgID}}
	alerter := &mockAlerter{}
	notifPrefs := &mockNotifPrefStore{}

	rule := &stubRule{
		name: "test-rule",
		insights: []Insight{
			{
				Type:           "budget_approaching",
				Severity:       "warning",
				Title:          "Agent foo approaching budget limit",
				Description:    "Agent foo has used 85% of budget",
				Recommendation: "Consider increasing budget",
				NodeID:         "agent-foo",
				NodeType:       "agent",
			},
		},
	}

	engine := NewInsightEngine(store, alerter, notifPrefs,
		WithRules(rule),
		WithInterval(50*time.Millisecond),
	)

	ctx, cancel := context.WithCancel(context.Background())
	engine.Run(ctx)

	// Wait for at least one evaluation cycle
	require.Eventually(t, func() bool {
		return len(store.savedInsights()) > 0
	}, 2*time.Second, 10*time.Millisecond)

	cancel()
	require.NoError(t, engine.Stop())

	saved := store.savedInsights()
	require.Len(t, saved, 1)
	assert.Equal(t, "budget_approaching", saved[0].Type)
	assert.Equal(t, "warning", saved[0].Severity)
	assert.Equal(t, orgID, saved[0].OrgID)
}

func TestInsightEngine_DeduplicatesWithin24h(t *testing.T) {
	orgID := uuid.New()
	insightID := uuid.New()

	store := &mockInsightStore{
		orgs: []uuid.UUID{orgID},
		// Pre-populate with a recent insight of same type+nodeID
		insights: []Insight{
			{
				ID:        insightID,
				OrgID:     orgID,
				Type:      "unused_route",
				NodeID:    "route-xyz",
				CreatedAt: time.Now().Add(-1 * time.Hour), // 1h ago
			},
		},
	}
	alerter := &mockAlerter{}
	notifPrefs := &mockNotifPrefStore{}

	rule := &stubRule{
		name: "unused-route",
		insights: []Insight{
			{
				Type:     "unused_route",
				Severity: "info",
				Title:    "Route route-xyz unused",
				NodeID:   "route-xyz",
				NodeType: "route",
			},
		},
	}

	engine := NewInsightEngine(store, alerter, notifPrefs,
		WithRules(rule),
		WithInterval(50*time.Millisecond),
	)

	ctx, cancel := context.WithCancel(context.Background())
	engine.Run(ctx)

	// Give a couple of cycles
	time.Sleep(200 * time.Millisecond)
	cancel()
	require.NoError(t, engine.Stop())

	// Should still have only the original insight (dedup prevented new one)
	saved := store.savedInsights()
	assert.Len(t, saved, 1)
	assert.Equal(t, insightID, saved[0].ID)
}

func TestInsightEngine_RuleErrorDoesNotStopOtherRules(t *testing.T) {
	orgID := uuid.New()
	store := &mockInsightStore{orgs: []uuid.UUID{orgID}}
	alerter := &mockAlerter{}
	notifPrefs := &mockNotifPrefStore{}

	failingRule := &stubRule{
		name: "failing-rule",
		err:  assert.AnError,
	}

	workingRule := &stubRule{
		name: "working-rule",
		insights: []Insight{
			{
				Type:     "cert_expiry",
				Severity: "critical",
				Title:    "Cert expiring soon",
				NodeID:   "cert-abc",
				NodeType: "certificate",
			},
		},
	}

	engine := NewInsightEngine(store, alerter, notifPrefs,
		WithRules(failingRule, workingRule),
		WithInterval(50*time.Millisecond),
	)

	ctx, cancel := context.WithCancel(context.Background())
	engine.Run(ctx)

	require.Eventually(t, func() bool {
		return len(store.savedInsights()) > 0
	}, 2*time.Second, 10*time.Millisecond)

	cancel()
	require.NoError(t, engine.Stop())

	saved := store.savedInsights()
	require.Len(t, saved, 1)
	assert.Equal(t, "cert_expiry", saved[0].Type)
}

func TestInsightEngine_RespectsNotificationPreferences(t *testing.T) {
	orgID := uuid.New()
	store := &mockInsightStore{orgs: []uuid.UUID{orgID}}
	alerter := &mockAlerter{}

	// Disable unused_route notifications
	notifPrefs := &mockNotifPrefStore{
		prefs: map[uuid.UUID]*NotificationPreferences{
			orgID: {
				InsightTypes: map[string]bool{
					"budget_approaching": true,
					"unused_route":       false,
				},
			},
		},
	}

	enabledRule := &stubRule{
		name: "budget-rule",
		insights: []Insight{
			{Type: "budget_approaching", Severity: "warning", Title: "Budget alert", NodeID: "a1", NodeType: "agent"},
		},
	}

	disabledRule := &stubRule{
		name: "unused-rule",
		insights: []Insight{
			{Type: "unused_route", Severity: "info", Title: "Unused route", NodeID: "r1", NodeType: "route"},
		},
	}

	engine := NewInsightEngine(store, alerter, notifPrefs,
		WithRules(enabledRule, disabledRule),
		WithInterval(50*time.Millisecond),
	)

	ctx, cancel := context.WithCancel(context.Background())
	engine.Run(ctx)

	require.Eventually(t, func() bool {
		return len(store.savedInsights()) >= 2
	}, 2*time.Second, 10*time.Millisecond)

	cancel()
	require.NoError(t, engine.Stop())

	// Both insights should be saved (persisted regardless of notification pref)
	saved := store.savedInsights()
	require.Len(t, saved, 2)

	// But only the enabled one should have been alerted
	assert.Equal(t, 1, alerter.sentCount())
}

func TestInsight_Struct(t *testing.T) {
	ins := Insight{
		ID:             uuid.New(),
		OrgID:          uuid.New(),
		Type:           "high_error_rate",
		Severity:       "critical",
		Title:          "Route api has 8% error rate",
		Description:    "Sustained error rate above 5% for 1 hour",
		Recommendation: "Check backend health",
		ActionURL:      "/routes/api",
		NodeID:         "route-api",
		NodeType:       "route",
		CreatedAt:      time.Now(),
	}

	assert.NotEqual(t, uuid.Nil, ins.ID)
	assert.Equal(t, "high_error_rate", ins.Type)
	assert.Equal(t, "critical", ins.Severity)
	assert.Nil(t, ins.DismissedAt)
}
