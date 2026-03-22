package identity

import (
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
)

// SCIM 2.0 schema URIs (RFC 7643).
const (
	SCIMSchemaUser              = "urn:ietf:params:scim:schemas:core:2.0:User"
	SCIMSchemaGroup             = "urn:ietf:params:scim:schemas:core:2.0:Group"
	SCIMSchemaListResponse      = "urn:ietf:params:scim:api:messages:2.0:ListResponse"
	SCIMSchemaPatchOp           = "urn:ietf:params:scim:api:messages:2.0:PatchOp"
	SCIMSchemaServiceProvider   = "urn:ietf:params:scim:schemas:core:2.0:ServiceProviderConfig"
	SCIMSchemaResourceType      = "urn:ietf:params:scim:schemas:core:2.0:ResourceType"
	SCIMSchemaSchema            = "urn:ietf:params:scim:schemas:core:2.0:Schema"
	SCIMSchemaError             = "urn:ietf:params:scim:api:messages:2.0:Error"

	maxSCIMBody = 64 * 1024
)

// SCIMName represents a user's name per SCIM spec.
type SCIMName struct {
	GivenName  string `json:"givenName,omitempty"`
	FamilyName string `json:"familyName,omitempty"`
}

// SCIMEmail represents an email value with a primary flag.
type SCIMEmail struct {
	Value   string `json:"value"`
	Primary bool   `json:"primary,omitempty"`
}

// SCIMMeta holds resource metadata.
type SCIMMeta struct {
	ResourceType string `json:"resourceType"`
	Created      string `json:"created,omitempty"`
	LastModified string `json:"lastModified,omitempty"`
}

// SCIMUser represents a SCIM 2.0 User resource.
type SCIMUser struct {
	Schemas    []string    `json:"schemas"`
	ID         string      `json:"id"`
	ExternalID string      `json:"externalId,omitempty"`
	UserName   string      `json:"userName"`
	Name       SCIMName    `json:"name,omitempty"`
	Emails     []SCIMEmail `json:"emails,omitempty"`
	Active     bool        `json:"active"`
	Meta       SCIMMeta    `json:"meta"`
}

// SCIMGroupMember is a member reference in a group.
type SCIMGroupMember struct {
	Value   string `json:"value"`
	Display string `json:"display,omitempty"`
}

// SCIMGroup represents a SCIM 2.0 Group resource.
type SCIMGroup struct {
	Schemas     []string          `json:"schemas"`
	ID          string            `json:"id"`
	DisplayName string            `json:"displayName"`
	Members     []SCIMGroupMember `json:"members,omitempty"`
	Meta        SCIMMeta          `json:"meta"`
}

// SCIMListResponse wraps a list of SCIM resources.
type SCIMListResponse struct {
	Schemas      []string `json:"schemas"`
	TotalResults int      `json:"totalResults"`
	StartIndex   int      `json:"startIndex"`
	ItemsPerPage int      `json:"itemsPerPage"`
	Resources    []any    `json:"Resources"`
}

// SCIMPatchOp represents a single patch operation per RFC 7644.
type SCIMPatchOp struct {
	Op    string `json:"op"`
	Path  string `json:"path,omitempty"`
	Value any    `json:"value,omitempty"`
}

// SCIMPatchRequest is the body of a SCIM PATCH request.
type SCIMPatchRequest struct {
	Schemas    []string      `json:"schemas"`
	Operations []SCIMPatchOp `json:"Operations"`
}

// SCIMError is an error response per RFC 7644 section 3.12.
type SCIMError struct {
	Schemas []string `json:"schemas"`
	Detail  string   `json:"detail"`
	Status  string   `json:"status"`
}

// SCIMFilter represents a parsed SCIM filter (basic equality only).
type SCIMFilter struct {
	Attribute string
	Operator  string
	Value     string
}

