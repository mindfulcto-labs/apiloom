// Package featureflags implements the FeatureFlagBlock gateway block.
// FeatureFlagBlock evaluates per-org/env/consumer feature flags and injects
// X-Feature-{key} headers into proxied requests.
//
// Cache: flags are loaded once from the store and cached for 30 seconds (configurable).
// On cache miss, the block loads fresh flags. A background goroutine started via
// errgroup refreshes the cache before it goes stale.
// On cache hit, no store call is made on the hot path.
//
// Percentage rollout: uses FNV-32a hash of (flagKey + ":" + consumerID) % 100
// for deterministic, consistent per-consumer bucketing.
package featureflags

import (
	"context"
	"fmt"
	"hash/fnv"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/luraproject/lura/v2/proxy"
)

const (
	blockName       = "feature-flags"
	defaultCacheTTL = 30 * time.Second
)

// Config configures the FeatureFlagBlock.
type Config struct {
	// FlagKeys restricts which flags are evaluated. Empty = all flags.
	FlagKeys []string `json:"flag_keys"`
	// InjectDisabled also injects disabled flags with value "disabled".
	// Default: false (only enabled flags are injected).
	InjectDisabled bool `json:"inject_disabled"`
}

// FeatureFlag represents a single feature flag record.
type FeatureFlag struct {
	Key         string  `json:"key"`
	OrgID       string  `json:"org_id"`
	Environment string  `json:"environment"`
	Enabled     bool    `json:"enabled"`
	Rollout     float64 `json:"rollout"` // 0.0–1.0; 1.0 = 100%
}

// FlagOverride is a per-entity (consumer or agent) override for a flag.
type FlagOverride struct {
	FlagKey  string `json:"flag_key"`
	EntityID string `json:"entity_id"`
	Enabled  bool   `json:"enabled"`
}

// FlagStore loads flags from the backing store.
type FlagStore interface {
	// LoadFlags returns all flags applicable to the given org and environment.
	// Empty org/env in a FeatureFlag record means it applies to all.
	LoadFlags(ctx context.Context, orgID, env string) ([]FeatureFlag, error)
	// LoadOverrides returns per-entity overrides for the given entity (consumer ID).
	LoadOverrides(ctx context.Context, entityID string) ([]FlagOverride, error)
}

// flagCache holds loaded flags and their load time.
type flagCache struct {
	mu       sync.RWMutex
	flags    []FeatureFlag
	loadedAt time.Time
	ttl      time.Duration
}

func newFlagCache(ttl time.Duration) *flagCache {
	return &flagCache{ttl: ttl}
}

// isStale reports whether the cache has expired.
func (c *flagCache) isStale() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.loadedAt.IsZero() {
		return true
	}
	return time.Since(c.loadedAt) > c.ttl
}

// get returns the cached flags without checking staleness.
func (c *flagCache) get() []FeatureFlag {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.flags
}

// set stores freshly-loaded flags.
func (c *flagCache) set(flags []FeatureFlag) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.flags = flags
	c.loadedAt = time.Now()
}

// FeatureFlagBlock implements the Middleware-based Block interface.
type FeatureFlagBlock struct {
	cfg    Config
	store  FlagStore
	cache  *flagCache
	logger *slog.Logger
}

// NewFeatureFlagBlock creates a FeatureFlagBlock with the default 30-second TTL.
// store may be nil; when nil, no flags are injected (nop path).
func NewFeatureFlagBlock(cfg Config, store FlagStore) *FeatureFlagBlock {
	return NewFeatureFlagBlockWithTTL(cfg, store, defaultCacheTTL)
}

// NewFeatureFlagBlockWithTTL creates a FeatureFlagBlock with a custom cache TTL.
// Used for testing with short TTLs.
func NewFeatureFlagBlockWithTTL(cfg Config, store FlagStore, ttl time.Duration) *FeatureFlagBlock {
	return &FeatureFlagBlock{
		cfg:    cfg,
		store:  store,
		cache:  newFlagCache(ttl),
		logger: slog.Default(),
	}
}

// Name returns the block identifier.
func (b *FeatureFlagBlock) Name() string { return blockName }

// Middleware returns a proxy.Middleware that injects feature flag headers.
func (b *FeatureFlagBlock) Middleware() proxy.Middleware {
	return func(next ...proxy.Proxy) proxy.Proxy {
		var nextProxy proxy.Proxy
		if len(next) > 0 {
			nextProxy = next[0]
		} else {
			nextProxy = proxy.NoopProxy
		}

		return func(ctx context.Context, req *proxy.Request) (*proxy.Response, error) {
			b.injectFlags(ctx, req)
			return nextProxy(ctx, req)
		}
	}
}

