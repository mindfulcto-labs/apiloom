package insights

import (
	"context"
	"fmt"
	"log"
	"math"
	"time"

	"github.com/google/uuid"
)

// --- Data source interfaces (consumer-defined) ---

// BudgetStatus represents the current budget consumption for an agent.
type BudgetStatus struct {
	AgentID    string
	AgentName  string
	UsedValue  float64
	LimitValue float64
	PeriodEnd  time.Time
}

// BudgetQuerier provides agent budget status data.
type BudgetQuerier interface {
	ListBudgetStatuses(ctx context.Context, orgID uuid.UUID) ([]BudgetStatus, error)
}

// SLOStatus represents the current SLO evaluation for a service.
type SLOStatus struct {
	SLOID           string
	SLOName         string
	BurnRate        float64
	RemainingBudget float64
}

// SLOQuerier provides SLO status data.
type SLOQuerier interface {
	ListSLOStatuses(ctx context.Context, orgID uuid.UUID) ([]SLOStatus, error)
}

// RouteTraffic represents the traffic count for a route over a period.
type RouteTraffic struct {
	RouteID      string
	RouteName    string
	RequestCount int64
}

// TrafficQuerier provides route traffic data.
type TrafficQuerier interface {
	ListRouteTraffic(ctx context.Context, orgID uuid.UUID, since time.Time) ([]RouteTraffic, error)
}

// CertStatus represents a TLS certificate and its expiration.
type CertStatus struct {
	CertID    string
	Domain    string
	ExpiresAt time.Time
}

// CertQuerier provides certificate status data.
type CertQuerier interface {
	ListCertificates(ctx context.Context, orgID uuid.UUID) ([]CertStatus, error)
}

// RouteErrorRate represents the error rate for a route over a window.
type RouteErrorRate struct {
	RouteID   string
	RouteName string
	ErrorRate float64 // percentage (0-100)
}

// ErrorRateQuerier provides route error rate data.
type ErrorRateQuerier interface {
	ListRouteErrorRates(ctx context.Context, orgID uuid.UUID, window time.Duration) ([]RouteErrorRate, error)
}

// --- Rule implementations ---

// BudgetApproachingRule fires when an agent budget exceeds 80% with >1h remaining in period.
type BudgetApproachingRule struct {
	querier BudgetQuerier
}

// NewBudgetApproachingRule creates a BudgetApproachingRule with the given data source.
func NewBudgetApproachingRule(querier BudgetQuerier) *BudgetApproachingRule {
	return &BudgetApproachingRule{querier: querier}
}

func (r *BudgetApproachingRule) Name() string { return "budget_approaching" }

func (r *BudgetApproachingRule) Evaluate(ctx context.Context, orgID uuid.UUID) ([]Insight, error) {
	if r.querier == nil {
		log.Printf("insights: BudgetApproachingRule: data source unavailable, skipping")
		return nil, nil
	}

	statuses, err := r.querier.ListBudgetStatuses(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("listing budget statuses: %w", err)
	}

	var insights []Insight
	for _, b := range statuses {
		if b.LimitValue <= 0 {
			continue
		}

		ratio := b.UsedValue / b.LimitValue
		remaining := time.Until(b.PeriodEnd)

		if ratio >= 0.8 && remaining > 1*time.Hour {
			insights = append(insights, Insight{
				ID:             uuid.New(),
				Type:           "budget_approaching",
				Severity:       "warning",
				Title:          fmt.Sprintf("Agent %s approaching budget limit", b.AgentName),
				Description:    fmt.Sprintf("Agent %s has used %.0f%% of its budget with %s remaining in the period.", b.AgentName, ratio*100, formatDuration(remaining)),
				Recommendation: "Consider increasing budget or reviewing agent activity.",
				ActionURL:      fmt.Sprintf("/agents/%s", b.AgentID),
				NodeID:         b.AgentID,
				NodeType:       "agent",
				CreatedAt:      time.Now(),
			})
		}
	}

	return insights, nil
}

