package declarative

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDetectDrift(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		manifest       *GatewayManifest
		actualRoutes   []RouteManifest
		actualBackends []BackendManifest
		wantDrift      bool
		wantMissing    int
		wantExtra      int
		wantModified   int
	}{
		{
			name: "no drift when everything matches",
			manifest: &GatewayManifest{
				Spec: ManifestSpec{
					Routes: []RouteManifest{
						{Name: "route-a", Config: map[string]interface{}{"endpoint": "/a"}},
					},
					Backends: []BackendManifest{
						{Name: "backend-a", Config: map[string]interface{}{"host": "http://a.example.com"}},
					},
				},
			},
			actualRoutes: []RouteManifest{
				{Name: "route-a", Config: map[string]interface{}{"endpoint": "/a"}},
			},
			actualBackends: []BackendManifest{
				{Name: "backend-a", Config: map[string]interface{}{"host": "http://a.example.com"}},
			},
			wantDrift:    false,
			wantMissing:  0,
			wantExtra:    0,
			wantModified: 0,
		},
		{
			name: "drift when resource missing from live",
			manifest: &GatewayManifest{
				Spec: ManifestSpec{
					Routes: []RouteManifest{
						{Name: "route-a", Config: map[string]interface{}{"endpoint": "/a"}},
						{Name: "route-b", Config: map[string]interface{}{"endpoint": "/b"}},
					},
				},
			},
			actualRoutes:   []RouteManifest{},
			actualBackends: nil,
			wantDrift:      true,
			wantMissing:    2,
			wantExtra:      0,
			wantModified:   0,
		},
		{
			name: "drift when extra resource in live",
			manifest: &GatewayManifest{
				Spec: ManifestSpec{
					Routes: nil,
				},
			},
			actualRoutes: []RouteManifest{
				{Name: "route-extra", Config: map[string]interface{}{"endpoint": "/extra"}},
			},
			actualBackends: nil,
			wantDrift:      true,
			wantMissing:    0,
			wantExtra:      1,
			wantModified:   0,
		},
		{
			name: "drift when resource modified",
			manifest: &GatewayManifest{
				Spec: ManifestSpec{
					Backends: []BackendManifest{
						{Name: "backend-a", Config: map[string]interface{}{"host": "http://new.example.com"}},
					},
				},
			},
			actualRoutes: nil,
			actualBackends: []BackendManifest{
				{Name: "backend-a", Config: map[string]interface{}{"host": "http://old.example.com"}},
			},
			wantDrift:    true,
			wantMissing:  0,
			wantExtra:    0,
			wantModified: 1,
		},
		{
			name: "mixed drift categories",
			manifest: &GatewayManifest{
				Spec: ManifestSpec{
					Routes: []RouteManifest{
						{Name: "new-route", Config: map[string]interface{}{"endpoint": "/new"}},
						{Name: "changed-route", Config: map[string]interface{}{"endpoint": "/changed-v2"}},
					},
					Backends: []BackendManifest{
						{Name: "ok-backend", Config: map[string]interface{}{"host": "http://ok.example.com"}},
					},
				},
			},
			actualRoutes: []RouteManifest{
				{Name: "changed-route", Config: map[string]interface{}{"endpoint": "/changed-v1"}},
				{Name: "stale-route", Config: map[string]interface{}{"endpoint": "/stale"}},
			},
			actualBackends: []BackendManifest{
				{Name: "ok-backend", Config: map[string]interface{}{"host": "http://ok.example.com"}},
			},
			wantDrift:    true,
			wantMissing:  1,
			wantExtra:    1,
			wantModified: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			before := time.Now()
			report := DetectDrift(tt.manifest, tt.actualRoutes, tt.actualBackends)
			after := time.Now()

			require.NotNil(t, report)
			assert.Equal(t, tt.wantDrift, report.HasDrift())
			assert.False(t, report.Timestamp.IsZero(), "timestamp should be set")
			assert.True(t, !report.Timestamp.Before(before) && !report.Timestamp.After(after),
				"timestamp should be between before and after")

			var missing, extra, modified int
			for _, e := range report.Entries {
				switch e.Action {
				case DiffCreate:
					missing++
				case DiffDelete:
					extra++
				case DiffUpdate:
					modified++
				}
			}
			assert.Equal(t, tt.wantMissing, missing, "missing count")
			assert.Equal(t, tt.wantExtra, extra, "extra count")
			assert.Equal(t, tt.wantModified, modified, "modified count")
		})
	}
}

func TestDriftReport_Summary(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		entries []DiffEntry
		want    string
	}{
		{
			name:    "no drift",
			entries: nil,
			want:    "No drift detected",
		},
		{
			name: "only missing",
			entries: []DiffEntry{
				{Kind: "route", Name: "r1", Action: DiffCreate},
			},
			want: "1 resource(s) drifted: 1 missing, 0 extra, 0 modified",
		},
		{
			name: "only extra",
			entries: []DiffEntry{
				{Kind: "route", Name: "r1", Action: DiffDelete},
				{Kind: "backend", Name: "b1", Action: DiffDelete},
			},
			want: "2 resource(s) drifted: 0 missing, 2 extra, 0 modified",
		},
		{
			name: "mixed",
			entries: []DiffEntry{
				{Kind: "route", Name: "r1", Action: DiffCreate},
				{Kind: "route", Name: "r2", Action: DiffDelete},
				{Kind: "backend", Name: "b1", Action: DiffUpdate},
			},
			want: "3 resource(s) drifted: 1 missing, 1 extra, 1 modified",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			report := &DriftReport{
				Entries:   tt.entries,
				Timestamp: time.Now(),
			}
			assert.Equal(t, tt.want, report.Summary())
		})
	}
}

func TestDriftReport_JSON(t *testing.T) {
	t.Parallel()

	report := &DriftReport{
		Entries: []DiffEntry{
			{Kind: "route", Name: "r1", Action: DiffCreate, Details: "new route"},
		},
		Timestamp: time.Date(2026, 3, 22, 10, 0, 0, 0, time.UTC),
	}

	data, err := json.Marshal(report)
	require.NoError(t, err)

	var decoded DriftReport
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Len(t, decoded.Entries, 1)
	assert.Equal(t, "route", decoded.Entries[0].Kind)
	assert.False(t, decoded.Timestamp.IsZero())
}
