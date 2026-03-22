package identity

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- In-memory stores for testing ---

type memSCIMUserStore struct {
	mu    sync.RWMutex
	users map[string]map[string]SCIMUser // orgID -> userID -> user
}

func newMemUserStore() *memSCIMUserStore {
	return &memSCIMUserStore{users: make(map[string]map[string]SCIMUser)}
}

func (s *memSCIMUserStore) ListUsers(orgID uuid.UUID, filter *SCIMFilter, startIndex, count int) ([]SCIMUser, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	orgUsers := s.users[orgID.String()]
	var result []SCIMUser
	for _, u := range orgUsers {
		if filter != nil {
			if !matchUserFilter(u, filter) {
				continue
			}
		}
		result = append(result, u)
	}

	total := len(result)
	// Apply pagination.
	start := startIndex - 1
	if start < 0 {
		start = 0
	}
	if start >= len(result) {
		return nil, total, nil
	}
	end := start + count
	if end > len(result) {
		end = len(result)
	}
	return result[start:end], total, nil
}

func matchUserFilter(u SCIMUser, f *SCIMFilter) bool {
	switch f.Attribute {
	case "userName":
		return u.UserName == f.Value
	case "active":
		return fmt.Sprintf("%t", u.Active) == f.Value
	case "externalId":
		return u.ExternalID == f.Value
	}
	return false
}

func (s *memSCIMUserStore) GetUser(orgID uuid.UUID, id string) (*SCIMUser, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	orgUsers := s.users[orgID.String()]
	u, ok := orgUsers[id]
	if !ok {
		return nil, fmt.Errorf("not found")
	}
	return &u, nil
}

func (s *memSCIMUserStore) CreateUser(orgID uuid.UUID, user SCIMUser) (*SCIMUser, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	orgKey := orgID.String()
	if s.users[orgKey] == nil {
		s.users[orgKey] = make(map[string]SCIMUser)
	}

	// Check for duplicate userName.
	for _, existing := range s.users[orgKey] {
		if existing.UserName == user.UserName {
			return nil, fmt.Errorf("user already exists: %s", user.UserName)
		}
	}

	user.ID = uuid.New().String()
	s.users[orgKey][user.ID] = user
	return &user, nil
}

func (s *memSCIMUserStore) ReplaceUser(orgID uuid.UUID, id string, user SCIMUser) (*SCIMUser, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	orgKey := orgID.String()
	if _, ok := s.users[orgKey][id]; !ok {
		return nil, fmt.Errorf("not found")
	}
	user.ID = id
	s.users[orgKey][id] = user
	return &user, nil
}

func (s *memSCIMUserStore) DeleteUser(orgID uuid.UUID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	orgKey := orgID.String()
	if _, ok := s.users[orgKey][id]; !ok {
		return fmt.Errorf("not found")
	}
	delete(s.users[orgKey], id)
	return nil
}

type memSCIMGroupStore struct {
	mu     sync.RWMutex
	groups map[string]map[string]SCIMGroup // orgID -> groupID -> group
}

func newMemGroupStore() *memSCIMGroupStore {
	return &memSCIMGroupStore{groups: make(map[string]map[string]SCIMGroup)}
}

func (s *memSCIMGroupStore) ListGroups(orgID uuid.UUID, filter *SCIMFilter, startIndex, count int) ([]SCIMGroup, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	orgGroups := s.groups[orgID.String()]
	var result []SCIMGroup
	for _, g := range orgGroups {
		if filter != nil && filter.Attribute == "displayName" && g.DisplayName != filter.Value {
			continue
		}
		result = append(result, g)
	}

	total := len(result)
	start := startIndex - 1
	if start < 0 {
		start = 0
	}
	if start >= len(result) {
		return nil, total, nil
	}
	end := start + count
	if end > len(result) {
		end = len(result)
	}
	return result[start:end], total, nil
}

func (s *memSCIMGroupStore) GetGroup(orgID uuid.UUID, id string) (*SCIMGroup, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	orgGroups := s.groups[orgID.String()]
	g, ok := orgGroups[id]
	if !ok {
		return nil, fmt.Errorf("not found")
	}
	return &g, nil
}

func (s *memSCIMGroupStore) CreateGroup(orgID uuid.UUID, group SCIMGroup) (*SCIMGroup, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	orgKey := orgID.String()
	if s.groups[orgKey] == nil {
		s.groups[orgKey] = make(map[string]SCIMGroup)
	}

	group.ID = uuid.New().String()
	s.groups[orgKey][group.ID] = group
	return &group, nil
}

func (s *memSCIMGroupStore) ReplaceGroup(orgID uuid.UUID, id string, group SCIMGroup) (*SCIMGroup, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	orgKey := orgID.String()
	if _, ok := s.groups[orgKey][id]; !ok {
		return nil, fmt.Errorf("not found")
	}
	group.ID = id
	s.groups[orgKey][id] = group
	return &group, nil
}

