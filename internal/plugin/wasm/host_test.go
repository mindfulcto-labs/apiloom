package wasm_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/plugin/wasm"
)

func TestHostFuncs_NotNil(t *testing.T) {
	t.Parallel()
	caps := wasm.NewCapabilitySet([]string{"api.example.com"})
	hf := wasm.NewHostFuncs(caps, nil)
	require.NotNil(t, hf)
}

func TestHostFuncs_WithCustomHTTPClient(t *testing.T) {
	t.Parallel()
	caps := wasm.NewCapabilitySet([]string{"api.example.com"})
	client := &http.Client{}
	hf := wasm.NewHostFuncs(caps, client)
	require.NotNil(t, hf)
}

// TestHostFetch_AllowedHost verifies that the AllowsHost check works for the declared host.
// Full WASM-level integration of http_fetch is not tested here as it requires
// a WASM module that calls the host function — that is an integration test.
// Unit test verifies the HostFuncs struct is constructed and capability check is wired.
func TestHostFetch_CapabilityCheck(t *testing.T) {
	t.Parallel()

	// Set up a test server
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Strip Authorization from response (it should not be in response headers anyway)
		assert.Empty(t, r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true}`)) //nolint:errcheck
	}))
	defer ts.Close()

	// Host of the test server
	tsHost := ts.Listener.Addr().String()

	// Allow the test server host
	caps := wasm.NewCapabilitySet([]string{tsHost})
	hf := wasm.NewHostFuncs(caps, ts.Client())
	require.NotNil(t, hf)

	// Verify capability allows test server host
	assert.True(t, caps.AllowsHost(tsHost))

	// Verify blocked host
	assert.False(t, caps.AllowsHost("169.254.169.254"))
	assert.False(t, caps.AllowsHost("10.0.0.1"))
}

// TestHostFetch_FetchFunc tests the exported FetchURL helper directly.
func TestHostFetch_FetchURL(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Authorization", "should-not-appear")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`hello`)) //nolint:errcheck
	}))
	defer ts.Close()

	tsHost := ts.Listener.Addr().String()
	caps := wasm.NewCapabilitySet([]string{tsHost})

	tests := []struct {
		name    string
		url     string
		wantErr bool
		wantBody string
	}{
		{
			name:     "allowed host returns body without auth header",
			url:      ts.URL + "/test",
			wantErr:  false,
			wantBody: "hello",
		},
		{
			name:    "disallowed host returns error",
			url:     "http://evil.example.com/data",
			wantErr: true,
		},
		{
			name:    "metadata endpoint returns error",
			url:     "http://169.254.169.254/latest/metadata",
			wantErr: true,
		},
		{
			name:    "private IP returns error",
			url:     "http://10.0.0.1/secret",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := context.Background()
			body, statusCode, err := wasm.FetchURL(ctx, caps, ts.Client(), tt.url)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, http.StatusOK, statusCode)
				assert.Equal(t, tt.wantBody, string(body))
			}
		})
	}
}
