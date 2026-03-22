# Phase 3: Advanced Self-Service (v0.3.0)

<domain>
API onboarding wizard (upload OpenAPI → auto-configure everything), bulk import from Postman/Kong, environment management (dev/staging/prod promotion), API versioning with migration guides.
</domain>

<decisions>
- SS-3.1: Onboarding wizard in portal — drag-and-drop OpenAPI, auto-generate routes+backends+docs
- SS-3.2: Postman collection parser + Kong declarative YAML parser in fgctl
- SS-3.3: Environment model (dev/staging/prod), promotion workflow via fgctl and portal
- SS-3.4: API version tracking, auto-diff between versions, migration guide generation
- SS-3.5: Canary deploys — weight-based routing between versions (P2, minimal implementation)
</decisions>
