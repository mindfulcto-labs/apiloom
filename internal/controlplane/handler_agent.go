package controlplane

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"github.com/flexgateway/flexgateway/internal/audit"
	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/domain"
)

// AgentStoreInterface abstracts the AgentStore for handler testing.
type AgentStoreInterface interface {
	Create(ctx context.Context, agent *domain.Agent) error
	Get(ctx context.Context, id uuid.UUID) (*domain.Agent, error)
	GetByName(ctx context.Context, orgID uuid.UUID, name string) (*domain.Agent, error)
	List(ctx context.Context, filter AgentListFilter, params ListParams) (*PagedResponse[domain.Agent], error)
	Update(ctx context.Context, id uuid.UUID, req UpdateAgentRequest) (*domain.Agent, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, newStatus domain.AgentStatus) (*domain.Agent, error)
}

// AgentAuditInterface abstracts the audit logger for handler testing.
type AgentAuditInterface interface {
	RecordAgentAction(ctx context.Context, entry audit.AgentAuditEntry) error
	ListAuditTrail(ctx context.Context, params audit.AuditListParams) (*audit.AuditPage, error)
}

// AgentHandler handles HTTP requests for agent CRUD and audit operations.
type AgentHandler struct {
	store  AgentStoreInterface
	audit  AgentAuditInterface
}

// NewAgentHandler creates an AgentHandler with the given dependencies.
func NewAgentHandler(store AgentStoreInterface, auditLog AgentAuditInterface) *AgentHandler {
	return &AgentHandler{
		store: store,
		audit: auditLog,
	}
}

// RegisterAgentRoutes mounts agent endpoints onto the router.
func RegisterAgentRoutes(r chi.Router, h *AgentHandler) {
	r.Route("/agents", func(r chi.Router) {
		r.Post("/", h.create)
		r.Get("/", h.list)
		r.Get("/{id}", h.getByID)
		r.Put("/{id}", h.update)
		r.Post("/{id}/suspend", h.suspend)
		r.Post("/{id}/revoke", h.revoke)
		r.Get("/{id}/audit", h.auditTrail)
	})
}

// --- Request/Response types ---

// CreateAgentRequest is the request body for creating an agent.
type CreateAgentRequest struct {
	Name          string                `json:"name"`
	Description   string                `json:"description,omitempty"`
	OwnerID       uuid.UUID             `json:"owner_id"`
	Capabilities  []string              `json:"capabilities"`
	TrustLevel    domain.TrustLevel     `json:"trust_level"`
	Metadata      json.RawMessage       `json:"metadata,omitempty"`
	// AGT-01: Behavioral governance fields.
	AutonomyLevel domain.AutonomyLevel  `json:"autonomy_level,omitempty"`
	MaxCallDepth  int                   `json:"max_call_depth,omitempty"`
	AllowedTools  []string              `json:"allowed_tools,omitempty"`
}

// Validate checks required fields.
func (r CreateAgentRequest) Validate() error {
	if len(r.Name) < 3 || len(r.Name) > 255 {
		return fmt.Errorf("name must be between 3 and 255 characters")
	}
	if r.OwnerID == uuid.Nil {
		return fmt.Errorf("owner_id is required")
	}
	if r.Capabilities == nil {
		return fmt.Errorf("capabilities must not be nil")
	}
	if !domain.ValidTrustLevels()[r.TrustLevel] {
		return fmt.Errorf("invalid trust level %q", r.TrustLevel)
	}
	return nil
}

