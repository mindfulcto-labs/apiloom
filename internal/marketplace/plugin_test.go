package marketplace

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewMarketplacePlugin(t *testing.T) {
	partnerID := uuid.New()
	manifest := PluginManifest{
		MinGatewayVersion: "0.5.0",
		MaxMemoryMB:       128,
		TimeoutSeconds:    5,
		DeclaredUpstreams: []string{"api.example.com:443"},
		Permissions:       []string{"read:headers"},
	}

	tests := []struct {
		name          string
		pluginName    string
		description   string
		version       string
		category      string
		grpcInterface string
		manifest      PluginManifest
		wantErr       bool
		errContains   string
	}{
		{
			name:          "valid plugin",
			pluginName:    "Rate Limiter Pro",
			description:   "Advanced rate limiting",
			version:       "1.0.0",
			category:      "security",
			grpcInterface: "localhost:9001",
			manifest:      manifest,
		},
		{
			name:          "missing name",
			pluginName:    "",
			description:   "desc",
			version:       "1.0",
			category:      "cat",
			grpcInterface: "localhost:9001",
			manifest:      manifest,
			wantErr:       true,
			errContains:   "name is required",
		},
		{
			name:          "missing description",
			pluginName:    "Plugin",
			description:   "",
			version:       "1.0",
			category:      "cat",
			grpcInterface: "localhost:9001",
			manifest:      manifest,
			wantErr:       true,
			errContains:   "description is required",
		},
		{
			name:          "missing version",
			pluginName:    "Plugin",
			description:   "desc",
			version:       "",
			category:      "cat",
			grpcInterface: "localhost:9001",
			manifest:      manifest,
			wantErr:       true,
			errContains:   "version is required",
		},
		{
			name:          "missing category",
			pluginName:    "Plugin",
			description:   "desc",
			version:       "1.0",
			category:      "",
			grpcInterface: "localhost:9001",
			manifest:      manifest,
			wantErr:       true,
			errContains:   "category is required",
		},
		{
			name:          "missing grpc interface",
			pluginName:    "Plugin",
			description:   "desc",
			version:       "1.0",
			category:      "cat",
			grpcInterface: "",
			manifest:      manifest,
			wantErr:       true,
			errContains:   "grpc_interface is required",
		},
		{
			name:          "invalid manifest timeout",
			pluginName:    "Plugin",
			description:   "desc",
			version:       "1.0",
			category:      "cat",
			grpcInterface: "localhost:9001",
			manifest:      PluginManifest{TimeoutSeconds: 0, MaxMemoryMB: 128},
			wantErr:       true,
			errContains:   "timeout_seconds must be positive",
		},
		{
			name:          "invalid manifest memory",
			pluginName:    "Plugin",
			description:   "desc",
			version:       "1.0",
			category:      "cat",
			grpcInterface: "localhost:9001",
			manifest:      PluginManifest{TimeoutSeconds: 5, MaxMemoryMB: 0},
			wantErr:       true,
			errContains:   "max_memory_mb must be positive",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p, err := NewMarketplacePlugin(partnerID, tc.pluginName, tc.description, tc.version, tc.category, tc.grpcInterface, tc.manifest)

			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.errContains)
				assert.Nil(t, p)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, p)
			assert.Equal(t, PluginStatusDraft, p.Status)
			assert.Equal(t, partnerID, p.PartnerID)
			assert.Equal(t, tc.pluginName, p.Name)
			assert.Equal(t, tc.grpcInterface, p.GRPCInterface)
			assert.Equal(t, int64(0), p.DownloadCount)
			assert.Equal(t, float64(0), p.AvgRating)
			assert.NotEqual(t, uuid.Nil, p.ID)
			assert.False(t, p.CreatedAt.IsZero())
		})
	}
}

func TestPluginRatingValidation(t *testing.T) {
	orgID := uuid.New()
	pluginID := uuid.New()

	tests := []struct {
		name        string
		score       int
		review      string
		wantErr     bool
		errContains string
	}{
		{"valid rating score 1", 1, "poor", false, ""},
		{"valid rating score 5", 5, "excellent", false, ""},
		{"valid rating score 3 no review", 3, "", false, ""},
		{"score too low", 0, "bad", true, "score must be between 1 and 5"},
		{"score too high", 6, "amazing", true, "score must be between 1 and 5"},
		{"negative score", -1, "", true, "score must be between 1 and 5"},
		{"review too long", 3, longString(2001), true, "review must be at most 2000 characters"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r, err := NewPluginRating(orgID, pluginID, tc.score, tc.review)

			if tc.wantErr {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.errContains)
				assert.Nil(t, r)
				return
			}

			require.NoError(t, err)
			require.NotNil(t, r)
			assert.Equal(t, orgID, r.OrgID)
			assert.Equal(t, pluginID, r.PluginID)
			assert.Equal(t, tc.score, r.Score)
			assert.NotEqual(t, uuid.Nil, r.ID)
		})
	}
}

func TestComputeAvgRating(t *testing.T) {
	tests := []struct {
		name   string
		scores []int
		expect float64
	}{
		{"no ratings", nil, 0},
		{"single rating", []int{4}, 4.0},
		{"multiple ratings", []int{1, 3, 5}, 3.0},
		{"all fives", []int{5, 5, 5, 5}, 5.0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var ratings []PluginRating
			for _, s := range tc.scores {
				ratings = append(ratings, PluginRating{Score: s})
			}
			assert.InDelta(t, tc.expect, ComputeAvgRating(ratings), 0.001)
		})
	}
}

func longString(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = 'a'
	}
	return string(b)
}

func TestPluginStatusTransitions(t *testing.T) {
	tests := []struct {
		from   PluginStatus
		to     PluginStatus
		expect bool
	}{
		{PluginStatusDraft, PluginStatusSubmitted, true},
		{PluginStatusDraft, PluginStatusPublished, false},
		{PluginStatusSubmitted, PluginStatusApproved, true},
		{PluginStatusSubmitted, PluginStatusRejected, true},
		{PluginStatusApproved, PluginStatusPublished, true},
		{PluginStatusPublished, PluginStatusDeprecated, true},
		{PluginStatusRejected, PluginStatusDraft, true},
		{PluginStatusPublished, PluginStatusDraft, false},
	}

	for _, tc := range tests {
		t.Run(fmt.Sprintf("%s_to_%s", tc.from, tc.to), func(t *testing.T) {
			p := &MarketplacePlugin{Status: tc.from}
			assert.Equal(t, tc.expect, p.CanTransitionTo(tc.to))
		})
	}
}
