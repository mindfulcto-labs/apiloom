// Package controlplane provides the control plane REST API server
// that manages routes, backends, consumers, AI models, and token budgets.
package controlplane

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"golang.org/x/sync/errgroup"

	"github.com/flexgateway/flexgateway/internal/audit"
	"github.com/flexgateway/flexgateway/internal/authz"
	"github.com/flexgateway/flexgateway/internal/billing"
	cpgithub "github.com/flexgateway/flexgateway/internal/controlplane/github"
	"github.com/flexgateway/flexgateway/internal/compliance"
	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
	"github.com/flexgateway/flexgateway/internal/gateway/a2a"
	"github.com/flexgateway/flexgateway/internal/golden"
	"github.com/flexgateway/flexgateway/internal/governance"
	"github.com/flexgateway/flexgateway/internal/guardrail"
	"github.com/flexgateway/flexgateway/internal/healing"
	"github.com/flexgateway/flexgateway/internal/identity"
	"github.com/flexgateway/flexgateway/internal/marketplace"
	"github.com/flexgateway/flexgateway/internal/notification"
	"github.com/flexgateway/flexgateway/internal/ontology"
	"github.com/flexgateway/flexgateway/internal/plugin"
	"github.com/flexgateway/flexgateway/internal/remediation"
	"github.com/flexgateway/flexgateway/internal/webhook"
)

// Server holds the control plane API dependencies and wires all handlers
// into a single HTTP handler.
type Server struct {
	pool               *pgxpool.Pool
	configStore        *config.ConfigStore
	store              *Store
	version            string
	startTime          time.Time
	billingHandler     *BillingHandler
	mutationMiddleware func(http.Handler) http.Handler
	authorizer         authz.Authorizer

	// Autonomous ops subsystems (Phase 10)
	healingStore    healing.Store
	healingPipeline *healing.Pipeline
	goldenStore     golden.Store
	goldenApplier   *golden.Applier
	guardrailStore  guardrail.Store
	guardrailEngine *guardrail.Engine
	compChecker     *compliance.Checker

	// Compliance engine subsystems (Phase v08-09)
	complianceEngine  compliance.ComplianceEngine
	cascadeErasureSvc ErasureRunner
}

// NewServer creates a control plane Server. The pool may be nil for testing
// (handlers that need DB access will return errors).
func NewServer(pool *pgxpool.Pool, version string, startTime time.Time) *Server {
	s := &Server{
		pool:      pool,
		version:   version,
		startTime: startTime,
		// Default to StubAuthorizer (fail-closed for unauthenticated, allow for authenticated org members).
		authorizer: authz.NewStubAuthorizer(slog.Default()),
	}
	if pool != nil {
		s.configStore = config.NewConfigStore(pool)
		s.store = NewStore(pool)
		// Wire the mutation interceptor for immutable audit logging of config changes.
		immutableLogger := audit.NewImmutableLogger(pool)
		diffComputer := audit.NewDiffComputer()
		s.mutationMiddleware = audit.NewMutationInterceptor(immutableLogger, diffComputer)

		// Phase 10: Autonomous ops subsystems.
		s.healingStore = healing.NewPGStore(pool)
		s.healingPipeline = healing.NewPipeline(s.healingStore, healing.NewDefaultExecutor(), nil)
		s.goldenStore = golden.NewPGStore(pool)
		s.goldenApplier = golden.NewApplier(s.goldenStore, &nopGoldenRouteCreator{})
		s.guardrailStore = guardrail.NewPGStore(pool)
		s.guardrailEngine = guardrail.NewEngine(s.guardrailStore)
		s.compChecker = compliance.NewChecker(
			s.guardrailEngine,
			s.guardrailStore,
			&nopRouteScanner{},
			compliance.DefaultConfig(),
		)

		// Phase v08-09: Compliance engine with live scores and cascade erasure.
		pgQ := compliance.NewPGQuerier(pool)
		pgP := compliance.NewPGEvidencePersister(pool)
		s.complianceEngine = compliance.NewComplianceEngine(pgQ, pgP)
		pgCQ := compliance.NewPGCascadeQuerier(pool)
		s.cascadeErasureSvc = compliance.NewCascadeErasureService(pgCQ)
	}
	// Initialize nop stores for test mode (no pool).
	if s.healingStore == nil {
		s.healingStore = &nopHealingStore{}
	}
	if s.goldenStore == nil {
		s.goldenStore = &nopGoldenStore{}
		s.goldenApplier = golden.NewApplier(s.goldenStore, &nopGoldenRouteCreator{})
	}
	if s.guardrailStore == nil {
		s.guardrailStore = &nopGuardrailStore{}
	}
	if s.healingPipeline == nil {
		s.healingPipeline = healing.NewPipeline(s.healingStore, healing.NewDefaultExecutor(), nil)
	}
	if s.complianceEngine == nil {
		s.complianceEngine = &nopComplianceEngine{}
	}
	if s.cascadeErasureSvc == nil {
		s.cascadeErasureSvc = &nopCascadeErasureService{}
	}

	s.billingHandler = s.newBillingHandler()
	return s
}

