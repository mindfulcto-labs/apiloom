---
slug: why-we-built-flexgateway
title: Why We Built FlexGateway
authors: [venkat]
tags: [launch, architecture, open-source]
---

API gateways are infrastructure that most teams need and few teams enjoy setting up. The existing options work, but each one forces a set of tradeoffs that get harder to live with as your stack grows -- especially if you're routing LLM traffic alongside traditional APIs.

FlexGateway is an open-source API gateway written in Go. It uses PostgreSQL as its only external dependency. It has built-in support for LLM routing, token budgets, and multi-provider fallback. This post covers why it exists, how it works, and how to try it.

<!-- truncate -->

## The Problem

Most API gateways fall into one of three categories, and each has a gap.

**Full-featured enterprise gateways** like Kong are powerful. They handle auth, rate limiting, transformations, and have large plugin ecosystems. But they run on OpenResty/Lua, which means a different language and runtime from what most backend teams use day-to-day. The features teams actually need -- rate limiting with sliding windows, mutual TLS, granular analytics -- often sit behind enterprise licenses. And the operational footprint is heavy: Kong needs PostgreSQL or Cassandra for config storage, plus Redis for rate limiting.

**Cloud-native gateways** like Apache APISIX and KrakenD narrow the scope. APISIX is also Lua-based on OpenResty, requires etcd as a dependency, and has limited LLM support. KrakenD is Go-based and fast, but it's stateless by design (file-based config, no database), which makes dynamic route management harder. Its enterprise features are behind an AGPL/commercial license.

**The AI gap** is where things get interesting. Teams building with LLMs are cobbling together custom proxy layers on top of their existing gateway: one service to handle OpenAI, another for Anthropic, custom code for token counting, ad-hoc scripts for budget enforcement. Token budgets, model routing, fallback chains when a provider goes down -- these are gateway concerns, but no existing gateway treats them that way.

Then there's the plugin story. Most gateways offer plugin systems, but they're either language-specific (Lua for Kong/APISIX), require compiling into the binary with no external plugin support, or have plugin APIs that change between versions. Writing a rate limiter plugin in Lua when your team writes Go all day is friction that adds up.

**The dependency problem** compounds everything. Most gateways require two or three backing stores: one for configuration, another for rate limiting, sometimes a third for analytics. That means running PostgreSQL plus Redis plus etcd, or some subset. Each store has its own failure modes, its own backup strategy, its own operational overhead. For teams that already run PostgreSQL, adding Redis just for rate limit counters is hard to justify.

We wanted a gateway that handled API traffic and LLM traffic through the same system, ran on a single database, and kept its most useful features in the open-source core.

## What We Built

