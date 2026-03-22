package security

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/luraproject/lura/v2/proxy"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestBlock(t *testing.T, cfg Config) *Block {
	t.Helper()
	reg := prometheus.NewRegistry()
	b, err := New(cfg, reg)
	require.NoError(t, err)
	return b
}

func makeProxy(resp *proxy.Response, err error) proxy.Proxy {
	return func(_ context.Context, _ *proxy.Request) (*proxy.Response, error) {
		return resp, err
	}
}

func TestBlock_Name(t *testing.T) {
	t.Parallel()
	b := newTestBlock(t, Config{})
	assert.Equal(t, "security", b.Name())
}

func TestBlock_OWASPBlocks_Injection(t *testing.T) {
	t.Parallel()
	b := newTestBlock(t, Config{
		OWASPEnabled: true,
		OWASPRules: OWASPRuleConfig{
			InjectionEnabled: true,
		},
	})

	mw := b.Middleware()
	p := mw(makeProxy(&proxy.Response{
		Data:       map[string]interface{}{"ok": true},
		IsComplete: true,
	}, nil))

	req := &proxy.Request{
		Method:  "GET",
		Path:    "/api",
		Headers: map[string][]string{},
		Query:   mustParseQuery("q=1'+OR+'1'='1"),
	}

	resp, err := p(context.Background(), req)
	require.Error(t, err)
	assert.Nil(t, resp)
	assert.Contains(t, err.Error(), "security violation")
}

func TestBlock_OWASPDisabled_PassesThrough(t *testing.T) {
	t.Parallel()
	b := newTestBlock(t, Config{
		OWASPEnabled: false,
	})

	mw := b.Middleware()
	upstream := &proxy.Response{
		Data:       map[string]interface{}{"ok": true},
		IsComplete: true,
	}
	p := mw(makeProxy(upstream, nil))

	req := &proxy.Request{
		Method:  "GET",
		Path:    "/api",
		Headers: map[string][]string{},
		Query:   mustParseQuery("q=1'+OR+'1'='1"),
	}

	resp, err := p(context.Background(), req)
	require.NoError(t, err)
	assert.NotNil(t, resp)
}

func TestBlock_DLP_MasksPIIInRequestBody(t *testing.T) {
	t.Parallel()
	b := newTestBlock(t, Config{
		DLPEnabled:  true,
		DLPStrategy: "redact",
	})

	mw := b.Middleware()
	var capturedBody string
	capture := func(_ context.Context, req *proxy.Request) (*proxy.Response, error) {
		if req.Body != nil {
			data, _ := io.ReadAll(req.Body)
			capturedBody = string(data)
		}
		return &proxy.Response{
			Data:       map[string]interface{}{"ok": true},
			IsComplete: true,
		}, nil
	}

	p := mw(capture)

	body := `{"email": "alice@example.com", "name": "Alice"}`
	req := &proxy.Request{
		Method:  "POST",
		Path:    "/api/users",
		Headers: map[string][]string{"Content-Type": {"application/json"}},
		Body:    io.NopCloser(strings.NewReader(body)),
	}

	resp, err := p(context.Background(), req)
	require.NoError(t, err)
	assert.NotNil(t, resp)
	assert.NotContains(t, capturedBody, "alice@example.com")
	assert.Contains(t, capturedBody, "[REDACTED]")
}

func TestBlock_DLP_MasksPIIInResponseBody(t *testing.T) {
	t.Parallel()
	b := newTestBlock(t, Config{
		DLPEnabled:  true,
		DLPStrategy: "redact",
	})

	mw := b.Middleware()
	upstream := &proxy.Response{
		Data: map[string]interface{}{
			"email": "bob@example.com",
			"name":  "Bob",
		},
		IsComplete: true,
	}
	p := mw(makeProxy(upstream, nil))

	req := &proxy.Request{
		Method:  "GET",
		Path:    "/api/users/1",
		Headers: map[string][]string{},
	}

	resp, err := p(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	// Response data re-serialized should have PII masked.
	data, _ := json.Marshal(resp.Data)
	assert.NotContains(t, string(data), "bob@example.com")
}

func TestBlock_SecretScan_RedactsSecretsInResponse(t *testing.T) {
	t.Parallel()
	b := newTestBlock(t, Config{
		SecretScanEnabled: true,
	})

	mw := b.Middleware()
	upstream := &proxy.Response{
		Data: map[string]interface{}{
			"config": "aws_key=AKIAIOSFODNN7EXAMPLE",
		},
		IsComplete: true,
	}
	p := mw(makeProxy(upstream, nil))

	req := &proxy.Request{
		Method:  "GET",
		Path:    "/api/config",
		Headers: map[string][]string{},
	}

	resp, err := p(context.Background(), req)
	require.NoError(t, err)
	require.NotNil(t, resp)

	data, _ := json.Marshal(resp.Data)
	assert.NotContains(t, string(data), "AKIAIOSFODNN7EXAMPLE")
}

func TestBlock_AllDisabled_PassesThrough(t *testing.T) {
	t.Parallel()
	b := newTestBlock(t, Config{})

	mw := b.Middleware()
	upstream := &proxy.Response{
		Data:       map[string]interface{}{"ok": true},
		IsComplete: true,
	}
	p := mw(makeProxy(upstream, nil))

	req := &proxy.Request{
		Method:  "GET",
		Path:    "/api",
		Headers: map[string][]string{},
	}

	resp, err := p(context.Background(), req)
	require.NoError(t, err)
	assert.Equal(t, upstream, resp)
}

func TestBlock_Metrics_IncrementOnDetection(t *testing.T) {
	t.Parallel()
	reg := prometheus.NewRegistry()
	b, err := New(Config{
		SecretScanEnabled: true,
	}, reg)
	require.NoError(t, err)

	mw := b.Middleware()
	upstream := &proxy.Response{
		Data: map[string]interface{}{
			"key": "AKIAIOSFODNN7EXAMPLE",
		},
		IsComplete: true,
	}
	p := mw(makeProxy(upstream, nil))

	req := &proxy.Request{
		Method:  "GET",
		Path:    "/api/config",
		Headers: map[string][]string{},
	}

	_, err = p(context.Background(), req)
	require.NoError(t, err)

	// Verify metric was incremented.
	mfs, err := reg.Gather()
	require.NoError(t, err)

	var found bool
	for _, mf := range mfs {
		if mf.GetName() == "flexgw_security_detections_total" {
			found = true
			assert.Greater(t, len(mf.GetMetric()), 0)
		}
	}
	assert.True(t, found, "expected flexgw_security_detections_total metric")
}

func TestBlock_NoNextProxy(t *testing.T) {
	t.Parallel()
	b := newTestBlock(t, Config{})

	mw := b.Middleware()
	p := mw() // no next proxy

	_, err := p(context.Background(), &proxy.Request{})
	require.Error(t, err)
}

// mustParseQuery parses a raw query string into url.Values.
func mustParseQuery(raw string) map[string][]string {
	r, _ := http.NewRequest("GET", "http://example.com/?"+raw, nil)
	return r.URL.Query()
}