func (s *memSCIMGroupStore) DeleteGroup(orgID uuid.UUID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	orgKey := orgID.String()
	if _, ok := s.groups[orgKey][id]; !ok {
		return fmt.Errorf("not found")
	}
	delete(s.groups[orgKey], id)
	return nil
}

type memSCIMTokenValidator struct {
	tokens map[string]string // orgID -> token
}

func newMemTokenValidator(orgID uuid.UUID, token string) *memSCIMTokenValidator {
	return &memSCIMTokenValidator{
		tokens: map[string]string{orgID.String(): token},
	}
}

func (v *memSCIMTokenValidator) ValidateSCIMToken(orgID uuid.UUID, token string) bool {
	expected, ok := v.tokens[orgID.String()]
	if !ok {
		return false
	}
	return ConstantTimeTokenCompare(expected, token)
}

// --- Tests ---

var scimTestOrgID = uuid.MustParse("10000000-0000-0000-0000-000000000001")

func TestParseSCIMFilter(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    *SCIMFilter
		wantErr bool
	}{
		{
			name:  "empty filter",
			input: "",
			want:  nil,
		},
		{
			name:  "userName equality",
			input: `userName eq "john"`,
			want:  &SCIMFilter{Attribute: "userName", Operator: "eq", Value: "john"},
		},
		{
			name:  "active boolean",
			input: `active eq true`,
			want:  &SCIMFilter{Attribute: "active", Operator: "eq", Value: "true"},
		},
		{
			name:    "unsupported operator",
			input:   `userName co "john"`,
			wantErr: true,
		},
		{
			name:    "too few parts",
			input:   `userName`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseSCIMFilter(tt.input)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			if tt.want == nil {
				assert.Nil(t, got)
			} else {
				require.NotNil(t, got)
				assert.Equal(t, tt.want.Attribute, got.Attribute)
				assert.Equal(t, tt.want.Operator, got.Operator)
				assert.Equal(t, tt.want.Value, got.Value)
			}
		})
	}
}