// ParseSCIMFilter parses basic SCIM filter expressions.
// Supports: attribute eq "value" and attribute eq true|false.
func ParseSCIMFilter(raw string) (*SCIMFilter, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}

	parts := strings.SplitN(raw, " ", 3)
	if len(parts) < 3 {
		return nil, fmt.Errorf("invalid SCIM filter: expected 'attribute op value'")
	}

	attr := parts[0]
	op := strings.ToLower(parts[1])
	val := parts[2]

	if op != "eq" {
		return nil, fmt.Errorf("unsupported SCIM filter operator %q: only 'eq' is supported", op)
	}

	// Remove surrounding quotes if present.
	if len(val) >= 2 && val[0] == '"' && val[len(val)-1] == '"' {
		val = val[1 : len(val)-1]
	}

	return &SCIMFilter{
		Attribute: attr,
		Operator:  op,
		Value:     val,
	}, nil
}

// SCIMUserStore provides persistence for SCIM user resources.
type SCIMUserStore interface {
	ListUsers(orgID uuid.UUID, filter *SCIMFilter, startIndex, count int) ([]SCIMUser, int, error)
	GetUser(orgID uuid.UUID, id string) (*SCIMUser, error)
	CreateUser(orgID uuid.UUID, user SCIMUser) (*SCIMUser, error)
	ReplaceUser(orgID uuid.UUID, id string, user SCIMUser) (*SCIMUser, error)
	DeleteUser(orgID uuid.UUID, id string) error
}

// SCIMGroupStore provides persistence for SCIM group resources.
type SCIMGroupStore interface {
	ListGroups(orgID uuid.UUID, filter *SCIMFilter, startIndex, count int) ([]SCIMGroup, int, error)
	GetGroup(orgID uuid.UUID, id string) (*SCIMGroup, error)
	CreateGroup(orgID uuid.UUID, group SCIMGroup) (*SCIMGroup, error)
	ReplaceGroup(orgID uuid.UUID, id string, group SCIMGroup) (*SCIMGroup, error)
	DeleteGroup(orgID uuid.UUID, id string) error
}

// SCIMTokenValidator retrieves the SCIM bearer token for an org.
type SCIMTokenValidator interface {
	ValidateSCIMToken(orgID uuid.UUID, token string) bool
}

// SCIMServer handles SCIM 2.0 protocol operations.
type SCIMServer struct {
	users  SCIMUserStore
	groups SCIMGroupStore
	tokens SCIMTokenValidator
}

// NewSCIMServer creates a new SCIM server with the given stores.
func NewSCIMServer(users SCIMUserStore, groups SCIMGroupStore, tokens SCIMTokenValidator) *SCIMServer {
	return &SCIMServer{users: users, groups: groups, tokens: tokens}
}

// WriteSCIMError writes a SCIM error response. Exported for use in handler wiring.
func WriteSCIMError(w http.ResponseWriter, status int, detail string) {
	w.Header().Set("Content-Type", "application/scim+json")
	w.WriteHeader(status)
	resp := SCIMError{
		Schemas: []string{SCIMSchemaError},
		Detail:  detail,
		Status:  fmt.Sprintf("%d", status),
	}
	json.NewEncoder(w).Encode(resp) //nolint:errcheck
}

// writeSCIMJSON writes a SCIM JSON response.
func writeSCIMJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/scim+json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) //nolint:errcheck
}

// AuthenticateSCIM is middleware that validates the SCIM bearer token.
func (s *SCIMServer) AuthenticateSCIM(orgID uuid.UUID, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") {
			WriteSCIMError(w, http.StatusUnauthorized, "Bearer token required")
			return
		}
		token := strings.TrimPrefix(auth, "Bearer ")
		if !s.tokens.ValidateSCIMToken(orgID, token) {
			WriteSCIMError(w, http.StatusUnauthorized, "invalid SCIM token")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// HandleListUsers handles GET /Users.
func (s *SCIMServer) HandleListUsers(orgID uuid.UUID) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filter, err := ParseSCIMFilter(r.URL.Query().Get("filter"))
		if err != nil {
			WriteSCIMError(w, http.StatusBadRequest, err.Error())
			return
		}

		startIndex := intQuery(r, "startIndex", 1)
		count := intQuery(r, "count", 100)

		users, total, err := s.users.ListUsers(orgID, filter, startIndex, count)
		if err != nil {
			WriteSCIMError(w, http.StatusInternalServerError, "listing users: "+err.Error())
			return
		}

		resources := make([]any, len(users))
		for i := range users {
			resources[i] = users[i]
		}

		resp := SCIMListResponse{
			Schemas:      []string{SCIMSchemaListResponse},
			TotalResults: total,
			StartIndex:   startIndex,
			ItemsPerPage: len(users),
			Resources:    resources,
		}
		writeSCIMJSON(w, http.StatusOK, resp)
	}
}

