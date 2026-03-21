---
sidebar_position: 1
title: Architecture Overview
---

# Architecture Overview

FlexGateway is split into two binaries: a **data plane** that processes API requests and a **control plane** that manages configuration.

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
                     +-------------------------------------------+
```

## Component Responsibilities

| Component | Responsibility | Binary |
|-----------|---------------|--------|
| Gateway Core | HTTP routing, block chain execution, backend proxying, SSE streaming | `flexgateway` |
| Control Plane | CRUD for routes, backends, consumers, plugins, and AI models | `flexcontrolplane` |
| CLI | Command-line management and scripting | `fgctl` |
| K8s Operator | Watch Gateway API CRDs, sync to Postgres | Embedded in control plane |

## Request Processing

1. Client sends HTTP request to gateway port (default 8080)
2. Router matches request to a route
3. Block chain executes in order: Auth, RateLimit, Transform, etc.
4. Proxy forwards to upstream backend
5. Response returned to client

## Config Propagation

Configuration changes flow through PostgreSQL's LISTEN/NOTIFY:

```
Dashboard   -> REST API     -> Postgres -> NOTIFY -> Data Plane reload
CLI         -> REST API     -> Postgres -> NOTIFY -> Data Plane reload
CRD change  -> K8s Operator -> Postgres -> NOTIFY -> Data Plane reload
```

The data plane never queries the database on the hot path. Configuration is loaded at startup and pushed via LISTEN/NOTIFY, with reloads completing in under 1 second and zero dropped requests.

## Key Design Decisions

- **Lura framework** as data plane foundation
- **PostgreSQL** as single data store for config, rate limits, and analytics
- **Block interface** for all features beyond core routing
- **LISTEN/NOTIFY** for config propagation (not polling)

See [Decisions Log](/docs/DECISIONS.md) for the full ADR history.
