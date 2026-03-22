# Phase 4: MCP Server & Platform API - Context

**Gathered:** 2026-03-22
**Status:** Ready for planning
**Source:** PRD-PLATFORM.md

<domain>
## Phase Boundary

Phase 4 makes FlexGateway controllable from AI coding agents (Claude Code, Codex, OpenCode) via an MCP server, adds a webhook event system for external integrations, and config versioning for rollback.

**What ships:** Go MCP server with 15 tools, webhook event system with HMAC signing, config versioning with rollback capability.

**What does NOT ship:** A2A protocol (v0.4.0), agent governance/budgets (v0.4.0).
</domain>

<decisions>
## Implementation Decisions

### MCP Server (MCP-4.1)
- Go implementation using MCP SDK (or hand-rolled JSON-RPC over stdio/HTTP)
- 15 tools: list-routes, get-route, create-route, update-route, delete-route, import-openapi, get-traffic-stats, get-request-logs, list-consumers, manage-consumer-keys, search, get-config-diff, apply-config, get-health, troubleshoot
- Auth: API key with org-scoped permissions
- Budget: max operations per session (configurable, default 100)
- Runs as a separate process or embedded in controlplane binary
- Talks to control plane API (reuse existing REST endpoints)

### Webhook Events (MCP-4.2)
- Events: route.created/updated/deleted, consumer.created/key.rotated/key.revoked, plugin.enabled/disabled/config.changed, budget.threshold.reached, traffic.anomaly.detected, config.version.changed
- Delivery: HTTP POST with retry (3 attempts, exponential backoff)
- Registration: via control plane API
- Signing: HMAC-SHA256 on payload
- Storage: webhook_endpoints table + webhook_deliveries table

### Config Versioning (MCP-4.3)
- Every config mutation creates a version (auto-incrementing per org)
- config_versions table: version, org_id, snapshot (JSONB), author, created_at
- fgctl config history — show change log
- fgctl config rollback --to-version=42
- Portal: config diff viewer (already in Phase 3 audit log)
</decisions>

<deferred>
- Agent governance with budgets (v0.4.0)
- A2A protocol support (v0.5.0)
- MCP tool expansion beyond 15 (future)
</deferred>

---
*Phase: v02-04-mcp-server*
