# CNCF Sandbox Application: FlexGateway

## 1. Name

FlexGateway

## 2. Description

FlexGateway is an open-source API intelligence platform written in Go. It provides an AI-native API gateway, ontology-driven API management, and MCP-native agent governance. The platform consists of a Lura-based data plane, a control plane with REST and gRPC APIs, a CLI (fgctl), a Kubernetes operator, and a Next.js dashboard.

PostgreSQL is the only external dependency. Configuration storage, rate limiting, AI token budgets, compliance state, and usage analytics all run against a single Postgres instance. There is no Redis, etcd, or Cassandra requirement.

Key capabilities:

- **Gateway core:** HTTP routing, block chain request processing, backend proxying, SSE streaming, hot-reload via LISTEN/NOTIFY
- **AI proxy:** OpenAI-compatible endpoint supporting OpenAI, Anthropic, and Google Gemini; multi-provider routing (round-robin, cost-optimized, latency-optimized, capability-based); automatic fallback with circuit breakers; token counting and budget enforcement
- **Ontology engine:** Graph-based API relationship modeling with automatic dependency discovery, impact analysis, and cascade operations
- **Agent governance:** MCP server for AI agent tool access control; A2A (agent-to-agent) protocol support with per-pair rate limiting
- **Security:** OWASP API Security Top 10 checks, DLP with PII masking, secret scanning with entropy analysis, immutable audit log with cryptographic hash chain
- **Compliance:** SOC 2 Type I control evaluation, GDPR data residency routing and right-to-erasure with ontology-powered cascade, envelope encryption for secrets at rest
- **Enterprise identity:** OIDC and SAML SSO, SCIM 2.0 provisioning, IP allowlisting with SSRF prevention, MFA enforcement per organization
- **Marketplace:** Partner portal with API product listings, plugin marketplace with sandboxed execution (gRPC-only), revenue sharing engine with Stripe Connect
- **Multi-cluster federation:** Control plane manages multiple data planes with parallel config synchronization via errgroup
- **Plugin system:** Native Go plugins and gRPC plugins in any language; plugin SDK exported at `pkg/flex/`

## 3. Alignment with CNCF Mission

FlexGateway aligns with the CNCF mission to make cloud-native computing ubiquitous in several ways:

**Kubernetes-native operation.** The embedded Kubernetes operator watches Gateway API CRDs and synchronizes state to PostgreSQL. Configuration changes from CRDs propagate to data planes via LISTEN/NOTIFY within one second. The project ships Helm charts for both the gateway and control plane.

**OpenTelemetry observability.** The gateway exports traces via OTLP/gRPC using the official OpenTelemetry Go SDK. Prometheus metrics are exposed at a standard `/metrics` endpoint. Structured logging follows OpenTelemetry semantic conventions.

**Cloud-native API management.** The block architecture treats every capability (auth, rate limiting, AI proxy, security checks, compliance) as a composable middleware block implementing a two-method Go interface. This follows the cloud-native principle of small, composable components. The data plane is stateless on the request hot path -- all state lives in PostgreSQL and is loaded into memory.

**Multi-cluster support.** The federation layer enables a single control plane to manage data planes across multiple clusters with parallel configuration push and cluster health monitoring.

**Container-first deployment.** Production builds use `CGO_ENABLED=0` with distroless base images. The CI pipeline produces multi-architecture container images.

## 4. Comparison with Similar Projects

| Feature | FlexGateway | Kong | Envoy Gateway | Apache APISIX | Traefik |
|---------|------------|------|---------------|---------------|---------|
| Language | Go | Lua/OpenResty | Go/C++ | Lua/OpenResty | Go |
| External dependencies | PostgreSQL only | PostgreSQL + Redis (or Cassandra) | Envoy + etcd | etcd | None (file-based) |
| AI/LLM proxy | Built-in (multi-provider, token budgets, fallback) | Plugin (limited) | Not built-in | Plugin (limited) | Not built-in |
| Ontology/API graph | Built-in (dependency discovery, impact analysis) | No | No | No | No |
| Agent governance | MCP server + A2A protocol | No | No | No | No |
| Plugin system | Go native + gRPC (any language) | Lua | Envoy filters (C++/Wasm) | Lua | Plugin (Go) |
| Compliance framework | SOC 2 + GDPR built-in | Enterprise only | No | No | No |
| Configuration model | Database-backed, hot-reload | Database-backed | CRD-based | etcd-backed | File/CRD-based |
| Security blocks | OWASP, DLP, secret scanning, audit log | WAF plugin (enterprise) | Limited | WAF plugin | Limited |