// SLODegradingRule fires when an SLO burn rate exceeds 1.5.
type SLODegradingRule struct {
	querier SLOQuerier
}

// NewSLODegradingRule creates a SLODegradingRule with the given data source.
func NewSLODegradingRule(querier SLOQuerier) *SLODegradingRule {
	return &SLODegradingRule{querier: querier}
}

func (r *SLODegradingRule) Name() string { return "slo_degrading" }

func (r *SLODegradingRule) Evaluate(ctx context.Context, orgID uuid.UUID) ([]Insight, error) {
	if r.querier == nil {
		log.Printf("insights: SLODegradingRule: data source unavailable, skipping")
		return nil, nil
	}

	statuses, err := r.querier.ListSLOStatuses(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("listing SLO statuses: %w", err)
	}

	var insights []Insight
	for _, s := range statuses {
		if s.BurnRate >= 1.5 {
			hoursRemaining := estimateBudgetExhaustion(s.RemainingBudget, s.BurnRate)
			insights = append(insights, Insight{
				ID:             uuid.New(),
				Type:           "slo_degrading",
				Severity:       "warning",
				Title:          fmt.Sprintf("SLO '%s' burn rate elevated", s.SLOName),
				Description:    fmt.Sprintf("SLO '%s' has a burn rate of %.1f (consuming budget %.0f%% faster than sustainable).", s.SLOName, s.BurnRate, (s.BurnRate-1)*100),
				Recommendation: fmt.Sprintf("Error budget will be exhausted in approximately %.0f hours at current rate.", hoursRemaining),
				ActionURL:      fmt.Sprintf("/slos/%s", s.SLOID),
				NodeID:         s.SLOID,
				NodeType:       "slo",
				CreatedAt:      time.Now(),
			})
		}
	}

	return insights, nil
}

// UnusedRouteRule fires for routes with zero traffic in 7 days.
type UnusedRouteRule struct {
	querier TrafficQuerier
}

// NewUnusedRouteRule creates an UnusedRouteRule with the given data source.
func NewUnusedRouteRule(querier TrafficQuerier) *UnusedRouteRule {
	return &UnusedRouteRule{querier: querier}
}

func (r *UnusedRouteRule) Name() string { return "unused_route" }

func (r *UnusedRouteRule) Evaluate(ctx context.Context, orgID uuid.UUID) ([]Insight, error) {
	if r.querier == nil {
		log.Printf("insights: UnusedRouteRule: data source unavailable, skipping")
		return nil, nil
	}

	since := time.Now().Add(-7 * 24 * time.Hour)
	routes, err := r.querier.ListRouteTraffic(ctx, orgID, since)
	if err != nil {
		return nil, fmt.Errorf("listing route traffic: %w", err)
	}

	var insights []Insight
	for _, rt := range routes {
		if rt.RequestCount == 0 {
			insights = append(insights, Insight{
				ID:             uuid.New(),
				Type:           "unused_route",
				Severity:       "info",
				Title:          fmt.Sprintf("Route '%s' has had no traffic for 7 days", rt.RouteName),
				Description:    fmt.Sprintf("Route '%s' received zero requests in the past 7 days.", rt.RouteName),
				Recommendation: "Consider deprecating or investigating why this route is unused.",
				ActionURL:      fmt.Sprintf("/routes/%s", rt.RouteID),
				NodeID:         rt.RouteID,
				NodeType:       "route",
				CreatedAt:      time.Now(),
			})
		}
	}

	return insights, nil
}

// CertificateExpiryRule fires for TLS certificates expiring within 14 days.
type CertificateExpiryRule struct {
	querier CertQuerier
}

// NewCertificateExpiryRule creates a CertificateExpiryRule with the given data source.
func NewCertificateExpiryRule(querier CertQuerier) *CertificateExpiryRule {
	return &CertificateExpiryRule{querier: querier}
}

func (r *CertificateExpiryRule) Name() string { return "cert_expiry" }