FlexGateway is a Go-based API gateway built on the [Lura framework](https://luraproject.org/). Lura (the engine behind KrakenD) provides a battle-tested HTTP proxy layer with middleware composition. FlexGateway extends it with a block-based architecture, PostgreSQL-backed configuration, and an AI proxy.

**PostgreSQL is the only external dependency.** Configuration storage, rate limiting counters, AI token budgets, and usage analytics all live in Postgres. Rate limit counters use an `UNLOGGED` table -- they're ephemeral data, so the slight risk of losing them on a database crash is an acceptable tradeoff for write performance. There is no Redis to manage, no etcd cluster to maintain.

**The block architecture** is how features compose. Every capability beyond core routing -- authentication, rate limiting, CORS, circuit breaking, AI proxying -- is a Block implementing a two-method Go interface:

```go
type Block interface {
    Name() string
    Middleware() proxy.Middleware
}
```

Blocks are ordered in a chain per route. When a request arrives, it passes through each block in sequence. Any block can inspect, modify, or reject the request. If a block rejects (returns a ProblemError), the remaining blocks and the backend are never called. This keeps the gateway kernel minimal -- it only knows how to route requests and run block chains.

**Hot-reload via LISTEN/NOTIFY.** When you change configuration through the Control Plane API, the change writes to PostgreSQL, a trigger fires NOTIFY, and the gateway's dedicated listener connection picks it up. After a 100ms debounce window (to coalesce rapid changes), the gateway reloads from Postgres. Sub-second propagation, zero dropped requests, no restart.

Custom blocks can also run as external **gRPC plugins** -- separate processes in any language. The gateway dials the plugin process, calls its `OnRequest`/`OnResponse` RPCs, and integrates the result into the block chain. This means you can write plugins in Python, Rust, or whatever fits your team, without forking the gateway or learning a new scripting language.

**AI-native from day one.** The AI proxy block supports OpenAI, Anthropic, and Google Gemini through a single OpenAI-compatible endpoint. It's not a sidecar or a separate service -- it's a block in the chain, configured the same way as auth or rate limiting.

## The AI Gateway Difference

The AI proxy exposes an OpenAI-compatible `/v1/chat/completions` endpoint. Your application sends requests in OpenAI format regardless of which provider handles them. The gateway translates to provider-specific wire formats (Anthropic's messages API, Gemini's generateContent API) transparently.

**Multi-provider routing** distributes requests across providers. Four strategies are available: round-robin (default), cost-optimized (routes to the cheapest provider for the model), latency-optimized (routes based on observed response times), and capability-based (filters models by required capabilities like vision or function calling before applying a strategy).

**Fallback chains** handle provider failures automatically. Each provider has an independent circuit breaker (using [gobreaker](https://github.com/sony/gobreaker)). When a provider accumulates too many 5xx failures, its circuit opens and the gateway routes to the next available provider. No application code changes needed -- register multiple models and the gateway handles failover.

**Token counting and budget enforcement** happen at the gateway level. Before each request, the gateway estimates input tokens using tiktoken (cl100k_base encoding) and checks the consumer's budget. After the response, it reconciles with actual usage from the provider and refunds any overestimate. Budgets can be per-consumer or per-team, with hourly/daily/monthly periods. Hard enforcement blocks requests when the budget is exceeded; soft enforcement logs warnings but allows the request through.

**SSE streaming works across all providers.** The gateway sets response headers and flushes the initial 200 status before the first chunk arrives from the provider. Anthropic and Gemini event formats are translated to OpenAI-compatible SSE events inline during streaming -- no buffering, no delayed first byte.

This belongs in the gateway, not in application code. Token counting, budget management, provider fallback, and streaming translation are cross-cutting concerns. If you have five services calling LLMs, you don't want five implementations of circuit breaking and budget enforcement.

## Architecture in 60 Seconds

FlexGateway splits into two binaries: a **data plane** that processes requests and a **control plane** that manages configuration.

```
                     +------------------------------------------+
                     |            CONTROL PLANE                  |
                     |                                           |
  CLI (fgctl) ------>|  +----------+   +-----------------+      |
                     |  | REST API |   | K8s Operator    |      |
                     |  | (Go)     |   | (CRD watcher)   |      |
                     |  +----+-----+   +--------+--------+      |
                     |       +--------+---------+               |
                     |           +----v-----+                   |
                     |           | Postgres  |                   |
                     |           +----+-----+                   |
                     +----------------+-------------------------+
                              LISTEN/ | NOTIFY
                     +----------------+-------------------------+
                     |           DATA PLANE                      |
                     |   +-------------------------------+       |
                     |   |  Router -> Block Chain -> Proxy|      |
                     |   +-------------------------------+       |
                     +------------------------------------------+
```

The control plane exposes a REST API for managing routes, backends, consumers, API keys, AI models, and token budgets. All writes go to PostgreSQL. A Kubernetes operator (embedded in the control plane binary) watches CRDs and syncs them to Postgres.

The data plane never queries PostgreSQL on the request hot path. Configuration is loaded into memory at startup and updated via LISTEN/NOTIFY. The LISTEN connection uses a dedicated `pgx.Conn` separate from the connection pool to avoid deadlock risks.

Config propagation flow:

```
API/CLI/CRD change -> Postgres write -> NOTIFY trigger -> Gateway reload
```

The debounce window (100ms default) coalesces rapid changes into a single reload. The reload is atomic -- the new configuration takes effect for all subsequent requests.

## Performance

Performance targets for v0.1.0: 10,000 requests per second, p99 latency under 50ms, and less than 5ms of gateway overhead per request.

The benchmark harness includes both Go microbenchmarks (isolating individual components like the proxy handler, block chain, and route matcher) and k6 load tests (end-to-end with Docker Compose). The k6 scenarios use a staged load profile: 100 VUs ramp-up, 500 VUs sustained for 2 minutes, 1000 VUs peak for 1 minute, then ramp-down.

The benchmark results file ([benchmarks/results/v0.1.0.md](https://github.com/cto-venkat/flex-gateway/blob/main/benchmarks/results/v0.1.0.md)) includes a comparison table with published benchmarks from Kong, KrakenD, and APISIX. A few things to note about that comparison:

- KrakenD is stateless (no database), which gives it a structural advantage in raw throughput. FlexGateway's PostgreSQL-backed configuration adds overhead but enables dynamic route management and relational queries.
- Numbers come from each project's published benchmarks, run on different hardware. Direct comparison is approximate.
- FlexGateway's design point is not raw throughput maximization. The tradeoff is richer configuration management and AI-native features at the cost of some latency.

We'll update the results with actual numbers as we run benchmarks on standardized hardware. The harness and scripts are in the repository for anyone to reproduce.

One architectural note on performance: the data plane never queries PostgreSQL on the request hot path. Config is loaded into memory and updated via LISTEN/NOTIFY. Rate limit counters flush to Postgres asynchronously in batches (using pgx.Batch for single-round-trip multi-key upserts). The hot path is Go memory operations, not database queries.

## What's Free, Forever

FlexGateway is licensed under Apache 2.0. The following features are in the open-source core and will stay there:

- JWT and API key authentication
- Rate limiting (local and distributed)
- Mutual TLS
- CORS, size limits, timeouts
- Circuit breaker and retry
- AI proxy with multi-provider routing
- Token counting and budget enforcement
- SSE streaming
- Hot-reload via LISTEN/NOTIFY
- Prometheus metrics and OpenTelemetry tracing
- Plugin system (native Go and gRPC)
- Helm charts and Docker images

This is a commitment, not a launch promotion. Teams pick infrastructure based on long-term stability. Moving auth or rate limiting behind a paywall after adoption is a pattern that erodes trust. If you build on FlexGateway's core features today, they'll work the same way in two years.

## Try It in 5 Minutes

You need Docker. That's it.

```bash
git clone https://github.com/cto-venkat/flex-gateway.git
cd flex-gateway
docker compose up -d
```

This starts PostgreSQL, the gateway (port 18080), and the control plane (port 18081).

Create a backend pointing to httpbin.org:

```bash
curl -s -X POST http://localhost:18081/api/v1/backends \
  -H "Content-Type: application/json" \
  -d '{"name": "httpbin", "config": {"urls": ["https://httpbin.org"], "timeout": "10s"}}' | jq .id
```

Create a route (replace `BACKEND_ID` with the ID from above):

```bash
curl -s -X POST http://localhost:18081/api/v1/routes \
  -H "Content-Type: application/json" \
  -d '{"name": "demo", "config": {"path": "/demo/*", "methods": ["GET"], "backend_id": "BACKEND_ID", "strip_prefix": "/demo"}}'
```

Proxy a request:

```bash
curl http://localhost:18080/demo/get
```

You should see the httpbin `/get` response, proxied through FlexGateway. The full [Quickstart guide](https://flexgateway.io/docs/getting-started/quickstart) walks through health checks and cleanup.

## What's Coming

The v0.1.0 release covers the gateway core, authentication, rate limiting, AI proxy, observability, control plane API, and plugin system. Here's what's next:

- **CLI tool (fgctl):** Command-line interface for managing routes, consumers, and models without curl.
- **Web dashboard:** Next.js-based management UI with real-time traffic visualization.
- **Kubernetes operator:** Full Gateway API support with CRD-based configuration.
- **Semantic cache:** Cache LLM responses by semantic similarity to reduce provider costs and latency.
- **Response transformation:** JSON-to-JSON mapping and header manipulation blocks.
- **WebSocket proxying:** Bidirectional WebSocket support with per-connection blocks.

The project is on [GitHub](https://github.com/cto-venkat/flex-gateway). Issues and pull requests are open. For questions and discussion, use [GitHub Discussions](https://github.com/cto-venkat/flex-gateway/discussions).

Contributions are welcome. The codebase follows conventional commits, uses table-driven tests throughout, and has a `CONTRIBUTING.md` in the repository root. The plugin SDK (`pkg/flex`) is the only exported package, so external plugins have zero dependency on internal packages.

If you're building with LLMs and tired of maintaining a separate proxy layer, or if you want an API gateway that doesn't require Redis, give FlexGateway a look. The code is there, the docs are there, and `docker compose up` is one command.
