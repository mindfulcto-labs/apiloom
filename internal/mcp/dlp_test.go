package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// testPresidioAnalyzeResponse is the JSON shape returned by Presidio /analyze in tests.
type testPresidioAnalyzeResponse []struct {
	EntityType string  `json:"entity_type"`
	Start      int     `json:"start"`
	End        int     `json:"end"`
	Score      float64 `json:"score"`
}

// testPresidioAnonymizeResponse is the JSON shape returned by Presidio /anonymize in tests.
type testPresidioAnonymizeResponse struct {
	Text string `json:"text"`
}

func TestDLPScanner_Scan(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		inputText      string
		serverResponse any
		serverStatus   int
		serverDelay    time.Duration
		wantFindings   int
		wantEntityType string
		wantErr        bool
	}{
		{
			name:      "email in text returns EMAIL_ADDRESS finding",
			inputText: "Contact me at user@example.com please",
			serverResponse: testPresidioAnalyzeResponse{
				{EntityType: "EMAIL_ADDRESS", Start: 14, End: 30, Score: 0.85},
			},
			serverStatus:   http.StatusOK,
			wantFindings:   1,
			wantEntityType: "EMAIL_ADDRESS",
		},
		{
			name:           "clean text returns empty findings",
			inputText:      "Hello, this is a safe message with no PII.",
			serverResponse: testPresidioAnalyzeResponse{},
			serverStatus:   http.StatusOK,
			wantFindings:   0,
		},
		{
			name:         "non-200 from Presidio returns error",
			inputText:    "some text",
			serverStatus: http.StatusInternalServerError,
			wantErr:      true,
		},
		{
			name:        "Presidio response delay >50ms returns error (timeout)",
			inputText:   "some text",
			serverDelay: 60 * time.Millisecond,
			serverResponse: testPresidioAnalyzeResponse{},
			serverStatus: http.StatusOK,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tt.serverDelay > 0 {
					time.Sleep(tt.serverDelay)
				}
				w.WriteHeader(tt.serverStatus)
				if tt.serverResponse != nil {
					_ = json.NewEncoder(w).Encode(tt.serverResponse)
				}
			}))
			defer srv.Close()

			scanner, err := NewDLPScanner(srv.URL, nil)
			require.NoError(t, err)

			ctx := context.Background()
			findings, err := scanner.Scan(ctx, tt.inputText)
			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			assert.Len(t, findings, tt.wantFindings)
			if tt.wantFindings > 0 {
				assert.Equal(t, tt.wantEntityType, findings[0].EntityType)
				assert.GreaterOrEqual(t, findings[0].Score, 0.5)
			}
		})
	}
}

func TestDLPScanner_NewDLPScanner_EmptyURL(t *testing.T) {
	t.Parallel()

	_, err := NewDLPScanner("", nil)
	require.Error(t, err, "empty presidioURL should return error at construction time")
}

func TestDLPScanner_Mask(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		inputText      string
		findings       []Finding
		serverResponse any
		serverStatus   int
		wantContains   string
		wantOriginal   bool
		wantErr        bool
	}{
		{
			name:      "mask replaces email with REDACTED pattern",
			inputText: "Contact me at user@example.com please",
			findings: []Finding{
				{EntityType: "EMAIL_ADDRESS", Start: 14, End: 30, Score: 0.85},
			},
			serverResponse: testPresidioAnonymizeResponse{Text: "Contact me at [REDACTED:EMAIL_ADDRESS] please"},
			serverStatus:   http.StatusOK,
			wantContains:   "[REDACTED:EMAIL_ADDRESS]",
		},
		{
			name:         "empty findings returns original text unchanged",
			inputText:    "Hello, clean text",
			findings:     []Finding{},
			wantOriginal: true,
		},
		{
			name:      "non-200 from anonymize returns error",
			inputText: "text with PII",
			findings: []Finding{
				{EntityType: "EMAIL_ADDRESS", Start: 0, End: 5, Score: 0.9},
			},
			serverStatus: http.StatusInternalServerError,
			wantErr:      true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.serverStatus)
				if tt.serverResponse != nil {
					_ = json.NewEncoder(w).Encode(tt.serverResponse)
				}
			}))
			defer srv.Close()

			scanner, err := NewDLPScanner(srv.URL, nil)
			require.NoError(t, err)

			ctx := context.Background()
			masked, err := scanner.Mask(ctx, tt.inputText, tt.findings)
			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
			if tt.wantOriginal {
				assert.Equal(t, tt.inputText, masked)
			}
			if tt.wantContains != "" {
				assert.Contains(t, masked, tt.wantContains)
			}
		})
	}
}
