package controlplane

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flexgateway/flexgateway/internal/audit"
	"github.com/flexgateway/flexgateway/internal/block/featureflags"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/governance"
	"github.com/flexgateway/flexgateway/internal/marketplace"
	"github.com/flexgateway/flexgateway/internal/plugin"
	"github.com/flexgateway/flexgateway/internal/webhook"
)

// poolStatusDB implements StatusDB using a pgxpool.Pool.
type poolStatusDB struct {
	pool *pgxpool.Pool
}

func (db *poolStatusDB) Ping(ctx context.Context) error {
	return db.pool.Ping(ctx)
}

func (db *poolStatusDB) CountActive(ctx context.Context, table string) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Only allow known tables to prevent SQL injection.
	var query string
	switch table {
	case "routes":
		query = `SELECT COUNT(*) FROM routes WHERE is_active = true`
	case "backends":
		query = `SELECT COUNT(*) FROM backends`
	case "consumers":
		query = `SELECT COUNT(*) FROM consumers WHERE is_active = true`
	default:
		return 0, fmt.Errorf("unknown table: %s", table)
	}

	var count int64
	err := db.pool.QueryRow(ctx, query).Scan(&count)
	return count, err
}

// nopStatusDB is a no-op StatusDB for testing without a database.
type nopStatusDB struct{}

func (db *nopStatusDB) Ping(_ context.Context) error                        { return nil }
func (db *nopStatusDB) CountActive(_ context.Context, _ string) (int64, error) { return 0, nil }

// nopRouteConfigStore is a no-op implementation for testing.
type nopRouteConfigStore struct{}

func (s *nopRouteConfigStore) SaveRoute(_ context.Context, _ *domain.RouteConfig) (*domain.RouteConfig, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopRouteConfigStore) LoadRoute(_ context.Context, _ uuid.UUID) (*domain.RouteConfig, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopRouteConfigStore) DeleteRoute(_ context.Context, _ uuid.UUID) error {
	return fmt.Errorf("no database connection")
}

// nopRouteStore is a no-op implementation for testing.
type nopRouteStore struct{}

func (s *nopRouteStore) UpdateRoute(_ context.Context, _ uuid.UUID, _ UpdateRouteRequest) (*domain.RouteConfig, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopRouteStore) ListRoutesPaged(_ context.Context, _ ListParams) (*PagedResponse[domain.RouteConfig], error) {
	return &PagedResponse[domain.RouteConfig]{Data: []domain.RouteConfig{}}, nil
}

// nopBackendConfigStore is a no-op implementation for testing.
type nopBackendConfigStore struct{}

func (s *nopBackendConfigStore) SaveBackend(_ context.Context, _ *domain.BackendConfig) (*domain.BackendConfig, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopBackendConfigStore) LoadBackend(_ context.Context, _ uuid.UUID) (*domain.BackendConfig, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopBackendConfigStore) DeleteBackend(_ context.Context, _ uuid.UUID) error {
	return fmt.Errorf("no database connection")
}

// nopBackendStore is a no-op implementation for testing.
type nopBackendStore struct{}

func (s *nopBackendStore) UpdateBackend(_ context.Context, _ uuid.UUID, _ UpdateBackendRequest) (*domain.BackendConfig, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopBackendStore) ListBackendsPaged(_ context.Context, _ ListParams) (*PagedResponse[domain.BackendConfig], error) {
	return &PagedResponse[domain.BackendConfig]{Data: []domain.BackendConfig{}}, nil
}

// nopConsumerConfigStore is a no-op implementation for testing.
type nopConsumerConfigStore struct{}

func (s *nopConsumerConfigStore) CreateConsumer(_ context.Context, _ string, _ json.RawMessage) (*domain.Consumer, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopConsumerConfigStore) GetConsumer(_ context.Context, _ uuid.UUID) (*domain.Consumer, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopConsumerConfigStore) DeleteConsumer(_ context.Context, _ uuid.UUID) error {
	return fmt.Errorf("no database connection")
}
func (s *nopConsumerConfigStore) CreateAPIKey(_ context.Context, _ uuid.UUID, _ json.RawMessage) (string, *domain.APIKey, error) {
	return "", nil, fmt.Errorf("no database connection")
}
func (s *nopConsumerConfigStore) RevokeAPIKey(_ context.Context, _ uuid.UUID) error {
	return fmt.Errorf("no database connection")
}
func (s *nopConsumerConfigStore) RotateAPIKey(_ context.Context, _ uuid.UUID, _ time.Duration) (string, *domain.APIKey, error) {
	return "", nil, fmt.Errorf("no database connection")
}
func (s *nopConsumerConfigStore) GetAPIKey(_ context.Context, _ uuid.UUID) (*domain.APIKey, error) {
	return nil, fmt.Errorf("no database connection")
}

