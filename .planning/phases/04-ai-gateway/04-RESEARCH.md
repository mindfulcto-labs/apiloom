# Phase 4: AI Gateway — Research

**Researched:** 2026-03-21
**Domain:** LLM proxy, multi-provider adapters, SSE streaming in Go, token counting, budget enforcement, cost tracking
**Confidence:** HIGH

---

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions
- **LLM Proxy (REQ-4.1):** /v1/chat/completions endpoint, OpenAI-compatible request/response, tool calling pass-through, sanitized error responses (never raw provider body), NOT a Block — separate HTTP handler registered on specific routes
- **Multi-Provider (REQ-4.2):** Provider interface `Translate(request) -> providerRequest` / `TranslateResponse(providerResponse) -> response`; OpenAI/Anthropic/Google adapters; provider health via metrics
- **Model Routing (REQ-4.3):** Router interface `Route(request, []Model) -> Model`; strategies: round-robin, cost-optimized, latency-optimized, capability-based, weighted
- **Fallback Chains (REQ-4.4):** Ordered list of models per route; failover on timeout/5xx/429; integrates with circuit breaker from Phase 3; X-FlexGateway-Model-Used header; configurable fail-fast vs fail-over
- **SSE Streaming (REQ-4.5):** Bypass Lura response body reading; use http.Flusher for chunked streaming; stream data line-by-line; token counting accumulates from streamed chunks; no added latency to TTFT
- **Token Counting (REQ-4.6):** Pre-request character-count estimation with provider multipliers; post-response reconcile with actual counts; streamed: accumulate from final usage event; record prompt/completion/total tokens; X-FlexGateway-Tokens-Used header
- **Token Budgets (REQ-4.7):** Pessimistic reservation (deduct estimated pre-request, refund delta post-response); budget per key/team, per period (hour/day/month); token AND cost (USD) budgets; hard 429 enforcement; soft enforcement option; per-request cost ceiling (denial-of-wallet prevention)
- **Cost Tracking (REQ-4.8):** cost = (input_tokens * input_price) + (output_tokens * output_price); model pricing table in Postgres; attribution by consumer/team/model/route; ai_usage_log table; plain Postgres aggregates for MVP
- **Prompt/Response Logging (REQ-4.9):** Per-route config: off/metadata-only/full; PII redaction via configurable regex; never log provider API keys; stored in Postgres with configurable retention
- **Block chain placement:** AI proxy handler is NOT in the Block chain — it is a separate route registered on the chi router in BuildHandler; the existing Block chain (auth → rate limit → timeout → circuit breaker) applies before the AI proxy handler via chi middleware
- **Database migrations:** Continue sequence at 005 (ai_models), 006 (ai_usage_log), 007 (token_budgets)
- **SSRF prevention:** Validate all provider base URLs against private IP ranges (per security.md)
- **LLM timeout:** 120s per concurrency.md (not the default 30s)

### Claude's Discretion
- OpenAI request/response struct definitions
- Provider adapter implementation details
- How AI proxy handler integrates with gateway server (separate mux path vs block)
- Pricing table schema
- Budget storage and check implementation
- SSE streaming buffer management
- Token estimation character multipliers per provider

### Deferred Ideas (OUT OF SCOPE)
- Semantic cache with pgvector (FR-4.10, P2)
- MCP protocol support (Phase 2+ roadmap)
- Agent behavioral governance (Phase 3+ roadmap)
- TimescaleDB continuous aggregates for cost (Phase 2)
- Graph RAG for AI-powered management (Phase 3)
- Dashboard cost visualization (Phase 6)
</user_constraints>

---

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|-----------------|
| REQ-4.1 | LLM proxy with OpenAI-compatible API (/v1/chat/completions) | OpenAI ChatCompletionRequest/Response structs documented; handler registered directly on chi router alongside existing routes |
| REQ-4.2 | Multi-provider support (OpenAI, Anthropic, Google) | Provider interface pattern; format translation matrices documented for all 3 providers |
| REQ-4.3 | Model routing strategies (5 types) | Router interface with pluggable strategies; routing state requires atomic counters for round-robin |
| REQ-4.4 | Model fallback chains with circuit breaker | Integrate existing gobreaker-based CircuitBreakerBlock; per-provider circuit breakers keyed by model name |
| REQ-4.5 | SSE streaming for LLM responses | http.Flusher pattern confirmed; bufio.Scanner for reading upstream SSE lines; upstream client needs 120s timeout |
| REQ-4.6 | Token counting (pre-estimate + post-reconcile) | tiktoken-go/tokenizer v0.7.0 for OpenAI; character-count estimation for Anthropic/Gemini; reconcile from usage field |
| REQ-4.7 | Per-key/per-team token budget enforcement | Pessimistic reservation with Postgres-backed budget table; atomic int64 for in-memory hot path |
| REQ-4.8 | Token cost tracking and attribution | ai_models pricing table + ai_usage_log; plain Postgres queries for MVP aggregates |
| REQ-4.9 | Prompt/response logging (configurable verbosity) | Per-route LogLevel config; PII redaction before storage; metadata vs full log modes |
</phase_requirements>