func TestSCIMServer_Users_CRUD(t *testing.T) {
	userStore := newMemUserStore()
	groupStore := newMemGroupStore()
	tokenValidator := newMemTokenValidator(scimTestOrgID, "test-scim-token")
	server := NewSCIMServer(userStore, groupStore, tokenValidator)

	t.Run("create user", func(t *testing.T) {
		body := `{"userName":"jdoe","name":{"givenName":"John","familyName":"Doe"},"emails":[{"value":"jdoe@example.com","primary":true}],"active":true,"externalId":"ext-123"}`
		req := httptest.NewRequest(http.MethodPost, "/Users", bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		server.HandleCreateUser(scimTestOrgID)(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)

		var user SCIMUser
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &user))
		assert.Equal(t, "jdoe", user.UserName)
		assert.Equal(t, "John", user.Name.GivenName)
		assert.Equal(t, "Doe", user.Name.FamilyName)
		assert.True(t, user.Active)
		assert.Equal(t, "ext-123", user.ExternalID)
		assert.NotEmpty(t, user.ID)
		assert.Equal(t, "User", user.Meta.ResourceType)
		assert.Contains(t, user.Schemas, SCIMSchemaUser)
	})

	t.Run("create user rejects missing userName", func(t *testing.T) {
		body := `{"name":{"givenName":"No","familyName":"Name"}}`
		req := httptest.NewRequest(http.MethodPost, "/Users", bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		server.HandleCreateUser(scimTestOrgID)(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("create duplicate userName returns 409", func(t *testing.T) {
		body := `{"userName":"jdoe","active":true}`
		req := httptest.NewRequest(http.MethodPost, "/Users", bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		server.HandleCreateUser(scimTestOrgID)(w, req)

		assert.Equal(t, http.StatusConflict, w.Code)
	})

	t.Run("list users returns all", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/Users", nil)
		w := httptest.NewRecorder()
		server.HandleListUsers(scimTestOrgID)(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp SCIMListResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, 1, resp.TotalResults)
		assert.Contains(t, resp.Schemas, SCIMSchemaListResponse)
	})

	t.Run("list users with filter", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, `/Users?filter=userName+eq+"jdoe"`, nil)
		w := httptest.NewRecorder()
		server.HandleListUsers(scimTestOrgID)(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp SCIMListResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, 1, resp.TotalResults)
	})

	t.Run("list users with non-matching filter", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, `/Users?filter=userName+eq+"nobody"`, nil)
		w := httptest.NewRecorder()
		server.HandleListUsers(scimTestOrgID)(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp SCIMListResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, 0, resp.TotalResults)
	})

	// Get the created user's ID for further operations.
	var createdID string
	{
		req := httptest.NewRequest(http.MethodGet, "/Users", nil)
		w := httptest.NewRecorder()
		server.HandleListUsers(scimTestOrgID)(w, req)
		var resp SCIMListResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		// Extract ID from first resource.
		b, _ := json.Marshal(resp.Resources[0])
		var u SCIMUser
		json.Unmarshal(b, &u)
		createdID = u.ID
	}

	t.Run("get user by id", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/Users/"+createdID, nil)
		w := httptest.NewRecorder()
		server.HandleGetUser(scimTestOrgID, createdID)(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var user SCIMUser
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &user))
		assert.Equal(t, createdID, user.ID)
		assert.Equal(t, "jdoe", user.UserName)
	})

	t.Run("get nonexistent user returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/Users/nonexistent", nil)
		w := httptest.NewRecorder()
		server.HandleGetUser(scimTestOrgID, "nonexistent")(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("replace user", func(t *testing.T) {
		body := `{"userName":"jdoe_updated","name":{"givenName":"Jane","familyName":"Doe"},"active":false}`
		req := httptest.NewRequest(http.MethodPut, "/Users/"+createdID, bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		server.HandleReplaceUser(scimTestOrgID, createdID)(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var user SCIMUser
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &user))
		assert.Equal(t, "jdoe_updated", user.UserName)
		assert.Equal(t, "Jane", user.Name.GivenName)
		assert.False(t, user.Active)
	})

	t.Run("patch user replace active", func(t *testing.T) {
		body := `{"schemas":["urn:ietf:params:scim:api:messages:2.0:PatchOp"],"Operations":[{"op":"replace","path":"active","value":true}]}`
		req := httptest.NewRequest(http.MethodPatch, "/Users/"+createdID, bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		server.HandlePatchUser(scimTestOrgID, createdID)(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var user SCIMUser
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &user))
		assert.True(t, user.Active)
	})

	t.Run("patch user remove externalId", func(t *testing.T) {
		// First set an externalId.
		patchSet := `{"schemas":["urn:ietf:params:scim:api:messages:2.0:PatchOp"],"Operations":[{"op":"replace","path":"externalId","value":"ext-999"}]}`
		req := httptest.NewRequest(http.MethodPatch, "/Users/"+createdID, bytes.NewBufferString(patchSet))
		w := httptest.NewRecorder()
		server.HandlePatchUser(scimTestOrgID, createdID)(w, req)
		require.Equal(t, http.StatusOK, w.Code)

		// Now remove it.
		patchRemove := `{"schemas":["urn:ietf:params:scim:api:messages:2.0:PatchOp"],"Operations":[{"op":"remove","path":"externalId"}]}`
		req = httptest.NewRequest(http.MethodPatch, "/Users/"+createdID, bytes.NewBufferString(patchRemove))
		w = httptest.NewRecorder()
		server.HandlePatchUser(scimTestOrgID, createdID)(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		var user SCIMUser
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &user))
		assert.Empty(t, user.ExternalID)
	})

	t.Run("delete user", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/Users/"+createdID, nil)
		w := httptest.NewRecorder()
		server.HandleDeleteUser(scimTestOrgID, createdID)(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)

		// Verify it's gone.
		req = httptest.NewRequest(http.MethodGet, "/Users/"+createdID, nil)
		w = httptest.NewRecorder()
		server.HandleGetUser(scimTestOrgID, createdID)(w, req)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("delete nonexistent user returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/Users/nonexistent", nil)
		w := httptest.NewRecorder()
		server.HandleDeleteUser(scimTestOrgID, "nonexistent")(w, req)

		assert.Equal(t, http.StatusNotFound, w.Code)
	})
}