// nopConsumerStore is a no-op implementation for testing.
type nopConsumerStore struct{}

func (s *nopConsumerStore) UpdateConsumer(_ context.Context, _ uuid.UUID, _ UpdateConsumerRequest) (*domain.Consumer, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopConsumerStore) ListConsumersPaged(_ context.Context, _ ListParams) (*PagedResponse[domain.Consumer], error) {
	return &PagedResponse[domain.Consumer]{Data: []domain.Consumer{}}, nil
}
func (s *nopConsumerStore) ListAPIKeys(_ context.Context, _ uuid.UUID, _ ListParams) (*PagedResponse[domain.APIKey], error) {
	return &PagedResponse[domain.APIKey]{Data: []domain.APIKey{}}, nil
}

// nopAIStore is a no-op implementation for testing.
type nopAIStore struct{}

func (s *nopAIStore) CreateAIModel(_ context.Context, _ CreateAIModelRequest) (*AIModelRow, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopAIStore) ListAIModelsPaged(_ context.Context, _ ListParams) (*PagedResponse[AIModelRow], error) {
	return &PagedResponse[AIModelRow]{Data: []AIModelRow{}}, nil
}
func (s *nopAIStore) GetAIModel(_ context.Context, _ uuid.UUID) (*AIModelRow, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopAIStore) UpdateAIModel(_ context.Context, _ uuid.UUID, _ UpdateAIModelRequest) (*AIModelRow, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopAIStore) DeleteAIModel(_ context.Context, _ uuid.UUID) error {
	return fmt.Errorf("no database connection")
}
func (s *nopAIStore) CreateTokenBudget(_ context.Context, _ CreateTokenBudgetRequest) (*TokenBudgetRow, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopAIStore) ListTokenBudgetsPaged(_ context.Context, _ ListParams) (*PagedResponse[TokenBudgetRow], error) {
	return &PagedResponse[TokenBudgetRow]{Data: []TokenBudgetRow{}}, nil
}
func (s *nopAIStore) GetTokenBudget(_ context.Context, _ uuid.UUID) (*TokenBudgetRow, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopAIStore) UpdateTokenBudget(_ context.Context, _ uuid.UUID, _ UpdateTokenBudgetRequest) (*TokenBudgetRow, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopAIStore) DeleteTokenBudget(_ context.Context, _ uuid.UUID) error {
	return fmt.Errorf("no database connection")
}

// nopConfigVersionStore is a no-op implementation for testing.
type nopConfigVersionStore struct{}

func (s *nopConfigVersionStore) CreateVersion(_ context.Context, _ json.RawMessage, _, _ string) (*ConfigVersion, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopConfigVersionStore) ListVersions(_ context.Context, _ ListParams) (*PagedResponse[ConfigVersion], error) {
	return &PagedResponse[ConfigVersion]{Data: []ConfigVersion{}}, nil
}
func (s *nopConfigVersionStore) GetVersion(_ context.Context, _ int) (*ConfigVersion, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopConfigVersionStore) GetLatestVersion(_ context.Context) (*ConfigVersion, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopConfigVersionStore) RollbackToVersion(_ context.Context, _ int) (*ConfigVersion, error) {
	return nil, fmt.Errorf("no database connection")
}

// nopPluginStore is a no-op implementation for testing.
type nopPluginStore struct{}

func (s *nopPluginStore) Create(_ context.Context, _ *plugin.PluginRecord) (*plugin.PluginRecord, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopPluginStore) Get(_ context.Context, _ uuid.UUID) (*plugin.PluginRecord, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopPluginStore) List(_ context.Context, _ plugin.ListPluginParams) (*plugin.PagedPlugins, error) {
	return &plugin.PagedPlugins{Data: []plugin.PluginRecord{}}, nil
}
func (s *nopPluginStore) UpdateConfig(_ context.Context, _ uuid.UUID, _ json.RawMessage) (*plugin.PluginRecord, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopPluginStore) UpdateEnabled(_ context.Context, _ uuid.UUID, _ bool) (*plugin.PluginRecord, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopPluginStore) UpdateOrdering(_ context.Context, _ uuid.UUID, _ int) (*plugin.PluginRecord, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopPluginStore) Delete(_ context.Context, _ uuid.UUID) error {
	return fmt.Errorf("no database connection")
}

