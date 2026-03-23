package governance_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/governance"
)

// stubScorecardStore implements ScorecardStore for unit testing.
type stubScorecardStore struct {
	blocksForAPI  map[string][]string // apiID -> block names
	hasOpenAPI    map[string]bool
	hasExamples   map[string]bool
	hasDesc       map[string]bool
	testCoverage  map[string]float64 // apiID -> coverage (0–1), -1 = no data
	apisForTeam   map[string][]string // teamID -> []apiID
}

func (s *stubScorecardStore) ListBlocksForAPI(_ context.Context, apiID string) ([]string, error) {
	return s.blocksForAPI[apiID], nil
}

func (s *stubScorecardStore) HasOpenAPISpec(_ context.Context, apiID string) (bool, error) {
	return s.hasOpenAPI[apiID], nil
}

func (s *stubScorecardStore) HasExamples(_ context.Context, apiID string) (bool, error) {
	return s.hasExamples[apiID], nil
}

func (s *stubScorecardStore) HasDescription(_ context.Context, apiID string) (bool, error) {
	return s.hasDesc[apiID], nil
}

func (s *stubScorecardStore) TestCoverage(_ context.Context, apiID string) (float64, bool, error) {
	cov, ok := s.testCoverage[apiID]
	return cov, ok, nil
}

func (s *stubScorecardStore) ListAPIIDsForTeam(_ context.Context, teamID string) ([]string, error) {
	return s.apisForTeam[teamID], nil
}

func TestScorecardForAPI_Security(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		blocks     []string
		wantScore  float64
	}{
		{
			name:      "both auth and ratelimit",
			blocks:    []string{"api-key", "rate-limit"},
			wantScore: 1.0,
		},
		{
			name:      "auth only",
			blocks:    []string{"jwt"},
			wantScore: 0.5,
		},
		{
			name:      "ratelimit only",
			blocks:    []string{"rate-limit"},
			wantScore: 0.5,
		},
		{
			name:      "no security blocks",
			blocks:    []string{"cors"},
			wantScore: 0.0,
		},
		{
			name:      "no blocks at all",
			blocks:    []string{},
			wantScore: 0.0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			store := &stubScorecardStore{
				blocksForAPI:  map[string][]string{"api-1": tc.blocks},
				hasOpenAPI:    map[string]bool{"api-1": false},
				hasExamples:   map[string]bool{"api-1": false},
				hasDesc:       map[string]bool{"api-1": false},
				testCoverage:  map[string]float64{},
			}
			svc := governance.NewScorecardService(store)
			card, err := svc.ScorecardForAPI(context.Background(), "api-1")
			require.NoError(t, err)
			assert.InDelta(t, tc.wantScore, card.Security, 0.001, "security score mismatch")
		})
	}
}

func TestScorecardForAPI_Documentation(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		hasSpec   bool
		hasDesc   bool
		hasEx     bool
		wantScore float64
	}{
		{name: "spec + desc + examples", hasSpec: true, hasDesc: true, hasEx: true, wantScore: 1.0},
		{name: "spec only", hasSpec: true, hasDesc: false, hasEx: false, wantScore: 0.5},
		{name: "no spec", hasSpec: false, hasDesc: true, hasEx: true, wantScore: 0.0},
		{name: "nothing", hasSpec: false, hasDesc: false, hasEx: false, wantScore: 0.0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			store := &stubScorecardStore{
				blocksForAPI:  map[string][]string{"api-1": {}},
				hasOpenAPI:    map[string]bool{"api-1": tc.hasSpec},
				hasExamples:   map[string]bool{"api-1": tc.hasEx},
				hasDesc:       map[string]bool{"api-1": tc.hasDesc},
				testCoverage:  map[string]float64{},
			}
			svc := governance.NewScorecardService(store)
			card, err := svc.ScorecardForAPI(context.Background(), "api-1")
			require.NoError(t, err)
			assert.InDelta(t, tc.wantScore, card.Documentation, 0.001)
		})
	}
}