**Differentiation:**

- **AI-native:** FlexGateway is the first open-source gateway with a built-in AI intelligence layer -- LLM proxy with multi-provider routing, token budget enforcement, and streaming translation are core features, not plugins.
- **Ontology-driven:** The graph-based API relationship engine enables automatic dependency discovery, impact analysis before changes, and cascade operations (such as GDPR erasure across related data).
- **Agent governance:** MCP server integration and A2A protocol support provide governance for AI agents accessing APIs, including tool-level access control and per-pair rate limiting.
- **Single dependency:** PostgreSQL handles configuration, rate limiting, token budgets, compliance state, and analytics. No Redis or etcd cluster to operate.
- **Plugin marketplace:** Built-in partner portal and plugin marketplace with sandboxed execution and revenue sharing.

## 5. Sponsors from TOC

To be identified. We welcome introductions to TOC sponsors interested in API management, AI infrastructure, or API governance.

## 6. Unique Value

FlexGateway addresses a gap in the CNCF landscape: there is no cloud-native API gateway that treats AI workloads as first-class citizens while maintaining full traditional API gateway functionality.

Specific contributions to the ecosystem:

1. **AI gateway pattern:** Demonstrates how to integrate LLM proxy, token budgets, and multi-provider routing into a standard API gateway architecture
2. **Ontology-driven management:** Introduces graph-based API relationship modeling to the cloud-native ecosystem
3. **Agent governance:** Provides a reference implementation for governing AI agent access to APIs using MCP and A2A protocols
4. **Compliance as infrastructure:** Shows how SOC 2 and GDPR compliance controls can be embedded in the API gateway layer rather than bolted on after the fact

## 7. Preferred Maturity Level

Sandbox

The project is pre-1.0 with active development across all subsystems. The Sandbox level is appropriate because:

- The core gateway has been built through five milestone releases (v0.1.0 through v0.5.0)
- The architecture is stable (block interface, LISTEN/NOTIFY propagation, plugin SDK)
- The project needs community adoption and feedback before advancing toward Incubating

## 8. License

Apache License 2.0 (SPDX: Apache-2.0)

The project includes a public commitment that authentication, rate limiting, and mTLS remain in the free core permanently. See [GOVERNANCE.md](../GOVERNANCE.md).

## 9. Source Control