// AgentResponse is the API response DTO for an agent.
type AgentResponse struct {
	ID            uuid.UUID             `json:"id"`
	OrgID         uuid.UUID             `json:"org_id"`
	Name          string                `json:"name"`
	Description   string                `json:"description,omitempty"`
	OwnerID       uuid.UUID             `json:"owner_id"`
	Capabilities  []string              `json:"capabilities"`
	TrustLevel    domain.TrustLevel     `json:"trust_level"`
	Status        domain.AgentStatus    `json:"status"`
	Metadata      json.RawMessage       `json:"metadata,omitempty"`
	// AGT-01: Behavioral governance fields.
	AutonomyLevel domain.AutonomyLevel  `json:"autonomy_level"`
	MaxCallDepth  int                   `json:"max_call_depth"`
	AllowedTools  []string              `json:"allowed_tools,omitempty"`
	CreatedAt     time.Time             `json:"created_at"`
	UpdatedAt     time.Time             `json:"updated_at"`
}

// AgentCreateResponse wraps the agent response with the one-time API key.
type AgentCreateResponse struct {
	Agent  AgentResponse `json:"agent"`
	APIKey string        `json:"api_key"`
}

// agentResponseFromDomain maps a domain Agent to an API response.
func agentResponseFromDomain(a domain.Agent) AgentResponse {
	return AgentResponse{
		ID:            a.ID,
		OrgID:         a.OrgID,
		Name:          a.Name,
		Description:   a.Description,
		OwnerID:       a.OwnerID,
		Capabilities:  a.Capabilities,
		TrustLevel:    a.TrustLevel,
		Status:        a.Status,
		Metadata:      a.Metadata,
		AutonomyLevel: a.AutonomyLevel,
		MaxCallDepth:  a.MaxCallDepth,
		AllowedTools:  a.AllowedTools,
		CreatedAt:     a.CreatedAt,
		UpdatedAt:     a.UpdatedAt,
	}
}

// --- Handlers ---

func (h *AgentHandler) create(w http.ResponseWriter, r *http.Request) {
	var req CreateAgentRequest
	if err := decodeBody(r, &req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}
	if err := req.Validate(); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "missing org context")
		return
	}

	// Generate API key using crypto/rand.
	rawKey, keyHash, err := generateAgentAPIKey()
	if err != nil {
		WriteProblem(w, http.StatusInternalServerError, "internal", "failed to generate API key")
		return
	}

	agent := &domain.Agent{
		ID:            uuid.New(),
		OrgID:         orgID,
		Name:          req.Name,
		Description:   req.Description,
		OwnerID:       req.OwnerID,
		Capabilities:  req.Capabilities,
		TrustLevel:    req.TrustLevel,
		Status:        domain.AgentActive,
		APIKeyHash:    keyHash,
		Metadata:      req.Metadata,
		AutonomyLevel: req.AutonomyLevel,
		MaxCallDepth:  req.MaxCallDepth,
		AllowedTools:  req.AllowedTools,
	}

	// Validate applies defaults (autonomy_level -> "low", max_call_depth -> 10)
	// and enforces constraints on new governance fields.
	if err := agent.Validate(); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	if err := h.store.Create(r.Context(), agent); err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	// Record audit entry.
	h.recordAudit(r.Context(), agent.ID, agent.OrgID, "agent_created", r.RemoteAddr, nil)

	WriteJSON(w, http.StatusCreated, AgentCreateResponse{
		Agent:  agentResponseFromDomain(*agent),
		APIKey: rawKey,
	})
}

func (h *AgentHandler) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	agent, err := h.store.Get(r.Context(), id)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, agentResponseFromDomain(*agent))
}

func (h *AgentHandler) list(w http.ResponseWriter, r *http.Request) {
	orgID, err := config.OrgFromContext(r.Context())
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", "missing org context")
		return
	}

	params := ParseListParams(r.URL.Query())
	filter := AgentListFilter{OrgID: orgID}

	if statusParam := r.URL.Query().Get("status"); statusParam != "" {
		s := domain.AgentStatus(statusParam)
		filter.Status = &s
	}

	result, err := h.store.List(r.Context(), filter, params)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	resp := PagedResponse[AgentResponse]{
		Data:       make([]AgentResponse, 0, len(result.Data)),
		NextCursor: result.NextCursor,
		HasMore:    result.HasMore,
	}
	for _, a := range result.Data {
		resp.Data = append(resp.Data, agentResponseFromDomain(a))
	}

	WriteJSON(w, http.StatusOK, resp)
}

