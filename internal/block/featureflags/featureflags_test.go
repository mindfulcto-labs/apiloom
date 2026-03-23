package featureflags_test

import (
	"context"
	"testing"
	"time"

	"github.com/luraproject/lura/v2/proxy"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/flexgateway/flexgateway/internal/block/featureflags"
)

// getHeader is a test helper to get first value of a map[string][]string header.
func getHeader(headers map[string][]string, key string) string {
	if vals, ok := headers[key]; ok && len(vals) > 0 {
		return vals[0]
	}
	return ""
}

// stubFlagStore implements FlagStore for unit testing.
type stubFlagStore struct {
	flags []featureflags.FeatureFlag
}

func (s *stubFlagStore) LoadFlags(_ context.Context, orgID, env string) ([]featureflags.FeatureFlag, error) {
	var result []featureflags.FeatureFlag
	for _, f := range s.flags {
		if (f.OrgID == "" || f.OrgID == orgID) &&
			(f.Environment == "" || f.Environment == env) {
			result = append(result, f)
		}
	}
	return result, nil
}

func (s *stubFlagStore) LoadOverrides(_ context.Context, entityID string) ([]featureflags.FlagOverride, error) {
	return nil, nil
}

func TestFeatureFlagBlock_Name(t *testing.T) {
	t.Parallel()
	b := featureflags.NewFeatureFlagBlock(featureflags.Config{}, nil)
	assert.Equal(t, "feature-flags", b.Name())
}

func TestFeatureFlagBlock_InjectsEnabledFlags(t *testing.T) {
	t.Parallel()
	store := &stubFlagStore{
		flags: []featureflags.FeatureFlag{
			{Key: "new-agent-ui", OrgID: "org-1", Enabled: true, Rollout: 1.0},
			{Key: "beta-pricing", OrgID: "org-1", Enabled: true, Rollout: 1.0},
		},
	}
	b := featureflags.NewFeatureFlagBlock(featureflags.Config{}, store)

	called := false
	mw := b.Middleware()
	next := func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
		called = true
		// Verify headers were injected.
		assert.Equal(t, "enabled", getHeader(req.Headers, "X-Feature-New-Agent-Ui"))
		assert.Equal(t, "enabled", getHeader(req.Headers, "X-Feature-Beta-Pricing"))
		return &proxy.Response{Metadata: proxy.Metadata{StatusCode: 200}}, nil
	}

	req := makeRequest("org-1", "production")
	_, err := mw(next)(context.Background(), req)
	require.NoError(t, err)
	assert.True(t, called)
}

func TestFeatureFlagBlock_DoesNotInjectDisabledByDefault(t *testing.T) {
	t.Parallel()
	store := &stubFlagStore{
		flags: []featureflags.FeatureFlag{
			{Key: "disabled-flag", OrgID: "org-1", Enabled: false, Rollout: 1.0},
		},
	}
	b := featureflags.NewFeatureFlagBlock(featureflags.Config{InjectDisabled: false}, store)

	mw := b.Middleware()
	next := func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
		// Disabled flag should NOT be present.
		assert.Empty(t, getHeader(req.Headers, "X-Feature-Disabled-Flag"))
		return &proxy.Response{Metadata: proxy.Metadata{StatusCode: 200}}, nil
	}

	req := makeRequest("org-1", "production")
	_, err := mw(next)(context.Background(), req)
	require.NoError(t, err)
}

func TestFeatureFlagBlock_InjectsDisabledWhenConfigured(t *testing.T) {
	t.Parallel()
	store := &stubFlagStore{
		flags: []featureflags.FeatureFlag{
			{Key: "disabled-flag", OrgID: "org-1", Enabled: false, Rollout: 1.0},
		},
	}
	b := featureflags.NewFeatureFlagBlock(featureflags.Config{InjectDisabled: true}, store)

	mw := b.Middleware()
	next := func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
		assert.Equal(t, "disabled", getHeader(req.Headers, "X-Feature-Disabled-Flag"))
		return &proxy.Response{Metadata: proxy.Metadata{StatusCode: 200}}, nil
	}

	req := makeRequest("org-1", "production")
	_, err := mw(next)(context.Background(), req)
	require.NoError(t, err)
}