// StartBackgroundWorkers launches background goroutines for healing pipeline polling
// and continuous compliance checking. Returns when ctx is cancelled.
func (s *Server) StartBackgroundWorkers(ctx context.Context) error {
	if s.healingPipeline == nil || s.compChecker == nil {
		// No pool — skip background workers (test mode).
		<-ctx.Done()
		return ctx.Err()
	}
	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return s.healingPipeline.Run(ctx) })
	g.Go(func() error { return s.compChecker.Run(ctx, uuid.Nil) })
	return g.Wait()
}

// Handler returns an http.Handler with the chi router mounting all
// control plane endpoints under /api/v1/.
func (s *Server) Handler() http.Handler {
	r := chi.NewRouter()

	// Middleware stack.
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	// Health endpoint (no auth required — used by K8s probes and self-monitoring).
	r.Get("/healthz", s.handleHealthz)

	r.Route("/api/v1", func(r chi.Router) {
		// Stripe webhook endpoint: NO org context middleware (Stripe calls directly).
		if s.billingHandler != nil {
			r.Group(func(r chi.Router) {
				s.billingHandler.WebhookRoutes(r)
			})
		}

		// Billing plans endpoint: public, no auth required.
		if s.billingHandler != nil {
			r.Group(func(r chi.Router) {
				r.Get("/billing/plans", s.billingHandler.HandleListPlans)
			})
		}

		// GitHub webhook receiver: no org context (GitHub calls directly).
		// Signature validation is performed inside the handler.
		r.Group(func(r chi.Router) {
			ghHandler := cpgithub.NewHandler(s.pool, slog.Default())
			r.Post("/webhooks/github", ghHandler.HandleWebhook)
		})

		// Portal routes: external consumer endpoints — no org context header (consumers auth via JWT).
		// Portal consumer identity is injected by PortalJWTMiddleware (stub: allows all for dev).
		r.Group(func(r chi.Router) {
			r.Use(PortalConsumerMiddleware)
			r.Route("/portal", func(r chi.Router) {
				// Consumer dashboard: usage, keys, key rotation.
				dashHandler := NewPortalDashboardHandler(
					&nopPortalTraceStore{},
					&nopPortalKeyStore{},
				)
				dashHandler.Routes(r)

				// Team management with OpenFGA RBAC.
				teamsHandler := NewPortalTeamsHandler(
					&nopPortalTeamStore{},
					s.authorizer,
				)
				teamsHandler.Routes(r)

				// Webhook management + test-fire.
				webhooksHandler := NewPortalWebhooksHandler(&nopPortalWebhookStore{})
				webhooksHandler.Routes(r)
			})
		})

		// SCIM 2.0 provisioning: uses OrgContext + SCIM bearer token auth (not standard API auth).
		r.Group(func(r chi.Router) {
			r.Use(OrgContextMiddleware)
			scimHandler := s.newSCIMHandler()
			r.Route("/scim/v2", scimHandler.Routes)
		})

		// All other endpoints require org context.
		r.Group(func(r chi.Router) {
			r.Use(OrgContextMiddleware)

			// Per-request authorization: enforces Authorizer.Check on all mutations.
			// Applied before mutation interceptor so unauthorized requests are never audited.
			r.Use(PerRequestAuthzMiddleware(s.authorizer))

			// Mutation interceptor: audits all successful POST/PUT/PATCH/DELETE.
			if s.mutationMiddleware != nil {
				r.Use(s.mutationMiddleware)
			}

			// Status endpoint.
			statusDB := s.newStatusDB()
			statusHandler := NewStatusHandler(statusDB, s.version, s.startTime)
			statusHandler.Routes(r)

			// Route CRUD.
			routeHandler := s.newRouteHandler()
			r.Route("/routes", func(r chi.Router) {
				routeHandler.Routes(r)

				// API version history + canary config (nested under route).
				apiVersionHandler := s.newAPIVersionHandler()
				r.Route("/{id}/versions", apiVersionHandler.Routes)
				r.Route("/{id}/canary", apiVersionHandler.CanaryRoutes)
			})

			// Backend CRUD.
			backendHandler := s.newBackendHandler()
			r.Route("/backends", backendHandler.Routes)

			// Consumer & API Key CRUD.
			consumerHandler := s.newConsumerHandler()
			r.Route("/consumers", consumerHandler.Routes)

			// AI model and token budget CRUD.
			aiHandler := s.newAIHandler()
			aiHandler.Routes(r)

			// Config version history and rollback.
			configVersionHandler := s.newConfigVersionHandler()
			r.Route("/config", configVersionHandler.Routes)

			// Webhook endpoint management.
			webhookHandler := s.newWebhookHandler()
			r.Route("/webhooks", webhookHandler.Routes)

			// Environment management.
			envHandler := s.newEnvironmentHandler()
			r.Route("/environments", envHandler.Routes)

			// Agent CRUD and audit trail.
			RegisterAgentRoutes(r, s.newAgentHandler())

			// Plugin CRUD.
			RegisterPluginRoutes(r, s.newPluginStore())

			// Ontology graph query endpoints.
			if s.pool != nil {
				ageStore := ontology.NewAGEStore(s.pool)
				shadowDetector := ontology.NewShadowDetector(ageStore)
				graphSvc := ontology.NewGraphQueryServiceWithShadow(ageStore, shadowDetector)
				RegisterGraphRoutes(r, graphSvc)
			}

			// Import (OpenAPI upload, preview, apply).
			importHandler := s.newImportHandler()
			r.Route("/import", func(r chi.Router) {
				r.Post("/preview", importHandler.HandlePreview)
				r.Post("/apply", importHandler.HandleApply)
			})

			// SSO configuration and login/callback.
			ssoHandler := s.newSSOHandler()
			r.Route("/sso", ssoHandler.Routes)

			// Billing endpoints (subscription, subscribe, portal).
			if s.billingHandler != nil {
				r.Route("/billing", s.billingHandler.Routes)
			}

			// Partner and marketplace listing management.
			partnerHandler := s.newPartnerHandler()
			r.Route("/partners", func(r chi.Router) {
				partnerHandler.PartnerRoutes(r)

				// Revenue and payout endpoints nested under partners.
				revenueHandler := s.newRevenueHandler()
				revenueHandler.RevenueRoutes(r)
			})
			r.Route("/marketplace", partnerHandler.MarketplaceRoutes)

			// API product marketplace: partner registration, product submission, and approval.
			// POST /partner/register is open (no auth); product and analytics routes use partner JWT.
			ppHandler := s.newPartnerProductHandler()
			r.Post("/partner/register", ppHandler.handlePartnerRegister)
			r.Group(func(r chi.Router) {
				r.Get("/partner/me", ppHandler.handlePartnerMe)
				r.Post("/partner/products", ppHandler.handlePartnerProductSubmit)
				r.Get("/partner/products", ppHandler.handlePartnerProductList)
				r.Get("/partner/analytics", ppHandler.handlePartnerAnalytics)
			})
			// Operator-only: approve partner API product (uses existing operator auth from OrgContextMiddleware).
			r.Post("/partner/products/{id}/approve", ppHandler.handlePartnerProductApprove)

			// Audit log export and chain verification.
			auditHandler := s.newAuditHandler()
			auditHandler.Routes(r)

			// Security status endpoint.
			securityHandler := s.newSecurityHandler()
			securityHandler.Routes(r)

			// Compliance dashboard endpoints.
			complianceHandler := s.newComplianceHandler()
			r.Route("/compliance", complianceHandler.Routes)

			// Approval workflow for high-risk agent actions.
			approvalHandler := NewApprovalHandler(governance.NewMemoryApprovalStore(), slog.Default())
			approvalHandler.Register(r)

			// A2A trust policy management.
			a2aPolicyHandler := NewA2APolicyHandler(a2a.NewInMemoryTrustStore(), slog.Default())
			a2aPolicyHandler.Register(r)

			// Remediation action catalog (read-only registry; Phase 10 adds execution).
			RegisterRemediationRoutes(r, remediation.NewRegistry())

			// Phase 10: Autonomous ops — healing pipeline, golden paths, guardrails, compliance.
			RegisterHealingRoutes(r, s.healingStore, s.healingPipeline)
			RegisterGoldenRoutes(r, s.goldenStore, s.goldenApplier)
			RegisterGuardrailRoutes(r, s.guardrailStore)
			RegisterComplianceRoutes(r, s.guardrailStore)

			// Phase v08-09: Compliance engine — live framework scores, evidence, erasure.
			{
				var evidenceStore EvidenceReader = &nopEvidenceStore{}
				if s.pool != nil {
					evidenceStore = compliance.NewPGEvidenceStore(s.pool)
				}
				RegisterComplianceEngineRoutes(r, s.complianceEngine, s.cascadeErasureSvc, evidenceStore)
			}

			// Real Postgres-backed notification endpoints (replaces stub /notifications route).
			var notifStore *notification.Store
			if s.pool != nil {
				notifStore = notification.NewStore(s.pool)
			}
			RegisterRealNotificationRoutes(r, notifStore)

			// Platform OTel export config and self-monitoring.
			r.Get("/platform/otel-config", s.handleGetOtelConfig)
			r.Put("/platform/otel-config", s.handlePutOtelConfig)
			r.Get("/platform/self-monitoring", s.handleGetSelfMonitoring)

			// Federation cluster management and config sync.
			federationMgr := newInMemoryFederationManager()
			federationSyncer := &nopFederationSyncer{}
			federationHdlr := newFederationHandler(federationMgr, federationSyncer)
			federationHdlr.RegisterFederationRoutes(r)

			// Governance scorecards, naming analysis, agent cards, feature flags.
			{
				scorecardSvc := governance.NewScorecardService(&nopScorecardStore{})
				namingAnalyzer := governance.NewNamingAnalyzerService(&nopSpecReader{})
				agentCardStore := newInMemoryAgentCardStore()
				flagCRUDStore := newInMemoryFlagCRUDStore()
				govHdlr := NewGovernanceHandler(scorecardSvc, namingAnalyzer, agentCardStore, flagCRUDStore)
				govHdlr.RegisterGovernanceRoutes(r)
			}

			// Stub endpoints for features without full backend yet.
			// Returns empty data so the portal doesn't spam 404 errors.
			// Note: /notifications route is now real (above); stubs cover announcements,
			// insights, traffic, billing, SLOs, and audit.
			RegisterNotificationStubRoutes(r)
		})
	})

	return r
}

