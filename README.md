# FlexGateway

The unified API management platform. One place to manage, monitor, and govern your entire API ecosystem.

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.25+-00ADD8.svg)](https://go.dev)

## What is FlexGateway?

FlexGateway is an open-source API intelligence platform that replaces 6 disconnected tools with 1. Built in Go on the [Lura framework](https://luraproject.org/) with PostgreSQL, it combines API gateway, developer portal, AI proxy, and management console into a single, connected platform.

### Why FlexGateway?

Platform engineers manage their API ecosystem across 6-7 disconnected tools — gateway, portal, monitoring, docs, billing, SDK generation. When something breaks at scale, nobody can tell you why. FlexGateway fixes this.

**One platform for three ecosystems:**
- **Internal teams** — manage APIs, monitor traffic, troubleshoot issues, govern AI agents
- **External clients** — discover APIs, subscribe, get credentials, read docs, track usage
- **Partners** — publish APIs, list plugins, earn revenue through the marketplace

### Key Features

- **Unified control plane** — manage routes, consumers, plugins, AI models from one dashboard
- **AI-native gateway** — LLM proxy with multi-provider routing, token budgets, SSE streaming
- **MCP server** — manage your gateway from Claude Code, Codex, or any AI coding agent
- **Composable blocks** — every feature is a hot-swappable plugin implementing a defined interface
- **Real-time observability** — OpenTelemetry tracing, Prometheus metrics, Grafana dashboards
- **Request-level debugging** — inspect any request with full trace, headers, body, latency breakdown
- **Bulk import** — import 60+ APIs from OpenAPI specs in minutes, not days
- **Multi-tenant** — organization-level isolation with Postgres Row-Level Security
- **Apache 2.0** — auth, rate limiting, mTLS permanently free. No license rug-pulls.

## Quick Start

### Docker Compose (2 minutes)

```bash
git clone https://github.com/cto-venkat/flex-gateway.git
cd flex-gateway
docker compose up -d
```

Gateway: `http://localhost:18080` | Control plane: `http://localhost:18081`

```bash
# Check health
curl http://localhost:18080/healthz

# Import APIs from OpenAPI spec
fgctl import openapi ./specs/payments.yaml

# Or apply declarative config
fgctl apply -f routes.yaml
```

### Helm (Kubernetes)

```bash
helm install flexgateway charts/flexgateway \
  --set postgresql.auth.password=your-password
```

## Architecture

```
Control Plane (REST API) -> Postgres -> LISTEN/NOTIFY -> Data Plane (Lura)

Data Plane: Router -> Block Chain -> Proxy -> Backend
Blocks: Auth | RateLimit | AIProxy | CORS | Transform | CircuitBreaker

Composed Services: Zitadel (identity) | OpenFGA (authz) | OpenMeter (billing) | Scalar (API docs)
```

## Building from Source

```bash
make build          # Build all binaries (gateway, controlplane, fgctl)
make test           # Run tests with race detector
make lint           # Run golangci-lint
make docker         # Build production container images
make all            # lint + test + build
```

## Project Structure

```
cmd/gateway/         — Data plane binary
cmd/controlplane/    — Control plane binary
cmd/fgctl/           — CLI tool (import, apply, export, diff)
internal/gateway/    — Lura integration, block chain, routing
internal/block/      — Block implementations (auth, ratelimit, aiproxy, cors...)
internal/config/     — Postgres config store, LISTEN/NOTIFY, hot reload
internal/ai/         — LLM provider adapters, token counting, budgets
internal/controlplane/ — REST API handlers, stores
internal/observability/ — OTel, Prometheus, structured logging
internal/plugin/     — Plugin SDK host, gRPC adapter, lifecycle
pkg/flex/            — Public plugin SDK
charts/flexgateway/  — Helm chart
```

## Roadmap

- **v0.1.0** — Gateway Core (routing, auth, rate limiting, AI proxy, observability, plugins) ✓
- **v0.2.0** — Unified Control Plane (multi-tenancy, portal, MCP server, bulk import) — in progress
- **v0.3.0** — Client Portal & Billing (self-service, OpenMeter, GitOps)
- **v0.4.0** — Intelligence & Agents (ontology graph, impact analysis, AI agent governance)
- **v0.5.0** — Ecosystem & Compliance (marketplace, SOC2, GDPR, CNCF sandbox)

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for guidelines.

## License

Apache License 2.0. See [LICENSE](LICENSE).

**Public commitment:** Authentication, rate limiting, and mTLS remain in the free core permanently.