// HandleGetUser handles GET /Users/{id}.
func (s *SCIMServer) HandleGetUser(orgID uuid.UUID, id string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		user, err := s.users.GetUser(orgID, id)
		if err != nil {
			WriteSCIMError(w, http.StatusNotFound, "user not found")
			return
		}
		writeSCIMJSON(w, http.StatusOK, user)
	}
}

// HandleCreateUser handles POST /Users.
func (s *SCIMServer) HandleCreateUser(orgID uuid.UUID) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, maxSCIMBody))
		if err != nil {
			WriteSCIMError(w, http.StatusBadRequest, "reading request body")
			return
		}

		var user SCIMUser
		if err := json.Unmarshal(body, &user); err != nil {
			WriteSCIMError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
			return
		}

		if user.UserName == "" {
			WriteSCIMError(w, http.StatusBadRequest, "userName is required")
			return
		}

		user.Schemas = []string{SCIMSchemaUser}
		user.Meta.ResourceType = "User"
		now := timeNowUTC().Format(time.RFC3339)
		user.Meta.Created = now
		user.Meta.LastModified = now

		created, err := s.users.CreateUser(orgID, user)
		if err != nil {
			if strings.Contains(err.Error(), "already exists") {
				WriteSCIMError(w, http.StatusConflict, err.Error())
				return
			}
			WriteSCIMError(w, http.StatusInternalServerError, "creating user: "+err.Error())
			return
		}

		writeSCIMJSON(w, http.StatusCreated, created)
	}
}

// HandleReplaceUser handles PUT /Users/{id}.
func (s *SCIMServer) HandleReplaceUser(orgID uuid.UUID, id string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, maxSCIMBody))
		if err != nil {
			WriteSCIMError(w, http.StatusBadRequest, "reading request body")
			return
		}

		var user SCIMUser
		if err := json.Unmarshal(body, &user); err != nil {
			WriteSCIMError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
			return
		}

		user.ID = id
		user.Schemas = []string{SCIMSchemaUser}
		user.Meta.ResourceType = "User"
		user.Meta.LastModified = timeNowUTC().Format(time.RFC3339)

		replaced, err := s.users.ReplaceUser(orgID, id, user)
		if err != nil {
			WriteSCIMError(w, http.StatusNotFound, "user not found")
			return
		}

		writeSCIMJSON(w, http.StatusOK, replaced)
	}
}

// HandlePatchUser handles PATCH /Users/{id}.
func (s *SCIMServer) HandlePatchUser(orgID uuid.UUID, id string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		existing, err := s.users.GetUser(orgID, id)
		if err != nil {
			WriteSCIMError(w, http.StatusNotFound, "user not found")
			return
		}

		body, err := io.ReadAll(io.LimitReader(r.Body, maxSCIMBody))
		if err != nil {
			WriteSCIMError(w, http.StatusBadRequest, "reading request body")
			return
		}

		var patch SCIMPatchRequest
		if err := json.Unmarshal(body, &patch); err != nil {
			WriteSCIMError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
			return
		}

		for _, op := range patch.Operations {
			if err := applyUserPatchOp(existing, op); err != nil {
				WriteSCIMError(w, http.StatusBadRequest, err.Error())
				return
			}
		}

		existing.Meta.LastModified = timeNowUTC().Format(time.RFC3339)

		replaced, err := s.users.ReplaceUser(orgID, id, *existing)
		if err != nil {
			WriteSCIMError(w, http.StatusInternalServerError, "saving patched user: "+err.Error())
			return
		}

		writeSCIMJSON(w, http.StatusOK, replaced)
	}
}

