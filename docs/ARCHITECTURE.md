# FlexGateway Architecture

## High-Level Architecture

```
                     +------------------------------------------+
                     |            CONTROL PLANE                  |
                     |                                           |
  Dashboard -------->|  +----------+   +-----------------+      |
  (Next.js)          |  | REST API |   | K8s Operator    |      |
                     |  | (Go)     |   | (CRD watcher)   |      |
  CLI (fgctl) ------>|  +----+-----+   +--------+--------+      |
                     |       +--------+---------+               |
                     |           +----v-----+                   |
                     |           | Postgres  |                   |
                     |           +----+-----+                   |
                     +----------------+-------------------------+
                              LISTEN/ | NOTIFY
                     +----------------+-------------------------+
                     |           DATA PLANE                      |
                     |   +-------------------------------+       |
                     |   |   Lura-based Gateway Core     |       |
                     |   |                               |       |
                     |   |  +------+  +-------+  +-----+|       |
                     |   |  |Router|->| Block |->|Proxy||       |
                     |   |  |      |  | Chain |  |     ||       |
                     |   |  +------+  +-------+  +-----+|       |
                     |   |                               |       |
                     |   |  Blocks: Auth | RateLimit | AI|       |
                     |   |  Proxy | CORS | Transform     |       |
                     |   +-------------------------------+       |
                     |   +-------------------------------+       |
                     |   |   OpenTelemetry Exporter       |       |
                     |   +-------------------------------+       |
                     +-------------------------------------------+
```

## Component Responsibilities

| Component | Responsibility | Binary |
|-----------|---------------|--------|
| Gateway Core | HTTP routing, block chain execution, backend proxying, SSE streaming | `flexgateway` |
| Control Plane | CRUD for APIs/routes/consumers/plugins, config validation | `flexcontrolplane` |
| CLI | Command-line management, scripting, automation | `fgctl` |
| K8s Operator | Watch Gateway API CRDs, sync to Postgres | (embedded in controlplane) |
| Dashboard | Web UI for management and monitoring | (Next.js, Phase 2) |

## Data Flow

### Request Processing
1. Client sends HTTP request to gateway
2. Router matches request to a route
3. Block chain executes in order: Auth -> RateLimit -> Transform -> ...
4. Proxy forwards to upstream backend
5. Response block chain executes in reverse
6. Response returned to client

### Config Propagation
```
CRD change  -> K8s Operator -> Postgres -> NOTIFY -> Data Plane
Dashboard   -> REST API     -> Postgres -> NOTIFY -> Data Plane
CLI         -> REST API     -> Postgres -> NOTIFY -> Data Plane
```

## v0.5 Components

### Security Block Pipeline
Composite block chaining OWASP checks, DLP/PII masking, and secret scanning. Immutable audit log with SHA-256 hash chain.

### Compliance Framework
SOC 2 Type I and GDPR control evaluation via SystemProber/GDPRProber interfaces. Envelope encryption for secrets. Compliance dashboard with readiness scores.

### Enterprise Identity
OIDC and SAML SSO, SCIM 2.0 provisioning, IP allowlisting (SSRF-safe), MFA enforcement.

### Marketplace
Partner portal, API product listings, plugin marketplace with gRPC sandbox, revenue sharing via Stripe Connect.

### Multi-Cluster Federation
ClusterManager with health monitoring. ConfigSyncer for parallel config push. A2A protocol with per-pair rate limiting.

## Key Design Decisions

See `docs/DECISIONS.md` for the full ADR log.

- **Lura framework** as data plane foundation (fork and extend)
- **PostgreSQL** as single data store (config, rate limits, analytics)
- **Block interface** for all features beyond core routing
- **LISTEN/NOTIFY** for config propagation (not polling)
- **Go stack** exclusively (exception: Next.js dashboard)
