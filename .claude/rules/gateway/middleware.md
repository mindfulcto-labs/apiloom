---
description: Block/middleware development patterns for FlexGateway
globs: ["internal/block/**/*.go"]
---

# Block Development

## Creating a New Block
1. Create directory: `internal/block/<name>/`
2. Define config: `config.go` with JSON schema
3. Write failing tests: `<name>_test.go` with table-driven cases
4. Implement Block interface: `<name>.go`
5. Register in block registry: `internal/block/registry.go`
6. Run security-review skill on new code

## Block Registration
```go
func init() {
    // Blocks self-register via init — this is the ONE acceptable use of init()
    registry.Register("auth-jwt", NewJWTBlock)
}
```

## Configuration Pattern
```go
type Config struct {
    Enabled bool   `json:"enabled"`
    // block-specific fields...
}

func (b *MyBlock) ConfigSchema() json.RawMessage {
    schema, _ := json.Marshal(jsonschema.Reflect(&Config{}))
    return schema
}
```

## Error Handling in Blocks
- OnRequest errors: return error to reject request (401, 403, 429)
- OnResponse errors: log and pass through (don't break response to client)
- Never panic in a block — catch and return error
