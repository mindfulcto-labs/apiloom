// Package governance provides the progressive autonomy engine for AI agent actions.
// scorecards.go adds cross-API governance scoring across 4 dimensions.
package governance

import (
	"context"
	"strings"
	"time"
)

// APIScorecard captures a per-API governance score across 4 weighted dimensions.
// Overall = Security*0.4 + Documentation*0.2 + TestCoverage*0.2 + Consistency*0.2
type APIScorecard struct {
	APIID         string    `json:"api_id"`
	Security      float64   `json:"security"`      // 0–1
	Documentation float64   `json:"documentation"` // 0–1
	TestCoverage  float64   `json:"test_coverage"` // 0–1
	Consistency   float64   `json:"consistency"`   // 0–1
	Overall       float64   `json:"overall"`       // weighted average
	ComputedAt    time.Time `json:"computed_at"`
}

// TeamScorecard aggregates per-API scorecards for all APIs owned by a team.
type TeamScorecard struct {
	TeamID  string        `json:"team_id"`
	APIs    []APIScorecard `json:"apis"`
	Average APIScorecard  `json:"average"` // mean across all APIs
}

// ScorecardStore is the data access interface used by ScorecardService.
// Defined in consumer package (this package) per Go interfaces-in-consumer rule.
type ScorecardStore interface {
	// ListBlocksForAPI returns the block names configured for the API.
	ListBlocksForAPI(ctx context.Context, apiID string) ([]string, error)
	// HasOpenAPISpec reports whether the API has a stored OpenAPI spec.
	HasOpenAPISpec(ctx context.Context, apiID string) (bool, error)
	// HasExamples reports whether the API spec includes example values.
	HasExamples(ctx context.Context, apiID string) (bool, error)
	// HasDescription reports whether the API has a description field.
	HasDescription(ctx context.Context, apiID string) (bool, error)
	// TestCoverage returns (coverage 0–1, found bool, error).
	// found is false when no test results exist for this API.
	TestCoverage(ctx context.Context, apiID string) (float64, bool, error)
	// ListAPIIDsForTeam returns all API IDs owned by the team.
	ListAPIIDsForTeam(ctx context.Context, teamID string) ([]string, error)
}

// ScorecardService computes governance scorecards per API and per team.
type ScorecardService struct {
	store ScorecardStore
}

// NewScorecardService creates a ScorecardService backed by the given store.
func NewScorecardService(store ScorecardStore) *ScorecardService {
	return &ScorecardService{store: store}
}

// ScorecardForAPI computes the 4-dimension scorecard for a single API.
func (s *ScorecardService) ScorecardForAPI(ctx context.Context, apiID string) (APIScorecard, error) {
	card := APIScorecard{
		APIID:       apiID,
		ComputedAt:  time.Now().UTC(),
		Consistency: 1.0, // default to full consistency — degraded by naming analyzer
	}

	var err error

	// --- Security dimension ---
	card.Security, err = s.computeSecurity(ctx, apiID)
	if err != nil {
		return APIScorecard{}, err
	}

	// --- Documentation dimension ---
	card.Documentation, err = s.computeDocumentation(ctx, apiID)
	if err != nil {
		return APIScorecard{}, err
	}

	// --- Test coverage dimension ---
	card.TestCoverage, err = s.computeTestCoverage(ctx, apiID)
	if err != nil {
		return APIScorecard{}, err
	}

	// Overall: weighted average as per spec.
	card.Overall = card.Security*0.4 +
		card.Documentation*0.2 +
		card.TestCoverage*0.2 +
		card.Consistency*0.2

	return card, nil
}

// computeSecurity scores the security dimension from configured blocks.
// 1.0 = both auth AND rate-limit present, 0.5 = only one, 0.0 = neither.
func (s *ScorecardService) computeSecurity(ctx context.Context, apiID string) (float64, error) {
	blocks, err := s.store.ListBlocksForAPI(ctx, apiID)
	if err != nil {
		return 0, err
	}

	hasAuth := false
	hasRateLimit := false
	for _, b := range blocks {
		bl := strings.ToLower(b)
		if strings.Contains(bl, "auth") || strings.Contains(bl, "jwt") ||
			strings.Contains(bl, "api-key") || strings.Contains(bl, "apikey") {
			hasAuth = true
		}
		if strings.Contains(bl, "rate") || strings.Contains(bl, "ratelimit") ||
			strings.Contains(bl, "rate-limit") {
			hasRateLimit = true
		}
	}

	switch {
	case hasAuth && hasRateLimit:
		return 1.0, nil
	case hasAuth || hasRateLimit:
		return 0.5, nil
	default:
		return 0.0, nil
	}
}

// computeDocumentation scores the documentation dimension.
// 1.0 = spec + description + examples, 0.5 = spec only, 0.0 = no spec.
func (s *ScorecardService) computeDocumentation(ctx context.Context, apiID string) (float64, error) {
	hasSpec, err := s.store.HasOpenAPISpec(ctx, apiID)
	if err != nil {
		return 0, err
	}
	if !hasSpec {
		return 0.0, nil
	}

	hasDesc, err := s.store.HasDescription(ctx, apiID)
	if err != nil {
		return 0, err
	}

	hasEx, err := s.store.HasExamples(ctx, apiID)
	if err != nil {
		return 0, err
	}

	if hasDesc && hasEx {
		return 1.0, nil
	}
	return 0.5, nil
}

// computeTestCoverage returns the test coverage score.
// If no test run results exist for this API, defaults to 0.5.
func (s *ScorecardService) computeTestCoverage(ctx context.Context, apiID string) (float64, error) {
	cov, found, err := s.store.TestCoverage(ctx, apiID)
	if err != nil {
		return 0, err
	}
	if !found {
		return 0.5, nil // no data → neutral score
	}
	return cov, nil
}

// ScorecardForTeam aggregates per-API scorecards for all APIs owned by the team.
func (s *ScorecardService) ScorecardForTeam(ctx context.Context, teamID string) (TeamScorecard, error) {
	apiIDs, err := s.store.ListAPIIDsForTeam(ctx, teamID)
	if err != nil {
		return TeamScorecard{}, err
	}

	team := TeamScorecard{TeamID: teamID}
	if len(apiIDs) == 0 {
		return team, nil
	}

	for _, id := range apiIDs {
		card, err := s.ScorecardForAPI(ctx, id)
		if err != nil {
			return TeamScorecard{}, err
		}
		team.APIs = append(team.APIs, card)
	}

	// Compute average.
	n := float64(len(team.APIs))
	avg := APIScorecard{APIID: teamID, ComputedAt: time.Now().UTC()}
	for _, c := range team.APIs {
		avg.Security += c.Security
		avg.Documentation += c.Documentation
		avg.TestCoverage += c.TestCoverage
		avg.Consistency += c.Consistency
		avg.Overall += c.Overall
	}
	avg.Security /= n
	avg.Documentation /= n
	avg.TestCoverage /= n
	avg.Consistency /= n
	avg.Overall /= n
	team.Average = avg

	return team, nil
}
