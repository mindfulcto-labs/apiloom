# Phase 12: Migration Wizards — Context

**Phase ID:** v08-12-migration-wizards
**Milestone:** Apiloom v0.8.0
**Date:** 2026-03-23

## Problem Statement

The most common objection to adopting a new API gateway is migration friction. Teams running Kong,
AWS API Gateway, Apigee, or Tyk cannot justify the switching cost when they have hundreds of routes
in existing config. Apiloom currently has no import path: every route must be created manually.
This phase removes that barrier by providing automated migration from the 5 most common API platforms
plus OpenAPI spec import, a guided migration wizard UI, and post-migration validation.

## What Already Exists (Do Not Redo)

| Asset | State | Location |
|-------|-------|----------|
| fgctl CLI | Go CLI with cobra, subcommands for routes/consumers/keys | `cmd/fgctl/` |
| Route CRUD API | POST /api/v1/routes, PUT, DELETE | `internal/controlplane/handler_routes.go` |
| Studio deploy endpoint | POST /api/v1/studio/deploy (from v08-11) | `internal/controlplane/handler_studio.go` |
| Block registry | All blocks with ConfigSchema | `internal/block/registry.go` |
| OpenAPI spec | api/openapi/v1.yaml for Apiloom itself | `api/openapi/v1.yaml` |

## Gaps (What This Phase Must Close)

### OpenAPI Import (MIG-01)
- No way to import routes from an OpenAPI spec
- No drag-and-drop import UI

### Platform Importers (MIG-02)
- No Kong config importer (declarative.yaml / dbless config)
- No AWS API Gateway importer (exported swagger.json)
- No Apigee importer (API proxy bundle ZIP)
- No Postman importer (collection v2.1 JSON)
- No Tyk importer (API definition JSON)

### Migration Wizard UI (MIG-03)
- No step-by-step guided migration flow
- No progress tracking across multi-step migration
- No preview of what will be imported before creating

### CLI Bulk Import (MIG-04)
- `fgctl` has no `import` subcommand
- No `fgctl import --from kong` command
- No progress reporting or dry-run mode

### Post-Migration Validation (MIG-05)
- No automated validation that imported routes respond correctly
- No migration report showing success/failure counts

## Scope Decisions

### In Scope
- MIG-01: OpenAPI spec import (drag-and-drop YAML/JSON → extract paths → create routes)
- MIG-02: Kong declarative YAML importer + AWS API Gateway swagger.json importer (highest demand)
- MIG-03: 4-step migration wizard UI (source select → preview → configure → deploy)
- MIG-04: `fgctl import --from {kong|aws|openapi} --file {path}` with dry-run and progress
- MIG-05: Post-migration validation — send HEAD request to each imported route, report 2xx/non-2xx counts

### Deferred
- Apigee importer (ZIP bundle format is complex — v0.9.0)
- Postman importer (collection → routes mapping is lossy — v0.9.0)
- Tyk importer (v0.9.0)
- Live traffic replay for migration validation (v0.9.0)

## Architecture Notes

### Importer Interface
```go
// Importer interface defined in consumer package (migration package)
type Importer interface {
    Import(ctx context.Context, input io.Reader) ([]ImportedRoute, error)
    Source() string // "kong" | "aws" | "openapi"
    Validate(ctx context.Context, input io.Reader) ([]ValidationError, error)
}

type ImportedRoute struct {
    Name        string
    ListenPath  string
    Method      string
    UpstreamURL string
    StripPrefix bool
    Tags        []string
    Metadata    map[string]string // source-specific metadata
    SuggestedBlocks []string // blocks to add based on source config
}
```

### Kong Importer
Kong declarative config format (kong.yaml / dbless):
```yaml
services:
  - name: my-service
    url: http://backend.example.com
    routes:
      - name: my-route
        paths: ["/v1/orders"]
        methods: ["GET", "POST"]
        plugins:
          - name: jwt
          - name: rate-limiting
            config:
              minute: 100
```

Mapping: service.url → upstream_url, route.paths[0] → listen_path, plugins → suggested blocks.

### AWS API Gateway Importer
AWS exports API Gateway as Swagger 2.0 / OpenAPI 3.0 JSON.
Fields used: `paths` (keys = listen_path), `x-amazon-apigateway-integration.uri` (upstream_url).
```json
{
  "/orders": {
    "get": {
      "x-amazon-apigateway-integration": {
        "uri": "http://backend.internal/orders",
        "httpMethod": "GET"
      }
    }
  }
}
```

### Migration Wizard Steps
1. **Select Source**: Choose Kong / AWS API Gateway / OpenAPI / Manual
2. **Upload & Preview**: Drag-and-drop file, preview parsed routes table (name, path, upstream, blocks)
3. **Configure**: Per-route: review suggested blocks, adjust upstream URLs, set strip_prefix
4. **Deploy**: POST /api/v1/migration/import — create all routes + blocks
5. **Validate**: Auto-test each route, show results table (green/red per route)
