---
name: add-block
description: Guided workflow to add a new block (middleware/plugin) to FlexGateway
---

# Add Block Workflow

Follow these steps in order to add a new block to FlexGateway.

## 1. Create Directory Structure
```
internal/block/<name>/
  config.go      — configuration struct with JSON schema
  <name>.go      — Block interface implementation
  <name>_test.go — table-driven tests
```

## 2. Write Failing Tests First (TDD Red)
Create `<name>_test.go` with:
- Table-driven tests covering happy path, error cases, edge cases
- Test that OnRequest rejects invalid requests correctly
- Test that OnResponse transforms correctly
- Test config validation
- Use `testutil.NewMockGateway(t)` for test context

## 3. Define Configuration
In `config.go`:
- Define Config struct with JSON tags
- Add validation method
- Return JSON schema from ConfigSchema()

## 4. Implement Block Interface
In `<name>.go`:
- Implement: OnRequest, OnResponse, Name, Version, ConfigSchema
- Optional: BlockWithMetrics, BlockWithHealthCheck, BlockWithShutdown
- Follow Lura proxy pattern (NOT http.Handler)

## 5. Register Block
Add to `internal/block/registry.go`:
```go
registry.Register("<name>", New<Name>Block)
```

## 6. Security Review
Run through security checklist:
- [ ] No math/rand usage
- [ ] No hardcoded secrets
- [ ] Input validation on all external data
- [ ] Error messages don't leak internals
- [ ] Timeouts on all external calls

## 7. Run Verification
```bash
make lint
make test
go test -race ./internal/block/<name>/...
```
