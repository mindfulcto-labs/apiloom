---
sidebar_position: 2
title: Block System
---

# Block System

Every feature beyond core routing in FlexGateway is implemented as a Block. This page covers the Block interface, the block chain execution model, and how to build custom blocks.

:::note
This page is a placeholder. Full content will be added in a subsequent documentation plan.
:::

## Block Interface

```go
type Block interface {
    Name() string
    Middleware(next http.Handler) http.Handler
}
```

## Built-in Blocks

| Block | Purpose |
|-------|---------|
| Auth (JWT) | JWT validation with JWKS support |
| Auth (API Key) | API key authentication with consumer lookup |
| Rate Limit | Token bucket + sliding window rate limiting |
| AI Proxy | LLM multi-provider routing with token budgets |
| CORS | Cross-origin resource sharing |
| Circuit Breaker | Failure detection and recovery |
| Timeout | Per-route request timeouts |
| mTLS | Mutual TLS for upstream connections |
