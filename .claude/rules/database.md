---
description: Database patterns for FlexGateway PostgreSQL usage
globs: ["internal/config/**/*.go", "internal/block/ratelimit/**/*.go", "internal/controlplane/**/*.go"]
---

# Database (PostgreSQL)

## Driver
- Use `pgx/v5` directly. NOT `database/sql`.
- Connection pool: `pgxpool.Pool` with min 5, max 20, health check period 30s.
- `context.Context` on EVERY query. No exceptions.

## LISTEN/NOTIFY
- Use a DEDICATED `pgx.Conn` for LISTEN, NOT from the pool.
- If LISTEN uses a pool connection, all pool connections block during query -> deadlock.
```go
// GOOD: dedicated connection
conn, err := pgx.Connect(ctx, connString)
defer conn.Close(ctx)
conn.Exec(ctx, "LISTEN config_changes")

// BAD: pool connection
conn, err := pool.Acquire(ctx) // holds pool slot forever
```

## Queries
- ALL queries via sqlc-generated code. No hand-written query execution.
- Migrations via golang-migrate: `internal/config/migrations/` numbered SQL files.
- Format: `000001_create_apis.up.sql`, `000001_create_apis.down.sql`

## Transactions
```go
tx, err := pool.Begin(ctx)
if err != nil {
    return fmt.Errorf("beginning tx: %w", err)
}
defer tx.Rollback(ctx) // safe even after commit
// ... operations ...
if err := tx.Commit(ctx); err != nil {
    return fmt.Errorf("committing tx: %w", err)
}
```

## Rate Limiting Tables
- Use UNLOGGED tables for rate limit counters (skip WAL, acceptable data loss).
- Sliding window: `WHERE created_at > NOW() - interval` with clock skew tolerance.
- Graceful degradation: fall back to local rate limiting if Postgres unreachable.

## Connection Error Handling
- Retry transient errors (connection reset, timeout) with exponential backoff.
- Do NOT retry constraint violations or syntax errors.
- Log connection pool stats periodically for debugging.

## MVP Scope
- Plain Postgres for all features. No extensions in MVP.
- TimescaleDB continuous aggregates: deferred to Phase 2.
- Apache AGE graph queries: deferred to Phase 2.
- pgvector semantic cache: deferred to Phase 2 (FR-4.10 is P2).