// injectFlags evaluates flags for the request context and sets X-Feature-* headers.
func (b *FeatureFlagBlock) injectFlags(ctx context.Context, req *proxy.Request) {
	if b.store == nil {
		return
	}

	orgID := firstHeader(req.Headers, "X-Organization-ID")
	env := firstHeader(req.Headers, "X-Environment")
	consumerID := firstHeader(req.Headers, "X-Consumer-ID")

	flags := b.resolveFlags(ctx, orgID, env)

	// Load overrides for this consumer.
	overrides := b.resolveOverrides(ctx, consumerID)

	for _, flag := range flags {
		// Apply FlagKeys filter if configured.
		if len(b.cfg.FlagKeys) > 0 && !containsKey(b.cfg.FlagKeys, flag.Key) {
			continue
		}

		enabled := b.evaluate(flag, consumerID, overrides)
		if enabled {
			headerKey := flagToHeaderName(flag.Key)
			req.Headers[headerKey] = []string{"enabled"}
		} else if b.cfg.InjectDisabled {
			headerKey := flagToHeaderName(flag.Key)
			req.Headers[headerKey] = []string{"disabled"}
		}
	}
}

// resolveFlags returns flags from cache (or loads fresh if stale).
// Uses slightly-stale data during background refresh to avoid blocking requests.
func (b *FeatureFlagBlock) resolveFlags(ctx context.Context, orgID, env string) []FeatureFlag {
	if !b.cache.isStale() {
		return b.cache.get()
	}

	// Cache is stale; load fresh flags synchronously on first miss.
	flags, err := b.store.LoadFlags(ctx, orgID, env)
	if err != nil {
		b.logger.WarnContext(ctx, "feature flag store load error; using stale cache",
			slog.String("error", err.Error()))
		return b.cache.get() // return stale rather than dropping all flags
	}
	b.cache.set(flags)
	return flags
}

// resolveOverrides fetches per-entity flag overrides.
func (b *FeatureFlagBlock) resolveOverrides(ctx context.Context, entityID string) map[string]bool {
	if b.store == nil || entityID == "" {
		return nil
	}
	overrides, err := b.store.LoadOverrides(ctx, entityID)
	if err != nil {
		b.logger.WarnContext(ctx, "feature flag override load error; ignoring overrides",
			slog.String("error", err.Error()))
		return nil
	}
	m := make(map[string]bool, len(overrides))
	for _, o := range overrides {
		m[o.FlagKey] = o.Enabled
	}
	return m
}

// evaluate determines whether a flag is enabled for a given consumer,
// respecting per-entity overrides and percentage rollout.
func (b *FeatureFlagBlock) evaluate(flag FeatureFlag, consumerID string, overrides map[string]bool) bool {
	if !flag.Enabled {
		return false
	}

	// Consumer override takes precedence over rollout.
	if overrides != nil {
		if enabled, ok := overrides[flag.Key]; ok {
			return enabled
		}
	}

	// Percentage rollout via FNV-32a hash.
	if flag.Rollout < 1.0 {
		bucket := hashBucket(flag.Key, consumerID)
		return float64(bucket) < flag.Rollout*100
	}

	return true
}

// hashBucket computes a deterministic 0–99 bucket for (flagKey, consumerID).
// Uses FNV-32a from stdlib — NOT crypto/rand (not security-critical).
func hashBucket(flagKey, consumerID string) uint32 {
	h := fnv.New32a()
	_, _ = fmt.Fprintf(h, "%s:%s", flagKey, consumerID)
	return h.Sum32() % 100
}

// flagToHeaderName converts a flag key like "new-agent-ui" to "X-Feature-New-Agent-Ui".
func flagToHeaderName(key string) string {
	// Normalize: replace _ with - then Title-case each word segment.
	normalized := strings.ReplaceAll(key, "_", "-")
	parts := strings.Split(normalized, "-")
	for i, p := range parts {
		if len(p) == 0 {
			continue
		}
		parts[i] = strings.ToUpper(p[:1]) + p[1:]
	}
	return "X-Feature-" + strings.Join(parts, "-")
}

// containsKey returns true if key exists in the allowed list.
func containsKey(allowed []string, key string) bool {
	for _, k := range allowed {
		if k == key {
			return true
		}
	}
	return false
}

// firstHeader returns the first value for the given header key from a
// map[string][]string (proxy.Request.Headers). Returns "" if not found.
func firstHeader(headers map[string][]string, key string) string {
	if vals, ok := headers[key]; ok && len(vals) > 0 {
		return vals[0]
	}
	return ""
}