GitHub: [https://github.com/flexgateway/flexgateway](https://github.com/flexgateway/flexgateway)

## 10. External Dependencies

All dependencies are permissively licensed (Apache 2.0, MIT, or BSD):

| Dependency | License | Purpose |
|-----------|---------|---------|
| github.com/luraproject/lura/v2 | Apache-2.0 | HTTP proxy framework (data plane foundation) |
| github.com/go-chi/chi/v5 | MIT | HTTP router for control plane API |
| github.com/jackc/pgx/v5 | MIT | PostgreSQL driver |
| github.com/golang-migrate/migrate/v4 | MIT | Database migration management |
| github.com/lestrrat-go/jwx/v2 | MIT | JWT/JWK/JWKS handling for auth and SSO |
| github.com/spf13/cobra | Apache-2.0 | CLI framework for fgctl |
| github.com/stretchr/testify | MIT | Test assertions |
| github.com/prometheus/client_golang | Apache-2.0 | Prometheus metrics |
| go.opentelemetry.io/otel | Apache-2.0 | OpenTelemetry tracing |
| github.com/sony/gobreaker/v2 | MIT | Circuit breaker |
| github.com/tiktoken-go/tokenizer | MIT | Token counting for AI budget enforcement |
| github.com/stripe/stripe-go/v82 | MIT | Stripe Connect for marketplace payouts |
| github.com/google/uuid | BSD-3-Clause | UUID generation |
| github.com/jellydator/ttlcache/v3 | MIT | TTL cache for compliance evaluations |
| github.com/getkin/kin-openapi | MIT | OpenAPI schema validation |
| golang.org/x/crypto | BSD-3-Clause | Cryptographic primitives |
| golang.org/x/sync | BSD-3-Clause | errgroup for concurrent operations |
| golang.org/x/time | BSD-3-Clause | Rate limiting primitives |
| google.golang.org/grpc | Apache-2.0 | gRPC for plugin system |
| google.golang.org/protobuf | BSD-3-Clause | Protocol buffer serialization |
| k8s.io/apimachinery | Apache-2.0 | Kubernetes API types |
| sigs.k8s.io/yaml | MIT / Apache-2.0 | YAML parsing |

No LGPL, GPL, AGPL, or SSPL dependencies. No CGO dependencies in production builds.

## 11. Initial Committers

| Name | Affiliation | GitHub |
|------|------------|--------|
| Venkat | FlexIT Consulting | @cto-venkat |

Additional maintainers will be added following the contributor ladder defined in [GOVERNANCE.md](../GOVERNANCE.md).

## 12. Infrastructure Requests from CNCF

- **CI/CD:** GitHub Actions (already configured; would benefit from CNCF-provided runners for multi-architecture builds)
- **Artifact hosting:** Container images currently on GitHub Container Registry; would move to CNCF-hosted registry if available
- **Documentation hosting:** Currently self-hosted Docusaurus site; would benefit from CNCF documentation infrastructure

## 13. Communication Channels

- **Development discussions:** [GitHub Discussions](https://github.com/flexgateway/flexgateway/discussions)
- **Real-time chat:** Discord server (link in repository README)
- **Issue tracking:** [GitHub Issues](https://github.com/flexgateway/flexgateway/issues)
- **Security reports:** security@flexgateway.io (see [SECURITY.md](./SECURITY.md))

## 14. Website

Documentation site: [https://flexgateway.io](https://flexgateway.io) (Docusaurus-based)

The documentation covers architecture, quickstart guides, API reference, plugin development, deployment guides, and CRD reference.

## 15. Release Methodology

- **Versioning:** Semantic versioning (semver.org)
- **Commit convention:** Conventional commits (feat, fix, test, docs, refactor, chore)
- **Release process:** Git tag (`v*.*.*`) triggers automated CI pipeline that builds container images, generates changelog from conventional commits, and publishes a GitHub Release
- **Release cadence:** Minor releases every 4-8 weeks during active development; patch releases as needed for security fixes
- **Artifacts:** Multi-architecture container images (linux/amd64, linux/arm64), Helm charts, pre-built binaries

See [GOVERNANCE.md](../GOVERNANCE.md) for the full release process and approval requirements.

## 16. Social Media Accounts

- GitHub: [flexgateway](https://github.com/flexgateway)

Additional social media presence will be established as the community grows.

## 17. Community Size

The project is in its initial release phase. Current metrics:

- 1 maintainer
- 5 milestone releases completed (v0.1.0 through v0.5.0)
- Active development across gateway core, AI proxy, compliance, marketplace, and federation subsystems

Community growth is a primary goal of the Sandbox application.

## 18. Adopters

Early-stage project. Adopter list will be maintained in an `ADOPTERS.md` file in the repository root.

## 19. Security Process

The project maintains a comprehensive security policy documented in [SECURITY.md](./SECURITY.md).

**Vulnerability reporting:** Email security@flexgateway.io. Acknowledgment within 24 hours, initial triage within 72 hours, fix target within 90 days.

**Severity classification:** CVSS v3.1 scoring. Critical vulnerabilities receive patch releases within 7 days.

**Safe harbor:** The project commits to not pursuing legal action against good-faith security researchers.

**Security architecture:** Defense-in-depth with OWASP API Security Top 10 checks, DLP with PII detection, secret scanning with entropy analysis, immutable audit log with cryptographic hash chain, SCIM provisioning with constant-time token comparison, SSO via OIDC/SAML with live metadata validation, and IP allowlisting with SSRF prevention.

**Dependency management:** All dependencies are permissively licensed. `govulncheck` and `gosec` run in CI. No CGO dependencies in production builds.

## 20. Appendix: Architecture Reference

For detailed architecture documentation, see:

- [Architecture Overview](./docs/architecture/overview.md)
- [Block System](./docs/architecture/block-system.md)
- [Data Flow](./docs/architecture/data-flow.md)
- [Decisions Log](./DECISIONS.md)

For the project governance model, contributor ladder, and release process, see [GOVERNANCE.md](../GOVERNANCE.md).

For contribution guidelines, see [CONTRIBUTING.md](../CONTRIBUTING.md).