func TestSCIMServer_Groups_CRUD(t *testing.T) {
	userStore := newMemUserStore()
	groupStore := newMemGroupStore()
	tokenValidator := newMemTokenValidator(scimTestOrgID, "test-scim-token")
	server := NewSCIMServer(userStore, groupStore, tokenValidator)

	t.Run("create group", func(t *testing.T) {
		body := `{"displayName":"Engineering","members":[{"value":"u1","display":"User One"}]}`
		req := httptest.NewRequest(http.MethodPost, "/Groups", bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		server.HandleCreateGroup(scimTestOrgID)(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)

		var group SCIMGroup
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &group))
		assert.Equal(t, "Engineering", group.DisplayName)
		assert.Len(t, group.Members, 1)
		assert.Equal(t, "Group", group.Meta.ResourceType)
	})

	t.Run("create group rejects missing displayName", func(t *testing.T) {
		body := `{"members":[]}`
		req := httptest.NewRequest(http.MethodPost, "/Groups", bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		server.HandleCreateGroup(scimTestOrgID)(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	// Get created group ID.
	var groupID string
	{
		req := httptest.NewRequest(http.MethodGet, "/Groups", nil)
		w := httptest.NewRecorder()
		server.HandleListGroups(scimTestOrgID)(w, req)
		var resp SCIMListResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		b, _ := json.Marshal(resp.Resources[0])
		var g SCIMGroup
		json.Unmarshal(b, &g)
		groupID = g.ID
	}

	t.Run("list groups", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/Groups", nil)
		w := httptest.NewRecorder()
		server.HandleListGroups(scimTestOrgID)(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp SCIMListResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Equal(t, 1, resp.TotalResults)
	})

	t.Run("get group by id", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/Groups/"+groupID, nil)
		w := httptest.NewRecorder()
		server.HandleGetGroup(scimTestOrgID, groupID)(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("replace group", func(t *testing.T) {
		body := `{"displayName":"Platform Team","members":[]}`
		req := httptest.NewRequest(http.MethodPut, "/Groups/"+groupID, bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		server.HandleReplaceGroup(scimTestOrgID, groupID)(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var group SCIMGroup
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &group))
		assert.Equal(t, "Platform Team", group.DisplayName)
	})

	t.Run("patch group add members", func(t *testing.T) {
		body := `{"schemas":["urn:ietf:params:scim:api:messages:2.0:PatchOp"],"Operations":[{"op":"add","path":"members","value":[{"value":"u2","display":"User Two"},{"value":"u3","display":"User Three"}]}]}`
		req := httptest.NewRequest(http.MethodPatch, "/Groups/"+groupID, bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		server.HandlePatchGroup(scimTestOrgID, groupID)(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var group SCIMGroup
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &group))
		assert.Len(t, group.Members, 2)
	})

	t.Run("patch group remove specific member", func(t *testing.T) {
		body := `{"schemas":["urn:ietf:params:scim:api:messages:2.0:PatchOp"],"Operations":[{"op":"remove","path":"members","value":[{"value":"u2"}]}]}`
		req := httptest.NewRequest(http.MethodPatch, "/Groups/"+groupID, bytes.NewBufferString(body))
		w := httptest.NewRecorder()
		server.HandlePatchGroup(scimTestOrgID, groupID)(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var group SCIMGroup
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &group))
		assert.Len(t, group.Members, 1)
		assert.Equal(t, "u3", group.Members[0].Value)
	})

	t.Run("delete group", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/Groups/"+groupID, nil)
		w := httptest.NewRecorder()
		server.HandleDeleteGroup(scimTestOrgID, groupID)(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)
	})
}

func TestSCIMServer_Discovery(t *testing.T) {
	server := NewSCIMServer(newMemUserStore(), newMemGroupStore(), newMemTokenValidator(scimTestOrgID, "tok"))

	t.Run("ServiceProviderConfig", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/ServiceProviderConfig", nil)
		w := httptest.NewRecorder()
		server.HandleServiceProviderConfig()(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "application/scim+json", w.Header().Get("Content-Type"))

		var resp map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		schemas := resp["schemas"].([]any)
		assert.Equal(t, SCIMSchemaServiceProvider, schemas[0])
		patch := resp["patch"].(map[string]any)
		assert.True(t, patch["supported"].(bool))
	})

	t.Run("ResourceTypes", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/ResourceTypes", nil)
		w := httptest.NewRecorder()
		server.HandleResourceTypes()(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp []map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Len(t, resp, 2)
		assert.Equal(t, "User", resp[0]["name"])
		assert.Equal(t, "Group", resp[1]["name"])
	})

	t.Run("Schemas", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/Schemas", nil)
		w := httptest.NewRecorder()
		server.HandleSchemas()(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var resp []map[string]any
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
		assert.Len(t, resp, 2)
	})
}

func TestSCIMServer_BearerAuth(t *testing.T) {
	server := NewSCIMServer(newMemUserStore(), newMemGroupStore(), newMemTokenValidator(scimTestOrgID, "valid-token"))
	inner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	t.Run("missing bearer token returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/Users", nil)
		w := httptest.NewRecorder()
		server.AuthenticateSCIM(scimTestOrgID, inner).ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("invalid bearer token returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/Users", nil)
		req.Header.Set("Authorization", "Bearer wrong-token")
		w := httptest.NewRecorder()
		server.AuthenticateSCIM(scimTestOrgID, inner).ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("valid bearer token passes through", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/Users", nil)
		req.Header.Set("Authorization", "Bearer valid-token")
		w := httptest.NewRecorder()
		server.AuthenticateSCIM(scimTestOrgID, inner).ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestConstantTimeTokenCompare(t *testing.T) {
	assert.True(t, ConstantTimeTokenCompare("abc", "abc"))
	assert.False(t, ConstantTimeTokenCompare("abc", "def"))
	assert.False(t, ConstantTimeTokenCompare("abc", "ab"))
}