---

## Summary

Phase 4 builds FlexGateway's primary differentiator: a unified LLM proxy that accepts the OpenAI chat completions format and routes requests to OpenAI, Anthropic, or Google Gemini while handling SSE streaming, token accounting, and budget enforcement. The architecture decision that drives all implementation choices is that the AI proxy is NOT a Block in the middleware chain — it is a dedicated HTTP handler registered on /v1/chat/completions in BuildHandler, sitting behind the existing Block chain (auth, rate limit, timeout, circuit breaker) via chi middleware.

The three provider formats are substantially different. OpenAI uses `messages[]` with system role; Anthropic requires separate `system` string and `messages[]` with user/assistant alternation, mandatory `max_tokens`, and its own streaming event vocabulary (`content_block_delta`, `message_delta`); Gemini uses `contents[]` with user/model roles and `systemInstruction` object, with a separate streaming endpoint (`streamGenerateContent?alt=sse`). Each adapter must translate bidirectionally between the OpenAI canonical format and the provider native format. SSE forwarding must be done by reading the upstream response body line-by-line with `bufio.Scanner`, forwarding each `data:` line directly, and flushing with `http.Flusher` — the Lura proxy pipeline must be bypassed entirely for streaming responses.

Token budget enforcement uses a pessimistic reservation pattern: estimate tokens before the request, reserve them atomically against the Postgres budget table, send the request, then reconcile with actual counts and refund any over-reservation. The hot path uses `atomic.Int64` with periodic Postgres sync to avoid per-request database writes on the budget check.

**Primary recommendation:** Use `internal/ai/` for provider adapters, token counting, routing, and budget logic; use `internal/block/aiproxy/` for the HTTP handler that wires everything together and registers on the chi router. Keep provider adapters behind a `Provider` interface so they can be tested independently.

---

## Standard Stack

### Core
| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| `net/http` + `bufio` | stdlib | SSE proxy streaming, upstream calls | http.Flusher + bufio.Scanner is the standard Go SSE proxy pattern |
| `github.com/tiktoken-go/tokenizer` | v0.7.0 | Token counting for OpenAI models (cl100k_base, o200k_base) | Pure Go, no CGO, embeds vocab as Go maps, supports GPT-4o/GPT-5 |
| `github.com/jackc/pgx/v5` | v5.8.0 (existing) | Budget table, usage log, pricing table | Already in go.mod; pgx.Batch for bulk usage inserts |
| `github.com/sony/gobreaker/v2` | v2.4.0 (existing) | Per-provider circuit breaker | Already used in Phase 3; create one CB per model in fallback chain |
| `golang.org/x/sync/errgroup` | existing | Goroutine lifecycle for streaming goroutines | Required by concurrency.md |

### Supporting
| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| `encoding/json` | stdlib | Provider request/response marshaling | All provider adapters |
| `sync/atomic` | stdlib | Budget reservation hot path, routing counters | atomic.Int64 for counter; avoid sync.Mutex on hot path |
| `regexp` | stdlib | PII redaction in prompt/response logger | Per security.md: configurable regex patterns |
| `io` | stdlib | LimitReader on provider response bodies | Per security.md: wrap all body reads |

### Alternatives Considered
| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| tiktoken-go/tokenizer | pkoukk/tiktoken-go | Both pure Go; tiktoken-go/tokenizer is more actively maintained (v0.7.0 Aug 2025) |
| tiktoken-go/tokenizer | Character-count estimation for all | tiktoken is more accurate for OpenAI; estimation is fine for Anthropic/Gemini since actual counts come back in response |
| Direct http.Client upstream calls | Anthropic SDK (anthropic-sdk-go) | SDK adds 10KB+ dependency; direct http.Client is simpler, more controllable, already aligned with existing gateway patterns |

**Installation:**
```bash
go get github.com/tiktoken-go/tokenizer@v0.7.0
```

No other new dependencies needed — all others are already in go.mod.

---

## Architecture Patterns

### Recommended Project Structure
```
internal/ai/
├── provider/
│   ├── provider.go          # Provider interface + model types
│   ├── openai/adapter.go    # OpenAI adapter (passthrough + SSE)
│   ├── anthropic/adapter.go # Anthropic adapter (format translation)
│   └── gemini/adapter.go    # Gemini adapter (format translation)
├── router/
│   ├── router.go            # Router interface
│   └── strategies.go        # round-robin, cost, latency, capability, weighted
├── token/
│   ├── counter.go           # Estimate() + Reconcile() per provider
│   └── tiktoken.go          # OpenAI tiktoken wrapper
├── budget/
│   ├── budget.go            # BudgetStore interface + Postgres impl
│   └── reservation.go       # Reserve/Refund pessimistic pattern
└── log/
    └── ailog.go             # UsageLogger: metadata and full modes

internal/block/aiproxy/
├── handler.go               # HTTP handler: parse -> route -> budget -> adapt -> call -> stream -> reconcile
├── config.go                # AIProxyConfig (providers, models, routing, budget)
└── handler_test.go          # Table-driven + integration tests
```

