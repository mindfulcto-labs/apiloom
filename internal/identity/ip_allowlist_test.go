package identity

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseAllowlist(t *testing.T) {
	tests := []struct {
		name    string
		cidrs   []string
		wantLen int
		wantErr bool
	}{
		{
			name:    "empty list returns empty allowlist",
			cidrs:   nil,
			wantLen: 0,
		},
		{
			name:    "valid public CIDRs",
			cidrs:   []string{"1.2.3.0/24", "8.8.8.0/24"},
			wantLen: 2,
		},
		{
			name:    "invalid CIDR format",
			cidrs:   []string{"not-a-cidr"},
			wantErr: true,
		},
		{
			name:    "private range 10.x rejected",
			cidrs:   []string{"10.0.0.0/8"},
			wantErr: true,
		},
		{
			name:    "private range 192.168.x rejected",
			cidrs:   []string{"192.168.1.0/24"},
			wantErr: true,
		},
		{
			name:    "private range 172.16.x rejected",
			cidrs:   []string{"172.16.0.0/12"},
			wantErr: true,
		},
		{
			name:    "link-local range rejected",
			cidrs:   []string{"169.254.0.0/16"},
			wantErr: true,
		},
		{
			name:    "localhost rejected",
			cidrs:   []string{"127.0.0.0/8"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseAllowlist(tt.cidrs)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.wantLen, len(got.CIDRs))
		})
	}
}

func TestIPAllowlist_Contains(t *testing.T) {
	allowlist, err := ParseAllowlist([]string{"1.2.3.0/24", "5.6.0.0/16"})
	require.NoError(t, err)

	tests := []struct {
		name string
		ip   string
		want bool
	}{
		{"IP in first CIDR", "1.2.3.100", true},
		{"IP in second CIDR", "5.6.7.8", true},
		{"IP not in any CIDR", "9.9.9.9", false},
		{"boundary IP (network address)", "1.2.3.0", true},
		{"boundary IP (broadcast)", "1.2.3.255", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ip := net.ParseIP(tt.ip)
			require.NotNil(t, ip)
			assert.Equal(t, tt.want, allowlist.Contains(ip))
		})
	}
}

func TestIPAllowlist_IsEmpty(t *testing.T) {
	empty, err := ParseAllowlist(nil)
	require.NoError(t, err)
	assert.True(t, empty.IsEmpty())

	nonEmpty, err := ParseAllowlist([]string{"1.2.3.0/24"})
	require.NoError(t, err)
	assert.False(t, nonEmpty.IsEmpty())
}

// --- Mock AllowlistProvider ---

type mockAllowlistProvider struct {
	allowlists map[uuid.UUID]*IPAllowlist
}

func (m *mockAllowlistProvider) GetAllowlist(orgID uuid.UUID) *IPAllowlist {
	return m.allowlists[orgID]
}

func TestIPAllowlistMiddleware(t *testing.T) {
	orgID := uuid.MustParse("30000000-0000-0000-0000-000000000001")

	allowlist, err := ParseAllowlist([]string{"1.2.3.0/24"})
	require.NoError(t, err)

	provider := &mockAllowlistProvider{
		allowlists: map[uuid.UUID]*IPAllowlist{orgID: allowlist},
	}

	orgExtractor := func(r *http.Request) (uuid.UUID, bool) {
		// Simple: always return orgID.
		return orgID, true
	}

	mw := IPAllowlistMiddleware(provider, orgExtractor)

	inner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK")) //nolint:errcheck
	})
	handler := mw(inner)

	t.Run("allowed IP passes through", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.RemoteAddr = "1.2.3.100:12345"
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.Equal(t, "OK", w.Body.String())
	})

	t.Run("blocked IP returns 403", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.RemoteAddr = "9.9.9.9:12345"
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)

		assert.Equal(t, http.StatusForbidden, w.Code)
		assert.Contains(t, w.Body.String(), "IP not in allowlist")
	})

	t.Run("empty allowlist permits all IPs", func(t *testing.T) {
		emptyOrgID := uuid.MustParse("30000000-0000-0000-0000-000000000002")
		emptyProvider := &mockAllowlistProvider{
			allowlists: map[uuid.UUID]*IPAllowlist{emptyOrgID: {}},
		}
		emptyExtractor := func(_ *http.Request) (uuid.UUID, bool) {
			return emptyOrgID, true
		}
		emptyMW := IPAllowlistMiddleware(emptyProvider, emptyExtractor)
		emptyHandler := emptyMW(inner)

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.RemoteAddr = "9.9.9.9:12345"
		w := httptest.NewRecorder()
		emptyHandler.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("no org context passes through", func(t *testing.T) {
		noOrgExtractor := func(_ *http.Request) (uuid.UUID, bool) {
			return uuid.Nil, false
		}
		noOrgMW := IPAllowlistMiddleware(provider, noOrgExtractor)
		noOrgHandler := noOrgMW(inner)

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.RemoteAddr = "9.9.9.9:12345"
		w := httptest.NewRecorder()
		noOrgHandler.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("nil allowlist (not configured) permits all", func(t *testing.T) {
		noConfigOrgID := uuid.MustParse("30000000-0000-0000-0000-000000000003")
		nilProvider := &mockAllowlistProvider{
			allowlists: map[uuid.UUID]*IPAllowlist{},
		}
		nilExtractor := func(_ *http.Request) (uuid.UUID, bool) {
			return noConfigOrgID, true
		}
		nilMW := IPAllowlistMiddleware(nilProvider, nilExtractor)
		nilHandler := nilMW(inner)

		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.RemoteAddr = "9.9.9.9:12345"
		w := httptest.NewRecorder()
		nilHandler.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})
}
