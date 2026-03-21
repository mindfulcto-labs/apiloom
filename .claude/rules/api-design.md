---
description: REST API design conventions for FlexGateway control plane
globs: ["internal/controlplane/**/*.go"]
---

# API Design

## REST Conventions
- Base path: `/api/v1/`
- Resources: plural nouns (`/api/v1/apis`, `/api/v1/consumers`, `/api/v1/routes`)
- CRUD: POST (create), GET (read), PUT (full update), PATCH (partial), DELETE
- IDs: UUIDs, never auto-increment integers in URLs

## Pagination
- Cursor-based, not offset-based (offset breaks under concurrent writes).
- Query params: `?cursor=<opaque>&limit=20`
- Response: `{ "data": [...], "next_cursor": "...", "has_more": true }`

## Error Responses (RFC 7807)
```json
{
  "type": "https://flexgateway.io/errors/not-found",
  "title": "Resource Not Found",
  "status": 404,
  "detail": "API with ID abc-123 does not exist",
  "instance": "/api/v1/apis/abc-123"
}
```

## Status Codes
- 200: success with body
- 201: created (POST)
- 204: success, no body (DELETE)
- 400: invalid request (validation errors)
- 401: unauthenticated
- 403: unauthorized (valid auth, insufficient permissions)
- 404: not found
- 409: conflict (duplicate key, version mismatch)
- 429: rate limited (include Retry-After header)
- 500: internal error (never expose details)

## Authorization (BOLA Prevention)
- Every endpoint that takes a resource ID MUST verify the caller owns or has permission.
- Never assume that authentication = authorization.
- Even in MVP (before OpenFGA): check consumer ownership on all resource endpoints.

## OpenAPI Spec
- The OpenAPI 3.0 spec is the contract. Implementation must match.
- Spec lives at `api/openapi/v1.yaml`
- `oasdiff` in CI detects breaking changes.
- Spec-first: update spec, then implement.

## Input Validation
- Validate all inputs at the handler layer.
- Return 400 with specific field-level errors.
- Max request body: 10MB default (configurable per-route).