### Pattern 1: Provider Interface
**What:** Each provider implements a two-method interface for request translation and response translation. The interface is defined in the consumer package (`internal/ai/provider`), not in the adapter packages.
**When to use:** Every call to an LLM provider goes through an adapter.

```go
// Source: CONTEXT.md locked decision + Go interface-in-consumer rule
type Provider interface {
    // Translate converts an OpenAI-format ChatRequest into the provider's native request format.
    Translate(req *ChatRequest) (providerReq any, err error)
    // TranslateResponse converts the provider's native response into OpenAI format.
    TranslateResponse(providerResp []byte, model string) (*ChatResponse, error)
    // Call executes the translated request against the provider API.
    // For streaming requests, Call returns immediately after starting the stream;
    // the caller is responsible for reading StreamReader.
    Call(ctx context.Context, providerReq any, streaming bool) (*ProviderResult, error)
}

type ProviderResult struct {
    Body       io.ReadCloser // streaming: raw SSE body; non-streaming: JSON body
    StatusCode int
    Streaming  bool
}
```

### Pattern 2: SSE Streaming Proxy
**What:** Read the upstream SSE stream line-by-line, forward each `data:` line to the client, accumulate tokens from the final `usage` event. Never buffer the full body.
**When to use:** Any request where `stream: true` is set.

```go
// Source: Official Go stdlib; http.Flusher pattern from oneuptime.com 2026-01-25
func streamSSE(w http.ResponseWriter, upstream io.Reader, tokenAccum *TokenAccumulator) error {
    flusher, ok := w.(http.Flusher)
    if !ok {
        return errors.New("streaming not supported: ResponseWriter does not implement http.Flusher")
    }

    w.Header().Set("Content-Type", "text/event-stream")
    w.Header().Set("Cache-Control", "no-cache")
    w.Header().Set("Connection", "keep-alive")
    w.Header().Set("X-Accel-Buffering", "no") // prevents nginx buffering

    scanner := bufio.NewScanner(upstream)
    for scanner.Scan() {
        line := scanner.Text()
        if line == "" {
            fmt.Fprint(w, "\n")
            flusher.Flush()
            continue
        }
        // Intercept usage events before forwarding
        if strings.HasPrefix(line, "data: ") {
            tokenAccum.MaybeExtract(line[6:])
        }
        fmt.Fprintf(w, "%s\n", line)
        flusher.Flush()
    }
    return scanner.Err()
}
```

### Pattern 3: Pessimistic Budget Reservation
**What:** Deduct estimated tokens before the request. Refund the over-estimate after reconciliation with actual counts.
**When to use:** Every request with a budget-enforced consumer/team.

```go
// Source: security.md token budgets rule + CONTEXT.md REQ-4.7
type BudgetStore interface {
    // Reserve deducts estimated tokens. Returns ErrBudgetExceeded if limit reached.
    Reserve(ctx context.Context, key BudgetKey, estimated int64, estimatedCostUSD float64) error
    // Refund returns unused reservation after actual counts are known.
    Refund(ctx context.Context, key BudgetKey, estimated, actual int64, actualCostUSD float64) error
    // CheckCeiling returns ErrBudgetExceeded if estimated cost exceeds per-request ceiling.
    CheckCeiling(ctx context.Context, key BudgetKey, estimatedCostUSD float64) error
}
```

### Pattern 4: AI Proxy Handler Registration
**What:** The AI proxy handler bypasses the Lura proxy pipeline. It is registered as a chi route in BuildHandler, but the Block chain (auth, rate limit, etc.) still applies via chi middleware.
**When to use:** /v1/chat/completions and any future AI endpoints.

```go
// Source: CONTEXT.md architecture decision + server.go existing pattern
// In BuildHandler, after registering normal routes:
r.Post("/v1/chat/completions", aiProxyHandler.ServeHTTP)
// The existing chi middleware (auth block, rate limit, etc.) wraps the entire router
// so security enforcement applies before reaching the AI handler.
```

### Anti-Patterns to Avoid
- **Forwarding raw provider error bodies:** Always sanitize. Extract error type from provider response, return a ProblemError with sanitized message. Provider name is included, raw body is never forwarded (security.md).
- **Reading full streaming body before forwarding:** Never buffer the complete LLM response in memory. Use bufio.Scanner line-by-line forwarding.
- **Using math/rand for jitter in retry/backoff within fallback chain:** Use crypto/rand (security.md, already established in retry block).
- **Provider API keys in logs or error messages:** Strip from all log fields. Use redacted placeholders.
- **Blocking the fallback chain on open circuit:** Check circuit breaker state before attempting next model in fallback. Skip providers with open circuits immediately.
- **Single http.Client for all providers:** Create per-provider http.Client instances with appropriate timeouts (120s for LLM per concurrency.md).

