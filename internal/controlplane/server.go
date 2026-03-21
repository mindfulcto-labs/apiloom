// Package controlplane provides the control plane REST API server
// that manages routes, backends, consumers, AI models, and token budgets.
package controlplane

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/plugin"
)

// Server holds the control plane API dependencies and wires all handlers
// into a single HTTP handler.
type Server struct {
	pool        *pgxpool.Pool
	configStore *config.ConfigStore
	store       *Store
	version     string
	startTime   time.Time
}

// NewServer creates a control plane Server. The pool may be nil for testing
// (handlers that need DB access will return errors).
func NewServer(pool *pgxpool.Pool, version string, startTime time.Time) *Server {
	s := &Server{
		pool:      pool,
		version:   version,
		startTime: startTime,
	}
	if pool != nil {
		s.configStore = config.NewConfigStore(pool)
		s.store = NewStore(pool)
	}
	return s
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

	r.Route("/api/v1", func(r chi.Router) {
		// Status endpoint.
		statusDB := s.newStatusDB()
		statusHandler := NewStatusHandler(statusDB, s.version, s.startTime)
		statusHandler.Routes(r)

		// Route CRUD.
		routeHandler := s.newRouteHandler()
		r.Route("/routes", routeHandler.Routes)

		// Backend CRUD.
		backendHandler := s.newBackendHandler()
		r.Route("/backends", backendHandler.Routes)

		// Consumer & API Key CRUD.
		consumerHandler := s.newConsumerHandler()
		r.Route("/consumers", consumerHandler.Routes)

		// AI model and token budget CRUD.
		aiHandler := s.newAIHandler()
		aiHandler.Routes(r)

		// Plugin CRUD.
		RegisterPluginRoutes(r, s.newPluginStore())
	})

	return r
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
