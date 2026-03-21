---
description: Concurrency patterns for FlexGateway
globs: ["**/*.go"]
---

# Concurrency

## Goroutine Lifecycle
Every goroutine MUST be tracked by either:
- `errgroup.Group` tied to a parent context, OR
- `sync.WaitGroup` checked in the graceful shutdown path

Bare `go func()` is PROHIBITED outside of tests.

```go
// GOOD
g, ctx := errgroup.WithContext(ctx)
g.Go(func() error {
    return s.listenNotify(ctx)
})

// BAD
go s.listenNotify(ctx) // no tracking, no error propagation
```

## Channel Buffering
- Hot-path data channels (event pipelines, request queues): buffered >= 64
- Control channels (done, shutdown, error signals): unbuffered or buffered 1
- Config reload: coalesce rapid notifications with 100ms debounce timer

## HTTP Response Body
After every `http.Client.Do` or `http.Transport.RoundTrip`:
```go
resp, err := client.Do(req)
if err != nil {
    return fmt.Errorf("calling upstream: %w", err)
}
defer resp.Body.Close()
// Drain body to enable connection reuse
io.Copy(io.Discard, resp.Body)
```
The `defer resp.Body.Close()` MUST be immediately after the nil-error check.

## Context Timeouts
Every external call MUST have a context timeout:
- HTTP calls to upstreams: 30 seconds (120s for LLM streaming)
- Database queries: 5 seconds
- gRPC plugin calls: 10 seconds
- JWKS fetch: 10 seconds

```go
ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
defer cancel()
```

## Atomic Operations
- Hot-path structs with atomic fields: pad to 64-byte cache line boundaries
- Use `atomic.Int64` for counters, not `sync.Mutex` on the hot path
- No `sync.Map` for security-critical state (rate limit counters, budget tracking)
  - sync.Map lacks type safety and performs poorly under write contention
  - Use sharded maps with per-shard mutexes for concurrent counters

## Graceful Shutdown
Shutdown sequence (order matters):
1. Receive SIGTERM
2. Wait 3-5 seconds (allow K8s endpoint removal to propagate)
3. Stop accepting new connections
4. Drain in-flight requests (configurable timeout, default 30s)
5. Close LISTEN/NOTIFY connection
6. Stop gRPC plugin connections
7. Flush OTel spans and metrics
8. Close Postgres pool
9. Exit 0