---

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Token counting for OpenAI | Custom char estimator | tiktoken-go/tokenizer | GPT models use BPE tokenization; char estimate can be 30% off; tiktoken-go is pure Go, no CGO |
| Circuit breaker per provider | Custom 3-state machine | gobreaker (already in go.mod) | sony/gobreaker/v2 already battle-tested in Phase 3; create one CB per model |
| SSE line parsing | Custom SSE parser | bufio.Scanner with "\n" split | The SSE spec is newline-delimited; Scanner handles partial reads, backpressure, and error detection correctly |
| JWT claim extraction for consumer | Re-parse JWT | auth.GetConsumer(ctx) | Already set by auth block upstream in the chain; just call the existing context accessor |

**Key insight:** The existing Phase 3 infrastructure (gobreaker, auth context, pgx pool) is reused extensively. The AI layer builds on top of the established patterns rather than introducing new concurrency primitives.

---

## Common Pitfalls

### Pitfall 1: WriteTimeout Conflict with SSE Streaming
**What goes wrong:** Go's default http.Server.WriteTimeout kills SSE connections before the LLM finishes. A 30s WriteTimeout terminates a 2-minute Opus response mid-stream.
**Why it happens:** WriteTimeout counts from the start of the response write, not from the last byte written.
**How to avoid:** For SSE routes, either set WriteTimeout to 0 (disabled) on the server, or use a custom ResponseController with per-request deadlines. The existing server.go sets WriteTimeout: 30s globally — the AI proxy must override this per request using `http.NewResponseController(w).SetWriteDeadline(time.Time{})` or by registering a sub-router with a longer timeout.
**Warning signs:** Client receives incomplete SSE stream; stream cuts off at exactly 30s.

### Pitfall 2: Anthropic's Mandatory max_tokens Field
**What goes wrong:** Anthropic's Messages API requires `max_tokens` to be explicitly set. OpenAI clients often omit it. The Anthropic adapter must supply a default (e.g., 4096) when not provided.
**Why it happens:** Anthropic API returns HTTP 400 if max_tokens is absent, while OpenAI auto-determines it.
**How to avoid:** In the Anthropic adapter, always set max_tokens — use the value from the OpenAI request if present, or a sensible default if absent.
**Warning signs:** 400 errors specifically from Anthropic requests, even with valid content.

### Pitfall 3: Anthropic SSE Event Format vs OpenAI SSE Format
**What goes wrong:** The streaming proxy forwards Anthropic's native event format (`content_block_delta`, `message_delta`, `message_stop`) directly to clients expecting OpenAI's format (`chat.completion.chunk` with `choices[].delta.content`). OpenAI SDK clients break.
**Why it happens:** The SSE proxy must translate event-by-event, not just pass through bytes.
**How to avoid:** For streaming Anthropic responses, translate each `content_block_delta` event into an OpenAI-format `chat.completion.chunk` before writing to the client. The `message_delta` event contains the final usage counts — extract them for token reconciliation.
**Warning signs:** Client-side OpenAI SDK throws JSON parse errors on streaming responses from Anthropic-backed routes.

### Pitfall 4: Gemini Uses a Different Streaming Endpoint
**What goes wrong:** Sending `stream: true` to Gemini's `generateContent` endpoint has no effect. Streaming requires calling `streamGenerateContent?alt=sse`.
**Why it happens:** Gemini's streaming is not controlled by a request parameter but by endpoint selection.
**How to avoid:** The Gemini adapter must inspect the `streaming` flag and construct the correct URL (`/v1beta/models/{model}:streamGenerateContent?alt=sse` vs `/v1beta/models/{model}:generateContent`).
**Warning signs:** Gemini streaming requests return a single complete response instead of streaming chunks.

### Pitfall 5: Budget Reservation Race on Stream Interruption
**What goes wrong:** If the client disconnects mid-stream, the goroutine reading the upstream response may be abandoned, leaving a full pessimistic reservation that never gets refunded.
**Why it happens:** context cancellation from client disconnect kills the request context; the budget refund code path may not execute.
**How to avoid:** Use `defer budget.Refund(...)` with a detached context (not the request context) so the refund always executes even after client disconnect. The refund should use a short-lived background context with a 5s timeout.
**Warning signs:** Budget counters grow monotonically even when requests are cancelled; consumers hit budget limits prematurely.

### Pitfall 6: Gemini Role Names Differ
**What goes wrong:** Gemini uses `user` and `model` as role names; OpenAI uses `user`, `assistant`, `system`; Anthropic uses `user` and `assistant` with `system` as a top-level field.
**How to avoid:** Each adapter maps roles explicitly: `assistant` → `model` (Gemini); separate `system` message into top-level `system` field (Anthropic); `model` → `assistant` on response translation.

---

## API Format Reference

### OpenAI Chat Completions Request (canonical format)
```json
{
  "model": "gpt-4o",
  "messages": [
    {"role": "system", "content": "You are helpful."},
    {"role": "user", "content": "Hello"}
  ],
  "temperature": 0.7,
  "max_tokens": 2048,
  "stream": false,
  "tools": [...],
  "tool_choice": "auto",
  "top_p": 1.0,
  "frequency_penalty": 0,
  "presence_penalty": 0,
  "stop": null,
  "user": "user-123"
}
```