// handleHealthz returns JSON health status with postgres and age dependency probes.
// Returns 200 if all healthy, 503 if postgres is down.
func (s *Server) handleHealthz(w http.ResponseWriter, r *http.Request) {
	type depStatus struct {
		Status  string `json:"status"`
		Latency string `json:"latency_ms,omitempty"`
		Detail  string `json:"detail,omitempty"`
	}
	type healthResp struct {
		Status       string               `json:"status"`
		Dependencies map[string]depStatus `json:"dependencies"`
	}

	deps := make(map[string]depStatus)
	overall := "ok"

	if s.pool != nil {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		start := time.Now()
		_, err := s.pool.Exec(ctx, "SELECT 1")
		latency := time.Since(start)
		if err != nil {
			deps["postgres"] = depStatus{Status: "down", Detail: "connection failed"}
			overall = "down"
		} else {
			deps["postgres"] = depStatus{
				Status:  "ok",
				Latency: fmt.Sprintf("%d", latency.Milliseconds()),
			}
		}

		// AGE extension probe (non-critical: degraded, not down)
		ageCtx, ageCancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer ageCancel()
		var extVer string
		ageErr := s.pool.QueryRow(ageCtx,
			"SELECT extversion FROM pg_extension WHERE extname='age'",
		).Scan(&extVer)
		if ageErr != nil {
			deps["age"] = depStatus{Status: "degraded", Detail: "extension not available"}
			if overall == "ok" {
				overall = "degraded"
			}
		} else {
			deps["age"] = depStatus{Status: "ok", Detail: extVer}
		}
	}

	deps["plugins"] = depStatus{Status: "ok"}

	resp := healthResp{Status: overall, Dependencies: deps}
	w.Header().Set("Content-Type", "application/json")
	if overall == "down" {
		w.WriteHeader(http.StatusServiceUnavailable)
	} else {
		w.WriteHeader(http.StatusOK)
	}
	json.NewEncoder(w).Encode(resp) //nolint:errcheck
}