// nopWebhookStore is a no-op implementation for testing.
type nopWebhookStore struct{}

func (s *nopWebhookStore) CreateEndpoint(_ context.Context, _ *webhook.WebhookEndpoint) (*webhook.WebhookEndpoint, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopWebhookStore) ListEndpoints(_ context.Context, _ uuid.UUID) ([]webhook.WebhookEndpoint, error) {
	return []webhook.WebhookEndpoint{}, nil
}
func (s *nopWebhookStore) GetEndpoint(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*webhook.WebhookEndpoint, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopWebhookStore) DeleteEndpoint(_ context.Context, _ uuid.UUID, _ uuid.UUID) error {
	return fmt.Errorf("no database connection")
}
func (s *nopWebhookStore) ListDeliveries(_ context.Context, _ uuid.UUID, _ uuid.UUID, _, _ int) ([]webhook.WebhookDelivery, error) {
	return []webhook.WebhookDelivery{}, nil
}

// nopAgentStore is a no-op implementation for testing without a database.
type nopAgentStore struct{}

func (s *nopAgentStore) Create(_ context.Context, _ *domain.Agent) error {
	return fmt.Errorf("no database connection")
}
func (s *nopAgentStore) Get(_ context.Context, _ uuid.UUID) (*domain.Agent, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopAgentStore) GetByName(_ context.Context, _ uuid.UUID, _ string) (*domain.Agent, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopAgentStore) List(_ context.Context, _ AgentListFilter, _ ListParams) (*PagedResponse[domain.Agent], error) {
	return &PagedResponse[domain.Agent]{Data: []domain.Agent{}}, nil
}
func (s *nopAgentStore) Update(_ context.Context, _ uuid.UUID, _ UpdateAgentRequest) (*domain.Agent, error) {
	return nil, fmt.Errorf("no database connection")
}
func (s *nopAgentStore) UpdateStatus(_ context.Context, _ uuid.UUID, _ domain.AgentStatus) (*domain.Agent, error) {
	return nil, fmt.Errorf("no database connection")
}

// nopAuditLogger is a no-op implementation for testing without a database.
type nopAuditLogger struct{}

func (l *nopAuditLogger) RecordAgentAction(_ context.Context, _ audit.AgentAuditEntry) error {
	return nil
}
func (l *nopAuditLogger) ListAuditTrail(_ context.Context, _ audit.AuditListParams) (*audit.AuditPage, error) {
	return &audit.AuditPage{Data: []audit.AgentAuditEntry{}}, nil
}

// nopPartnerProductStore is a no-op PartnerProductStore for testing without a database.
type nopPartnerProductStore struct{}

func (n *nopPartnerProductStore) CreatePartnerAccount(_ context.Context, _ marketplace.PartnerAccount) error {
	return nil
}
func (n *nopPartnerProductStore) GetPartnerAccount(_ context.Context, _ uuid.UUID) (marketplace.PartnerAccount, error) {
	return marketplace.PartnerAccount{}, marketplace.ErrNotFound
}
func (n *nopPartnerProductStore) SubmitProduct(_ context.Context, p marketplace.APIProduct) (marketplace.APIProduct, error) {
	return p, nil
}
func (n *nopPartnerProductStore) ApproveProduct(_ context.Context, _, _ uuid.UUID) error {
	return nil
}
func (n *nopPartnerProductStore) GetPartnerAnalytics(_ context.Context, partnerID uuid.UUID) (marketplace.PartnerAnalytics, error) {
	return marketplace.PartnerAnalytics{PartnerID: partnerID}, nil
}

// nopMarketplaceStore is a no-op marketplace store for testing.
type nopMarketplaceStore struct{}

