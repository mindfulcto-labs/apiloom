# FlexGateway

The operating system for APIs and AI agents. An open-source API intelligence platform built in Go.

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.25+-00ADD8.svg)](https://go.dev)

## What is FlexGateway?

FlexGateway is a high-performance API gateway built on the [Lura framework](https://luraproject.org/) with a PostgreSQL-backed configuration store. It ships with AI-native capabilities from day one: LLM proxy, multi-model routing, token budgets, and SSE streaming.

**What separates it from the 100 existing gateways:** a knowledge graph (ontology) that auto-builds from traffic and configuration, mapping every API, service, consumer, team, agent, policy, and dependency into a queryable intelligence layer.

### Key Features

- **Single dependency** — PostgreSQL for config, rate limiting, and analytics. No etcd, no Redis, no Cassandra.
- **Hot-reload** — Config changes via Postgres LISTEN/NOTIFY propagate in under 1 second with zero dropped requests.
- **Block architecture** — Every component beyond routing is a hot-swappable plugin implementing a defined interface.
- **AI-native** — LLM proxy with multi-provider routing, token budgets, cost tracking, and SSE streaming.
- **Kubernetes-native** — Gateway API CRDs, Helm charts, operators. But also works with Docker Compose.
- **Apache 2.0** — No license rug-pulls. Auth, rate limiting, and mTLS are permanently free.

## Quick Start

### Docker Compose (2 minutes)

```bash
git clone https://github.com/cto-venkat/flex-gateway.git
cd flex-gateway
docker compose up -d
```

Gateway available at `http://localhost:18080`. Check health:

```bash
curl http://localhost:18080/healthz
curl http://localhost:18080/readyz
curl http://localhost:18080/healthz/deep
```

### Helm (Kubernetes)

```bash
helm install flexgateway charts/flexgateway \
  --set postgresql.auth.password=your-password \
  --set config.databaseURL=postgres://user:pass@host:5432/flexgateway
```

## Architecture

```
Control Plane (REST API) -> Postgres -> LISTEN/NOTIFY -> Data Plane (Lura)

Data Plane pipeline: Router -> Block Chain -> Proxy -> Backend
Blocks: Auth | RateLimit | AIProxy | CORS | Transform | CircuitBreaker
```

The data plane processes every API request at wire speed. It never queries the database on the hot path — configuration is loaded at startup and pushed via LISTEN/NOTIFY.

## Building from Source

### Prerequisites

- Go 1.25+
- PostgreSQL 14+
- Docker (for integration tests)

### Build

```bash
make build          # Build all binaries to bin/
make test           # Run tests with race detector
make lint           # Run golangci-lint
make docker         # Build production container images
make all            # lint + test + build
```

### Development

```bash
# Start dev environment
docker compose up -d

# Run the gateway locally
export FLEXGW_DATABASE_URL="postgres://flexgw:flexgw_dev@localhost:15432/flexgateway?sslmode=disable"
go run ./cmd/gateway

# Run tests
make test                  # unit tests
make test-integration      # integration tests (requires Docker)
make bench                 # benchmarks
```

## Project Structure

```
cmd/gateway/         — Data plane binary
cmd/controlplane/    — Control plane binary
cmd/fgctl/           — CLI tool
internal/gateway/    — Lura integration, block chain, routing
internal/block/      — Block implementations (auth, ratelimit, aiproxy...)
internal/config/     — Postgres config store, LISTEN/NOTIFY, hot reload
internal/ai/         — LLM provider adapters, token counting, budgets
internal/k8s/        — Kubernetes operator, CRD types
pkg/flex/            — Public plugin SDK
charts/flexgateway/  — Helm chart
```

## Performance Targets

| Metric | Target |
|--------|--------|
| Throughput | 10,000 RPS sustained |
| Latency (p99) | < 50ms |
| Overhead per request | < 5ms |
| Cold start | < 5 seconds |
| Config reload | < 1 second, zero dropped requests |
| Container image | < 50MB (distroless) |
| Memory (idle) | < 100MB |

## Roadmap

- **Phase 1:** Gateway Core (routing, config store, hot-reload, health checks) ✓
- **Phase 2:** Authentication & Security (JWT, API keys, mTLS, CORS)
- **Phase 3:** Rate Limiting & Traffic Management
- **Phase 4:** AI Gateway (LLM proxy, multi-provider, token budgets)
- **Phase 5:** Observability (OpenTelemetry, Prometheus, Grafana)
- **Phase 6:** Control Plane API
- **Phase 7:** Plugin System (Go SDK, gRPC external plugins)
- **Phase 8:** Documentation & Launch

## License

Apache License 2.0. See [LICENSE](LICENSE) for details.

**Public commitment:** Authentication, rate limiting, and mTLS remain in the free core permanently. This boundary is defined publicly and will not change.
