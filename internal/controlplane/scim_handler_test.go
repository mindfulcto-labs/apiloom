package controlplane

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/identity"
)

// --- In-memory stores for SCIM handler tests ---

type memSCIMUsers struct {
	mu    sync.RWMutex
	users map[string]map[string]identity.SCIMUser
}

func newTestSCIMUsers() *memSCIMUsers {
	return &memSCIMUsers{users: make(map[string]map[string]identity.SCIMUser)}
}

func (s *memSCIMUsers) ListUsers(orgID uuid.UUID, _ *identity.SCIMFilter, _, _ int) ([]identity.SCIMUser, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []identity.SCIMUser
	for _, u := range s.users[orgID.String()] {
		result = append(result, u)
	}
	return result, len(result), nil
}

func (s *memSCIMUsers) GetUser(orgID uuid.UUID, id string) (*identity.SCIMUser, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[orgID.String()][id]
	if !ok {
		return nil, fmt.Errorf("not found")
	}
	return &u, nil
}

func (s *memSCIMUsers) CreateUser(orgID uuid.UUID, user identity.SCIMUser) (*identity.SCIMUser, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := orgID.String()
	if s.users[key] == nil {
		s.users[key] = make(map[string]identity.SCIMUser)
	}
	user.ID = uuid.New().String()
	s.users[key][user.ID] = user
	return &user, nil
}

func (s *memSCIMUsers) ReplaceUser(orgID uuid.UUID, id string, user identity.SCIMUser) (*identity.SCIMUser, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := orgID.String()
	if _, ok := s.users[key][id]; !ok {
		return nil, fmt.Errorf("not found")
	}
	user.ID = id
	s.users[key][id] = user
	return &user, nil
}

func (s *memSCIMUsers) DeleteUser(orgID uuid.UUID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := orgID.String()
	if _, ok := s.users[key][id]; !ok {
		return fmt.Errorf("not found")
	}
	delete(s.users[key], id)
	return nil
}

type memSCIMGroups struct {
	mu     sync.RWMutex
	groups map[string]map[string]identity.SCIMGroup
}

func newTestSCIMGroups() *memSCIMGroups {
	return &memSCIMGroups{groups: make(map[string]map[string]identity.SCIMGroup)}
}

func (s *memSCIMGroups) ListGroups(orgID uuid.UUID, _ *identity.SCIMFilter, _, _ int) ([]identity.SCIMGroup, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []identity.SCIMGroup
	for _, g := range s.groups[orgID.String()] {
		result = append(result, g)
	}
	return result, len(result), nil
}

func (s *memSCIMGroups) GetGroup(orgID uuid.UUID, id string) (*identity.SCIMGroup, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	g, ok := s.groups[orgID.String()][id]
	if !ok {
		return nil, fmt.Errorf("not found")
	}
	return &g, nil
}

func (s *memSCIMGroups) CreateGroup(orgID uuid.UUID, group identity.SCIMGroup) (*identity.SCIMGroup, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := orgID.String()
	if s.groups[key] == nil {
		s.groups[key] = make(map[string]identity.SCIMGroup)
	}
	group.ID = uuid.New().String()
	s.groups[key][group.ID] = group
	return &group, nil
}

func (s *memSCIMGroups) ReplaceGroup(orgID uuid.UUID, id string, group identity.SCIMGroup) (*identity.SCIMGroup, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := orgID.String()
	if _, ok := s.groups[key][id]; !ok {
		return nil, fmt.Errorf("not found")
	}
	group.ID = id
	s.groups[key][id] = group
	return &group, nil
}

func (s *memSCIMGroups) DeleteGroup(orgID uuid.UUID, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	key := orgID.String()
	if _, ok := s.groups[key][id]; !ok {
		return fmt.Errorf("not found")
	}
	delete(s.groups[key], id)
	return nil
}

type memSCIMTokens struct {
	tokens map[string]string
}

