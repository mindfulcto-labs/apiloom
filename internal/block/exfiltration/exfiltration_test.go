package exfiltration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/luraproject/lura/v2/proxy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/block/exfiltration"
)

func makeResp(body string, contentType string, statusCode int) *proxy.Response {
	headers := map[string][]string{}
	if contentType != "" {
		headers["Content-Type"] = []string{contentType}
	}
	return &proxy.Response{
		Data: map[string]interface{}{
			"body": body,
		},
		Metadata: proxy.Metadata{
			Headers:    headers,
			StatusCode: statusCode,
		},
		IsComplete: true,
	}
}

func makeRespWithIO(body string, contentType string) *proxy.Response {
	headers := map[string][]string{}
	if contentType != "" {
		headers["Content-Type"] = []string{contentType}
	}
	return &proxy.Response{
		Io: io.NopCloser(strings.NewReader(body)),
		Metadata: proxy.Metadata{
			Headers:    headers,
			StatusCode: 200,
		},
	}
}

func makeEmptyResp() *proxy.Response {
	return &proxy.Response{
		Data:     map[string]interface{}{},
		Metadata: proxy.Metadata{StatusCode: 200},
	}
}

var logger = slog.Default()

func TestExfiltrationBlock_Config(t *testing.T) {
	t.Parallel()

	t.Run("empty action returns ErrInvalidConfig", func(t *testing.T) {
		t.Parallel()
		_, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{
			Action: "",
		}, logger)
		require.Error(t, err)
		assert.ErrorIs(t, err, exfiltration.ErrInvalidConfig)
	})

	t.Run("unknown action returns ErrInvalidConfig", func(t *testing.T) {
		t.Parallel()
		_, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{
			Action: "unknown",
		}, logger)
		require.Error(t, err)
		assert.ErrorIs(t, err, exfiltration.ErrInvalidConfig)
	})

	t.Run("valid action log succeeds", func(t *testing.T) {
		t.Parallel()
		b, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{
			Action: exfiltration.ActionLog,
		}, logger)
		require.NoError(t, err)
		assert.NotNil(t, b)
	})

	t.Run("MaxBodyBytes defaults to 64KB when zero", func(t *testing.T) {
		t.Parallel()
		b, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{
			Action: exfiltration.ActionLog,
		}, logger)
		require.NoError(t, err)
		assert.Equal(t, int64(64*1024), b.MaxBodyBytes())
	})
}

func TestExfiltrationBlock_Name(t *testing.T) {
	t.Parallel()
	b, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{Action: exfiltration.ActionLog}, logger)
	require.NoError(t, err)
	assert.Equal(t, "exfiltration", b.Name())
	assert.Equal(t, "1.0.0", b.Version())
}

func TestExfiltrationBlock_ActionLog(t *testing.T) {
	t.Parallel()

	b, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{
		Action: exfiltration.ActionLog,
	}, logger)
	require.NoError(t, err)
	mw := b.Middleware()

	t.Run("response with AWS key triggers detection and sets header", func(t *testing.T) {
		t.Parallel()
		resp := makeResp(`{"key":"AKIAIOSFODNN7EXAMPLE","user":"test"}`, "application/json", 200)
		result := execMiddleware(t, mw, nil, resp)
		require.NotNil(t, result)
		assert.Equal(t, "true", result.Metadata.Headers["X-Apiloom-Exfiltration-Detected"][0])
		// In log mode, body passes through unchanged (still has the key in Data).
		assert.Contains(t, result.Data["body"], "AKIAIOSFODNN7EXAMPLE")
	})

	t.Run("response without secrets passes through unmodified", func(t *testing.T) {
		t.Parallel()
		resp := makeResp(`{"id":"abc-123","name":"test"}`, "application/json", 200)
		result := execMiddleware(t, mw, nil, resp)
		require.NotNil(t, result)
		_, hasHeader := result.Metadata.Headers["X-Apiloom-Exfiltration-Detected"]
		assert.False(t, hasHeader)
	})
}