func TestFeatureFlagBlock_PercentageRollout(t *testing.T) {
	t.Parallel()
	// With rollout=0.0 (0%), flag should never be enabled.
	store0 := &stubFlagStore{
		flags: []featureflags.FeatureFlag{
			{Key: "gradual", OrgID: "org-1", Enabled: true, Rollout: 0.0},
		},
	}
	b0 := featureflags.NewFeatureFlagBlock(featureflags.Config{}, store0)
	mw0 := b0.Middleware()
	next0 := func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
		assert.Empty(t, getHeader(req.Headers, "X-Feature-Gradual"),
			"rollout=0.0 should never enable for any consumer")
		return &proxy.Response{Metadata: proxy.Metadata{StatusCode: 200}}, nil
	}
	for i := 0; i < 10; i++ {
		req := makeRequestWithConsumer("org-1", "production", "consumer-"+string(rune('a'+i)))
		_, err := mw0(next0)(context.Background(), req)
		require.NoError(t, err)
	}

	// With rollout=1.0 (100%), flag should always be enabled.
	store1 := &stubFlagStore{
		flags: []featureflags.FeatureFlag{
			{Key: "full", OrgID: "org-1", Enabled: true, Rollout: 1.0},
		},
	}
	b1 := featureflags.NewFeatureFlagBlock(featureflags.Config{}, store1)
	mw1 := b1.Middleware()
	next1 := func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
		assert.Equal(t, "enabled", getHeader(req.Headers, "X-Feature-Full"))
		return &proxy.Response{Metadata: proxy.Metadata{StatusCode: 200}}, nil
	}
	for i := 0; i < 10; i++ {
		req := makeRequestWithConsumer("org-1", "production", "consumer-"+string(rune('a'+i)))
		_, err := mw1(next1)(context.Background(), req)
		require.NoError(t, err)
	}
}

func TestFeatureFlagBlock_FlagKeyFilter(t *testing.T) {
	t.Parallel()
	store := &stubFlagStore{
		flags: []featureflags.FeatureFlag{
			{Key: "flag-a", OrgID: "org-1", Enabled: true, Rollout: 1.0},
			{Key: "flag-b", OrgID: "org-1", Enabled: true, Rollout: 1.0},
		},
	}
	// Only inject flag-a.
	b := featureflags.NewFeatureFlagBlock(featureflags.Config{FlagKeys: []string{"flag-a"}}, store)
	mw := b.Middleware()
	next := func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
		assert.Equal(t, "enabled", getHeader(req.Headers, "X-Feature-Flag-A"))
		assert.Empty(t, getHeader(req.Headers, "X-Feature-Flag-B"))
		return &proxy.Response{Metadata: proxy.Metadata{StatusCode: 200}}, nil
	}

	req := makeRequest("org-1", "production")
	_, err := mw(next)(context.Background(), req)
	require.NoError(t, err)
}

func TestFeatureFlagCache_TTL(t *testing.T) {
	t.Parallel()
	store := &stubFlagStore{
		flags: []featureflags.FeatureFlag{
			{Key: "my-flag", OrgID: "org-1", Enabled: true, Rollout: 1.0},
		},
	}
	// Use short TTL for test.
	b := featureflags.NewFeatureFlagBlockWithTTL(featureflags.Config{}, store, 50*time.Millisecond)

	mw := b.Middleware()
	next := func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
		return &proxy.Response{Metadata: proxy.Metadata{StatusCode: 200}}, nil
	}

	req := makeRequest("org-1", "production")
	_, err := mw(next)(context.Background(), req)
	require.NoError(t, err)

	// Mutate store after first load.
	store.flags = nil

	// Within TTL: still uses cached flags (no reload needed).
	_, err = mw(next)(context.Background(), req)
	require.NoError(t, err)
}

func BenchmarkFeatureFlagOnRequest(b *testing.B) {
	store := &stubFlagStore{
		flags: []featureflags.FeatureFlag{
			{Key: "flag-a", OrgID: "org-1", Enabled: true, Rollout: 1.0},
			{Key: "flag-b", OrgID: "org-1", Enabled: true, Rollout: 0.5},
		},
	}
	block := featureflags.NewFeatureFlagBlock(featureflags.Config{}, store)
	// Pre-warm cache.
	req := makeRequest("org-1", "production")
	ctx := context.Background()
	mw := block.Middleware()
	noop := func(ctx context.Context, r *proxy.Request) (*proxy.Response, error) {
		return &proxy.Response{Metadata: proxy.Metadata{StatusCode: 200}}, nil
	}
	_, _ = mw(noop)(ctx, req)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			r := makeRequest("org-1", "production")
			_, _ = mw(noop)(ctx, r)
		}
	})
}

// makeRequest creates a minimal proxy.Request with org/env context headers.
func makeRequest(orgID, env string) *proxy.Request {
	return makeRequestWithConsumer(orgID, env, "consumer-default")
}

// makeRequestWithConsumer creates a proxy.Request with consumer identity.
// proxy.Request.Headers is map[string][]string.
func makeRequestWithConsumer(orgID, env, consumerID string) *proxy.Request {
	h := map[string][]string{
		"X-Organization-ID": {orgID},
		"X-Environment":     {env},
		"X-Consumer-ID":     {consumerID},
	}
	return &proxy.Request{Headers: h}
}