func newTestSCIMTokens(orgID uuid.UUID, token string) *memSCIMTokens {
	return &memSCIMTokens{tokens: map[string]string{orgID.String(): token}}
}

func (v *memSCIMTokens) ValidateSCIMToken(orgID uuid.UUID, token string) bool {
	expected, ok := v.tokens[orgID.String()]
	if !ok {
		return false
	}
	return identity.ConstantTimeTokenCompare(expected, token)
}

// --- Test setup ---

var scimHandlerTestOrgID = uuid.MustParse("20000000-0000-0000-0000-000000000001")

func scimRouter() (*chi.Mux, *identity.SCIMServer) {
	users := newTestSCIMUsers()
	groups := newTestSCIMGroups()
	tokens := newTestSCIMTokens(scimHandlerTestOrgID, "scim-test-token")
	scimServer := identity.NewSCIMServer(users, groups, tokens)
	handler := NewSCIMHandler(scimServer)

	r := chi.NewRouter()
	r.Route("/api/v1/scim/v2", func(r chi.Router) {
		// Inject org context and SCIM auth for tests.
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				ctx := config.ContextWithOrg(r.Context(), scimHandlerTestOrgID)
				next.ServeHTTP(w, r.WithContext(ctx))
			})
		})
		r.Use(func(next http.Handler) http.Handler {
			return scimServer.AuthenticateSCIM(scimHandlerTestOrgID, next)
		})
		handler.Routes(r)
	})

	return r, scimServer
}

// --- Tests ---

func TestSCIMHandler_Integration(t *testing.T) {
	router, _ := scimRouter()

	t.Run("unauthenticated request returns 401", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/scim/v2/Users", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("create and list users via handler", func(t *testing.T) {
		// Create.
		body := `{"userName":"handler_user","active":true}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/scim/v2/Users", bytes.NewBufferString(body))
		req.Header.Set("Authorization", "Bearer scim-test-token")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)

		var created identity.SCIMUser
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))

		// List.
		req = httptest.NewRequest(http.MethodGet, "/api/v1/scim/v2/Users", nil)
		req.Header.Set("Authorization", "Bearer scim-test-token")
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var list identity.SCIMListResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &list))
		assert.Equal(t, 1, list.TotalResults)

		// Get by ID.
		req = httptest.NewRequest(http.MethodGet, "/api/v1/scim/v2/Users/"+created.ID, nil)
		req.Header.Set("Authorization", "Bearer scim-test-token")
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		// Delete.
		req = httptest.NewRequest(http.MethodDelete, "/api/v1/scim/v2/Users/"+created.ID, nil)
		req.Header.Set("Authorization", "Bearer scim-test-token")
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)
	})

	t.Run("create and list groups via handler", func(t *testing.T) {
		body := `{"displayName":"Admins"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/scim/v2/Groups", bytes.NewBufferString(body))
		req.Header.Set("Authorization", "Bearer scim-test-token")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)

		var created identity.SCIMGroup
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &created))

		// List.
		req = httptest.NewRequest(http.MethodGet, "/api/v1/scim/v2/Groups", nil)
		req.Header.Set("Authorization", "Bearer scim-test-token")
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var list identity.SCIMListResponse
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &list))
		assert.Equal(t, 1, list.TotalResults)
	})

	t.Run("discovery endpoints return correct schemas", func(t *testing.T) {
		// ServiceProviderConfig still requires auth in this setup.
		req := httptest.NewRequest(http.MethodGet, "/api/v1/scim/v2/ServiceProviderConfig", nil)
		req.Header.Set("Authorization", "Bearer scim-test-token")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		req = httptest.NewRequest(http.MethodGet, "/api/v1/scim/v2/ResourceTypes", nil)
		req.Header.Set("Authorization", "Bearer scim-test-token")
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		req = httptest.NewRequest(http.MethodGet, "/api/v1/scim/v2/Schemas", nil)
		req.Header.Set("Authorization", "Bearer scim-test-token")
		w = httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})
}
