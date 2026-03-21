---
phase: 04-ai-gateway
plan: 01
subsystem: ai
tags: [openai, tiktoken, token-counting, provider-interface, sql-migrations]

requires:
  - phase: 02-auth-security
    provides: consumers table for foreign keys in ai_usage_log and token_budgets
provides:
  - ChatRequest/ChatResponse/ChatMessage OpenAI-compatible types
  - Provider interface (Translate, TranslateResponse, Call)
  - Token counter with tiktoken for OpenAI, char estimation for Anthropic/Gemini
  - SSRF validation for provider URLs
  - Database tables ai_models, ai_usage_log, token_budgets (migrations 005-007)
affects: [04-02, 04-03, 04-04, aiproxy, budget, router]

tech-stack:
  added: [tiktoken-go/tokenizer v0.7.0, dlclark/regexp2 v1.11.5]
  patterns: [provider-interface, token-estimation-reconciliation, ssrf-validation]

key-files:
  created:
    - internal/ai/types.go
    - internal/ai/types_test.go
    - internal/ai/provider/provider.go
    - internal/ai/provider/provider_test.go
    - internal/ai/token/counter.go
    - internal/ai/token/counter_test.go
    - internal/ai/token/tiktoken.go
    - internal/ai/token/tiktoken_test.go
    - internal/config/migrations/005_create_ai_models.up.sql
    - internal/config/migrations/005_create_ai_models.down.sql
    - internal/config/migrations/006_create_ai_usage_log.up.sql
    - internal/config/migrations/006_create_ai_usage_log.down.sql
    - internal/config/migrations/007_create_token_budgets.up.sql
    - internal/config/migrations/007_create_token_budgets.down.sql
  modified: [go.mod, go.sum]

key-decisions:
  - "Content field on ChatMessage uses any type to support both string and structured content array"
  - "Temperature/TopP use *float64 to distinguish zero from unset in JSON serialization"
  - "tiktoken cl100k_base shared codec instance initialized in init() for performance"
  - "SSRF validation resolves hostnames via net.LookupIP to catch DNS rebinding"
  - "token_budgets CHECK constraint requires either consumer_id or team to be non-null"

patterns-established:
  - "Provider interface: 3 methods (Translate, TranslateResponse, Call) per max-3-methods rule"
  - "Token estimation pattern: tiktoken for OpenAI, ceil(chars/4) for other providers"
  - "SSRF URL validation before any provider configuration is accepted"

requirements-completed: [REQ-4.1, REQ-4.2, REQ-4.6]

duration: 4min
completed: 2026-03-21
---

# Phase 4 Plan 1: AI Gateway Foundation Summary

**OpenAI-compatible types with Provider interface, tiktoken token counter, and 3 database migrations (ai_models, ai_usage_log, token_budgets)**

## Performance

- **Duration:** 4 min
- **Started:** 2026-03-21T13:40:27Z
- **Completed:** 2026-03-21T13:44:27Z
- **Tasks:** 2
- **Files modified:** 16

## Accomplishments
- OpenAI-compatible ChatRequest/ChatResponse types with full JSON round-trip fidelity including tool calls, streaming options, and all optional fields
- Provider interface contract with SSRF-safe URL validation blocking all private IP ranges and cloud metadata endpoints
- Token counter using tiktoken cl100k_base for OpenAI models with per-message overhead accounting, plus character-based estimation for Anthropic and Gemini
- Three database migrations (005-007) establishing ai_models pricing table, ai_usage_log with composite indexes, and token_budgets with CHECK constraints and partial unique indexes

## Task Commits

Each task was committed atomically:

1. **Task 1: AI domain types, Provider interface, and database migrations** - `1276fe4` (feat)
2. **Task 2: Token counter with tiktoken** - `3b08ce3` (feat)

## Files Created/Modified
- `internal/ai/types.go` - OpenAI-compatible ChatRequest, ChatResponse, ChatMessage, Usage, Model, ProviderResult, StreamChunk, Tool, ToolCall structs
- `internal/ai/types_test.go` - JSON round-trip tests for all types, role validation, tool call serialization
- `internal/ai/provider/provider.go` - Provider interface (3 methods), ProviderConfig, ValidateProviderURL SSRF check
- `internal/ai/provider/provider_test.go` - SSRF validation table-driven tests covering private IPs, localhost, cloud metadata
- `internal/ai/token/tiktoken.go` - tiktoken cl100k_base wrapper with per-message overhead and reply priming
- `internal/ai/token/tiktoken_test.go` - tiktoken encoding tests including multi-byte UTF-8
- `internal/ai/token/counter.go` - Counter with EstimateTokens, Reconcile, EstimateCost
- `internal/ai/token/counter_test.go` - Token estimation tests for all 3 providers, reconciliation, cost calculation
- `internal/config/migrations/005_create_ai_models.up.sql` - ai_models table with UNIQUE(provider, model_name)
- `internal/config/migrations/006_create_ai_usage_log.up.sql` - ai_usage_log table with composite indexes
- `internal/config/migrations/007_create_token_budgets.up.sql` - token_budgets table with CHECK constraints and partial unique indexes

## Decisions Made
- Content field on ChatMessage uses `any` type to support both string content and structured content arrays (multi-modal)
- Temperature and TopP use `*float64` pointers so JSON zero value is preserved (not omitted)
- tiktoken cl100k_base codec is shared as a package-level var initialized in init() -- safe for concurrent use
- SSRF validation resolves DNS hostnames to check resolved IPs against private ranges, not just hostname patterns
- token_budgets table has a CHECK constraint requiring at least one of consumer_id or team to be set

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
None

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- All AI types, Provider interface, and token counter are ready for provider adapter implementation (04-02)
- Database migrations 005-007 are ready for integration tests and budget enforcement (04-03, 04-04)
- Model routing (04-03) can reference the Model struct and Provider interface directly

## Self-Check: PASSED

All 11 key files verified present. Both task commits (1276fe4, 3b08ce3) confirmed in git log.

---
*Phase: 04-ai-gateway*
*Completed: 2026-03-21*
