package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Finding describes a single PII entity detected in text.
type Finding struct {
	EntityType string  `json:"entity_type"` // e.g. "EMAIL_ADDRESS", "US_SSN"
	Start      int     `json:"start"`
	End        int     `json:"end"`
	Score      float64 `json:"score"` // confidence 0.0-1.0
}

// DLPScanner inspects text for PII and masks detected entities.
// This interface is defined in the consumer (mcp) package per project convention.
type DLPScanner interface {
	Scan(ctx context.Context, text string) ([]Finding, error)
	Mask(ctx context.Context, text string, findings []Finding) (string, error)
}

// PresidioDLPScanner calls the Presidio HTTP sidecar for PII detection and masking.
// Presidio must be deployed as a sidecar service (Python, MIT license).
//
// Fail-closed behavior: on any error (timeout, non-200, network), Scan() returns
// an error. The caller (server.go) must reject the request, not pass through.
type PresidioDLPScanner struct {
	presidioURL string
	client      *http.Client
}

// presidioEntities is the fixed entity list we scan for.
var presidioEntities = []string{
	"EMAIL_ADDRESS",
	"PHONE_NUMBER",
	"CREDIT_CARD",
	"US_SSN",
	"US_PASSPORT",
	"IP_ADDRESS",
	"PERSON",
}

// presidioDLPTimeout is the maximum time we wait for a Presidio response.
// Fail-closed at 50ms to prevent latency impacts on the hot path.
const presidioDLPTimeout = 50 * time.Millisecond

// maxPresidioResponseBytes is the maximum body size we read from Presidio.
const maxPresidioResponseBytes = 1 << 20 // 1MB

// NewDLPScanner creates a PresidioDLPScanner pointed at the given Presidio URL.
// Returns error if presidioURL is empty.
func NewDLPScanner(presidioURL string, client *http.Client) (*PresidioDLPScanner, error) {
	if strings.TrimSpace(presidioURL) == "" {
		return nil, fmt.Errorf("presidioURL is required for DLP scanner")
	}

	if client == nil {
		// Slightly longer than the context timeout to allow the context to fire.
		client = &http.Client{Timeout: 60 * time.Millisecond}
	}

	return &PresidioDLPScanner{
		presidioURL: strings.TrimRight(presidioURL, "/"),
		client:      client,
	}, nil
}

// presidioAnalyzeRequest is the POST body sent to Presidio /analyze.
type presidioAnalyzeRequest struct {
	Text     string   `json:"text"`
	Language string   `json:"language"`
	Entities []string `json:"entities"`
}

// presidioAnalyzeResult is a single finding from Presidio /analyze response.
type presidioAnalyzeResult struct {
	EntityType string  `json:"entity_type"`
	Start      int     `json:"start"`
	End        int     `json:"end"`
	Score      float64 `json:"score"`
}

// Scan calls Presidio /analyze to detect PII entities in text.
// Fails closed on any error — the caller must reject the request if err != nil.
func (s *PresidioDLPScanner) Scan(ctx context.Context, text string) ([]Finding, error) {
	ctx, cancel := context.WithTimeout(ctx, presidioDLPTimeout)
	defer cancel()

	reqBody, err := json.Marshal(presidioAnalyzeRequest{
		Text:     text,
		Language: "en",
		Entities: presidioEntities,
	})
	if err != nil {
		return nil, fmt.Errorf("marshaling Presidio analyze request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.presidioURL+"/analyze", bytes.NewReader(reqBody))
	if err != nil {
		return nil, fmt.Errorf("creating Presidio analyze request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("calling Presidio /analyze: %w", err)
	}
	defer resp.Body.Close()
	// Drain body to allow connection reuse.
	defer io.Copy(io.Discard, resp.Body) //nolint:errcheck

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Presidio /analyze returned status %d", resp.StatusCode)
	}

	// Wrap with LimitReader to prevent unbounded reads.
	var results []presidioAnalyzeResult
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxPresidioResponseBytes)).Decode(&results); err != nil {
		return nil, fmt.Errorf("decoding Presidio /analyze response: %w", err)
	}

	findings := make([]Finding, 0, len(results))
	for _, r := range results {
		findings = append(findings, Finding{
			EntityType: r.EntityType,
			Start:      r.Start,
			End:        r.End,
			Score:      r.Score,
		})
	}
	return findings, nil
}

// presidioAnonymizeRequest is the POST body sent to Presidio /anonymize.
type presidioAnonymizeRequest struct {
	Text            string                     `json:"text"`
	Anonymizers     map[string]anonymizerSpec  `json:"anonymizers"`
	AnalyzerResults []presidioAnalyzeResult    `json:"analyzer_results"`
}

// anonymizerSpec specifies the replacement strategy for an entity type.
type anonymizerSpec struct {
	Type     string `json:"type"`
	NewValue string `json:"new_value"`
}

// presidioAnonymizeResponse is the response body from Presidio /anonymize.
type presidioAnonymizeResponse struct {
	Text string `json:"text"`
}

// Mask calls Presidio /anonymize to replace PII findings with [REDACTED:TYPE] tokens.
// Returns the original text unchanged when findings is empty.
// Fails closed on any error.
func (s *PresidioDLPScanner) Mask(ctx context.Context, text string, findings []Finding) (string, error) {
	if len(findings) == 0 {
		return text, nil
	}

	ctx, cancel := context.WithTimeout(ctx, presidioDLPTimeout)
	defer cancel()

	// Build per-entity-type anonymizer rules using [REDACTED:TYPE] format.
	anonymizers := make(map[string]anonymizerSpec, len(findings)+1)
	for _, f := range findings {
		anonymizers[f.EntityType] = anonymizerSpec{
			Type:     "replace",
			NewValue: "[REDACTED:" + f.EntityType + "]",
		}
	}
	// Fallback for any entity not explicitly listed.
	anonymizers["DEFAULT"] = anonymizerSpec{Type: "replace", NewValue: "[REDACTED]"}

	// Convert our Findings to the Presidio analyzer_results format.
	analyzerResults := make([]presidioAnalyzeResult, 0, len(findings))
	for _, f := range findings {
		analyzerResults = append(analyzerResults, presidioAnalyzeResult{
			EntityType: f.EntityType,
			Start:      f.Start,
			End:        f.End,
			Score:      f.Score,
		})
	}

	reqBody, err := json.Marshal(presidioAnonymizeRequest{
		Text:            text,
		Anonymizers:     anonymizers,
		AnalyzerResults: analyzerResults,
	})
	if err != nil {
		return "", fmt.Errorf("marshaling Presidio anonymize request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.presidioURL+"/anonymize", bytes.NewReader(reqBody))
	if err != nil {
		return "", fmt.Errorf("creating Presidio anonymize request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("calling Presidio /anonymize: %w", err)
	}
	defer resp.Body.Close()
	defer io.Copy(io.Discard, resp.Body) //nolint:errcheck

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("Presidio /anonymize returned status %d", resp.StatusCode)
	}

	var result presidioAnonymizeResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxPresidioResponseBytes)).Decode(&result); err != nil {
		return "", fmt.Errorf("decoding Presidio /anonymize response: %w", err)
	}

	return result.Text, nil
}
