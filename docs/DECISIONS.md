# Architecture Decision Records

## ADR-001: Use Lura Framework as Data Plane Foundation

**Date:** 2026-03-21
**Status:** Accepted

**Context:** Need a high-performance Go HTTP proxy as the gateway core.

**Decision:** Fork and extend KrakenD's Lura framework (Apache 2.0).

**Rationale:** Mature Go proxy with router-proxy-backend pipeline. Designed for embedding and extension. Provides HTTP routing, load balancing, backend aggregation.

**Risks:** SSE streaming not native. May need significant modifications.
**Mitigation:** Block interface abstraction allows swapping gateway core if needed.

---

## ADR-002: PostgreSQL as Single Data Store

**Date:** 2026-03-21
**Status:** Accepted

**Context:** Need storage for config, rate limiting, analytics, and eventually graph queries.

**Decision:** PostgreSQL for everything. Extensions added progressively (TimescaleDB, AGE, pgvector).

**Rationale:** Eliminates etcd + Redis + Cassandra. LISTEN/NOTIFY for config push. UNLOGGED tables for rate limiting. Single operational dependency.

**Trade-off:** Single point of failure. Mitigated by Postgres HA and local config caching.

---

## ADR-003: Block Interface Pattern

**Date:** 2026-03-21
**Status:** Accepted

**Context:** All gateway features (auth, rate limiting, AI proxy) need a uniform extension model.

**Decision:** Everything beyond core routing implements the Block interface. Max 3-5 methods on core interface, optional capabilities via composition.

**Rationale:** Hot-swappable via configuration. Uniform lifecycle management. Clean separation of concerns.

---

(Add new ADRs as architectural decisions are made during development)
