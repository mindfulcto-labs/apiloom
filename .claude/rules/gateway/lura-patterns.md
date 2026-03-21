---
description: Lura framework patterns for FlexGateway data plane
globs: ["internal/gateway/**/*.go", "internal/block/**/*.go", "cmd/gateway/**/*.go"]
---

# Lura Patterns

## Three Factory Layers (Build Bottom-Up)
1. **BackendFactory** — creates HTTP clients for upstreams
   - Customizations here: mTLS, retries, circuit breakers, timeouts
2. **ProxyFactory** — wraps backends with middleware (block chain)
   - Customizations here: auth, rate limiting, AI proxy, token budgets
3. **RouterFactory** — binds HTTP endpoints to proxy chains
   - Customizations here: CORS, request size limits, HTTP-level concerns

## Proxy Signature
Lura proxies are NOT `http.Handler`. They use:
```go
type Proxy func(ctx context.Context, request *proxy.Request) (*proxy.Response, error)
```

Middleware wraps proxies:
```go
type Middleware func(next ...proxy.Proxy) proxy.Proxy
```

Do NOT attempt to use `http.Handler`, `http.HandlerFunc`, or any `net/http` middleware patterns in the proxy chain. They will not compile.

## Block Interface
```go
type Block interface {
    OnRequest(ctx context.Context, req *proxy.Request) (*proxy.Request, error)
    OnResponse(ctx context.Context, req *proxy.Request, resp *proxy.Response) (*proxy.Response, error)
    Name() string
    Version() string
    ConfigSchema() json.RawMessage
}
```

Max 5 methods on the core interface. Optional capabilities via composition:
```go
type BlockWithMetrics interface {
    Block
    Metrics() []prometheus.Collector
}

type BlockWithHealthCheck interface {
    Block
    HealthCheck(ctx context.Context) error
}

type BlockWithShutdown interface {
    Block
    Shutdown(ctx context.Context) error
}
```

Use type assertions at registration time to discover capabilities:
```go
if m, ok := block.(BlockWithMetrics); ok {
    registry.MustRegister(m.Metrics()...)
}
```

## Configuration
- Extend Lura's `config.ServiceConfig` via `ExtraConfig` map.
- Plugin namespace: `ExtraConfig["github.com/flexgateway/flexgateway/block/<name>"]`
- NEVER create parallel config structs. NEVER duplicate Lura's config fields.

## SSE Streaming (AI Proxy)
- Lura's default transport buffers response bodies and tries to unmarshal as JSON.
- For SSE streaming: bypass Lura's response handling entirely.
- Use `http.Flusher` interface on the response writer.
- Set `Transfer-Encoding: chunked`, disable buffering.
- Proxy `text/event-stream` line-by-line as received from upstream.
- Token counting accumulates from streamed chunks.

## Config Hot Reload
- Postgres LISTEN/NOTIFY triggers config fetch.
- New config built in background goroutine.
- Atomic pointer swap replaces old config (NOT mutex lock during swap).
- In-flight requests complete with old config.
- New requests use new config immediately after swap.