// PortalConsumerMiddleware injects a stub PortalConsumer into the request context.
// In production this would validate the consumer JWT from the Authorization header.
// For now it allows all requests (solo dev mode) with a nil consumer ID — handlers
// that need a real consumer ID will return 401 if the context consumer is zero-value.
// Replace this with JWT validation when the portal auth flow is fully wired.
func PortalConsumerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// In dev/test mode, forward without consumer identity — handlers check ok flag.
		// Production: parse Bearer token, validate JWT, extract consumer claims.
		next.ServeHTTP(w, r)
	})
}

// OrgContextMiddleware extracts the organization ID from the X-Organization-ID header
// and injects it into the request context. Returns 400 if the header is missing or invalid.
// This is a transitional implementation -- Phase 2 replaces this with Zitadel token claims.
func OrgContextMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		orgHeader := r.Header.Get("X-Organization-ID")
		if orgHeader == "" {
			http.Error(w, `{"error":"X-Organization-ID header is required"}`, http.StatusBadRequest)
			return
		}

		orgID, err := uuid.Parse(orgHeader)
		if err != nil || orgID == uuid.Nil {
			http.Error(w, `{"error":"X-Organization-ID must be a valid non-nil UUID"}`, http.StatusBadRequest)
			return
		}

		ctx := config.ContextWithOrg(r.Context(), orgID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// newStatusDB returns a StatusDB backed by the pool, or a nop for testing.
func (s *Server) newStatusDB() StatusDB {
	if s.pool != nil {
		return &poolStatusDB{pool: s.pool}
	}
	return &nopStatusDB{}
}

// newRouteHandler creates a RouteHandler wired to the appropriate stores.
func (s *Server) newRouteHandler() *RouteHandler {
	if s.configStore != nil && s.store != nil {
		return NewRouteHandler(s.configStore, s.store)
	}
	return NewRouteHandler(&nopRouteConfigStore{}, &nopRouteStore{})
}

// newBackendHandler creates a BackendHandler wired to the appropriate stores.
func (s *Server) newBackendHandler() *BackendHandler {
	if s.configStore != nil && s.store != nil {
		return NewBackendHandler(s.configStore, s.store)
	}
	return NewBackendHandler(&nopBackendConfigStore{}, &nopBackendStore{})
}

// newConsumerHandler creates a ConsumerHandler wired to the appropriate stores.
func (s *Server) newConsumerHandler() *ConsumerHandler {
	if s.configStore != nil && s.store != nil {
		return NewConsumerHandler(s.configStore, s.store)
	}
	return NewConsumerHandler(&nopConsumerConfigStore{}, &nopConsumerStore{})
}

// newPluginStore creates a PluginStoreInterface wired to the pool, or a nop for testing.
func (s *Server) newPluginStore() PluginStoreInterface {
	if s.pool != nil {
		return plugin.NewPostgresStore(s.pool)
	}
	return &nopPluginStore{}
}

// newAIHandler creates an AIHandler wired to the store.
func (s *Server) newAIHandler() *AIHandler {
	if s.store != nil {
		return NewAIHandler(s.store)
	}
	return NewAIHandler(&nopAIStore{})
}

// newConfigVersionHandler creates a ConfigVersionHandler wired to the store.
func (s *Server) newConfigVersionHandler() *ConfigVersionHandler {
	if s.store != nil {
		return NewConfigVersionHandler(s.store)
	}
	return NewConfigVersionHandler(&nopConfigVersionStore{})
}

// newWebhookHandler creates a WebhookHandler wired to the webhook store.
func (s *Server) newWebhookHandler() *WebhookHandler {
	if s.pool != nil {
		return NewWebhookHandler(webhook.NewStore(s.pool))
	}
	return NewWebhookHandler(&nopWebhookStore{})
}

// newEnvironmentHandler creates an EnvironmentHandler wired to the store.
func (s *Server) newEnvironmentHandler() *EnvironmentHandler {
	if s.store != nil {
		return NewEnvironmentHandler(s.store)
	}
	return NewEnvironmentHandler(&nopEnvironmentStore{})
}

// newAPIVersionHandler creates an APIVersionHandler wired to the store.
func (s *Server) newAPIVersionHandler() *APIVersionHandler {
	if s.store != nil {
		return NewAPIVersionHandler(s.store)
	}
	return NewAPIVersionHandler(&nopAPIVersionStore{})
}

// newImportHandler creates an ImportHandler wired to the route and backend config stores.
func (s *Server) newImportHandler() *ImportHandler {
	if s.configStore != nil {
		return NewImportHandler(s.configStore, s.configStore)
	}
	return NewImportHandler(&nopRouteConfigStore{}, &nopBackendConfigStore{})
}

// newAgentHandler creates an AgentHandler wired to the agent store and audit logger.
func (s *Server) newAgentHandler() *AgentHandler {
	if s.pool != nil {
		agentStore := NewAgentStore(s.pool)
		auditLogger := audit.NewAgentAuditLogger(s.pool)
		return NewAgentHandler(agentStore, auditLogger)
	}
	return NewAgentHandler(&nopAgentStore{}, &nopAuditLogger{})
}

// newSCIMHandler creates a SCIMHandler with nop stores (production wiring will use real stores).
func (s *Server) newSCIMHandler() *SCIMHandler {
	scimServer := identity.NewSCIMServer(&nopSCIMUserStore{}, &nopSCIMGroupStore{}, &nopSCIMTokenValidator{})
	return NewSCIMHandler(scimServer)
}

// nopSCIMUserStore is a no-op SCIM user store for testing.
type nopSCIMUserStore struct{}

func (n *nopSCIMUserStore) ListUsers(_ uuid.UUID, _ *identity.SCIMFilter, _ int, _ int) ([]identity.SCIMUser, int, error) {
	return nil, 0, nil
}
func (n *nopSCIMUserStore) GetUser(_ uuid.UUID, _ string) (*identity.SCIMUser, error) {
	return nil, ErrSSONotConfigured
}
func (n *nopSCIMUserStore) CreateUser(_ uuid.UUID, u identity.SCIMUser) (*identity.SCIMUser, error) {
	return &u, nil
}
func (n *nopSCIMUserStore) ReplaceUser(_ uuid.UUID, _ string, u identity.SCIMUser) (*identity.SCIMUser, error) {
	return &u, nil
}
func (n *nopSCIMUserStore) DeleteUser(_ uuid.UUID, _ string) error { return nil }

// nopSCIMGroupStore is a no-op SCIM group store for testing.
type nopSCIMGroupStore struct{}

func (n *nopSCIMGroupStore) ListGroups(_ uuid.UUID, _ *identity.SCIMFilter, _ int, _ int) ([]identity.SCIMGroup, int, error) {
	return nil, 0, nil
}
func (n *nopSCIMGroupStore) GetGroup(_ uuid.UUID, _ string) (*identity.SCIMGroup, error) {
	return nil, ErrSSONotConfigured
}
func (n *nopSCIMGroupStore) CreateGroup(_ uuid.UUID, g identity.SCIMGroup) (*identity.SCIMGroup, error) {
	return &g, nil
}
func (n *nopSCIMGroupStore) ReplaceGroup(_ uuid.UUID, _ string, g identity.SCIMGroup) (*identity.SCIMGroup, error) {
	return &g, nil
}
func (n *nopSCIMGroupStore) DeleteGroup(_ uuid.UUID, _ string) error { return nil }

// nopSCIMTokenValidator always rejects tokens.
type nopSCIMTokenValidator struct{}

func (n *nopSCIMTokenValidator) ValidateSCIMToken(_ uuid.UUID, _ string) bool { return false }

// newSSOHandler creates an SSOHandler wired to a config store.
func (s *Server) newSSOHandler() *SSOHandler {
	if s.pool != nil {
		return NewSSOHandler(&nopSSOConfigStore{})
	}
	return NewSSOHandler(&nopSSOConfigStore{})
}

// nopSSOConfigStore is a no-op SSO config store for testing.
type nopSSOConfigStore struct{}

func (n *nopSSOConfigStore) GetSSOConfig(_ uuid.UUID) (*identity.SSOConfig, error) {
	return nil, ErrSSONotConfigured
}

func (n *nopSSOConfigStore) UpsertSSOConfig(_ uuid.UUID, _ identity.SSOConfig) error {
	return nil
}

func (n *nopSSOConfigStore) DeleteSSOConfig(_ uuid.UUID) error {
	return nil
}

// newBillingHandler creates a BillingHandler wired to PlanStore and StripeClient.
// Returns a handler with nop stores when billing is not configured (no Stripe keys).
func (s *Server) newBillingHandler() *BillingHandler {
	planStore := billing.NewPlanStore(s.pool)
	// StripeClient requires env vars; created with empty strings for now.
	// Production wiring will pass real keys from config.
	stripeClient := billing.NewStripeClient("", "", nil)
	return NewBillingHandler(planStore, stripeClient)
}

// newSecurityHandler creates a SecurityHandler with a static provider.
// Production wiring will use a live provider backed by config and audit stores.
func (s *Server) newSecurityHandler() *SecurityHandler {
	return NewSecurityHandler(&staticSecurityProvider{})
}

// newComplianceHandler creates a ComplianceHandler with SOC 2 and GDPR evaluators.
// Uses nop probers; production wiring will supply live probers.
func (s *Server) newComplianceHandler() *ComplianceHandler {
	soc2Set := compliance.NewSOC2ControlSet(&nopSystemProber{})
	gdprSet := compliance.NewGDPRControlSet(&nopGDPRProber{})
	evaluator := newMultiEvaluator(soc2Set, gdprSet)
	return NewComplianceHandler(evaluator, 5*time.Minute)
}

// nopSystemProber implements compliance.SystemProber for default wiring.
type nopSystemProber struct{}

func (n *nopSystemProber) AuthBlockEnabled(_ context.Context) bool          { return false }
func (n *nopSystemProber) JWTOrAPIKeyConfigured(_ context.Context) bool     { return false }
func (n *nopSystemProber) RBACActive(_ context.Context) bool                { return false }
func (n *nopSystemProber) OTelExportersConfigured(_ context.Context) bool   { return false }
func (n *nopSystemProber) AnomalyDetectionActive(_ context.Context) bool    { return false }
func (n *nopSystemProber) ConfigVersioningEnabled(_ context.Context) bool   { return false }
func (n *nopSystemProber) AuditLogForConfigChanges(_ context.Context) bool  { return false }

// nopGDPRProber implements compliance.GDPRProber for default wiring.
type nopGDPRProber struct{}

func (n *nopGDPRProber) ResidencyRoutingConfigured(_ context.Context) bool { return false }
func (n *nopGDPRProber) ErasureEndpointRegistered(_ context.Context) bool  { return false }
func (n *nopGDPRProber) AuditLoggingActive(_ context.Context) bool         { return false }

// newPartnerProductHandler creates a PartnerProductHandler wired to the PartnerStore.
func (s *Server) newPartnerProductHandler() *PartnerProductHandler {
	if s.pool != nil {
		return NewPartnerProductHandler(marketplace.NewPartnerStore(s.pool))
	}
	return NewPartnerProductHandler(&nopPartnerProductStore{})
}

// newPartnerHandler creates a PartnerHandler wired to the marketplace store.
func (s *Server) newPartnerHandler() *PartnerHandler {
	if s.pool != nil {
		return NewPartnerHandler(marketplace.NewStore(s.pool))
	}
	return NewPartnerHandler(&nopMarketplaceStore{})
}

// newRevenueHandler creates a RevenueHandler with a nop service.
// Production wiring will supply a real service backed by marketplace stores and Stripe.
func (s *Server) newRevenueHandler() *RevenueHandler {
	return NewRevenueHandler(&nopRevenueService{})
}

// nopRouteScanner is a no-op RouteScanner used when pool is nil.
type nopRouteScanner struct{}

func (n *nopRouteScanner) ScanRoutes(_ context.Context, _ uuid.UUID) ([]guardrail.RouteConfig, error) {
	return nil, nil
}

// nopHealingStore is a no-op healing.Store used when pool is nil.
type nopHealingStore struct{}

func (n *nopHealingStore) Save(_ context.Context, _ *healing.Event) error   { return nil }
func (n *nopHealingStore) Get(_ context.Context, _ uuid.UUID) (*healing.Event, error) {
	return nil, domain.ErrNotFound
}
func (n *nopHealingStore) UpdateState(_ context.Context, _ uuid.UUID, _ healing.PipelineState) error {
	return nil
}
func (n *nopHealingStore) SetApproved(_ context.Context, _ uuid.UUID, _ uuid.UUID) error { return nil }
func (n *nopHealingStore) SetCompleted(_ context.Context, _ uuid.UUID) error             { return nil }
func (n *nopHealingStore) SetFailed(_ context.Context, _ uuid.UUID, _ string) error      { return nil }
func (n *nopHealingStore) SetLearned(_ context.Context, _ uuid.UUID) error               { return nil }
func (n *nopHealingStore) ListPending(_ context.Context, _ uuid.UUID) ([]healing.Event, error) {
	return nil, nil
}

// nopGoldenStore is a no-op golden.Store used when pool is nil.
type nopGoldenStore struct{}

func (n *nopGoldenStore) Get(_ context.Context, _ uuid.UUID, _ string) (*golden.Template, error) {
	return nil, domain.ErrNotFound
}
func (n *nopGoldenStore) List(_ context.Context, _ uuid.UUID) ([]golden.Template, error) {
	return nil, nil
}
func (n *nopGoldenStore) Create(_ context.Context, _ *golden.Template) error { return nil }
func (n *nopGoldenStore) Delete(_ context.Context, _ uuid.UUID, _ uuid.UUID) error {
	return domain.ErrNotFound
}

// nopGuardrailStore is a no-op guardrail.Store used when pool is nil.
type nopGuardrailStore struct{}

func (n *nopGuardrailStore) ListEnabled(_ context.Context, _ uuid.UUID) ([]guardrail.Guardrail, error) {
	return nil, nil
}
func (n *nopGuardrailStore) SaveViolation(_ context.Context, _ *guardrail.ViolationRecord) error {
	return nil
}
func (n *nopGuardrailStore) ResolveViolation(_ context.Context, _ uuid.UUID, _ uuid.UUID) error {
	return nil
}
func (n *nopGuardrailStore) ListViolations(_ context.Context, _ uuid.UUID, _ bool) ([]guardrail.ViolationRecord, error) {
	return nil, nil
}
func (n *nopGuardrailStore) Create(_ context.Context, _ *guardrail.Guardrail) error { return nil }
func (n *nopGuardrailStore) Delete(_ context.Context, _ uuid.UUID, _ uuid.UUID) error {
	return domain.ErrNotFound
}

// nopComplianceEngine is a no-op ComplianceEngine used when pool is nil.
type nopComplianceEngine struct{}

func (n *nopComplianceEngine) Evaluate(_ context.Context, fw compliance.Framework) (compliance.ComplianceReport, error) {
	return compliance.ComplianceReport{Framework: fw}, nil
}

func (n *nopComplianceEngine) GetReadiness(_ context.Context) (map[compliance.Framework]float64, error) {
	return map[compliance.Framework]float64{}, nil
}

func (n *nopComplianceEngine) StartScheduler(_ context.Context) error { return nil }

// nopCascadeErasureService is a no-op ErasureRunner used when pool is nil.
type nopCascadeErasureService struct{}

func (n *nopCascadeErasureService) Erase(_ context.Context, consumerID string) (compliance.CascadeErasureReport, error) {
	return compliance.CascadeErasureReport{ConsumerID: consumerID}, nil
}

// nopEvidenceStore is a no-op EvidenceReader used when pool is nil or for route registration.
type nopEvidenceStore struct{}

func (n *nopEvidenceStore) GetEvidence(_ context.Context, _ compliance.Framework, _ int) ([]compliance.EngineControlResult, error) {
	return nil, nil
}
