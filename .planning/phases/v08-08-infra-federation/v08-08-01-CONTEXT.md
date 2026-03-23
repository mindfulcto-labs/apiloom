# Phase 8: Infrastructure & Federation — Context

**Phase ID:** v08-08-infra-federation
**Milestone:** Apiloom v0.8.0
**Date:** 2026-03-23

## Problem Statement

Apiloom v0.7.0 runs in a single cluster. Enterprise customers run multi-region, multi-cloud, and
air-gapped environments. Without federation, config changes must be manually applied per cluster,
edge latency is high for global users, and there is no declarative IaC path for Apiloom resources.
This phase delivers the infrastructure layer that makes Apiloom truly enterprise-deployable.

## What Already Exists (Do Not Redo)

| Asset | State | Location |
|-------|-------|----------|
| Postgres LISTEN/NOTIFY | Working single-cluster config propagation | `internal/config/` |
| Helm chart | Gateway + controlplane deployed, HPA added in v07-14 | `charts/flexgateway/` |
| K8s Operator | CRD watcher writing to Postgres | `internal/k8s/` |
| WASM sandbox (Wazero) | CGO_ENABLED=0, plugin isolation | `internal/block/sandbox/` |
| Block interface | Standard OnRequest/OnResponse contract | `internal/block/` |
| Control plane REST API | OpenAPI v1.yaml + Go handlers | `internal/controlplane/` |
| CI/CD | GitHub Actions with staging deploy + Helm OCI push | `.github/workflows/` |
| docker-compose | 5 services including OTel collector | `docker-compose.yml` |

## Gaps (What This Phase Must Close)

### Multi-Cluster Federation (INF-01)
- No ClusterManager: no registry of remote clusters, no health monitoring per cluster
- No ConfigSyncer: config changes only propagate via LISTEN/NOTIFY within one cluster
- No per-cluster health with automatic failover routing
- A2A protocol has no per-cluster rate limiting

### Edge Deployment via WASM (INF-02)
- WASM sandbox exists for plugins but no edge runtime compilation target
- No CDN PoP execution: auth and rate-limit blocks cannot run at Cloudflare Workers / Deno Deploy
- No WASM build target in Makefile
- No edge-specific block interface (budget < 1ms vs 50ms for plugin)

### Terraform Provider (INF-03)
- No Terraform provider: routes, backends, consumers, blocks all require direct API calls
- No Speakeasy config for auto-generation from OpenAPI spec
- No acceptance tests for Terraform resource CRUD

### Air-Gapped Deployment (INF-04)
- No air-gapped guide: regulated industries (financial, government, healthcare) have no documented path
- No offline image bundle script
- No private registry Helm overrides documented

### HPA/KEDA Auto-Scaling (INF-05)
- HPA defined in Helm (v07-14) but uses only CPU — no custom metrics
- No KEDA ScaledObject for queue-depth or request-rate scaling
- No PodDisruptionBudget ensuring availability during scale events (exists as PR template, not deployed)

## Scope Decisions

### In Scope
- INF-01: ClusterManager (register, deregister, health-check clusters) + ConfigSyncer (parallel push)
- INF-02: Edge WASM compilation target for auth and rate-limit blocks (Cloudflare Workers JS wrapper)
- INF-03: Terraform provider via Speakeasy codegen from OpenAPI spec; acceptance tests for routes + consumers
- INF-04: Air-gapped deployment guide (Helm + private registry + offline migration bundle)
- INF-05: KEDA ScaledObject in Helm chart + PodDisruptionBudget + custom metrics exporter

### Deferred
- NATS-based multi-cluster messaging (using HTTP push for v0.8.0, NATS deferred to v0.9.0)
- BGP/Anycast edge routing (CDN integration only, not BGP)
- Multi-region active-active write (single control plane per region, deferred)

## Architecture Notes

### ClusterManager Design
```
ClusterManager {
    Register(ctx, ClusterConfig) error
    Deregister(ctx, clusterID string) error
    List(ctx) ([]Cluster, error)
    Health(ctx, clusterID string) (ClusterHealth, error)
}

ClusterConfig {
    ID        string
    Name      string
    ControlPlaneURL string
    Token     string  // scoped API key, stored encrypted
    Region    string
    Tags      map[string]string
}
```

ConfigSyncer pushes via HTTP to each cluster's control plane API in parallel using `errgroup.Group`.
Failures are logged per-cluster but do not block other clusters (partial-success model).
Cluster health is polled every 30 seconds via `/healthz` endpoint.

### WASM Edge Build Target
Auth block and rate-limit block compile to `GOARCH=wasm GOOS=js` target.
The JS wrapper (Cloudflare Workers) loads the WASM module and calls exported functions.
WASM modules are < 2MB to fit within Cloudflare Worker script size limits.
Only OnRequest is supported at edge (no OnResponse — response already proxied).

### Terraform Provider
Speakeasy reads `api/openapi/v1.yaml` and generates a Terraform provider in Go.
Provider supports CRUD for: routes, backends, consumers, apikeys, blocks, policies.
Acceptance tests use `os.Getenv("APILOOM_ENDPOINT")` + `APILOOM_API_KEY` — skip if not set.

### KEDA ScaledObject
```yaml
scaleTargetRef: flexgateway
triggers:
  - type: prometheus
    metadata:
      serverAddress: http://prometheus:9090
      metricName: apiloom_requests_per_second
      threshold: "1000"
      query: sum(rate(apiloom_http_requests_total[1m]))
```

## Dependency on Prior Phases
- v07-11 (Security Foundation): credential vault for cluster tokens
- v07-14 (Platform Operations): Helm chart with HPA, CI/CD for provider release
- v08-07 (SDK & DX): OpenAPI spec completeness (provider reads from it)
