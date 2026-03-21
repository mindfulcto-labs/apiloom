---
phase: 04-ai-gateway
plan: 02
subsystem: ai
tags: [openai, anthropic, gemini, provider-adapter, sse-streaming, ssrf]

requires:
  - phase: 04-ai-gateway
    provides: Provider interface, ChatRequest/ChatResponse types, SSRF validation
provides:
  - OpenAI provider adapter with passthrough translation
  - Anthropic provider adapter with system message extraction and role mapping
  - Gemini provider adapter with role mapping and streaming endpoint selection
  - Sanitized error handling for all three providers
affects: [04-03, 04-04, 04-05, aiproxy, streaming]

tech-stack:
  added: []
  patterns: [provider-adapter-pattern, test-adapter-helper, error-sanitization]

key-files:
  created:
    - internal/ai/provider/openai/adapter.go
    - internal/ai/provider/openai/adapter_test.go
    - internal/ai/provider/anthropic/adapter.go
    - internal/ai/provider/anthropic/adapter_test.go
    - internal/ai/provider/gemini/adapter.go
    - internal/ai/provider/gemini/adapter_test.go
  modified: []

key-decisions:
  - "newAdapter helper (unexported) for test-only construction bypassing SSRF validation of httptest loopback URLs"
  - "Gemini uses geminiCallPayload struct to carry model name and streaming flag through Translate->Call boundary"
  - "Anthropic system messages concatenated with double newline when multiple system messages present"
  - "Gemini auth_mode configured via Models map key to avoid expanding ProviderConfig struct"

patterns-established:
  - "Provider adapter pattern: New validates URL, newAdapter skips for tests, both share same construction"
  - "Error sanitization: extract only error.message field from provider response, wrap in ProblemError"
  - "testAdapter helper in each adapter package for httptest-based testing"

requirements-completed: [REQ-4.2]

duration: 8min
completed: 2026-03-21
---

# Phase 4 Plan 2: Provider Adapters Summary

**OpenAI passthrough, Anthropic format translation (system extraction, max_tokens default), and Gemini role mapping (assistant->model) with dual streaming endpoints**

## Performance

- **Duration:** 8 min
- **Started:** 2026-03-21T13:49:22Z
- **Completed:** 2026-03-21T13:57:22Z
- **Tasks:** 2
- **Files modified:** 6

## Accomplishments
- Three provider adapters (OpenAI, Anthropic, Gemini) all implementing the Provider interface with Translate, TranslateResponse, and Call methods
- Request format translation: OpenAI passthrough with stream_options injection, Anthropic system message extraction with default max_tokens=4096, Gemini role mapping (assistant->model) with systemInstruction
- Response format translation: all three produce OpenAI-compatible ChatResponse including finish reason mapping, usage token mapping, and tool call extraction
- Error sanitization on all adapters: raw provider bodies never forwarded, only extracted error.message wrapped in ProblemError
- SSRF validation via ValidateProviderURL on all adapter constructors

## Task Commits

Each task was committed atomically:

1. **Task 1: OpenAI and Anthropic adapters** - `9820b53` (feat)
2. **Task 2: Gemini adapter** - `8bd7097` (feat)

## Files Created/Modified
- `internal/ai/provider/openai/adapter.go` - OpenAI adapter: passthrough translation, Bearer auth, 120s timeout, stream_options.include_usage for streaming
- `internal/ai/provider/openai/adapter_test.go` - Table-driven tests: Translate, TranslateResponse, Call (httptest), SSRF rejection, error sanitization, API key redaction
- `internal/ai/provider/anthropic/adapter.go` - Anthropic adapter: system message extraction, max_tokens default 4096, role mapping, tool_choice translation, x-api-key + anthropic-version headers
- `internal/ai/provider/anthropic/adapter_test.go` - Table-driven tests: system extraction, multi-system concat, tool mapping, response translation (text, max_tokens, tool_use), SSRF, error sanitization
- `internal/ai/provider/gemini/adapter.go` - Gemini adapter: contents[] with user/model roles, systemInstruction, generationConfig, functionDeclarations, dual auth (apikey/bearer), streaming endpoint selection
- `internal/ai/provider/gemini/adapter_test.go` - Table-driven tests: role mapping, system extraction, generation config, tools, streaming URL, bearer auth, SSRF, error sanitization

## Decisions Made
- Used unexported `newAdapter` helper in each package to bypass SSRF validation for httptest loopback URLs while keeping `New` constructors secure
- Gemini adapter carries model name and streaming flag via `geminiCallPayload` struct through Translate->Call to construct the correct URL endpoint
- Multiple Anthropic system messages are concatenated with double newline separator
- Gemini auth_mode is configured via the Models map ("auth_mode" key) to avoid adding fields to the shared ProviderConfig struct

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] SSRF validation blocks httptest loopback addresses**
- **Found during:** Task 1 (OpenAI/Anthropic adapter tests)
- **Issue:** httptest.NewServer binds to 127.0.0.1 which ValidateProviderURL correctly rejects as private IP
- **Fix:** Added unexported `newAdapter` constructor in each package and `testAdapter` test helper that bypasses URL validation for test-only usage
- **Files modified:** all adapter.go and adapter_test.go files
- **Verification:** All tests pass with -race, SSRF rejection tests still verify New() rejects private IPs
- **Committed in:** 9820b53, 8bd7097

---

**Total deviations:** 1 auto-fixed (1 blocking)
**Impact on plan:** Necessary for testability without compromising production SSRF protection. No scope creep.

## Issues Encountered
None beyond the SSRF/httptest deviation documented above.

## User Setup Required
None - no external service configuration required.

## Next Phase Readiness
- All three provider adapters are ready for model routing (04-03) and AI proxy block integration (04-04)
- Streaming support in all adapters ready for SSE stream translation (04-05)
- Error sanitization pattern established and consistent across all providers

## Self-Check: PASSED

All 6 key files verified present. Both task commits (9820b53, 8bd7097) confirmed in git log.

---
*Phase: 04-ai-gateway*
*Completed: 2026-03-21*