func (h *AgentHandler) update(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	var req UpdateAgentRequest
	if err := decodeBody(r, &req); err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	updated, err := h.store.Update(r.Context(), id, req)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	h.recordAudit(r.Context(), id, updated.OrgID, "agent_updated", r.RemoteAddr, nil)

	WriteJSON(w, http.StatusOK, agentResponseFromDomain(*updated))
}

func (h *AgentHandler) suspend(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	agent, err := h.store.UpdateStatus(r.Context(), id, domain.AgentSuspended)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	h.recordAudit(r.Context(), id, agent.OrgID, "status_change", r.RemoteAddr,
		json.RawMessage(`{"new_status":"suspended"}`))

	WriteJSON(w, http.StatusOK, agentResponseFromDomain(*agent))
}

func (h *AgentHandler) revoke(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	agent, err := h.store.UpdateStatus(r.Context(), id, domain.AgentRevoked)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	h.recordAudit(r.Context(), id, agent.OrgID, "status_change", r.RemoteAddr,
		json.RawMessage(`{"new_status":"revoked"}`))

	WriteJSON(w, http.StatusOK, agentResponseFromDomain(*agent))
}

func (h *AgentHandler) auditTrail(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		WriteProblem(w, http.StatusBadRequest, "validation", err.Error())
		return
	}

	params := audit.AuditListParams{
		AgentID: id,
		Cursor:  r.URL.Query().Get("cursor"),
	}

	if fromStr := r.URL.Query().Get("from"); fromStr != "" {
		t, parseErr := time.Parse(time.RFC3339, fromStr)
		if parseErr != nil {
			WriteProblem(w, http.StatusBadRequest, "validation", "from must be RFC3339 format")
			return
		}
		params.From = &t
	}
	if toStr := r.URL.Query().Get("to"); toStr != "" {
		t, parseErr := time.Parse(time.RFC3339, toStr)
		if parseErr != nil {
			WriteProblem(w, http.StatusBadRequest, "validation", "to must be RFC3339 format")
			return
		}
		params.To = &t
	}

	listParams := ParseListParams(r.URL.Query())
	params.Limit = listParams.EffectiveLimit()

	result, err := h.audit.ListAuditTrail(r.Context(), params)
	if err != nil {
		pe := ProblemFromError(err)
		WriteProblem(w, pe.Status, extractErrType(pe.Type), pe.Detail)
		return
	}

	WriteJSON(w, http.StatusOK, result)
}

// recordAudit is a fire-and-forget audit recording helper.
// Audit failures are logged but do not block the request.
func (h *AgentHandler) recordAudit(ctx context.Context, agentID, orgID uuid.UUID, action, ip string, details json.RawMessage) {
	if h.audit == nil {
		return
	}
	_ = h.audit.RecordAgentAction(ctx, audit.AgentAuditEntry{
		AgentID: agentID,
		OrgID:   orgID,
		Action:  action,
		Details: details,
		IP:      ip,
	})
}

// generateAgentAPIKey creates a random API key using crypto/rand.
// Returns the raw hex key (64 chars) and its bcrypt hash.
func generateAgentAPIKey() (rawKey, keyHash string, err error) {
	keyBytes := make([]byte, 32)
	if _, err := rand.Read(keyBytes); err != nil {
		return "", "", fmt.Errorf("reading crypto/rand: %w", err)
	}

	rawKey = hex.EncodeToString(keyBytes)

	hash, err := bcrypt.GenerateFromPassword([]byte(rawKey), 12)
	if err != nil {
		return "", "", fmt.Errorf("hashing API key: %w", err)
	}

	return rawKey, string(hash), nil
}
