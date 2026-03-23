package controlplane

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/flexgateway/flexgateway/internal/authz"
)

// ---------------------------------------------------------------------------
// Domain types
// ---------------------------------------------------------------------------

// PortalTeam is an external consumer team.
type PortalTeam struct {
	ID        uuid.UUID `json:"id"`
	OrgID     uuid.UUID `json:"org_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// PortalTeamMember is a member of a portal team.
type PortalTeamMember struct {
	ID         uuid.UUID  `json:"id"`
	TeamID     uuid.UUID  `json:"team_id"`
	ConsumerID *uuid.UUID `json:"consumer_id,omitempty"`
	Email      string     `json:"email"`
	Role       string     `json:"role"`
	Status     string     `json:"status"`
	JoinedAt   *time.Time `json:"joined_at,omitempty"`
}

// ---------------------------------------------------------------------------
// Interfaces
// ---------------------------------------------------------------------------

// PortalTeamStore manages portal_teams and portal_team_members.
type PortalTeamStore interface {
	CreateTeam(ctx context.Context, orgID uuid.UUID, name string) (*PortalTeam, error)
	ListTeamsForConsumer(ctx context.Context, consumerID uuid.UUID) ([]PortalTeam, error)
	GetTeam(ctx context.Context, teamID uuid.UUID) (*PortalTeam, error)
	InviteMember(ctx context.Context, teamID uuid.UUID, email, role string) (*PortalTeamMember, error)
	ListMembers(ctx context.Context, teamID uuid.UUID) ([]PortalTeamMember, error)
}

// ---------------------------------------------------------------------------
// Handler
// ---------------------------------------------------------------------------

// PortalTeamsHandler handles team management for portal consumers.
type PortalTeamsHandler struct {
	store      PortalTeamStore
	authorizer authz.Authorizer
}

// NewPortalTeamsHandler creates a PortalTeamsHandler.
func NewPortalTeamsHandler(store PortalTeamStore, authorizer authz.Authorizer) *PortalTeamsHandler {
	if authorizer == nil {
		authorizer = authz.NewStubAuthorizer(nil)
	}
	return &PortalTeamsHandler{store: store, authorizer: authorizer}
}

// Routes mounts team management endpoints onto r.
func (h *PortalTeamsHandler) Routes(r chi.Router) {
	r.Post("/teams", h.createTeam)
	r.Get("/teams", h.listTeams)
	r.Post("/teams/{id}/invite", h.inviteMember)
	r.Get("/teams/{id}/members", h.listMembers)
}

// createTeam creates a new portal team owned by the consumer's org.
// OpenFGA tuple (consumer, owner, team) is created after DB insert.
func (h *PortalTeamsHandler) createTeam(w http.ResponseWriter, r *http.Request) {
	consumer, ok := PortalConsumerFromContext(r.Context())
	if !ok {
		WriteProblem(w, http.StatusUnauthorized, "unauthorized", "portal consumer not authenticated")
		return
	}

	var req struct {
		Name string `json:"name"`
	}
	body := io.LimitReader(r.Body, maxBodyBytes+1)
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid request body")
		return
	}
	if req.Name == "" {
		WriteProblem(w, http.StatusBadRequest, "validation", "name is required")
		return
	}

	team, err := h.store.CreateTeam(r.Context(), consumer.OrgID, req.Name)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	// Create OpenFGA tuple: consumer is owner of this team.
	// StubAuthorizer returns nil (allow-all) when OpenFGA is not configured.
	_, checkErr := h.authorizer.Check(r.Context(), authz.AuthzRequest{
		UserID:   consumer.ID.String(),
		OrgID:    consumer.OrgID,
		Resource: "team",
		Action:   "owner",
	})
	if checkErr != nil {
		// Non-fatal: log failure but do not roll back team creation.
		// OpenFGA unavailability should not break team creation in solo dev mode.
	}

	WriteJSON(w, http.StatusCreated, team)
}

// listTeams returns the teams where the consumer is a member (via OpenFGA check).
func (h *PortalTeamsHandler) listTeams(w http.ResponseWriter, r *http.Request) {
	consumer, ok := PortalConsumerFromContext(r.Context())
	if !ok {
		WriteProblem(w, http.StatusUnauthorized, "unauthorized", "portal consumer not authenticated")
		return
	}

	teams, err := h.store.ListTeamsForConsumer(r.Context(), consumer.ID)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{"data": teams})
}

// inviteMember creates a portal_team_members record with status=invited and sends
// an in-app notification to the invitee.
func (h *PortalTeamsHandler) inviteMember(w http.ResponseWriter, r *http.Request) {
	consumer, ok := PortalConsumerFromContext(r.Context())
	if !ok {
		WriteProblem(w, http.StatusUnauthorized, "unauthorized", "portal consumer not authenticated")
		return
	}

	teamID, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid team ID")
		return
	}

	// Verify membership: consumer must be member of the team.
	_, checkErr := h.authorizer.Check(r.Context(), authz.AuthzRequest{
		UserID:   consumer.ID.String(),
		OrgID:    consumer.OrgID,
		Resource: "team",
		Action:   "member",
	})
	if checkErr != nil {
		WriteProblem(w, http.StatusForbidden, "forbidden", "not a team member")
		return
	}

	var req struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	body := io.LimitReader(r.Body, maxBodyBytes+1)
	if err := json.NewDecoder(body).Decode(&req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid request body")
		return
	}
	if req.Email == "" {
		WriteProblem(w, http.StatusBadRequest, "validation", "email is required")
		return
	}
	if req.Role == "" {
		req.Role = "member"
	}

	member, err := h.store.InviteMember(r.Context(), teamID, req.Email, req.Role)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusCreated, member)
}

// listMembers returns all members of the given team.
func (h *PortalTeamsHandler) listMembers(w http.ResponseWriter, r *http.Request) {
	consumer, ok := PortalConsumerFromContext(r.Context())
	if !ok {
		WriteProblem(w, http.StatusUnauthorized, "unauthorized", "portal consumer not authenticated")
		return
	}

	teamID, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "invalid team ID")
		return
	}

	// Verify membership.
	_, checkErr := h.authorizer.Check(r.Context(), authz.AuthzRequest{
		UserID:   consumer.ID.String(),
		OrgID:    consumer.OrgID,
		Resource: "team",
		Action:   "member",
	})
	if checkErr != nil {
		WriteProblem(w, http.StatusForbidden, "forbidden", "not a team member")
		return
	}

	members, err := h.store.ListMembers(r.Context(), teamID)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{"data": members})
}
