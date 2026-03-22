package controlplane

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/identity"
)

// SCIMHandler wires the SCIM 2.0 server into the control plane API.
type SCIMHandler struct {
	scim *identity.SCIMServer
}

// NewSCIMHandler creates a SCIMHandler wrapping a SCIM server.
func NewSCIMHandler(scim *identity.SCIMServer) *SCIMHandler {
	return &SCIMHandler{scim: scim}
}

// Routes mounts SCIM 2.0 endpoints under /scim/v2/.
// These routes use SCIM-specific bearer token auth, not the standard OrgContext auth.
func (h *SCIMHandler) Routes(r chi.Router) {
	// Discovery endpoints (no auth required per SCIM spec).
	r.Get("/ServiceProviderConfig", h.scim.HandleServiceProviderConfig())
	r.Get("/ResourceTypes", h.scim.HandleResourceTypes())
	r.Get("/Schemas", h.scim.HandleSchemas())

	// User endpoints.
	r.Get("/Users", h.withOrgSCIM(func(orgID uuid.UUID) http.HandlerFunc {
		return h.scim.HandleListUsers(orgID)
	}))
	r.Post("/Users", h.withOrgSCIM(func(orgID uuid.UUID) http.HandlerFunc {
		return h.scim.HandleCreateUser(orgID)
	}))
	r.Get("/Users/{userID}", h.withOrgSCIMID("userID", func(orgID uuid.UUID, id string) http.HandlerFunc {
		return h.scim.HandleGetUser(orgID, id)
	}))
	r.Put("/Users/{userID}", h.withOrgSCIMID("userID", func(orgID uuid.UUID, id string) http.HandlerFunc {
		return h.scim.HandleReplaceUser(orgID, id)
	}))
	r.Patch("/Users/{userID}", h.withOrgSCIMID("userID", func(orgID uuid.UUID, id string) http.HandlerFunc {
		return h.scim.HandlePatchUser(orgID, id)
	}))
	r.Delete("/Users/{userID}", h.withOrgSCIMID("userID", func(orgID uuid.UUID, id string) http.HandlerFunc {
		return h.scim.HandleDeleteUser(orgID, id)
	}))

	// Group endpoints.
	r.Get("/Groups", h.withOrgSCIM(func(orgID uuid.UUID) http.HandlerFunc {
		return h.scim.HandleListGroups(orgID)
	}))
	r.Post("/Groups", h.withOrgSCIM(func(orgID uuid.UUID) http.HandlerFunc {
		return h.scim.HandleCreateGroup(orgID)
	}))
	r.Get("/Groups/{groupID}", h.withOrgSCIMID("groupID", func(orgID uuid.UUID, id string) http.HandlerFunc {
		return h.scim.HandleGetGroup(orgID, id)
	}))
	r.Put("/Groups/{groupID}", h.withOrgSCIMID("groupID", func(orgID uuid.UUID, id string) http.HandlerFunc {
		return h.scim.HandleReplaceGroup(orgID, id)
	}))
	r.Patch("/Groups/{groupID}", h.withOrgSCIMID("groupID", func(orgID uuid.UUID, id string) http.HandlerFunc {
		return h.scim.HandlePatchGroup(orgID, id)
	}))
	r.Delete("/Groups/{groupID}", h.withOrgSCIMID("groupID", func(orgID uuid.UUID, id string) http.HandlerFunc {
		return h.scim.HandleDeleteGroup(orgID, id)
	}))
}

// withOrgSCIM extracts the org ID from context and calls the handler factory.
func (h *SCIMHandler) withOrgSCIM(fn func(uuid.UUID) http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID, err := config.OrgFromContext(r.Context())
		if err != nil {
			identity.WriteSCIMError(w, http.StatusBadRequest, "organization context required")
			return
		}
		fn(orgID)(w, r)
	}
}

// withOrgSCIMID extracts org ID and a URL parameter, then calls the handler factory.
func (h *SCIMHandler) withOrgSCIMID(param string, fn func(uuid.UUID, string) http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		orgID, err := config.OrgFromContext(r.Context())
		if err != nil {
			identity.WriteSCIMError(w, http.StatusBadRequest, "organization context required")
			return
		}
		id := chi.URLParam(r, param)
		fn(orgID, id)(w, r)
	}
}