### OpenAI Chat Completions Response (non-streaming)
```json
{
  "id": "chatcmpl-abc123",
  "object": "chat.completion",
  "created": 1677858242,
  "model": "gpt-4o",
  "choices": [{
    "index": 0,
    "message": {"role": "assistant", "content": "Hello!"},
    "finish_reason": "stop"
  }],
  "usage": {
    "prompt_tokens": 13,
    "completion_tokens": 7,
    "total_tokens": 20
  }
}
```

### OpenAI SSE Streaming Chunk
```
data: {"id":"chatcmpl-123","object":"chat.completion.chunk","created":1694268190,"model":"gpt-4o","choices":[{"index":0,"delta":{"content":"Hello"},"finish_reason":null}]}

data: {"id":"chatcmpl-123","object":"chat.completion.chunk","created":1694268190,"model":"gpt-4o","choices":[{"index":0,"delta":{},"finish_reason":"stop"}],"usage":{"prompt_tokens":13,"completion_tokens":7,"total_tokens":20}}

data: [DONE]
```
Note: usage appears in the final chunk before `[DONE]` when `stream_options: {include_usage: true}` is set.

### Anthropic Messages Request
```json
{
  "model": "claude-opus-4-6",
  "max_tokens": 2048,
  "system": "You are helpful.",
  "messages": [
    {"role": "user", "content": "Hello"}
  ],
  "temperature": 0.7,
  "top_p": 0.9,
  "stop_sequences": [],
  "stream": false,
  "tools": [...],
  "tool_choice": {"type": "auto"}
}
```
Key differences from OpenAI: `system` is top-level string (not a message); `max_tokens` is REQUIRED; `tool_choice` is an object with `type` field.

### Anthropic Streaming Event Sequence
```
event: message_start
data: {"type":"message_start","message":{"id":"msg_01","type":"message","role":"assistant","content":[],"model":"claude-opus-4-6","stop_reason":null,"stop_sequence":null,"usage":{"input_tokens":13,"output_tokens":0}}}

event: content_block_start
data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}

event: content_block_delta
data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hello"}}

event: content_block_stop
data: {"type":"content_block_stop","index":0}

event: message_delta
data: {"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":7}}

event: message_stop
data: {"type":"message_stop"}
```
Token extraction: `message_start.message.usage.input_tokens` (prompt) + `message_delta.usage.output_tokens` (completion, cumulative).

### Gemini generateContent Request
```json
{
  "contents": [
    {"role": "user", "parts": [{"text": "Hello"}]}
  ],
  "systemInstruction": {
    "parts": [{"text": "You are helpful."}]
  },
  "generationConfig": {
    "temperature": 0.7,
    "maxOutputTokens": 2048,
    "topP": 1.0,
    "stopSequences": []
  },
  "tools": [{"functionDeclarations": [...]}]
}
```
Key differences: `contents` not `messages`; role is `model` not `assistant`; `system` becomes `systemInstruction` object; streaming uses `streamGenerateContent?alt=sse` endpoint.

### Gemini Response
```json
{
  "candidates": [{
    "content": {"role": "model", "parts": [{"text": "Hello!"}]},
    "finishReason": "STOP"
  }],
  "usageMetadata": {
    "promptTokenCount": 13,
    "candidatesTokenCount": 7,
    "totalTokenCount": 20
  }
}
```
Token extraction: `usageMetadata.promptTokenCount` (prompt) + `usageMetadata.candidatesTokenCount` (completion).

---

## Provider Adapter Translation Matrix

| Field | OpenAI (canonical) | Anthropic | Gemini |
|-------|-------------------|-----------|--------|
| System prompt | `messages[{role:"system"}]` | Top-level `system` string | `systemInstruction.parts[0].text` |
| User/assistant roles | `user` / `assistant` | `user` / `assistant` | `user` / `model` |
| Messages array | `messages[]` | `messages[]` | `contents[]` |
| Message content | `content` string | `content` string or `[{type:"text"}]` | `parts[{text:"..."}]` |
| Max tokens | `max_tokens` (optional) | `max_tokens` (REQUIRED) | `generationConfig.maxOutputTokens` |
| Temperature | `temperature` | `temperature` | `generationConfig.temperature` |
| Top-p | `top_p` | `top_p` | `generationConfig.topP` |
| Streaming | `stream: true` | `stream: true` | Separate endpoint + `?alt=sse` |
| Prompt tokens (response) | `usage.prompt_tokens` | `usage.input_tokens` | `usageMetadata.promptTokenCount` |
| Completion tokens | `usage.completion_tokens` | `usage.output_tokens` | `usageMetadata.candidatesTokenCount` |
| Tools | `tools[{type,function}]` | `tools[{name,description,input_schema}]` | `tools[{functionDeclarations}]` |
| Tool choice | `tool_choice` string/obj | `tool_choice.type` obj | `toolConfig.functionCallingConfig.mode` |