func (n *nopMarketplaceStore) CreatePartner(_ context.Context, _ *marketplace.Partner) error {
	return nil
}
func (n *nopMarketplaceStore) GetPartner(_ context.Context, _ uuid.UUID) (*marketplace.Partner, error) {
	return nil, marketplace.ErrNotFound
}
func (n *nopMarketplaceStore) ListPartners(_ context.Context, _ marketplace.PartnerFilter) ([]marketplace.Partner, error) {
	return nil, nil
}
func (n *nopMarketplaceStore) UpdatePartnerStatus(_ context.Context, _ uuid.UUID, _ marketplace.PartnerStatus) (*marketplace.Partner, error) {
	return nil, marketplace.ErrNotFound
}
func (n *nopMarketplaceStore) CreateListing(_ context.Context, _ *marketplace.Listing) error {
	return nil
}
func (n *nopMarketplaceStore) GetListing(_ context.Context, _ uuid.UUID) (*marketplace.Listing, error) {
	return nil, marketplace.ErrNotFound
}
func (n *nopMarketplaceStore) ListListings(_ context.Context, _ marketplace.ListingFilter) ([]marketplace.Listing, error) {
	return nil, nil
}
func (n *nopMarketplaceStore) UpdateListing(_ context.Context, _ uuid.UUID, _, _, _, _ string, _ marketplace.PricingModel, _ int64) (*marketplace.Listing, error) {
	return nil, marketplace.ErrNotFound
}
func (n *nopMarketplaceStore) UpdateListingStatus(_ context.Context, _ uuid.UUID, _ marketplace.ListingStatus) (*marketplace.Listing, error) {
	return nil, marketplace.ErrNotFound
}
func (n *nopMarketplaceStore) SearchListings(_ context.Context, _, _ string, _, _ int) ([]marketplace.Listing, error) {
	return nil, nil
}

// nopRevenueService is a no-op RevenueService for testing.
type nopRevenueService struct{}

func (n *nopRevenueService) GetRevenueSummary(_ context.Context, _ uuid.UUID) (*marketplace.RevenueSummary, error) {
	return &marketplace.RevenueSummary{}, nil
}

func (n *nopRevenueService) ListTransactions(_ context.Context, _ uuid.UUID, _, _ int) ([]marketplace.RevenueTransaction, error) {
	return nil, nil
}

func (n *nopRevenueService) CreatePayout(_ context.Context, _ uuid.UUID, _ int64) (*marketplace.Payout, error) {
	return &marketplace.Payout{}, nil
}

func (n *nopRevenueService) ListPayouts(_ context.Context, _ uuid.UUID, _, _ int) ([]marketplace.Payout, error) {
	return nil, nil
}

// nopPortalTraceStore is a no-op PortalTraceStore for testing.
type nopPortalTraceStore struct{}

func (n *nopPortalTraceStore) GetConsumerUsageSummary(_ context.Context, _ uuid.UUID, _ time.Time) (*PortalUsageSummary, error) {
	return &PortalUsageSummary{
		Period:    "7d",
		TopRoutes: []PortalTopRoute{},
	}, nil
}

// nopPortalKeyStore is a no-op PortalKeyStore for testing.
type nopPortalKeyStore struct{}

func (n *nopPortalKeyStore) ListConsumerKeys(_ context.Context, _ uuid.UUID) ([]PortalAPIKey, error) {
	return []PortalAPIKey{}, nil
}

func (n *nopPortalKeyStore) RotateConsumerKey(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*PortalAPIKey, error) {
	return nil, fmt.Errorf("no database connection")
}

// nopPortalTeamStore is a no-op PortalTeamStore for testing.
type nopPortalTeamStore struct{}

func (n *nopPortalTeamStore) CreateTeam(_ context.Context, _ uuid.UUID, _ string) (*PortalTeam, error) {
	return nil, fmt.Errorf("no database connection")
}

func (n *nopPortalTeamStore) ListTeamsForConsumer(_ context.Context, _ uuid.UUID) ([]PortalTeam, error) {
	return []PortalTeam{}, nil
}

func (n *nopPortalTeamStore) GetTeam(_ context.Context, _ uuid.UUID) (*PortalTeam, error) {
	return nil, fmt.Errorf("no database connection")
}

func (n *nopPortalTeamStore) InviteMember(_ context.Context, _ uuid.UUID, _, _ string) (*PortalTeamMember, error) {
	return nil, fmt.Errorf("no database connection")
}

func (n *nopPortalTeamStore) ListMembers(_ context.Context, _ uuid.UUID) ([]PortalTeamMember, error) {
	return []PortalTeamMember{}, nil
}

// nopPortalWebhookStore is a no-op PortalWebhookStore for testing.
type nopPortalWebhookStore struct{}

func (n *nopPortalWebhookStore) CreatePortalWebhook(_ context.Context, _ uuid.UUID, _ string, _ []string, _ string) (*PortalWebhookEndpoint, error) {
	return nil, fmt.Errorf("no database connection")
}