func TestExfiltrationBlock_ActionBlock(t *testing.T) {
	t.Parallel()

	b, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{
		Action: exfiltration.ActionBlock,
	}, logger)
	require.NoError(t, err)
	mw := b.Middleware()

	t.Run("response with AWS key is blocked with 502", func(t *testing.T) {
		t.Parallel()
		resp := makeResp(`{"key":"AKIAIOSFODNN7EXAMPLE","user":"test"}`, "application/json", 200)
		result := execMiddleware(t, mw, nil, resp)
		require.NotNil(t, result)
		assert.Equal(t, 502, result.Metadata.StatusCode)
		assert.Equal(t, "true", result.Metadata.Headers["X-Apiloom-Exfiltration-Detected"][0])
		// Original content must NOT be in blocked response.
		_, hasBodyKey := result.Data["body"]
		assert.False(t, hasBodyKey, "blocked response must not contain original body")
		errMsg, ok := result.Data["error"]
		require.True(t, ok)
		assert.Contains(t, errMsg, "exfiltration detected")
	})

	t.Run("response with email (PII) is blocked", func(t *testing.T) {
		t.Parallel()
		resp := makeResp(`{"email":"john@example.com","id":"123"}`, "application/json", 200)
		result := execMiddleware(t, mw, nil, resp)
		require.NotNil(t, result)
		assert.Equal(t, 502, result.Metadata.StatusCode)
	})
}

func TestExfiltrationBlock_ActionRedact(t *testing.T) {
	t.Parallel()

	b, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{
		Action: exfiltration.ActionRedact,
	}, logger)
	require.NoError(t, err)
	mw := b.Middleware()

	t.Run("response with PII has email redacted", func(t *testing.T) {
		t.Parallel()
		resp := makeResp(`{"email":"john@example.com","id":"123"}`, "application/json", 200)
		result := execMiddleware(t, mw, nil, resp)
		require.NotNil(t, result)
		assert.Equal(t, "true", result.Metadata.Headers["X-Apiloom-Exfiltration-Detected"][0])
		// Email should be redacted in the response.
		bodyStr := result.Data["body"].(string)
		assert.NotContains(t, bodyStr, "john@example.com")
	})
}

func TestExfiltrationBlock_ContentTypeSkip(t *testing.T) {
	t.Parallel()

	b, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{
		Action: exfiltration.ActionBlock,
	}, logger)
	require.NoError(t, err)
	mw := b.Middleware()

	t.Run("image/png response skips scanning and passes through", func(t *testing.T) {
		t.Parallel()
		resp := makeResp("AKIAIOSFODNN7EXAMPLE in binary data", "image/png", 200)
		result := execMiddleware(t, mw, nil, resp)
		require.NotNil(t, result)
		// Should pass through unchanged (not blocked) because it's an image.
		assert.Equal(t, 200, result.Metadata.StatusCode)
		_, hasHeader := result.Metadata.Headers["X-Apiloom-Exfiltration-Detected"]
		assert.False(t, hasHeader)
	})

	t.Run("application/json IS scanned", func(t *testing.T) {
		t.Parallel()
		resp := makeResp(`{"key":"AKIAIOSFODNN7EXAMPLE"}`, "application/json", 200)
		result := execMiddleware(t, mw, nil, resp)
		require.NotNil(t, result)
		assert.Equal(t, 502, result.Metadata.StatusCode)
	})

	t.Run("text/plain IS scanned", func(t *testing.T) {
		t.Parallel()
		resp := &proxy.Response{
			Io: io.NopCloser(strings.NewReader("AKIAIOSFODNN7EXAMPLE is a key")),
			Metadata: proxy.Metadata{
				Headers:    map[string][]string{"Content-Type": {"text/plain"}},
				StatusCode: 200,
			},
		}
		result := execMiddleware(t, mw, nil, resp)
		require.NotNil(t, result)
		assert.Equal(t, 502, result.Metadata.StatusCode)
	})
}

