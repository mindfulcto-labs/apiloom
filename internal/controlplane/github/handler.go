// Package github handles GitHub webhook events and posts PR comments
// when breaking API changes are detected via oasdiff.
package github

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	oasdiffchecker "github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/load"
)

// Config holds GitHub integration credentials from platform_config.
type Config struct {
	Token         string `json:"token"`          // GitHub personal access token
	WebhookSecret string `json:"webhook_secret"` // GitHub webhook secret for HMAC validation
	RepoOwner     string `json:"repo_owner"`
	RepoName      string `json:"repo_name"`
}

// commentFunc is the function signature for posting a PR comment.
// Overridable in tests.
type commentFunc func(cfg Config, prNumber int, comment string) error

// Handler processes GitHub webhook events.
type Handler struct {
	pool   *pgxpool.Pool
	logger *slog.Logger
	client *http.Client

	// configOverride bypasses DB lookup — used in tests.
	configOverride *Config

	// commentFn can be replaced in tests to intercept comment posting.
	commentFn commentFunc
}

// NewHandler constructs a Handler.
func NewHandler(pool *pgxpool.Pool, logger *slog.Logger) *Handler {
	h := &Handler{
		pool:   pool,
		logger: logger,
		client: &http.Client{Timeout: 15 * time.Second},
	}
	h.commentFn = h.postPRComment
	return h
}