---

## Code Examples

### Token Estimation (Pre-Request)
```go
// Source: github.com/tiktoken-go/tokenizer README (verified HIGH confidence)
// For OpenAI models: use tiktoken
import "github.com/tiktoken-go/tokenizer"

func estimateTokensOpenAI(messages []ChatMessage) (int64, error) {
    enc, err := tokenizer.Get(tokenizer.Cl100kBase) // gpt-4, gpt-3.5-turbo
    if err != nil {
        return 0, fmt.Errorf("getting tokenizer: %w", err)
    }
    var total int64
    for _, m := range messages {
        ids, _, err := enc.Encode(m.Content)
        if err != nil {
            return 0, err
        }
        total += int64(len(ids)) + 4 // 4 tokens per message for role/sep overhead
    }
    return total + 2, nil // 2 tokens for reply priming
}

// For Anthropic/Gemini: character-count estimation
// Anthropic: ~4 chars/token (English text); Gemini: similar
func estimateTokensCharCount(text string, charsPerToken float64) int64 {
    return int64(math.Ceil(float64(len(text)) / charsPerToken))
}
```

### SSE Proxy Stream Handler
```go
// Source: Pattern derived from Go stdlib + http.Flusher docs
func (h *AIProxyHandler) proxyStreamingResponse(
    ctx context.Context,
    w http.ResponseWriter,
    upstream *http.Response,
    provider string,
    tokenAccum *TokenAccumulator,
) error {
    flusher, ok := w.(http.Flusher)
    if !ok {
        return errors.New("streaming unsupported")
    }

    // Disable write deadline for streaming (overrides server-level WriteTimeout)
    rc := http.NewResponseController(w)
    if err := rc.SetWriteDeadline(time.Time{}); err != nil {
        h.logger.Warn("could not clear write deadline", "err", err)
    }

    w.Header().Set("Content-Type", "text/event-stream")
    w.Header().Set("Cache-Control", "no-cache")
    w.Header().Set("Connection", "keep-alive")
    w.Header().Set("X-Accel-Buffering", "no")
    w.WriteHeader(http.StatusOK)

    scanner := bufio.NewScanner(upstream.Body)
    for scanner.Scan() {
        select {
        case <-ctx.Done():
            return ctx.Err()
        default:
        }
        line := scanner.Text()
        // Intercept data lines for token extraction before forwarding
        if strings.HasPrefix(line, "data: ") && line != "data: [DONE]" {
            tokenAccum.TryExtract(provider, line[6:])
        }
        if provider != "openai" {
            // Non-OpenAI: translate event to OpenAI SSE format
            translated, ok := h.translateStreamEvent(provider, line)
            if !ok {
                continue // skip non-translatable events (ping, etc.)
            }
            line = translated
        }
        fmt.Fprintf(w, "%s\n", line)
        flusher.Flush()
    }
    if err := scanner.Err(); err != nil {
        return fmt.Errorf("reading upstream stream: %w", err)
    }
    fmt.Fprint(w, "data: [DONE]\n\n")
    flusher.Flush()
    return nil
}
```

### Budget Reservation with Defer Refund
```go
// Source: CONTEXT.md REQ-4.7 + security.md token budgets rule
func (h *AIProxyHandler) checkAndReserveBudget(
    ctx context.Context,
    consumer *domain.Consumer,
    estimated int64,
    estimatedCostUSD float64,
) (func(actual int64, actualCost float64), error) {
    key := BudgetKeyFor(consumer)

    // Check per-request cost ceiling first (denial-of-wallet prevention)
    if err := h.budget.CheckCeiling(ctx, key, estimatedCostUSD); err != nil {
        return nil, domain.NewProblemError(http.StatusPaymentRequired, "cost_ceiling_exceeded",
            "request exceeds per-request cost ceiling")
    }

    // Pessimistic reservation
    if err := h.budget.Reserve(ctx, key, estimated, estimatedCostUSD); err != nil {
        return nil, domain.NewProblemError(http.StatusTooManyRequests, "budget_exceeded",
            "token budget exhausted")
    }

    // Return deferred refund function that uses detached context
    refund := func(actual int64, actualCost float64) {
        refundCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
        defer cancel()
        if err := h.budget.Refund(refundCtx, key, estimated, actual, actualCost); err != nil {
            h.logger.Error("budget refund failed", "consumer", consumer.ID, "err", err)
        }
    }
    return refund, nil
}
```

### AI Usage Log Insert
```go
// Source: CONTEXT.md database schema
const insertUsageLog = `
    INSERT INTO ai_usage_log
        (consumer_id, route_id, provider, model, prompt_tokens, completion_tokens,
         total_tokens, cost_usd, latency_ms, is_streaming)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
`
// Always parameterized; never fmt.Sprintf (security.md rule 7)
```

---

## Database Schema (Migrations 005-007)

