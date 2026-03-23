package controlplane

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/authz"
)

// ---------------------------------------------------------------------------
// Mock implementations
// ---------------------------------------------------------------------------

type mockPortalTeamStore struct {
	teams   []PortalTeam
	members []PortalTeamMember
	created *PortalTeam
	err     error
}

func (m *mockPortalTeamStore) CreateTeam(ctx context.Context, orgID uuid.UUID, name string) (*PortalTeam, error) {
	if m.err != nil {
		return nil, m.err
	}
	if m.created != nil {
		return m.created, nil
	}
	t := &PortalTeam{
		ID:        uuid.New(),
		OrgID:     orgID,
		Name:      name,
		CreatedAt: time.Now().UTC(),
	}
	return t, nil
}

func (m *mockPortalTeamStore) ListTeamsForConsumer(ctx context.Context, consumerID uuid.UUID) ([]PortalTeam, error) {
	return m.teams, m.err
}

func (m *mockPortalTeamStore) GetTeam(ctx context.Context, teamID uuid.UUID) (*PortalTeam, error) {
	for i := range m.teams {
		if m.teams[i].ID == teamID {
			return &m.teams[i], nil
		}
	}
	return nil, nil
}

func (m *mockPortalTeamStore) InviteMember(ctx context.Context, teamID uuid.UUID, email, role string) (*PortalTeamMember, error) {
	if m.err != nil {
		return nil, m.err
	}
	member := &PortalTeamMember{
		ID:     uuid.New(),
		TeamID: teamID,
		Email:  email,
		Role:   role,
		Status: "invited",
	}
	return member, nil
}

func (m *mockPortalTeamStore) ListMembers(ctx context.Context, teamID uuid.UUID) ([]PortalTeamMember, error) {
	return m.members, m.err
}

// ---------------------------------------------------------------------------
// Mock authorizer that records calls
// ---------------------------------------------------------------------------

type recordingAuthorizer struct {
	calledWith []authz.AuthzRequest
}

func (a *recordingAuthorizer) Check(ctx context.Context, req authz.AuthzRequest) (authz.AuthzResult, error) {
	a.calledWith = append(a.calledWith, req)
	return authz.AuthzResult{Allowed: true, Relation: "owner"}, nil
}

// ---------------------------------------------------------------------------
// Helper
// ---------------------------------------------------------------------------

func newTestPortalTeamsRouter(store PortalTeamStore, authorizer authz.Authorizer, consumerID uuid.UUID, orgID uuid.UUID) http.Handler {
	h := NewPortalTeamsHandler(store, authorizer)
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := PortalContextWithConsumer(r.Context(), PortalConsumer{ID: consumerID, OrgID: orgID})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	})
	h.Routes(r)
	return r
}

// ---------------------------------------------------------------------------
// TestTeamCreate
// ---------------------------------------------------------------------------

func TestTeamCreate(t *testing.T) {
	consumerID := uuid.New()
	orgID := uuid.New()

	store := &mockPortalTeamStore{}
	authorizer := &recordingAuthorizer{}
	router := newTestPortalTeamsRouter(store, authorizer, consumerID, orgID)

	body, _ := json.Marshal(map[string]string{"name": "Alpha Team"})
	req := httptest.NewRequest(http.MethodPost, "/teams", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	var got PortalTeam
	require.NoError(t, json.NewDecoder(rec.Body).Decode(&got))
	assert.Equal(t, "Alpha Team", got.Name)
	assert.NotEqual(t, uuid.Nil, got.ID)

	// Verify OpenFGA tuple was created (authorizer called)
	require.Len(t, authorizer.calledWith, 1, "OpenFGA tuple creation must call authorizer.Check")
	assert.Equal(t, "team", authorizer.calledWith[0].Resource)
}
