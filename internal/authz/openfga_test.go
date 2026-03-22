package authz_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/authz"
)

func TestOpenFGAAuthorizer_NewOpenFGAAuthorizer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		cfg     authz.OpenFGAConfig
		wantErr bool
	}{
		{
			name: "valid config succeeds",
			cfg: authz.OpenFGAConfig{
				APIURL:  "https://openfga.example.com",
				StoreID: "store-123",
				APIKey:  "api-key-xyz",
			},
			wantErr: false,
		},
		{
			name: "missing APIURL returns ErrInvalidConfig",
			cfg: authz.OpenFGAConfig{
				APIURL:  "",
				StoreID: "store-123",
				APIKey:  "api-key-xyz",
			},
			wantErr: true,
		},
		{
			name: "missing StoreID returns ErrInvalidConfig",
			cfg: authz.OpenFGAConfig{
				APIURL:  "https://openfga.example.com",
				StoreID: "",
				APIKey:  "api-key-xyz",
			},
			wantErr: true,
		},
		{
			name: "missing APIKey returns ErrInvalidConfig",
			cfg: authz.OpenFGAConfig{
				APIURL:  "https://openfga.example.com",
				StoreID: "store-123",
				APIKey:  "",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			_, err := authz.NewOpenFGAAuthorizer(tt.cfg)
			if tt.wantErr {
				require.Error(t, err)
				assert.ErrorIs(t, err, authz.ErrInvalidOpenFGAConfig)
			} else {
				require.NoError(t, err)
			}
		})
	}
}

func TestOpenFGAAuthorizer_Check(t *testing.T) {
	t.Parallel()

	orgID := uuid.New()
	userID := "user-abc"

	t.Run("allowed=true from OpenFGA", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Verify request structure.
			assert.Equal(t, http.MethodPost, r.Method)
			assert.Contains(t, r.URL.Path, "check")
			assert.Equal(t, "Bearer test-api-key", r.Header.Get("Authorization"))

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]bool{"allowed": true}) //nolint:errcheck
		}))
		t.Cleanup(srv.Close)

		authorizer, err := authz.NewOpenFGAAuthorizer(authz.OpenFGAConfig{
			APIURL:  srv.URL,
			StoreID: "store-123",
			APIKey:  "test-api-key",
		})
		require.NoError(t, err)

		result, err := authorizer.Check(t.Context(), authz.AuthzRequest{
			UserID:   userID,
			OrgID:    orgID,
			Resource: "route",
			Action:   "write",
		})
		require.NoError(t, err)
		assert.True(t, result.Allowed)
	})

	t.Run("allowed=false from OpenFGA", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]bool{"allowed": false}) //nolint:errcheck
		}))
		t.Cleanup(srv.Close)

		authorizer, err := authz.NewOpenFGAAuthorizer(authz.OpenFGAConfig{
			APIURL:  srv.URL,
			StoreID: "store-123",
			APIKey:  "test-api-key",
		})
		require.NoError(t, err)

		result, err := authorizer.Check(t.Context(), authz.AuthzRequest{
			UserID: userID, OrgID: orgID, Resource: "route", Action: "write",
		})
		require.NoError(t, err)
		assert.False(t, result.Allowed)
	})

	t.Run("non-200 from OpenFGA returns error (fail-closed)", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusInternalServerError)
		}))
		t.Cleanup(srv.Close)

		authorizer, err := authz.NewOpenFGAAuthorizer(authz.OpenFGAConfig{
			APIURL:  srv.URL,
			StoreID: "store-123",
			APIKey:  "test-api-key",
		})
		require.NoError(t, err)

		_, err = authorizer.Check(t.Context(), authz.AuthzRequest{
			UserID: userID, OrgID: orgID, Resource: "route", Action: "write",
		})
		require.Error(t, err, "non-200 must return error (fail-closed)")
	})

	t.Run("200 with invalid JSON returns error", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("not-json")) //nolint:errcheck
		}))
		t.Cleanup(srv.Close)

		authorizer, err := authz.NewOpenFGAAuthorizer(authz.OpenFGAConfig{
			APIURL:  srv.URL,
			StoreID: "store-123",
			APIKey:  "test-api-key",
		})
		require.NoError(t, err)

		_, err = authorizer.Check(t.Context(), authz.AuthzRequest{
			UserID: userID, OrgID: orgID, Resource: "route", Action: "write",
		})
		require.Error(t, err)
	})

	t.Run("network error returns error (fail-closed)", func(t *testing.T) {
		t.Parallel()
		// Point at a closed server.
		authorizer, err := authz.NewOpenFGAAuthorizer(authz.OpenFGAConfig{
			APIURL:  "http://127.0.0.1:1", // nothing listening here
			StoreID: "store-123",
			APIKey:  "test-api-key",
		})
		require.NoError(t, err)

		_, err = authorizer.Check(t.Context(), authz.AuthzRequest{
			UserID: userID, OrgID: orgID, Resource: "route", Action: "write",
		})
		require.Error(t, err, "network error must return error (fail-closed)")
	})
}