// HandleDeleteUser handles DELETE /Users/{id}.
func (s *SCIMServer) HandleDeleteUser(orgID uuid.UUID, id string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		if err := s.users.DeleteUser(orgID, id); err != nil {
			WriteSCIMError(w, http.StatusNotFound, "user not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// HandleListGroups handles GET /Groups.
func (s *SCIMServer) HandleListGroups(orgID uuid.UUID) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		filter, err := ParseSCIMFilter(r.URL.Query().Get("filter"))
		if err != nil {
			WriteSCIMError(w, http.StatusBadRequest, err.Error())
			return
		}

		startIndex := intQuery(r, "startIndex", 1)
		count := intQuery(r, "count", 100)

		groups, total, err := s.groups.ListGroups(orgID, filter, startIndex, count)
		if err != nil {
			WriteSCIMError(w, http.StatusInternalServerError, "listing groups: "+err.Error())
			return
		}

		resources := make([]any, len(groups))
		for i := range groups {
			resources[i] = groups[i]
		}

		resp := SCIMListResponse{
			Schemas:      []string{SCIMSchemaListResponse},
			TotalResults: total,
			StartIndex:   startIndex,
			ItemsPerPage: len(groups),
			Resources:    resources,
		}
		writeSCIMJSON(w, http.StatusOK, resp)
	}
}

// HandleGetGroup handles GET /Groups/{id}.
func (s *SCIMServer) HandleGetGroup(orgID uuid.UUID, id string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		group, err := s.groups.GetGroup(orgID, id)
		if err != nil {
			WriteSCIMError(w, http.StatusNotFound, "group not found")
			return
		}
		writeSCIMJSON(w, http.StatusOK, group)
	}
}

// HandleCreateGroup handles POST /Groups.
func (s *SCIMServer) HandleCreateGroup(orgID uuid.UUID) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, maxSCIMBody))
		if err != nil {
			WriteSCIMError(w, http.StatusBadRequest, "reading request body")
			return
		}

		var group SCIMGroup
		if err := json.Unmarshal(body, &group); err != nil {
			WriteSCIMError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
			return
		}

		if group.DisplayName == "" {
			WriteSCIMError(w, http.StatusBadRequest, "displayName is required")
			return
		}

		group.Schemas = []string{SCIMSchemaGroup}
		group.Meta.ResourceType = "Group"
		now := timeNowUTC().Format(time.RFC3339)
		group.Meta.Created = now
		group.Meta.LastModified = now

		created, err := s.groups.CreateGroup(orgID, group)
		if err != nil {
			WriteSCIMError(w, http.StatusInternalServerError, "creating group: "+err.Error())
			return
		}

		writeSCIMJSON(w, http.StatusCreated, created)
	}
}

// HandleReplaceGroup handles PUT /Groups/{id}.
func (s *SCIMServer) HandleReplaceGroup(orgID uuid.UUID, id string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(io.LimitReader(r.Body, maxSCIMBody))
		if err != nil {
			WriteSCIMError(w, http.StatusBadRequest, "reading request body")
			return
		}

		var group SCIMGroup
		if err := json.Unmarshal(body, &group); err != nil {
			WriteSCIMError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
			return
		}

		group.ID = id
		group.Schemas = []string{SCIMSchemaGroup}
		group.Meta.ResourceType = "Group"
		group.Meta.LastModified = timeNowUTC().Format(time.RFC3339)

		replaced, err := s.groups.ReplaceGroup(orgID, id, group)
		if err != nil {
			WriteSCIMError(w, http.StatusNotFound, "group not found")
			return
		}

		writeSCIMJSON(w, http.StatusOK, replaced)
	}
}

// HandlePatchGroup handles PATCH /Groups/{id}.
func (s *SCIMServer) HandlePatchGroup(orgID uuid.UUID, id string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		existing, err := s.groups.GetGroup(orgID, id)
		if err != nil {
			WriteSCIMError(w, http.StatusNotFound, "group not found")
			return
		}

		body, err := io.ReadAll(io.LimitReader(r.Body, maxSCIMBody))
		if err != nil {
			WriteSCIMError(w, http.StatusBadRequest, "reading request body")
			return
		}

		var patch SCIMPatchRequest
		if err := json.Unmarshal(body, &patch); err != nil {
			WriteSCIMError(w, http.StatusBadRequest, "invalid JSON: "+err.Error())
			return
		}

		for _, op := range patch.Operations {
			if err := applyGroupPatchOp(existing, op); err != nil {
				WriteSCIMError(w, http.StatusBadRequest, err.Error())
				return
			}
		}

		existing.Meta.LastModified = timeNowUTC().Format(time.RFC3339)

		replaced, err := s.groups.ReplaceGroup(orgID, id, *existing)
		if err != nil {
			WriteSCIMError(w, http.StatusInternalServerError, "saving patched group: "+err.Error())
			return
		}

		writeSCIMJSON(w, http.StatusOK, replaced)
	}
}