```sql
-- 005_create_ai_models.up.sql
CREATE TABLE ai_models (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider TEXT NOT NULL,
    model_name TEXT NOT NULL,
    display_name TEXT,
    input_price_per_token NUMERIC(20,10) NOT NULL DEFAULT 0,
    output_price_per_token NUMERIC(20,10) NOT NULL DEFAULT 0,
    capabilities TEXT[] DEFAULT '{}',
    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(provider, model_name)
);

-- 006_create_ai_usage_log.up.sql
CREATE TABLE ai_usage_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    consumer_id UUID REFERENCES consumers(id) ON DELETE SET NULL,
    route_id UUID,
    provider TEXT NOT NULL,
    model TEXT NOT NULL,
    prompt_tokens INTEGER,
    completion_tokens INTEGER,
    total_tokens INTEGER,
    cost_usd NUMERIC(10,6),
    latency_ms INTEGER,
    is_streaming BOOLEAN DEFAULT false,
    is_cache_hit BOOLEAN DEFAULT false,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX idx_ai_usage_log_consumer ON ai_usage_log (consumer_id, created_at DESC);
CREATE INDEX idx_ai_usage_log_model ON ai_usage_log (provider, model, created_at DESC);

-- 007_create_token_budgets.up.sql
CREATE TABLE token_budgets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    consumer_id UUID REFERENCES consumers(id) ON DELETE CASCADE,
    team TEXT,
    period TEXT NOT NULL CHECK (period IN ('hour', 'day', 'month')),
    max_tokens BIGINT,
    max_cost_usd NUMERIC(10,2),
    current_tokens BIGINT DEFAULT 0,
    current_cost_usd NUMERIC(10,6) DEFAULT 0,
    period_start TIMESTAMPTZ DEFAULT NOW(),
    enforcement TEXT DEFAULT 'hard' CHECK (enforcement IN ('hard', 'soft')),
    per_request_ceiling_usd NUMERIC(10,4),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    CHECK (consumer_id IS NOT NULL OR team IS NOT NULL)
);
CREATE UNIQUE INDEX idx_token_budgets_consumer_period
    ON token_budgets (consumer_id, period) WHERE consumer_id IS NOT NULL;
CREATE UNIQUE INDEX idx_token_budgets_team_period
    ON token_budgets (team, period) WHERE team IS NOT NULL;
```

---

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Per-provider SDK dependencies (openai-go, anthropic-sdk-go) | Direct http.Client + adapter pattern | Established pattern for gateways | No SDK bloat; full control over request/response lifecycle |
| Global WriteTimeout blocking SSE | http.NewResponseController per-request deadline | Go 1.20+ | Disable timeout per-stream without global server config change |
| tiktoken Python bindings via CGO | tiktoken-go/tokenizer v0.7.0 (pure Go, embedded vocab) | Aug 2025 (v0.7.0 with GPT-5) | CGO_ENABLED=0 maintained; no runtime downloads |
| Hard-coded provider routing | Router interface with pluggable strategies | Gateway-native design | New routing strategy = new struct implementing Router interface |

**Deprecated/outdated:**
- `math/rand` for any jitter/selection: replaced by `crypto/rand` (security.md, pre-existing rule)
- Lura's proxy pipeline for SSE: must be bypassed — Lura reads full response body before returning

---

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Go testing + testify v1.11.1 |
| Config file | none — build tags control integration |
| Quick run command | `go test -race -count=1 ./internal/ai/... ./internal/block/aiproxy/...` |
| Full suite command | `go test -race -tags=integration -count=1 ./...` |

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| REQ-4.1 | /v1/chat/completions returns OpenAI-format response | unit | `go test -run TestAIProxyHandler ./internal/block/aiproxy/...` | ❌ Wave 0 |
| REQ-4.2 | Each provider adapter translates request/response correctly | unit | `go test -run TestProvider ./internal/ai/provider/...` | ❌ Wave 0 |
| REQ-4.3 | Routing strategies select correct model | unit | `go test -run TestRouter ./internal/ai/router/...` | ❌ Wave 0 |
| REQ-4.4 | Fallback chain tries next model on 5xx/429/timeout | unit | `go test -run TestFallback ./internal/block/aiproxy/...` | ❌ Wave 0 |
| REQ-4.5 | SSE stream forwarded chunk-by-chunk, TTFT unaffected | unit | `go test -run TestStreamSSE ./internal/block/aiproxy/...` | ❌ Wave 0 |
| REQ-4.6 | Token estimation + post-reconcile correct | unit | `go test -run TestTokenCounter ./internal/ai/token/...` | ❌ Wave 0 |
| REQ-4.7 | Budget enforcement blocks at limit; refunds delta | unit+integration | `go test -race -tags=integration -run TestBudget ./internal/ai/budget/...` | ❌ Wave 0 |
| REQ-4.8 | Usage log row inserted with correct attribution | integration | `go test -race -tags=integration -run TestUsageLog ./internal/block/aiproxy/...` | ❌ Wave 0 |
| REQ-4.9 | Prompt logging: off/metadata/full modes; PII redacted | unit | `go test -run TestAILogger ./internal/ai/log/...` | ❌ Wave 0 |