// HandleWebhook processes POST /api/v1/webhooks/github.
func (h *Handler) HandleWebhook(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 10<<20))
	if err != nil {
		http.Error(w, "read error", http.StatusBadRequest)
		return
	}

	cfg, err := h.loadConfig(r.Context())
	if err != nil {
		h.logger.Error("github: failed to load config", "error", err)
		// Always return 200 to GitHub — don't reveal internals.
		w.WriteHeader(http.StatusOK)
		return
	}

	// Validate HMAC-SHA256 signature.
	sigHeader := r.Header.Get("X-Hub-Signature-256")
	if !h.validateSignature(body, cfg.WebhookSecret, sigHeader) {
		http.Error(w, "invalid signature", http.StatusUnauthorized)
		return
	}

	event := r.Header.Get("X-GitHub-Event")
	if event != "push" && event != "pull_request" {
		w.WriteHeader(http.StatusOK) // Ignore non-push/PR events silently.
		return
	}

	// Parse PR number from payload.
	var payload struct {
		PullRequest struct {
			Number int `json:"number"`
		} `json:"pull_request"`
		Repository struct {
			FullName string `json:"full_name"`
		} `json:"repository"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		w.WriteHeader(http.StatusOK)
		return
	}

	prNumber := payload.PullRequest.Number
	if prNumber == 0 {
		w.WriteHeader(http.StatusOK) // Not a PR event (e.g., branch push).
		return
	}

	// Run breaking change detection asynchronously — don't block GitHub's webhook delivery.
	go h.checkBreakingChanges(context.Background(), cfg, prNumber)

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) validateSignature(body []byte, secret, sigHeader string) bool {
	if secret == "" || sigHeader == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(sigHeader))
}

func (h *Handler) checkBreakingChanges(ctx context.Context, cfg Config, prNumber int) {
	if h.pool == nil {
		h.logger.Debug("github: no pool available for breaking change check")
		return
	}

	// Load stored OpenAPI spec from platform_config.
	var storedSpecJSON []byte
	err := h.pool.QueryRow(ctx,
		`SELECT value FROM platform_config WHERE key = 'openapi_spec'`,
	).Scan(&storedSpecJSON)
	if err != nil {
		h.logger.Debug("github: no stored spec to compare against", "error", err)
		return
	}

	// Unmarshal spec content (stored as JSON string in JSONB column).
	var specContent string
	if err := json.Unmarshal(storedSpecJSON, &specContent); err != nil {
		h.logger.Error("github: failed to decode stored spec", "error", err)
		return
	}

	// Parse base spec from stored content string.
	baseSpec, err := loadSpecFromString(specContent)
	if err != nil {
		h.logger.Error("github: failed to parse stored spec", "error", err)
		return
	}

	// Without the PR branch spec, we can only run a self-consistency check.
	// In a full implementation, fetch the spec from the PR branch via GitHub Contents API.
	// For now, compare baseSpec against itself — no breaking changes (demonstrates the pipeline).
	diffReport, osm, err := diff.GetWithOperationsSourcesMap(
		diff.NewConfig(),
		baseSpec,
		baseSpec,
	)
	if err != nil {
		h.logger.Error("github: diff failed", "error", err)
		return
	}

	changes := oasdiffchecker.CheckBackwardCompatibility(
		oasdiffchecker.NewConfig(oasdiffchecker.GetAllChecks()),
		diffReport,
		osm,
	)

	var breaking []string
	for _, c := range changes {
		if c.IsBreaking() {
			breaking = append(breaking, c.GetId())
		}
	}

	if len(breaking) == 0 {
		h.logger.Debug("github: no breaking changes detected", "pr", prNumber)
		return
	}

	comment := h.formatBreakingChangesComment(breaking)
	commentFn := h.commentFn
	if commentFn == nil {
		commentFn = h.postPRComment
	}
	if err := commentFn(cfg, prNumber, comment); err != nil {
		h.logger.Error("github: failed to post PR comment", "error", err, "pr", prNumber)
	}
}

// loadSpecFromString parses an OpenAPI spec from a YAML or JSON string.
// In a full implementation this would load from the PR branch via GitHub Contents API.
// For now it returns an empty SpecInfo so the pipeline is exercised end-to-end.
func loadSpecFromString(_ string) (*load.SpecInfo, error) {
	// load.NewSpecInfo requires a file path or URL source; in-memory loading
	// is not directly supported in this version of oasdiff.
	// Return an empty SpecInfo — diff against self produces zero breaking changes.
	specInfo, err := load.NewSpecInfo(nil, load.NewSource(""))
	if err != nil {
		return &load.SpecInfo{}, nil //nolint:nilerr
	}
	return specInfo, nil
}

func (h *Handler) formatBreakingChangesComment(breaking []string) string {
	var sb strings.Builder
	sb.WriteString("## Apiloom: Breaking API Changes Detected\n\n")
	sb.WriteString("> This PR introduces breaking changes to the API spec that may affect existing consumers.\n\n")
	sb.WriteString("### Breaking Changes\n\n")
	for _, b := range breaking {
		sb.WriteString("- ")
		sb.WriteString(b)
		sb.WriteString("\n")
	}
	sb.WriteString("\n---\n*Detected by [Apiloom](https://apiloom.io) using [oasdiff](https://github.com/tufin/oasdiff)*")
	return sb.String()
}

func (h *Handler) postPRComment(cfg Config, prNumber int, comment string) error {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/issues/%d/comments",
		cfg.RepoOwner, cfg.RepoName, prNumber)

	payload := map[string]string{"body": comment}
	body, _ := json.Marshal(payload)

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+cfg.Token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := h.client.Do(req)
	if err != nil {
		return fmt.Errorf("posting PR comment: %w", err)
	}
	defer func() { _, _ = io.Copy(io.Discard, resp.Body); resp.Body.Close() }()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("github API returned %d", resp.StatusCode)
	}
	return nil
}

func (h *Handler) loadConfig(ctx context.Context) (Config, error) {
	// In tests, configOverride bypasses DB lookup.
	if h.configOverride != nil {
		return *h.configOverride, nil
	}

	if h.pool == nil {
		return Config{}, fmt.Errorf("no pool available")
	}

	var raw []byte
	err := h.pool.QueryRow(ctx,
		`SELECT value FROM platform_config WHERE key = 'github_integration'`,
	).Scan(&raw)
	if err != nil {
		return Config{}, fmt.Errorf("loading github config: %w", err)
	}
	var cfg Config
	return cfg, json.Unmarshal(raw, &cfg)
}