// HandleDeleteGroup handles DELETE /Groups/{id}.
func (s *SCIMServer) HandleDeleteGroup(orgID uuid.UUID, id string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		if err := s.groups.DeleteGroup(orgID, id); err != nil {
			WriteSCIMError(w, http.StatusNotFound, "group not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// HandleServiceProviderConfig returns the SCIM service provider configuration.
func (s *SCIMServer) HandleServiceProviderConfig() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		config := map[string]any{
			"schemas":               []string{SCIMSchemaServiceProvider},
			"documentationUri":      "https://flexgateway.io/docs/scim",
			"patch":                 map[string]bool{"supported": true},
			"bulk":                  map[string]any{"supported": false, "maxOperations": 0, "maxPayloadSize": 0},
			"filter":               map[string]any{"supported": true, "maxResults": 200},
			"changePassword":       map[string]bool{"supported": false},
			"sort":                 map[string]bool{"supported": false},
			"etag":                 map[string]bool{"supported": false},
			"authenticationSchemes": []map[string]string{{"type": "oauthbearertoken", "name": "OAuth Bearer Token", "description": "Authentication scheme using the OAuth Bearer Token Standard"}},
		}
		writeSCIMJSON(w, http.StatusOK, config)
	}
}

// HandleResourceTypes returns the SCIM resource type definitions.
func (s *SCIMServer) HandleResourceTypes() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		types := []map[string]any{
			{
				"schemas":    []string{SCIMSchemaResourceType},
				"id":         "User",
				"name":       "User",
				"endpoint":   "/Users",
				"schema":     SCIMSchemaUser,
				"meta":       map[string]string{"resourceType": "ResourceType"},
			},
			{
				"schemas":    []string{SCIMSchemaResourceType},
				"id":         "Group",
				"name":       "Group",
				"endpoint":   "/Groups",
				"schema":     SCIMSchemaGroup,
				"meta":       map[string]string{"resourceType": "ResourceType"},
			},
		}
		writeSCIMJSON(w, http.StatusOK, types)
	}
}

// HandleSchemas returns the SCIM schema definitions.
func (s *SCIMServer) HandleSchemas() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		schemas := []map[string]any{
			{"id": SCIMSchemaUser, "name": "User", "description": "User Account"},
			{"id": SCIMSchemaGroup, "name": "Group", "description": "Group"},
		}
		writeSCIMJSON(w, http.StatusOK, schemas)
	}
}

// applyUserPatchOp applies a single SCIM patch operation to a user.
func applyUserPatchOp(user *SCIMUser, op SCIMPatchOp) error {
	opLower := strings.ToLower(op.Op)
	switch opLower {
	case "replace":
		return applyUserReplace(user, op.Path, op.Value)
	case "add":
		return applyUserReplace(user, op.Path, op.Value) // add and replace are equivalent for single-value attrs
	case "remove":
		return applyUserRemove(user, op.Path)
	default:
		return fmt.Errorf("unsupported SCIM patch op: %q", op.Op)
	}
}

