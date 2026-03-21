---
description: Testing standards for FlexGateway
globs: ["**/*_test.go"]
---

# Testing

## TDD Cycle (MANDATORY)
1. Write a failing test that describes the expected behavior
2. Run the test — confirm it fails for the right reason
3. Write the minimum code to make it pass
4. Run the test — confirm it passes
5. Refactor — clean up while keeping tests green
6. Repeat

## Table-Driven Tests
All logic with multiple cases MUST use table-driven tests:
```go
func TestValidateAPIKey(t *testing.T) {
    tests := []struct {
        name    string
        key     string
        wantErr error
    }{
        {name: "valid key", key: "flex_abc123", wantErr: nil},
        {name: "empty key", key: "", wantErr: ErrUnauthorized},
        {name: "expired key", key: "flex_expired", wantErr: ErrUnauthorized},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            t.Parallel()
            err := validator.Validate(ctx, tt.key)
            assert.ErrorIs(t, err, tt.wantErr)
        })
    }
}
```

## Parallel Tests
- `t.Parallel()` on all unit tests that do not share mutable state
- Integration tests: parallel at package level, serial within package if sharing DB

## Integration Tests
- Tag with `//go:build integration` at top of file
- Shared Postgres testcontainer per package via `TestMain`:
```go
func TestMain(m *testing.M) {
    pg := testutil.NewPostgres(context.Background())
    defer pg.Close()
    os.Exit(m.Run())
}
```
- Use `t.Cleanup` with per-test schema truncation, not per-test containers
- Never use `time.Sleep` for synchronization. Use `require.Eventually` or channels.

## Benchmarks
- Every hot-path function must have a `Benchmark*` function
- Run with: `go test -bench=. -benchmem -count=5`
- CI compares against baseline with `benchstat`
- Regression > 10% blocks the PR

## Fuzz Tests
- Every parser (JWT, URL routing, config JSON, gRPC messages) needs a fuzz target
- Go native fuzzing: `func FuzzParseRoute(f *testing.F) { ... }`
- Run in CI nightly with corpus management

## Coverage Targets
- 80%+ line coverage on `internal/block/**` and `internal/gateway/**`
- 90%+ on security components (`auth/`, `ratelimit/`)
- Coverage enforced in CI

## Assertions
- Use `testify/assert` for non-fatal, `testify/require` for fatal
- Prefer `require.ErrorIs` over `require.Error` when checking specific errors
- Prefer `require.Equal` over manual comparisons
