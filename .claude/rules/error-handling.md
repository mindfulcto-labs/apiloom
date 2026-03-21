---
description: Error handling patterns for FlexGateway
globs: ["**/*.go"]
---

# Error Handling

## Wrapping
Always wrap errors with context describing what was being done:
```go
if err != nil {
    return fmt.Errorf("creating consumer %s: %w", name, err)
}
```

## Sentinel Errors
Define in `internal/domain/errors.go` for business logic:
```go
var (
    ErrNotFound       = errors.New("not found")
    ErrAlreadyExists  = errors.New("already exists")
    ErrUnauthorized   = errors.New("unauthorized")
    ErrForbidden      = errors.New("forbidden")
    ErrRateLimited    = errors.New("rate limited")
    ErrBudgetExceeded = errors.New("budget exceeded")
)
```

## Structured Error Types
For errors that carry HTTP status, retry-ability, and log level:
```go
type AppError struct {
    Err        error
    StatusCode int
    Retryable  bool
    LogLevel   slog.Level
    Message    string // safe for external display
}
```

## Mapping
- Map domain errors to HTTP status codes in the handler layer ONLY
- Map domain errors to gRPC status codes in the gRPC layer ONLY
- Never leak internal error details to external callers
- Return RFC 7807 Problem Details for REST API errors

## Rules
- Never panic. Panics only for truly unrecoverable programmer errors.
- Never string-match on errors. Use `errors.Is()` and `errors.As()`.
- Never ignore errors with `_`. If you truly don't care, add a comment explaining why.
- Never return `nil, nil` — always return either a value or an error.
