package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// RegisterIntelligenceTools registers the intelligence tools with the given registry.
// These tools wrap the NL query and insights endpoints from the control plane.
func RegisterIntelligenceTools(reg *Registry, client *http.Client, apiBaseURL, orgID string) {
	h := &crudHelper{client: client, baseURL: strings.TrimRight(apiBaseURL, "/"), orgID: orgID}

	reg.Register(&Tool{
		Name:        "impact-analysis",
		Description: "Analyze the impact of a proposed change using the intelligence engine. Calls the NL query endpoint and returns a structured impact assessment with confidence score and suggested actions.",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"question":{"type":"string","description":"The impact question to analyze (e.g., 'What happens if I deprecate the payments API?')"},"context":{"type":"string","description":"Optional context about the change being considered"}},"required":["question"]}`),
		Handler:     h.impactAnalysis,
	})

	reg.Register(&Tool{
		Name:        "get-insights",
		Description: "Get current intelligence insights for the API gateway — anomalies, performance issues, security recommendations, and optimization opportunities.",
		InputSchema: json.RawMessage(`{"type":"object","properties":{"severity":{"type":"string","enum":["info","warning","critical"],"description":"Filter by severity level"},"limit":{"type":"integer","description":"Maximum number of insights to return (1-100, default 20)"}}}`),
		Handler:     h.getInsights,
	})
}

// ---------------------------------------------------------------------------
// impact-analysis
// ---------------------------------------------------------------------------

type impactAnalysisArgs struct {
	Question string `json:"question"`
	Context  string `json:"context"`
}

func (h *crudHelper) impactAnalysis(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
	var a impactAnalysisArgs
	if args != nil {
		if err := json.Unmarshal(args, &a); err != nil {
			return nil, fmt.Errorf("invalid arguments: %w", err)
		}
	}

	if a.Question == "" {
		return nil, fmt.Errorf("question is required")
	}

	// Format as an impact analysis question.
	question := "Impact analysis: " + a.Question
	if a.Context != "" {
		question += "\nContext: " + a.Context
	}

	// Call NL query endpoint with 10s timeout per concurrency rules.
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	reqBody := map[string]any{
		"question": question,
		"context":  map[string]string{"source": "mcp-impact-analysis"},
	}

	data, err := h.doRequest(ctx, http.MethodPost, "/api/v1/nl/query", reqBody)
	if err != nil {
		// Check for rate limited error.
		if strings.Contains(err.Error(), "429") || strings.Contains(err.Error(), "rate limit") {
			return nil, fmt.Errorf("Intelligence service rate limited, retry after 60s")
		}
		return nil, fmt.Errorf("calling intelligence service: %w", err)
	}

	// Parse the NL answer and format as readable text.
	var answer struct {
		Answer           string  `json:"answer"`
		QueryType        string  `json:"query_type"`
		Confidence       float64 `json:"confidence"`
		Sources          []string `json:"sources"`
		SuggestedActions []struct {
			ID         string `json:"id"`
			Label      string `json:"label"`
			ActionType string `json:"action_type"`
			RiskLevel  string `json:"risk_level"`
		} `json:"suggested_actions"`
		TurnID string `json:"turn_id"`
	}

	if err := json.Unmarshal(data, &answer); err != nil {
		return nil, fmt.Errorf("parsing intelligence response: %w", err)
	}

	// Format as human-readable text.
	var sb strings.Builder
	fmt.Fprintf(&sb, "## Impact Analysis\n\n")
	fmt.Fprintf(&sb, "**Question:** %s\n\n", a.Question)
	fmt.Fprintf(&sb, "**Answer:** %s\n\n", answer.Answer)
	fmt.Fprintf(&sb, "**Confidence:** %.0f%% (%s query)\n\n", answer.Confidence*100, answer.QueryType)

	if len(answer.Sources) > 0 {
		fmt.Fprintf(&sb, "**Evidence from:** %s\n\n", strings.Join(answer.Sources, ", "))
	}

	if len(answer.SuggestedActions) > 0 {
		fmt.Fprintf(&sb, "**Suggested Actions:**\n")
		for i, action := range answer.SuggestedActions {
			fmt.Fprintf(&sb, "%d. [%s risk] %s\n", i+1, action.RiskLevel, action.Label)
		}
	}

	result := map[string]any{
		"summary":           sb.String(),
		"confidence":        answer.Confidence,
		"query_type":        answer.QueryType,
		"sources":           answer.Sources,
		"suggested_actions": answer.SuggestedActions,
		"turn_id":           answer.TurnID,
	}

	return json.MarshalIndent(result, "", "  ")
}

// ---------------------------------------------------------------------------
// get-insights
// ---------------------------------------------------------------------------

type getInsightsArgs struct {
	Severity string `json:"severity"`
	Limit    int    `json:"limit"`
}

func (h *crudHelper) getInsights(ctx context.Context, args json.RawMessage) (json.RawMessage, error) {
	var a getInsightsArgs
	if args != nil {
		_ = json.Unmarshal(args, &a)
	}
	if a.Limit <= 0 {
		a.Limit = 20
	}
	if a.Limit > 100 {
		a.Limit = 100
	}

	// Build query parameters.
	params := url.Values{}
	params.Set("limit", fmt.Sprintf("%d", a.Limit))
	if a.Severity != "" {
		params.Set("severity", a.Severity)
	}

	// Call insights endpoint with 10s timeout.
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	path := "/api/v1/insights?" + params.Encode()
	data, err := h.doRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, fmt.Errorf("fetching insights: %w", err)
	}

	// Parse response.
	var resp struct {
		Data []struct {
			ID             string `json:"id"`
			Type           string `json:"type"`
			Severity       string `json:"severity"`
			Title          string `json:"title"`
			Description    string `json:"description"`
			Recommendation string `json:"recommendation"`
			ActionURL      string `json:"action_url"`
			CreatedAt      string `json:"created_at"`
		} `json:"data"`
		HasMore bool `json:"has_more"`
	}

	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, fmt.Errorf("parsing insights response: %w", err)
	}

	if len(resp.Data) == 0 {
		result := map[string]any{
			"message": "No insights found",
			"count":   0,
		}
		return json.MarshalIndent(result, "", "  ")
	}

	// Format each insight as text.
	var sb strings.Builder
	fmt.Fprintf(&sb, "## API Gateway Insights (%d found)\n\n", len(resp.Data))

	for _, insight := range resp.Data {
		emoji := severityEmoji(insight.Severity)
		fmt.Fprintf(&sb, "%s **[%s]** %s\n", emoji, strings.ToUpper(insight.Severity), insight.Title)
		fmt.Fprintf(&sb, "   %s\n", insight.Description)
		if insight.Recommendation != "" {
			fmt.Fprintf(&sb, "   Recommendation: %s\n", insight.Recommendation)
		}
		fmt.Fprintln(&sb)
	}

	if resp.HasMore {
		fmt.Fprintf(&sb, "*(showing %d of more results — increase limit to see more)*\n", a.Limit)
	}

	result := map[string]any{
		"summary":  sb.String(),
		"count":    len(resp.Data),
		"has_more": resp.HasMore,
		"insights": resp.Data,
	}

	return json.MarshalIndent(result, "", "  ")
}

// severityEmoji returns an emoji for the given severity level.
func severityEmoji(severity string) string {
	switch strings.ToLower(severity) {
	case "critical":
		return "🔴"
	case "warning":
		return "⚠️"
	default:
		return "ℹ️"
	}
}