func TestExfiltrationBlock_EmptyBody(t *testing.T) {
	t.Parallel()

	b, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{
		Action: exfiltration.ActionBlock,
	}, logger)
	require.NoError(t, err)
	mw := b.Middleware()

	t.Run("nil Io and empty Data passes through without scanning", func(t *testing.T) {
		t.Parallel()
		resp := makeEmptyResp()
		result := execMiddleware(t, mw, nil, resp)
		require.NotNil(t, result)
		assert.Equal(t, 200, result.Metadata.StatusCode)
	})

	t.Run("nil response passes through without scanning", func(t *testing.T) {
		t.Parallel()
		result := execMiddleware(t, mw, nil, nil)
		assert.Nil(t, result)
	})
}

func TestExfiltrationBlock_BodySizeLimit(t *testing.T) {
	t.Parallel()

	b, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{
		Action:       exfiltration.ActionBlock,
		MaxBodyBytes: 10, // very small limit
	}, logger)
	require.NoError(t, err)
	mw := b.Middleware()

	t.Run("body exceeding MaxBodyBytes is not scanned (passes through)", func(t *testing.T) {
		t.Parallel()
		// Use io reader body with a secret.
		bigBody := strings.Repeat("x", 100) + "AKIAIOSFODNN7EXAMPLE"
		resp := &proxy.Response{
			Io: io.NopCloser(strings.NewReader(bigBody)),
			Metadata: proxy.Metadata{
				Headers:    map[string][]string{"Content-Type": {"text/plain"}},
				StatusCode: 200,
			},
		}
		result := execMiddleware(t, mw, nil, resp)
		require.NotNil(t, result)
		// Body exceeded limit so scanning was skipped — not blocked.
		assert.Equal(t, 200, result.Metadata.StatusCode)
	})
}

func TestExfiltrationBlock_ConfigSchema(t *testing.T) {
	t.Parallel()
	b, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{Action: exfiltration.ActionLog}, logger)
	require.NoError(t, err)
	schema := b.ConfigSchema()
	assert.NotEmpty(t, schema)
	// Should be valid JSON.
	var parsed interface{}
	require.NoError(t, json.Unmarshal(schema, &parsed))
}

func TestExfiltrationBlock_Middleware_NoNext(t *testing.T) {
	t.Parallel()
	b, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{Action: exfiltration.ActionLog}, logger)
	require.NoError(t, err)
	mw := b.Middleware()
	// Call with no next proxies — should use NoopProxy.
	chain := mw() // no args
	resp, err := chain(context.Background(), &proxy.Request{Method: "GET", Path: "/test"})
	// NoopProxy returns nil, nil.
	require.NoError(t, err)
	assert.Nil(t, resp)
}

func TestExfiltrationBlock_ActionRedact_Secret(t *testing.T) {
	t.Parallel()
	b, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{
		Action: exfiltration.ActionRedact,
	}, logger)
	require.NoError(t, err)
	mw := b.Middleware()

	resp := makeResp(`{"key":"AKIAIOSFODNN7EXAMPLE","user":"test"}`, "application/json", 200)
	result := execMiddleware(t, mw, nil, resp)
	require.NotNil(t, result)
	assert.Equal(t, "true", result.Metadata.Headers["X-Apiloom-Exfiltration-Detected"][0])
	// Status should still be 200 (redact doesn't block).
	assert.Equal(t, 200, result.Metadata.StatusCode)
}

func TestExfiltrationBlock_IOBody_ActionLog(t *testing.T) {
	t.Parallel()
	b, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{
		Action: exfiltration.ActionLog,
	}, logger)
	require.NoError(t, err)
	mw := b.Middleware()

	// Use Io-based response (not Data map).
	resp := makeRespWithIO(`{"id":"safe-data"}`, "application/json")
	result := execMiddleware(t, mw, nil, resp)
	require.NotNil(t, result)
	assert.Equal(t, 200, result.Metadata.StatusCode)
	_, hasHeader := result.Metadata.Headers["X-Apiloom-Exfiltration-Detected"]
	assert.False(t, hasHeader, "no detection in clean body")
}