### Sampling Rate
- **Per task commit:** `go test -race -count=1 -short ./internal/ai/... ./internal/block/aiproxy/...`
- **Per wave merge:** `go test -race -count=1 ./...`
- **Phase gate:** Full suite green before `/gsd:verify-work`

### Wave 0 Gaps
- [ ] `internal/ai/provider/provider.go` — Provider interface definition
- [ ] `internal/ai/provider/openai/adapter_test.go` — OpenAI adapter unit tests
- [ ] `internal/ai/provider/anthropic/adapter_test.go` — Anthropic adapter unit tests
- [ ] `internal/ai/provider/gemini/adapter_test.go` — Gemini adapter unit tests
- [ ] `internal/ai/router/router_test.go` — routing strategy unit tests
- [ ] `internal/ai/token/counter_test.go` — token estimation unit tests
- [ ] `internal/ai/budget/budget_test.go` — budget reservation unit tests
- [ ] `internal/block/aiproxy/handler_test.go` — integration + unit handler tests
- [ ] `internal/config/migrations/005_create_ai_models.up.sql` — ai_models table
- [ ] `internal/config/migrations/006_create_ai_usage_log.up.sql` — usage log table
- [ ] `internal/config/migrations/007_create_token_budgets.up.sql` — token budgets table

---

## Open Questions

1. **WriteTimeout override for SSE routes**
   - What we know: `http.NewResponseController(w).SetWriteDeadline(time.Time{})` disables write deadline per-request in Go 1.20+. The current go.mod uses go 1.25.
   - What's unclear: Whether the existing server.go WriteTimeout: 30s will interfere even after calling SetWriteDeadline. Needs empirical verification with a test.
   - Recommendation: Add a smoke test that streams for >35s and verifies the connection stays alive.

2. **Gemini API key format and auth header**
   - What we know: Gemini uses `?key=API_KEY` query parameter OR `Authorization: Bearer` header (when using Vertex AI).
   - What's unclear: Which auth method Google recommends for their AI Studio API vs Vertex AI endpoint.
   - Recommendation: Support both; default to `?key=` for Google AI Studio, `Bearer` for Vertex. Config flag per provider instance.

3. **Budget table concurrency under high load**
   - What we know: Postgres UPDATE on a single row per consumer/period will serialize under contention.
   - What's unclear: Whether plain `UPDATE ... SET current_tokens = current_tokens + $1 WHERE ...` is sufficient for 10,000 RPS or if we need an in-memory cache with periodic flush.
   - Recommendation: Mirror the rate-limit architecture: atomic.Int64 in-memory counter + periodic Postgres sync (250ms interval, same pattern as distributed rate limiter from Phase 3).

---

## Sources

### Primary (HIGH confidence)
- Official Anthropic streaming docs (platform.claude.com/docs/en/build-with-claude/streaming) — event types, SSE sequence, usage fields
- Google Gemini API reference (ai.google.dev/api/generate-content) — request/response JSON schemas, streaming endpoint
- github.com/tiktoken-go/tokenizer README — v0.7.0, pure Go, CGO-free, GPT-5 support
- Project CLAUDE.md — Block interface, SSE pitfall #5, LLM timeout 120s, CGO_ENABLED=0 requirement
- Project .claude/rules/security.md — SSRF prevention, pessimistic reservation, never forward raw provider errors
- Project .claude/rules/concurrency.md — 120s LLM timeout, http.Client pattern, errgroup requirement
- Existing codebase (circuitbreaker/block.go, ratelimit/block.go) — gobreaker integration pattern, sharded atomic pattern

### Secondary (MEDIUM confidence)
- WebSearch: OpenAI chat completions SSE format — confirmed `data:` prefix, `[DONE]` terminator, usage in final chunk
- WebSearch: Anthropic messages API differences — system field, mandatory max_tokens, role naming confirmed
- WebSearch: tiktoken-go alternatives — tiktoken-go/tokenizer v0.7.0 confirmed as most maintained pure-Go option

### Tertiary (LOW confidence)
- Gemini auth header approach (AI Studio `?key=` vs Vertex `Bearer`) — needs official docs verification per implementation

---

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — tiktoken-go/tokenizer verified at v0.7.0 (Aug 2025); all other deps already in go.mod
- Architecture: HIGH — derived from locked CONTEXT.md decisions + verified against existing codebase patterns
- Provider format translation: HIGH — Anthropic docs directly fetched; Gemini API reference directly fetched; OpenAI format is canonical
- SSE streaming: HIGH — stdlib http.Flusher + bufio.Scanner pattern verified from official Go docs and current sources
- Budget enforcement: MEDIUM — pattern derived from security.md + Phase 3 rate limiter analogy; Postgres concurrency under load is Open Question #3

**Research date:** 2026-03-21
**Valid until:** 2026-04-21 (30 days — provider APIs are stable; tiktoken-go unlikely to break)
