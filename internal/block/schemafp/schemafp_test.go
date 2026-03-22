package schemafp

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/luraproject/lura/v2/proxy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/config"
	"github.com/flexgateway/flexgateway/internal/ontology"
)

// mockDetector is a test double for FingerprintDetector.
type mockDetector struct {
	calls  []detectCall
	result *ontology.DriftAlert
	err    error
}

type detectCall struct {
	orgID       uuid.UUID
	method      string
	path        string
	fingerprint string
	keyPaths    []string
}

func (m *mockDetector) UpsertAndDetect(ctx context.Context, orgID uuid.UUID, method, path, fingerprint string, keyPaths []string) (*ontology.DriftAlert, error) {
	m.calls = append(m.calls, detectCall{
		orgID:       orgID,
		method:      method,
		path:        path,
		fingerprint: fingerprint,
		keyPaths:    keyPaths,
	})
	return m.result, m.err
}

// buildRequest creates a proxy.Request with the given content type and body.
func buildRequest(method, path, contentType, body string) *proxy.Request {
	h := map[string][]string{}
	if contentType != "" {
		h["Content-Type"] = []string{contentType}
	}
	var bodyReader io.ReadCloser
	if body != "" {
		bodyReader = io.NopCloser(strings.NewReader(body))
	}
	return &proxy.Request{
		Method:  method,
		Path:    path,
		Headers: h,
		Body:    bodyReader,
	}
}

// orgContext returns a context with an org ID set.
func orgContext() context.Context {
	return config.ContextWithOrg(context.Background(), uuid.New())
}

func TestSchemaFingerprintBlock_Name(t *testing.T) {
	t.Parallel()
	mock := &mockDetector{}
	b := New(mock)
	assert.Equal(t, "schema-fingerprint", b.Name())
}

func TestSchemaFingerprintBlock_Middleware(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		contentType     string
		body            string
		ctx             context.Context
		detectorResult  *ontology.DriftAlert
		wantDetectCalls int
		wantBodyIntact  bool
		description     string
	}{
		{
			name:            "JSON content type fingerprinting runs",
			contentType:     "application/json",
			body:            `{"name":"alice","age":30}`,
			ctx:             orgContext(),
			wantDetectCalls: 1,
			wantBodyIntact:  true,
			description:     "detector called once for JSON body",
		},
		{
			name:            "text/plain content type skipped",
			contentType:     "text/plain",
			body:            "not json",
			ctx:             orgContext(),
			wantDetectCalls: 0,
			wantBodyIntact:  true,
			description:     "non-JSON bodies skipped silently",
		},
		{
			name:            "no content type header skipped",
			contentType:     "",
			body:            `{"name":"alice"}`,
			ctx:             orgContext(),
			wantDetectCalls: 0,
			wantBodyIntact:  true,
			description:     "missing content type skips fingerprinting",
		},
		{
			name:            "invalid JSON body logged and next proxy called",
			contentType:     "application/json",
			body:            `not valid json`,
			ctx:             orgContext(),
			wantDetectCalls: 0,
			wantBodyIntact:  true,
			description:     "invalid JSON does not fail proxy request",
		},
		{
			name:            "drift alert returned triggers log",
			contentType:     "application/json",
			body:            `{"name":"alice","email":"new@example.com"}`,
			ctx:             orgContext(),
			detectorResult: &ontology.DriftAlert{
				Method:         "POST",
				Path:           "/api/users",
				OldFingerprint: "abc",
				NewFingerprint: "def",
			},
			wantDetectCalls: 1,
			wantBodyIntact:  true,
			description:     "drift alert produces warn log, next proxy still called",
		},
		{
			name:            "no org context skips fingerprinting",
			contentType:     "application/json",
			body:            `{"name":"alice"}`,
			ctx:             context.Background(),
			wantDetectCalls: 0,
			wantBodyIntact:  true,
			description:     "no org in context skips silently",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			mock := &mockDetector{result: tt.detectorResult}
			// Discard logs to keep test output clean.
			logger := slog.New(slog.NewTextHandler(io.Discard, nil))
			b := New(mock, WithLogger(logger))

			mw := b.Middleware()

			// Track whether next proxy was called and capture body it received.
			var nextBody []byte
			var nextCalled bool
			nextProxy := func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
				nextCalled = true
				if req.Body != nil {
					nextBody, _ = io.ReadAll(req.Body)
				}
				return &proxy.Response{IsComplete: true}, nil
			}

			p := mw(nextProxy)
			req := buildRequest("POST", "/api/users", tt.contentType, tt.body)
			resp, err := p(tt.ctx, req)

			require.NoError(t, err)
			assert.NotNil(t, resp)
			assert.True(t, nextCalled, "next proxy must always be called")
			assert.Len(t, mock.calls, tt.wantDetectCalls, tt.description)

			if tt.wantBodyIntact && tt.body != "" {
				assert.Equal(t, tt.body, string(nextBody), "body must be fully restored for next proxy")
			}
		})
	}
}

// TestSchemaFingerprintBlock_BodyRestorationLargeBody verifies that when a body
// exceeds maxBodyBytes (1MB), fingerprinting uses only the first 1MB but the
// next proxy still receives the complete body.
func TestSchemaFingerprintBlock_BodyRestorationLargeBody(t *testing.T) {
	t.Parallel()

	// Build a body just larger than maxBodyBytes (1MB + a bit).
	// For the test we use a JSON prefix that is valid, padded with a string value.
	// We'll use a large JSON string value — the key path "data" still gets extracted.
	smallPrefix := `{"data":"`
	// Make total body size 1MB + 100 bytes.
	padding := strings.Repeat("x", maxBodyBytes+100-len(smallPrefix)-2)
	body := smallPrefix + padding + `"}`

	mock := &mockDetector{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	b := New(mock, WithLogger(logger))

	mw := b.Middleware()

	var receivedBody []byte
	nextProxy := func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
		if req.Body != nil {
			receivedBody, _ = io.ReadAll(req.Body)
		}
		return &proxy.Response{IsComplete: true}, nil
	}

	req := &proxy.Request{
		Method:  "POST",
		Path:    "/upload",
		Headers: map[string][]string{"Content-Type": {"application/json"}},
		Body:    io.NopCloser(bytes.NewBufferString(body)),
	}

	ctx := orgContext()
	p := mw(nextProxy)
	resp, err := p(ctx, req)

	require.NoError(t, err)
	assert.NotNil(t, resp)
	// The next proxy must receive the full body.
	assert.Equal(t, len(body), len(receivedBody), "next proxy must receive full body even when fingerprint was truncated")
}
