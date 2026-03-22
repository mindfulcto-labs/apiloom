# Phase 4: AI Gateway - Context

**Gathered:** 2026-03-21
**Status:** Ready for planning
**Source:** PRD Express Path (PRD.md) + KrakenD AI Gateway reference

<domain>
## Phase Boundary

Phase 4 delivers AI-native capabilities: a unified LLM proxy with OpenAI-compatible API, multi-provider support (OpenAI, Anthropic, Google), model routing strategies, fallback chains, SSE streaming, token counting, per-key/per-team token budgets, and cost tracking. This is the primary differentiator — what makes FlexGateway more than "just another gateway."

**What ships:** /v1/chat/completions endpoint, 3 provider adapters, 5 routing strategies, fallback chains with circuit breaker, SSE streaming proxy, token counting (pre-estimate + post-reconcile), token budget enforcement, cost tracking per consumer/model/route, prompt/response logging.

**What does NOT ship:** Semantic cache (P2, needs pgvector), MCP protocol support (Phase 2+), agent governance (Phase 3+), Graph RAG (Phase 3+). TimescaleDB for cost aggregation deferred — use plain Postgres aggregates for MVP.

**KrakenD reference:** KrakenD uses `ai/llm` namespace in ExtraConfig with per-provider config blocks. They use conditional routing (header-based, JWT claim-based, path-based) for model selection. Their approach uses Go templates for request/response translation. FlexGateway should do better: native Go adapters with proper interface contracts, not string templates.
</domain>

<decisions>
## Implementation Decisions

### LLM Proxy (REQ-4.1) [P0]
- Exposes /v1/chat/completions endpoint compatible with OpenAI SDK
- Accepts standard OpenAI request format (model, messages, temperature, max_tokens, etc.)
- Returns standard OpenAI response format (choices, usage)
- Supports function/tool calling pass-through
- Error responses: provider name + sanitized error (never raw provider body per security.md)
- NOT a Block in the block chain — this is a separate HTTP handler registered on specific routes

### Multi-Provider (REQ-4.2) [P0]
- Provider interface: Translate(request) -> providerRequest, TranslateResponse(providerResponse) -> response
- OpenAI adapter (native, no translation needed)
- Anthropic adapter (messages API format translation)
- Google Gemini adapter (generateContent API format translation)
- Provider config: API key (encrypted/env var), base URL, model mappings, timeout
- Provider health tracked via metrics (latency, error rate)
- Adding new provider = implement Provider interface

### Model Routing (REQ-4.3) [P0]
- Router interface: Route(request, []Model) -> Model
- Strategies: round-robin, cost-optimized, latency-optimized, capability-based, weighted
- Routing strategy configurable per route
- Model metadata: provider, cost per input/output token, capabilities (tags), weight

### Fallback Chains (REQ-4.4) [P0]
- Ordered list of models per route
- Failover on: timeout, 5xx, 429
- Integrates with circuit breaker from Phase 3
- X-FlexGateway-Model-Used response header
- Configurable: fail-fast vs fail-over

### SSE Streaming (REQ-4.5) [P0]
- Bypass Lura's response body reading (per CLAUDE.md pitfall #5)
- Use http.Flusher for chunked streaming
- Stream data: events line-by-line
- Token counting accumulates from streamed chunks
- No added latency to time-to-first-token
- Same endpoint handles streaming and non-streaming (based on stream: true/false)

### Token Counting (REQ-4.6) [P0]
- Pre-request: character-count estimation with provider-specific multipliers
- Post-response: reconcile with actual counts from provider response
- Streamed responses: accumulate from usage chunk (final SSE event)
- Record: prompt_tokens, completion_tokens, total_tokens
- X-FlexGateway-Tokens-Used response header

### Token Budgets (REQ-4.7) [P0]
- Pessimistic reservation (per security.md): deduct estimated pre-request, refund delta post-response
- Budget per key or team, per period (hour/day/month)
- Budget in tokens AND cost (USD)
- Hard enforcement: 429 with budget info
- Soft enforcement option: allow but emit warning metric
- Budget resets at period boundaries
- Per-request cost ceiling (denial-of-wallet prevention per security review)

### Cost Tracking (REQ-4.8) [P0]
- Cost = (input_tokens * input_price) + (output_tokens * output_price)
- Model pricing table in Postgres (admin-configurable)
- Attribution: consumer, team (from consumer metadata), model, route
- Plain Postgres aggregate queries for MVP (TimescaleDB deferred to Phase 2)
- Stored in ai_usage_log table

### Prompt/Response Logging (REQ-4.9) [P1]
- Per-route config: off (default), metadata-only, full
- Metadata: timestamp, token counts, model, latency, consumer_id
- Full: includes prompt and response content
- PII redaction: configurable regex patterns before storage
- Stored in Postgres with configurable retention
- Never log provider API keys (security.md)

### Claude's Discretion
- OpenAI request/response struct definitions
- Provider adapter implementation details
- How AI proxy handler integrates with gateway server (separate mux path vs block)
- Pricing table schema
- Budget storage and check implementation
- SSE streaming buffer management
</decisions>

<specifics>
## Specific Ideas

### AI Proxy Architecture
```
Client -> /v1/chat/completions -> AI Proxy Handler
  1. Parse OpenAI-format request
  2. Resolve model via Router (strategy-based)
  3. Estimate tokens (pre-request)
  4. Check budget (pessimistic reservation)
  5. Translate request to provider format (Adapter)
  6. Call provider (with fallback chain + circuit breaker)
  7. If streaming: proxy SSE events, accumulate tokens
  8. If non-streaming: translate response back to OpenAI format
  9. Reconcile actual tokens, update budget
  10. Log usage (metadata or full)
  11. Return response with FlexGateway headers
```

### Database Tables
```sql
-- 005: AI models and pricing
CREATE TABLE ai_models (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider TEXT NOT NULL,
    model_name TEXT NOT NULL,
    display_name TEXT,
    input_price_per_token NUMERIC(20,10),
    output_price_per_token NUMERIC(20,10),
    capabilities TEXT[] DEFAULT '{}',
    is_active BOOLEAN DEFAULT true,
    UNIQUE(provider, model_name)
);

-- 006: AI usage log
CREATE TABLE ai_usage_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    consumer_id UUID REFERENCES consumers(id),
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

-- 007: Token budgets
CREATE TABLE token_budgets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    consumer_id UUID REFERENCES consumers(id),
    team TEXT,
    period TEXT NOT NULL, -- 'hour', 'day', 'month'
    max_tokens BIGINT,
    max_cost_usd NUMERIC(10,2),
    current_tokens BIGINT DEFAULT 0,
    current_cost_usd NUMERIC(10,6) DEFAULT 0,
    period_start TIMESTAMPTZ DEFAULT NOW(),
    enforcement TEXT DEFAULT 'hard', -- 'hard' or 'soft'
    created_at TIMESTAMPTZ DEFAULT NOW()
);
```
</specifics>

<deferred>
## Deferred Ideas
- Semantic cache with pgvector (FR-4.10, P2)
- MCP protocol support (Phase 2+ roadmap)
- Agent behavioral governance (Phase 3+ roadmap)
- TimescaleDB continuous aggregates for cost (Phase 2)
- Graph RAG for AI-powered management (Phase 3)
- Dashboard cost visualization (Phase 6)
</deferred>

---

*Phase: 04-ai-gateway*
*Context gathered: 2026-03-21 via PRD Express Path + KrakenD reference*
