---
slug: flexgateway-v05-launch
title: "FlexGateway v0.5: Enterprise Security, Compliance, and a Plugin Marketplace"
authors: [venkat]
tags: [release, v0.5, security, compliance, marketplace, cncf]
---

FlexGateway v0.5 ships today. This release adds enterprise security controls, SOC 2 and GDPR compliance automation, SSO and SCIM provisioning, a plugin marketplace, and multi-cluster federation. We have also submitted FlexGateway for CNCF Sandbox consideration.

This post covers what shipped, why it matters, and what comes next.

<!-- truncate -->

## The Path from v0.1 to v0.5

FlexGateway started as a Go-based API gateway with a specific goal: handle both traditional API traffic and LLM traffic through a single system, backed by PostgreSQL alone. Five releases later, the scope has expanded considerably while maintaining the same architectural foundation.

**v0.1 (Nov 2025)** -- Gateway core. Lura-based data plane, block chain architecture, JWT and API key auth, rate limiting, AI proxy with multi-provider routing, token budgets, SSE streaming, LISTEN/NOTIFY hot reload, plugin system, fgctl CLI, Kubernetes operator.

**v0.2 (Dec 2025)** -- Unified control plane. Multi-tenant organizations, Next.js dashboard, MCP server for programmatic management, client SDKs.

**v0.3 (Jan 2026)** -- Client portal and billing. Self-service developer portal, Stripe billing with usage metering, GitOps workflow, Terraform provider.

**v0.4 (Feb 2026)** -- Intelligence and agents. Ontology engine with graph-based API relationships, MCP server for agent governance, anomaly detection, usage analytics.

**v0.5 (Mar 2026)** -- Ecosystem and compliance. Security hardening, compliance framework, enterprise identity, marketplace, federation.

The block architecture from v0.1 -- where every feature is a composable middleware unit implementing a two-method Go interface -- held up through all of this. Security checks, compliance evaluation, SSO validation -- they're all blocks in the chain.

## What Shipped in v0.5

### Security hardening

The security block is a composite block that chains three checks in a single position:

- OWASP API Security Top 10 detection using Go regexp pattern matching
- DLP with PII masking (redact, hash, or mask strategies)
- Secret scanning with Shannon entropy analysis (threshold 4.5) and pattern matching

Every security event writes to an immutable audit log backed by a SHA-256 hash chain. Each log entry includes the hash of the previous entry, so tampering with any entry breaks the chain from that point forward.

### Compliance framework

The compliance subsystem evaluates your gateway infrastructure against SOC 2 Type I controls and GDPR requirements. The SystemProber interface (for SOC 2) and GDPRProber interface run checks against live infrastructure but are injected as dependencies, so tests can run without real infrastructure.

GDPR right-to-erasure uses the ontology graph from v0.4. When a deletion request comes in, the system calls `GetNeighbors` on the ontology graph to discover related data across services, then cascades the deletion. Audit entries for the deleted data are anonymized rather than deleted -- you need to prove the erasure happened.

Envelope encryption protects secrets at rest. The `KEKProvider` interface accepts external KMS implementations, but ships with a `LocalKEKProvider` for development.

### Enterprise identity

OIDC and SAML SSO both work. The OIDC implementation uses `lestrrat-go/jwx/v2` for JWKS caching with background refresh. SAML uses stdlib `encoding/xml` and `crypto` packages to keep the build `CGO_ENABLED=0` compatible.

SCIM 2.0 provisioning handles user and group lifecycle from your identity provider. Token comparison uses constant-time operations. IP allowlisting supports per-organization rules and rejects private IP ranges at configuration time to prevent SSRF.

### Plugin marketplace

Partners register, submit API listings and plugins, and receive payouts through Stripe Connect. Plugins execute in a gRPC sandbox -- no native code execution on the gateway host. The revenue split defaults to 85/15 with a 0% take on the first $100K lifetime per partner.

### Multi-cluster federation

A single control plane can now manage data planes across multiple clusters. The ConfigSyncer pushes configuration in parallel using `errgroup`. Agent-to-agent (A2A) communication uses per-pair token bucket rate limiting to prevent any single agent pair from dominating bandwidth.

## Performance

The v0.5 benchmark suite targets 100K+ requests per second on reference hardware. The data plane architecture remains the same as v0.1: all configuration loaded into memory, LISTEN/NOTIFY for updates, no database queries on the request hot path. The security block adds latency per request (regex evaluation, entropy calculation), but the overhead stays under the budget for most workloads.

Rate limit counters still flush to PostgreSQL asynchronously in batches via `pgx.Batch`. The compliance evaluator uses a TTL cache to avoid re-evaluating controls on every request.

Benchmark results and reproduction scripts are in the repository at `benchmarks/`.

## CNCF Sandbox Application

We submitted FlexGateway for CNCF Sandbox consideration. The application covers the full project scope: alignment with the CNCF mission (Kubernetes-native operator, OpenTelemetry observability, cloud-native block architecture), comparison with existing projects (Kong, Envoy Gateway, APISIX, Traefik), dependency audit (all Apache 2.0 / MIT / BSD), and security process.

The full application is at [docs/CNCF-SANDBOX.md](https://github.com/flexgateway/flexgateway/blob/main/docs/CNCF-SANDBOX.md).

The core commitment has not changed: authentication, rate limiting, and mTLS stay in the free core permanently. That is in [GOVERNANCE.md](https://github.com/flexgateway/flexgateway/blob/main/GOVERNANCE.md) and it is not going to move.

## What's Next

With v0.5, the platform covers the full lifecycle from API routing through compliance and marketplace. The next focus areas:

- **Community growth.** Contributor documentation is in place. We are looking for early adopters and contributors, particularly around the plugin ecosystem and compliance frameworks for additional regulations.
- **Production hardening.** Running the gateway under sustained production load and addressing operational gaps.
- **Additional compliance frameworks.** HIPAA, PCI DSS, and ISO 27001 are on the roadmap.
- **Semantic caching.** Cache LLM responses by semantic similarity to reduce provider costs.
- **WebSocket proxying.** Bidirectional WebSocket support with per-connection blocks.

## Try It

```bash
git clone https://github.com/flexgateway/flexgateway.git
cd flex-gateway
docker compose up -d
```

PostgreSQL, the gateway (port 18080), and the control plane (port 18081) start in about 30 seconds. The [Quickstart guide](https://flexgateway.io/docs/getting-started/quickstart) walks through creating a route and proxying your first request.

The code is on [GitHub](https://github.com/flexgateway/flexgateway). Issues and pull requests are open. For questions, use [GitHub Discussions](https://github.com/flexgateway/flexgateway/discussions) or join the Discord.

If you find a security issue, report it to security@flexgateway.io. The full process is in [SECURITY.md](https://github.com/flexgateway/flexgateway/blob/main/docs/SECURITY.md).
