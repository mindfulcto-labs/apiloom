# Phase 7: SDK & Developer Experience — Context

**Phase ID:** v08-07-sdk-devex
**Milestone:** Apiloom v0.8.0
**Date:** 2026-03-23
**Depends On:** v08-01-lifecycle-core (for spec generation), v08-04-client-portal (for SDK download page stubs)

## Problem Statement

SDK generation is a "coming soon" placeholder in the client portal. There are no generated SDKs,
no package registry publishing, and no SDK telemetry. The interactive playground (Scalar embed)
exists but does not auto-update when specs change. Code snippets in the catalog are static templates,
not personalized to the consumer's API key. Developer experience is functional but not delightful.

Phase 7 builds a continuous, intelligent SDK generation pipeline that produces idiomatic code in
10+ languages, publishes to package registries automatically, and feeds telemetry back to the platform
for usage intelligence.

## What Already Exists (Do Not Redo)

| Asset | State | Location |
|-------|-------|----------|
| OpenAPI spec generation | AI-assisted spec generator | `internal/lifecycle/design/` (Phase 1) |
| SDK download placeholder | Language cards with "Coming soon" | `web/app/(client)/sdks/` (Phase 4) |
| Scalar catalog embed | Try-It sandbox in catalog detail | `web/app/(client)/catalog/[id]/` (Phase 4) |
| Generated specs | Stored in generated_specs table | `internal/config/migrations/000042*` (Phase 1) |
| GitHub webhook | Triggered on spec push events | `internal/webhook/github/` |
| AI LLM client | LLM calls for generation | `internal/ai/` |
| OTel tracing | Full request tracing | `internal/observability/` |

## Gaps (What This Phase Must Close)

### SDK-01: Continuous SDK Generation Pipeline
- No SDK generation — specs exist but no code produced
- No language-specific template engine
- SDK generation not triggered on spec changes
- `POST /api/v1/sdks/generate` does not exist

### SDK-02: AI-Assisted Idiomatic Code Generation
- Generated code would be generic (OpenAPI Generator quality) without AI improvement
- No language-specific idiom layer (Python async/await, Go error handling, JS Promises)
- No retry policy generation from gateway rate limit config
- No pagination iterator generation from spec pagination patterns

### SDK-03: Package Registry Publishing
- No publishing pipeline to npm, PyPI, Maven, Go modules
- Package manifest generation (package.json, setup.py, pom.xml, go.mod) not implemented
- Version tagging matching API version not implemented

### SDK-04: SDK Telemetry (Opt-In)
- No SDK usage telemetry design
- No opt-in mechanism in generated SDKs
- No telemetry endpoint on the platform side

### SDK-05: Interactive API Playground Improvements
- Scalar embed exists but code snippets are not consumer-specific
- Playground does not pre-fill with consumer's actual rate limits and quota info
- No "last ran" history for playground requests

## Key Design Decisions

- **SDK generation uses templates + AI polish** — two-pass generation: (1) OpenAPI Generator produces a raw SDK from spec (using the existing `openapi-generator` CLI as a subprocess or Go library), then (2) AI polishes it for idiomaticity. This is realistic and fast.
- **Languages in Phase 7: Python, TypeScript, Go, Java, cURL snippets** — the other 6 (Ruby, PHP, C#, Swift, Kotlin, Dart) deferred to later. Five languages cover 80% of consumers.
- **Package publishing is optional by default** — SDK generation always works. Publishing requires registry credentials configured in the operator dashboard. Missing credentials → generated code available for download only.
- **SDK telemetry format** — a lightweight optional sidecar in each SDK: `apiloom.telemetry.report(event)`. Events: SDK_CALL, SDK_ERROR, SDK_RATE_LIMITED. Batched and sent to `POST /api/v1/sdk-telemetry/ingest`. Consumer opt-in: `client = ApiloomClient(api_key="...", telemetry=True)`.
- **Spec trigger** — when generated_specs table changes (LISTEN/NOTIFY), SDK generation pipeline triggers automatically for all languages configured for that API. SDK artifacts stored in `sdk_artifacts` table and available for download.
- **Go module publishing** — use `GOMODPROXY` or GitHub releases. For Phase 7: GitHub release via API (create tag + upload ZIP of generated SDK). npm/PyPI publishing: `npm publish` and `twine upload` via subprocess.

## Phase Requirements (IDs to Reference)

- SDK-01: Continuous SDK generation pipeline triggered by spec changes
- SDK-02: AI-assisted idiomatic code improvement layer
- SDK-03: Package registry publishing (npm, PyPI, GitHub releases for Go)
- SDK-04: SDK telemetry opt-in endpoint
- SDK-05: Playground improvements (consumer-specific code snippets, request history)

## Success Criteria

1. POST /api/v1/sdks/generate produces a downloadable Python SDK from any valid OpenAPI spec
2. Generated Python SDK is idiomatic: uses httpx/async, has proper error types, includes retry with backoff
3. TypeScript SDK is idiomatic: typed interfaces per spec, fetch with proper types
4. Go SDK is idiomatic: context propagation, error wrapping, structs matching spec schemas
5. Spec change triggers automatic SDK regeneration for configured languages
6. POST /api/v1/sdk-telemetry/ingest receives and stores SDK usage events
7. Playground shows consumer-specific code snippets with their actual API key + rate limit info
