---
description: Performance patterns for FlexGateway hot path
globs: ["internal/gateway/**/*.go", "internal/block/**/*.go"]
---

# Performance

## sync.Pool for Request Buffers
```go
var bufPool = sync.Pool{
    New: func() any { return make([]byte, 0, 4096) },
}

// In hot path:
buf := bufPool.Get().([]byte)
buf = buf[:0] // reset length, keep capacity
defer bufPool.Put(buf)
```
Always reset state before returning to pool.

## Cache Line Alignment
```go
type RateLimiter struct {
    // Hot path — atomic counter on its own cache line
    counter atomic.Int64
    _       [56]byte // pad to 64 bytes

    // Cold path — config, rarely accessed
    limit   int64
    window  time.Duration
}
```

## pprof Endpoint
- Available at `/debug/pprof/` (disabled by default, enabled via config)
- CPU profile: `go tool pprof http://localhost:8080/debug/pprof/profile?seconds=30`
- Heap profile: `go tool pprof http://localhost:8080/debug/pprof/heap`
- Goroutine dump: `go tool pprof http://localhost:8080/debug/pprof/goroutine`

## Benchmark Requirements
- Every function in the proxy hot path needs a Benchmark* test
- Run: `go test -bench=. -benchmem -count=5 -benchtime=3s`
- Compare with: `benchstat old.txt new.txt`
- Target: < 5ms overhead per request through full block chain

## Memory Allocation
- Minimize allocations on hot path (check with -benchmem)
- Pre-allocate slices when size is known: `make([]T, 0, expectedSize)`
- Use strings.Builder for string concatenation
- Reuse http.Request/Response objects where possible