func TestScorecardForAPI_TestCoverage(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		cov       float64
		hasData   bool
		wantScore float64
	}{
		{name: "full coverage", cov: 1.0, hasData: true, wantScore: 1.0},
		{name: "partial coverage", cov: 0.75, hasData: true, wantScore: 0.75},
		{name: "zero coverage", cov: 0.0, hasData: true, wantScore: 0.0},
		{name: "no data defaults 0.5", cov: 0, hasData: false, wantScore: 0.5},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			covMap := map[string]float64{}
			if tc.hasData {
				covMap["api-1"] = tc.cov
			}
			store := &stubScorecardStore{
				blocksForAPI:  map[string][]string{"api-1": {}},
				hasOpenAPI:    map[string]bool{"api-1": false},
				hasExamples:   map[string]bool{"api-1": false},
				hasDesc:       map[string]bool{"api-1": false},
				testCoverage:  covMap,
			}
			svc := governance.NewScorecardService(store)
			card, err := svc.ScorecardForAPI(context.Background(), "api-1")
			require.NoError(t, err)
			assert.InDelta(t, tc.wantScore, card.TestCoverage, 0.001)
		})
	}
}

func TestScorecardForAPI_Overall(t *testing.T) {
	t.Parallel()
	// security=1.0, doc=1.0, test=1.0, consistency=1.0
	// overall = 1.0*0.4 + 1.0*0.2 + 1.0*0.2 + 1.0*0.2 = 1.0
	store := &stubScorecardStore{
		blocksForAPI:  map[string][]string{"api-1": {"api-key", "rate-limit"}},
		hasOpenAPI:    map[string]bool{"api-1": true},
		hasExamples:   map[string]bool{"api-1": true},
		hasDesc:       map[string]bool{"api-1": true},
		testCoverage:  map[string]float64{"api-1": 1.0},
	}
	svc := governance.NewScorecardService(store)
	card, err := svc.ScorecardForAPI(context.Background(), "api-1")
	require.NoError(t, err)
	assert.InDelta(t, 1.0, card.Overall, 0.001, "overall should be weighted average")
	assert.WithinDuration(t, time.Now(), card.ComputedAt, 5*time.Second)
	assert.Equal(t, "api-1", card.APIID)
}

func TestScorecardForTeam(t *testing.T) {
	t.Parallel()
	store := &stubScorecardStore{
		blocksForAPI: map[string][]string{
			"api-1": {"api-key", "rate-limit"},
			"api-2": {},
		},
		hasOpenAPI:   map[string]bool{"api-1": true, "api-2": false},
		hasExamples:  map[string]bool{"api-1": true, "api-2": false},
		hasDesc:      map[string]bool{"api-1": true, "api-2": false},
		testCoverage: map[string]float64{"api-1": 1.0, "api-2": 0.0},
		apisForTeam: map[string][]string{
			"team-1": {"api-1", "api-2"},
		},
	}
	svc := governance.NewScorecardService(store)
	team, err := svc.ScorecardForTeam(context.Background(), "team-1")
	require.NoError(t, err)
	assert.Equal(t, "team-1", team.TeamID)
	assert.Len(t, team.APIs, 2)
	// Average overall should be between 0 and 1
	assert.GreaterOrEqual(t, team.Average.Overall, 0.0)
	assert.LessOrEqual(t, team.Average.Overall, 1.0)
}

func TestScorecardForTeam_Empty(t *testing.T) {
	t.Parallel()
	store := &stubScorecardStore{
		blocksForAPI:  map[string][]string{},
		hasOpenAPI:    map[string]bool{},
		hasExamples:   map[string]bool{},
		hasDesc:       map[string]bool{},
		testCoverage:  map[string]float64{},
		apisForTeam:   map[string][]string{"team-empty": {}},
	}
	svc := governance.NewScorecardService(store)
	team, err := svc.ScorecardForTeam(context.Background(), "team-empty")
	require.NoError(t, err)
	assert.Equal(t, "team-empty", team.TeamID)
	assert.Empty(t, team.APIs)
}