func (n *nopPortalWebhookStore) ListPortalWebhooks(_ context.Context, _ uuid.UUID) ([]PortalWebhookEndpoint, error) {
	return []PortalWebhookEndpoint{}, nil
}

func (n *nopPortalWebhookStore) GetPortalWebhook(_ context.Context, _ uuid.UUID, _ uuid.UUID) (*PortalWebhookEndpoint, error) {
	return nil, fmt.Errorf("no database connection")
}

func (n *nopPortalWebhookStore) DeletePortalWebhook(_ context.Context, _ uuid.UUID, _ uuid.UUID) error {
	return fmt.Errorf("no database connection")
}

// ---------------------------------------------------------------------------
// nopScorecardStore — no-op governance.ScorecardStore (pool=nil mode)
// ---------------------------------------------------------------------------

type nopScorecardStore struct{}

func (n *nopScorecardStore) ListBlocksForAPI(_ context.Context, _ string) ([]string, error) {
	return nil, nil
}
func (n *nopScorecardStore) HasOpenAPISpec(_ context.Context, _ string) (bool, error) {
	return false, nil
}
func (n *nopScorecardStore) HasExamples(_ context.Context, _ string) (bool, error) {
	return false, nil
}
func (n *nopScorecardStore) HasDescription(_ context.Context, _ string) (bool, error) {
	return false, nil
}
func (n *nopScorecardStore) TestCoverage(_ context.Context, _ string) (float64, bool, error) {
	return 0, false, nil
}
func (n *nopScorecardStore) ListAPIIDsForTeam(_ context.Context, _ string) ([]string, error) {
	return nil, nil
}

// ---------------------------------------------------------------------------
// nopSpecReader — no-op governance.SpecReader (pool=nil mode)
// ---------------------------------------------------------------------------

type nopSpecReader struct{}

func (n *nopSpecReader) ListAllSpecs(_ context.Context) ([]governance.APISpec, error) {
	return nil, nil
}

// ---------------------------------------------------------------------------
// inMemoryAgentCardStore — in-memory AgentCardStore (no Postgres required)
// ---------------------------------------------------------------------------

type inMemoryAgentCardStore struct {
	cards sync.Map // map[string]*agentCard
}

func newInMemoryAgentCardStore() *inMemoryAgentCardStore {
	return &inMemoryAgentCardStore{}
}

func (s *inMemoryAgentCardStore) GetAgentCard(_ context.Context, agentID string) (*agentCard, error) {
	v, ok := s.cards.Load(agentID)
	if !ok {
		return nil, errAgentCardNotFound
	}
	return v.(*agentCard), nil
}

func (s *inMemoryAgentCardStore) UpsertAgentCard(_ context.Context, card *agentCard) error {
	s.cards.Store(card.AgentID, card)
	return nil
}

// ---------------------------------------------------------------------------
// inMemoryFlagCRUDStore — in-memory FeatureFlagCRUDStore (no Postgres required)
// ---------------------------------------------------------------------------

type inMemoryFlagCRUDStore struct {
	mu    sync.RWMutex
	flags map[string]featureflags.FeatureFlag
}

func newInMemoryFlagCRUDStore() *inMemoryFlagCRUDStore {
	return &inMemoryFlagCRUDStore{
		flags: make(map[string]featureflags.FeatureFlag),
	}
}

func (s *inMemoryFlagCRUDStore) ListFlags(_ context.Context, orgID string) ([]featureflags.FeatureFlag, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]featureflags.FeatureFlag, 0, len(s.flags))
	for _, f := range s.flags {
		if f.OrgID == orgID || f.OrgID == "" {
			result = append(result, f)
		}
	}
	return result, nil
}

func (s *inMemoryFlagCRUDStore) CreateFlag(_ context.Context, flag featureflags.FeatureFlag) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.flags[flag.Key] = flag
	return nil
}

func (s *inMemoryFlagCRUDStore) UpdateFlag(_ context.Context, flag featureflags.FeatureFlag) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.flags[flag.Key]; !ok {
		return errFlagNotFound
	}
	s.flags[flag.Key] = flag
	return nil
}

func (s *inMemoryFlagCRUDStore) DeleteFlag(_ context.Context, key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.flags[key]; !ok {
		return errFlagNotFound
	}
	delete(s.flags, key)
	return nil
}
