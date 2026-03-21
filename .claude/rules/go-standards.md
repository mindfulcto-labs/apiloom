---
description: Go coding standards for FlexGateway
globs: ["**/*.go"]
---

# Go Standards

## Conventions
- Follow Effective Go and Go Code Review Comments
- No `init()` functions — explicit initialization in `main()` or constructors
- No global mutable state — pass dependencies via constructors
- Context must be the first parameter: `func Foo(ctx context.Context, ...)`

## Style
- Exported types and functions must have doc comments
- Functions under 50 lines — extract helpers for readability
- No empty interface (`any`) in public APIs without strong justification
- Receiver names: short, consistent across methods (e.g., `s` for service, `h` for handler)

## Import Ordering
```go
import (
    "context"
    "fmt"

    "github.com/jackc/pgx/v5"
    "go.opentelemetry.io/otel"

    "github.com/flexgateway/flexgateway/internal/domain"
)
```
stdlib, blank line, external, blank line, internal.

## Naming
- Acronyms: `ID`, `URL`, `HTTP`, `API`, `SSE`, `JWT`, `TLS` (all caps)
- Interfaces: name by behavior (`Reader`, `Validator`), not `IReader` or `ReaderInterface`
- Constructors: `NewFoo(deps...) (*Foo, error)` — return pointer and error
- Options: use functional options pattern for complex constructors

## No init(), No Globals
```go
// BAD
var db *pgxpool.Pool
func init() { db = connect() }

// GOOD
type Server struct { db *pgxpool.Pool }
func NewServer(db *pgxpool.Pool) *Server { return &Server{db: db} }
```