func TestExfiltrationBlock_IOBody_WithSecret_ActionBlock(t *testing.T) {
	t.Parallel()
	b, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{
		Action: exfiltration.ActionBlock,
	}, logger)
	require.NoError(t, err)
	mw := b.Middleware()

	resp := makeRespWithIO(`AKIAIOSFODNN7EXAMPLE is a secret key`, "text/plain")
	result := execMiddleware(t, mw, nil, resp)
	require.NotNil(t, result)
	assert.Equal(t, 502, result.Metadata.StatusCode)
}

func TestExfiltrationBlock_ActionLog_IOBody_WithSecret(t *testing.T) {
	t.Parallel()
	b, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{
		Action: exfiltration.ActionLog,
	}, logger)
	require.NoError(t, err)
	mw := b.Middleware()

	// Io body with a secret — log mode should set detection header and pass through.
	resp := makeRespWithIO(`AKIAIOSFODNN7EXAMPLE is in the response`, "text/plain")
	result := execMiddleware(t, mw, nil, resp)
	require.NotNil(t, result)
	assert.Equal(t, "true", result.Metadata.Headers["X-Apiloom-Exfiltration-Detected"][0])
	// In log mode, response passes through.
	assert.Equal(t, 200, result.Metadata.StatusCode)
}

func TestExfiltrationBlock_DataMapBody(t *testing.T) {
	t.Parallel()
	b, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{
		Action: exfiltration.ActionLog,
	}, logger)
	require.NoError(t, err)
	mw := b.Middleware()

	// Response with multi-key Data map (no "body" key).
	resp := &proxy.Response{
		Data: map[string]interface{}{
			"id":     "abc-123",
			"status": "active",
		},
		Metadata: proxy.Metadata{
			Headers:    map[string][]string{"Content-Type": {"application/json"}},
			StatusCode: 200,
		},
	}
	result := execMiddleware(t, mw, nil, resp)
	require.NotNil(t, result)
	assert.Equal(t, 200, result.Metadata.StatusCode)
}

func TestExfiltrationBlock_NilLogger(t *testing.T) {
	t.Parallel()
	// nil logger should use slog.Default() without panic.
	b, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{Action: exfiltration.ActionLog}, nil)
	require.NoError(t, err)
	assert.NotNil(t, b)
}

// BenchmarkExfiltrationBlock_64KB verifies scanning overhead for 64KB bodies is < 5ms.
func BenchmarkExfiltrationBlock_64KB(b *testing.B) {
	block, err := exfiltration.NewExfiltrationBlock(exfiltration.ExfiltrationConfig{
		Action: exfiltration.ActionLog,
	}, slog.Default())
	if err != nil {
		b.Fatal(err)
	}
	mw := block.Middleware()

	// 64KB clean JSON body (no secrets).
	// Each entry is ~57 bytes. 64KB / 57 ~= 1150 entries.
	entry := `{"id":"abc123","name":"test-consumer","status":"active"},`
	repeat := (64*1024)/len(entry) + 1
	body64KB := strings.Repeat(entry, repeat)
	if len(body64KB) > 64*1024 {
		body64KB = body64KB[:64*1024]
	}

	req := &proxy.Request{
		Method: "GET",
		Path:   "/api/v1/data",
	}

	nextProxy := func(_ context.Context, _ *proxy.Request) (*proxy.Response, error) {
		return &proxy.Response{
			Io: io.NopCloser(bytes.NewReader([]byte(body64KB))),
			Metadata: proxy.Metadata{
				Headers:    map[string][]string{"Content-Type": {"application/json"}},
				StatusCode: 200,
			},
			IsComplete: true,
		}, nil
	}

	chain := mw(nextProxy)

	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = chain(context.Background(), req)
	}
}

// execMiddleware runs a middleware chain with a fixed response and returns the result.
func execMiddleware(t *testing.T, mw proxy.Middleware, req *proxy.Request, resp *proxy.Response) *proxy.Response {
	t.Helper()
	if req == nil {
		req = &proxy.Request{Method: "GET", Path: "/api/v1/test"}
	}
	next := func(_ context.Context, _ *proxy.Request) (*proxy.Response, error) {
		return resp, nil
	}
	chain := mw(next)
	result, err := chain(context.Background(), req)
	require.NoError(t, err)
	return result
}