func applyUserReplace(user *SCIMUser, path string, value any) error {
	switch strings.ToLower(path) {
	case "username":
		s, ok := value.(string)
		if !ok {
			return fmt.Errorf("userName must be a string")
		}
		user.UserName = s
	case "name.givenname":
		s, ok := value.(string)
		if !ok {
			return fmt.Errorf("name.givenName must be a string")
		}
		user.Name.GivenName = s
	case "name.familyname":
		s, ok := value.(string)
		if !ok {
			return fmt.Errorf("name.familyName must be a string")
		}
		user.Name.FamilyName = s
	case "active":
		b, ok := value.(bool)
		if !ok {
			return fmt.Errorf("active must be a boolean")
		}
		user.Active = b
	case "externalid":
		s, ok := value.(string)
		if !ok {
			return fmt.Errorf("externalId must be a string")
		}
		user.ExternalID = s
	case "":
		// No path: value is a map of attributes.
		m, ok := value.(map[string]any)
		if !ok {
			return fmt.Errorf("value must be an object when path is empty")
		}
		for k, v := range m {
			if err := applyUserReplace(user, k, v); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("unsupported SCIM user path: %q", path)
	}
	return nil
}

func applyUserRemove(user *SCIMUser, path string) error {
	switch strings.ToLower(path) {
	case "externalid":
		user.ExternalID = ""
	case "name.givenname":
		user.Name.GivenName = ""
	case "name.familyname":
		user.Name.FamilyName = ""
	case "emails":
		user.Emails = nil
	default:
		return fmt.Errorf("unsupported SCIM user remove path: %q", path)
	}
	return nil
}

// applyGroupPatchOp applies a single SCIM patch operation to a group.
func applyGroupPatchOp(group *SCIMGroup, op SCIMPatchOp) error {
	opLower := strings.ToLower(op.Op)
	switch opLower {
	case "replace":
		return applyGroupReplace(group, op.Path, op.Value)
	case "add":
		return applyGroupAdd(group, op.Path, op.Value)
	case "remove":
		return applyGroupRemove(group, op.Path, op.Value)
	default:
		return fmt.Errorf("unsupported SCIM patch op: %q", op.Op)
	}
}

func applyGroupReplace(group *SCIMGroup, path string, value any) error {
	switch strings.ToLower(path) {
	case "displayname":
		s, ok := value.(string)
		if !ok {
			return fmt.Errorf("displayName must be a string")
		}
		group.DisplayName = s
	default:
		return fmt.Errorf("unsupported SCIM group replace path: %q", path)
	}
	return nil
}

func applyGroupAdd(group *SCIMGroup, path string, value any) error {
	switch strings.ToLower(path) {
	case "members":
		members, err := parseMemberValues(value)
		if err != nil {
			return err
		}
		group.Members = append(group.Members, members...)
	default:
		return applyGroupReplace(group, path, value)
	}
	return nil
}

func applyGroupRemove(group *SCIMGroup, path string, value any) error {
	switch strings.ToLower(path) {
	case "members":
		if value == nil {
			group.Members = nil
			return nil
		}
		toRemove, err := parseMemberValues(value)
		if err != nil {
			return err
		}
		removeSet := make(map[string]bool, len(toRemove))
		for _, m := range toRemove {
			removeSet[m.Value] = true
		}
		filtered := make([]SCIMGroupMember, 0, len(group.Members))
		for _, m := range group.Members {
			if !removeSet[m.Value] {
				filtered = append(filtered, m)
			}
		}
		group.Members = filtered
	default:
		return fmt.Errorf("unsupported SCIM group remove path: %q", path)
	}
	return nil
}

func parseMemberValues(value any) ([]SCIMGroupMember, error) {
	arr, ok := value.([]any)
	if !ok {
		return nil, fmt.Errorf("members value must be an array")
	}
	members := make([]SCIMGroupMember, 0, len(arr))
	for _, item := range arr {
		m, ok := item.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("member must be an object")
		}
		member := SCIMGroupMember{}
		if v, ok := m["value"].(string); ok {
			member.Value = v
		}
		if d, ok := m["display"].(string); ok {
			member.Display = d
		}
		members = append(members, member)
	}
	return members, nil
}

// intQuery parses an integer query parameter with a default value.
func intQuery(r *http.Request, key string, def int) int {
	s := r.URL.Query().Get(key)
	if s == "" {
		return def
	}
	var v int
	if _, err := fmt.Sscanf(s, "%d", &v); err != nil || v < 1 {
		return def
	}
	return v
}

// ConstantTimeTokenCompare compares two tokens in constant time.
func ConstantTimeTokenCompare(a, b string) bool {
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}
