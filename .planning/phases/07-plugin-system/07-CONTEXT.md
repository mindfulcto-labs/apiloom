# Phase 7: Plugin System - Context

**Gathered:** 2026-03-21
**Status:** Ready for planning
**Source:** PRD Express Path (PRD.md)

<domain>
## Phase Boundary

Phase 7 formalizes the plugin system: the public Go SDK (pkg/flex/), gRPC external plugin interface, plugin lifecycle management, three example plugins, testing framework, and documentation. The Block interface from Phase 1 IS the plugin SDK — this phase packages it for external developers.

**What ships:** Public plugin SDK (pkg/flex/), protobuf definitions + gRPC plugin host, plugin registry with lifecycle management, 3 example plugins (custom auth, response transform, webhook), flex.TestContext testing framework, plugin tutorial doc.

**What does NOT ship:** WASM plugins (Phase 2), plugin marketplace (Phase 4+), visual block builder (Phase 5+).
</domain>

<decisions>
## Implementation Decisions

### Plugin SDK (REQ-7.1) [P0]
- Public package: pkg/flex/ (the ONLY exported package per CLAUDE.md)
- Exports: Block interface, BaseBlock embed helper, Config types, TestContext
- Block interface already defined in internal/gateway/block.go — re-export from pkg/flex/
- BaseBlock provides default implementations (no-op OnRequest/OnResponse)
- Plugin config via JSON schema with validation
- Plugin receives: request context with headers, body, consumer, route metadata
- Plugin can: modify request, modify response, reject request (return ProblemError)

### gRPC External Plugins (REQ-7.2) [P0]
- Protobuf service definition in api/plugin/v1/
- Gateway hosts gRPC client; plugin process hosts gRPC server
- Plugin receives: request metadata, headers, body (configurable — body opt-in for performance)
- Plugin returns: modified request/response or rejection with status code
- Registration via config: gRPC address, timeout, health check endpoint
- Target: < 5ms latency overhead per external plugin call
- Example implementations in Go and Python

### Plugin Lifecycle (REQ-7.3) [P0]
- Register: name, type (native/gRPC), config, target (global/route/consumer)
- Enable/disable: takes effect on next config reload (< 1 second)
- Configure: update config, validated against plugin's JSON schema
- Ordering: configurable execution order in block chain
- Stored in Postgres (new plugins table + migration)
- Manageable via control plane API

### Example Plugins (REQ-7.4) [P1]
- Example 1: Custom auth (validates custom token format)
- Example 2: Response transform (adds/modifies headers and body fields)
- Example 3: Webhook notification (POST to URL on request events)
- Each: source, tests, README

### Testing Framework (REQ-7.6) [P1]
- flex.TestContext: mock request/response pipeline
- Assertions: request modification, response modification, rejection
- Integration test helper: spin up gateway with plugin loaded
- go test compatible

### Plugin Docs (REQ-7.5) [P1]
- "Build Your First Plugin in 30 Minutes" tutorial
- Go native + gRPC paths
- API reference
- Best practices

### Claude's Discretion
- Protobuf message design for plugin interface
- How gRPC plugin host integrates with block chain
- Plugin registry Postgres schema
- buf.yaml/buf.gen.yaml setup (deferred from Phase 1, now needed)
- Example plugin directory structure
</decisions>

<deferred>
## Deferred
- WASM plugins via wazero (Phase 2)
- Plugin marketplace (Phase 4)
- Plugin signing/verification
- Plugin resource isolation
</deferred>

---

*Phase: 07-plugin-system*
*Context gathered: 2026-03-21 via PRD Express Path*