func (r *CertificateExpiryRule) Evaluate(ctx context.Context, orgID uuid.UUID) ([]Insight, error) {
	if r.querier == nil {
		log.Printf("insights: CertificateExpiryRule: data source unavailable, skipping")
		return nil, nil
	}

	certs, err := r.querier.ListCertificates(ctx, orgID)
	if err != nil {
		return nil, fmt.Errorf("listing certificates: %w", err)
	}

	var insights []Insight
	for _, c := range certs {
		daysUntilExpiry := time.Until(c.ExpiresAt).Hours() / 24

		if daysUntilExpiry <= 14 {
			severity := "warning"
			if daysUntilExpiry <= 7 {
				severity = "critical"
			}

			insights = append(insights, Insight{
				ID:             uuid.New(),
				Type:           "cert_expiry",
				Severity:       severity,
				Title:          fmt.Sprintf("Certificate for %s expires in %d days", c.Domain, int(math.Ceil(daysUntilExpiry))),
				Description:    fmt.Sprintf("TLS certificate for %s will expire on %s.", c.Domain, c.ExpiresAt.Format("2006-01-02")),
				Recommendation: "Rotate certificate or check cert-manager.",
				ActionURL:      fmt.Sprintf("/certificates/%s", c.CertID),
				NodeID:         c.CertID,
				NodeType:       "certificate",
				CreatedAt:      time.Now(),
			})
		}
	}

	return insights, nil
}

// HighErrorRateRule fires when a route has a sustained error rate >=5%.
type HighErrorRateRule struct {
	querier ErrorRateQuerier
}

// NewHighErrorRateRule creates a HighErrorRateRule with the given data source.
func NewHighErrorRateRule(querier ErrorRateQuerier) *HighErrorRateRule {
	return &HighErrorRateRule{querier: querier}
}

func (r *HighErrorRateRule) Name() string { return "high_error_rate" }

func (r *HighErrorRateRule) Evaluate(ctx context.Context, orgID uuid.UUID) ([]Insight, error) {
	if r.querier == nil {
		log.Printf("insights: HighErrorRateRule: data source unavailable, skipping")
		return nil, nil
	}

	routes, err := r.querier.ListRouteErrorRates(ctx, orgID, 1*time.Hour)
	if err != nil {
		return nil, fmt.Errorf("listing route error rates: %w", err)
	}

	var insights []Insight
	for _, rt := range routes {
		if rt.ErrorRate >= 5.0 {
			insights = append(insights, Insight{
				ID:             uuid.New(),
				Type:           "high_error_rate",
				Severity:       "critical",
				Title:          fmt.Sprintf("Route '%s' has %.1f%% error rate", rt.RouteName, rt.ErrorRate),
				Description:    fmt.Sprintf("Route '%s' has sustained a %.1f%% error rate over the past hour.", rt.RouteName, rt.ErrorRate),
				Recommendation: "Check backend health and recent changes.",
				ActionURL:      fmt.Sprintf("/routes/%s", rt.RouteID),
				NodeID:         rt.RouteID,
				NodeType:       "route",
				CreatedAt:      time.Now(),
			})
		}
	}

	return insights, nil
}

// --- Helpers ---

// estimateBudgetExhaustion estimates hours until SLO error budget is exhausted.
func estimateBudgetExhaustion(remainingBudget, burnRate float64) float64 {
	if burnRate <= 0 {
		return math.Inf(1)
	}
	// Simplified: assume 30-day window, remaining budget is fraction of total
	totalHours := 30.0 * 24.0
	hoursOfBudget := remainingBudget * totalHours
	return hoursOfBudget / burnRate
}

// formatDuration returns a human-readable duration string.
func formatDuration(d time.Duration) string {
	hours := int(d.Hours())
	if hours > 24 {
		days := hours / 24
		return fmt.Sprintf("%d days", days)
	}
	if hours > 0 {
		return fmt.Sprintf("%d hours", hours)
	}
	minutes := int(d.Minutes())
	return fmt.Sprintf("%d minutes", minutes)
}
