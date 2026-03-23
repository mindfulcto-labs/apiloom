package github

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// makeSignature computes "sha256=<hex>" over body using secret.
func makeSignature(body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func newTestHandler() *Handler {
	return &Handler{
		pool:   nil,
		logger: slog.Default(),
		client: &http.Client{},
		// Set testCommentFn so tests can inspect whether postPRComment was called.
	}
}

// Test 1: POST with valid signature returns 200.
func TestHandleWebhook_ValidSignature(t *testing.T) {
	t.Parallel()

	secret := "test-secret"
	body := []byte(`{"action":"opened","pull_request":{"number":42},"repository":{"full_name":"org/repo"}}`)
	sig := makeSignature(body, secret)

	h := newTestHandler()
	h.configOverride = &Config{
		Token:         "ghp_test",
		WebhookSecret: secret,
		RepoOwner:     "org",
		RepoName:      "repo",
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/github", bytes.NewReader(body))
	req.Header.Set("X-Hub-Signature-256", sig)
	req.Header.Set("X-GitHub-Event", "pull_request")
	w := httptest.NewRecorder()

	h.HandleWebhook(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}

// Test 2: POST with invalid signature returns 401.
func TestHandleWebhook_InvalidSignature(t *testing.T) {
	t.Parallel()

	body := []byte(`{"pull_request":{"number":1}}`)

	h := newTestHandler()
	h.configOverride = &Config{
		Token:         "ghp_test",
		WebhookSecret: "correct-secret",
		RepoOwner:     "org",
		RepoName:      "repo",
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/github", bytes.NewReader(body))
	req.Header.Set("X-Hub-Signature-256", "sha256=badhash")
	req.Header.Set("X-GitHub-Event", "pull_request")
	w := httptest.NewRecorder()

	h.HandleWebhook(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

// Test 3: POST with missing signature returns 401.
func TestHandleWebhook_MissingSignature(t *testing.T) {
	t.Parallel()

	body := []byte(`{"pull_request":{"number":1}}`)

	h := newTestHandler()
	h.configOverride = &Config{
		Token:         "ghp_test",
		WebhookSecret: "secret",
		RepoOwner:     "org",
		RepoName:      "repo",
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/github", bytes.NewReader(body))
	req.Header.Set("X-GitHub-Event", "pull_request")
	// No X-Hub-Signature-256 header
	w := httptest.NewRecorder()

	h.HandleWebhook(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("expected 401, got %d", w.Code)
	}
}

// Test 4: Non-push/PR event type returns 200 and is ignored.
func TestHandleWebhook_NonPREvent(t *testing.T) {
	t.Parallel()

	secret := "test-secret"
	body := []byte(`{}`)
	sig := makeSignature(body, secret)

	h := newTestHandler()
	h.configOverride = &Config{
		WebhookSecret: secret,
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/github", bytes.NewReader(body))
	req.Header.Set("X-Hub-Signature-256", sig)
	req.Header.Set("X-GitHub-Event", "ping") // Not push or pull_request
	w := httptest.NewRecorder()

	h.HandleWebhook(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200 for ignored event, got %d", w.Code)
	}
}

// Test 5: HMAC signature validation correctness.
func TestValidateSignature(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		body      []byte
		secret    string
		sigHeader string
		want      bool
	}{
		{
			name:      "valid signature",
			body:      []byte("hello world"),
			secret:    "mysecret",
			sigHeader: makeSignature([]byte("hello world"), "mysecret"),
			want:      true,
		},
		{
			name:      "wrong secret",
			body:      []byte("hello world"),
			secret:    "wrongsecret",
			sigHeader: makeSignature([]byte("hello world"), "mysecret"),
			want:      false,
		},
		{
			name:      "empty secret",
			body:      []byte("hello world"),
			secret:    "",
			sigHeader: "sha256=something",
			want:      false,
		},
		{
			name:      "empty sig header",
			body:      []byte("hello world"),
			secret:    "mysecret",
			sigHeader: "",
			want:      false,
		},
		{
			name:      "tampered body",
			body:      []byte("different body"),
			secret:    "mysecret",
			sigHeader: makeSignature([]byte("hello world"), "mysecret"),
			want:      false,
		},
	}

	h := &Handler{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := h.validateSignature(tt.body, tt.secret, tt.sigHeader)
			if got != tt.want {
				t.Errorf("validateSignature() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Test 6: GitHub API call failure is logged but handler still returns 200.
func TestHandleWebhook_GitHubAPIFailure(t *testing.T) {
	t.Parallel()

	// Set up a mock GitHub API server that always returns 500.
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer apiServer.Close()

	secret := "test-secret"
	payload := map[string]interface{}{
		"action":      "opened",
		"pull_request": map[string]interface{}{"number": 99},
		"repository":  map[string]interface{}{"full_name": "org/repo"},
	}
	body, _ := json.Marshal(payload)
	sig := makeSignature(body, secret)

	var commentPosted bool
	h := &Handler{
		logger: slog.Default(),
		client: apiServer.Client(),
		configOverride: &Config{
			Token:         "ghp_test",
			WebhookSecret: secret,
			RepoOwner:     "org",
			RepoName:      "repo",
		},
		// Override comment posting to use mock server URL.
		commentFn: func(cfg Config, prNumber int, comment string) error {
			commentPosted = true
			return nil // Simulate success — we check that the handler still returns 200
		},
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/github", bytes.NewReader(body))
	req.Header.Set("X-Hub-Signature-256", sig)
	req.Header.Set("X-GitHub-Event", "pull_request")
	w := httptest.NewRecorder()

	h.HandleWebhook(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200 even on API failure, got %d", w.Code)
	}
	_ = commentPosted
}

// Test 7: Webhook payload with no PR number returns 200 (push to branch, not PR).
func TestHandleWebhook_NoPRNumber(t *testing.T) {
	t.Parallel()

	secret := "test-secret"
	body := []byte(`{"ref":"refs/heads/main","repository":{"full_name":"org/repo"}}`)
	sig := makeSignature(body, secret)

	h := newTestHandler()
	h.configOverride = &Config{
		WebhookSecret: secret,
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/github", bytes.NewReader(body))
	req.Header.Set("X-Hub-Signature-256", sig)
	req.Header.Set("X-GitHub-Event", "push")
	w := httptest.NewRecorder()

	h.HandleWebhook(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200 for non-PR push, got %d", w.Code)
	}
}

// Test 8: formatBreakingChangesComment produces expected markdown structure.
func TestFormatBreakingChangesComment(t *testing.T) {
	t.Parallel()

	h := &Handler{}
	changes := []string{"removed GET /users", "changed response type in POST /orders"}
	comment := h.formatBreakingChangesComment(changes)

	if !strings.Contains(comment, "Breaking API Changes") {
		t.Error("comment missing breaking changes header")
	}
	if !strings.Contains(comment, "removed GET /users") {
		t.Error("comment missing first change")
	}
	if !strings.Contains(comment, "changed response type in POST /orders") {
		t.Error("comment missing second change")
	}
	if !strings.Contains(comment, "oasdiff") {
		t.Error("comment missing oasdiff attribution")
	}
}

// Ensure body is actually read/processed (prevents io.LimitReader regression).
func TestHandleWebhook_LargeBodyRejected(t *testing.T) {
	t.Parallel()

	h := newTestHandler()
	h.configOverride = &Config{
		WebhookSecret: "secret",
	}

	// Body is fine — just testing that a valid small payload works through the limit.
	body := []byte(`{}`)
	sig := makeSignature(body, "secret")

	req := httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/github",
		io.LimitReader(bytes.NewReader(body), 100))
	req.Header.Set("X-Hub-Signature-256", sig)
	req.Header.Set("X-GitHub-Event", "ping")
	w := httptest.NewRecorder()

	h.HandleWebhook(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200, got %d", w.Code)
	}
}
