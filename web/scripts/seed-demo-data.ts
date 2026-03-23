/**
 * seed-demo-data.ts — Populates the control plane with realistic demo data.
 *
 * Directly calls the control plane REST API (not the Next.js proxy).
 * Idempotent: 409 Conflict responses are treated as "already exists" and skipped.
 *
 * Usage:
 *   npx tsx scripts/seed-demo-data.ts
 *   CONTROL_PLANE_URL=http://host:18081 npx tsx scripts/seed-demo-data.ts
 */

const BASE_URL =
  process.env.CONTROL_PLANE_URL ?? "http://localhost:18081/api/v1"

const ORG_ID = process.env.ORG_ID ?? "00000000-0000-0000-0000-000000000001"

const HEADERS: Record<string, string> = {
  "Content-Type": "application/json",
  "X-Organization-ID": ORG_ID,
}

// ---------------------------------------------------------------------------
// Deterministic IDs (hardcoded so re-runs produce no duplicates)
// ---------------------------------------------------------------------------

const BACKEND_IDS = {
  userService:    "00000000-0000-0000-0002-000000000001",
  productService: "00000000-0000-0000-0002-000000000002",
  aiService:      "00000000-0000-0000-0002-000000000003",
  analyticsService: "00000000-0000-0000-0002-000000000004",
}

const ROUTE_IDS = {
  usersGet:       "00000000-0000-0000-0001-000000000001",
  usersPost:      "00000000-0000-0000-0001-000000000002",
  products:       "00000000-0000-0000-0001-000000000003",
  orders:         "00000000-0000-0000-0001-000000000004",
  payments:       "00000000-0000-0000-0001-000000000005",
  graphql:        "00000000-0000-0000-0001-000000000006",
  wsRealtime:     "00000000-0000-0000-0001-000000000007",
  grpcUser:       "00000000-0000-0000-0001-000000000008",
  sseEvents:      "00000000-0000-0000-0001-000000000009",
  aiCompletions:  "00000000-0000-0000-0001-000000000010",
  aiEmbeddings:   "00000000-0000-0000-0001-000000000011",
  search:         "00000000-0000-0000-0001-000000000012",
  notifications:  "00000000-0000-0000-0001-000000000013",
  webhooks:       "00000000-0000-0000-0001-000000000014",
  auth:           "00000000-0000-0000-0001-000000000015",
  analytics:      "00000000-0000-0000-0001-000000000016",
  // Shadow routes (detected from traffic, undocumented)
  shadowLegacy:   "00000000-0000-0000-0001-000000000017",
  shadowDebug:    "00000000-0000-0000-0001-000000000018",
  shadowInternal: "00000000-0000-0000-0001-000000000019",
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

interface SeedResult {
  created: number
  skipped: number
  failed: number
}

async function post(
  path: string,
  body: Record<string, unknown>
): Promise<{ ok: boolean; status: number; data: unknown }> {
  const url = `${BASE_URL}${path}`
  try {
    const res = await fetch(url, {
      method: "POST",
      headers: HEADERS,
      body: JSON.stringify(body),
    })
    const data = await res.json().catch(() => null)
    return { ok: res.ok, status: res.status, data }
  } catch (err) {
    return { ok: false, status: 0, data: err }
  }
}

async function seedEntities(
  label: string,
  path: string,
  entities: Record<string, unknown>[]
): Promise<SeedResult> {
  const result: SeedResult = { created: 0, skipped: 0, failed: 0 }

  for (const entity of entities) {
    const name =
      (entity.name as string) ??
      (entity.model_name as string) ??
      (entity.event_type as string) ??
      "unknown"
    const res = await post(path, entity)

    if (res.ok) {
      result.created++
      console.log(`  [+] ${label}: ${name}`)
    } else if (res.status === 409) {
      result.skipped++
      console.log(`  [=] ${label}: ${name} (already exists)`)
    } else {
      result.failed++
      console.error(
        `  [!] ${label}: ${name} failed (${res.status})`,
        res.data
      )
    }
  }

  return result
}

// ---------------------------------------------------------------------------
// Seed data definitions
// ---------------------------------------------------------------------------

const BACKENDS = [
  {
    id: BACKEND_IDS.userService,
    name: "user-service",
    config: {
      target_url: "http://user-service:8080",
      weight: 100,
      health_check_path: "/healthz",
    },
    metadata: { tier: "critical", region: "us-east-1" },
  },
  {
    id: BACKEND_IDS.productService,
    name: "product-service",
    config: {
      target_url: "http://product-service:8080",
      weight: 100,
      health_check_path: "/healthz",
    },
    metadata: { tier: "critical", region: "us-east-1" },
  },
  {
    id: BACKEND_IDS.aiService,
    name: "openai-backend",
    config: {
      target_url: "https://api.openai.com/v1",
      weight: 100,
      health_check_path: "/models",
    },
    metadata: { tier: "external", region: "global" },
  },
  {
    id: BACKEND_IDS.analyticsService,
    name: "analytics-service",
    config: {
      target_url: "http://analytics-service:9000",
      weight: 100,
      health_check_path: "/healthz",
    },
    metadata: { tier: "standard", region: "us-west-2" },
  },
]

const ROUTES = [
  // REST routes
  {
    id: ROUTE_IDS.usersGet,
    name: "users-list",
    config: {
      path: "/api/v1/users",
      methods: ["GET"],
      protocol: "rest",
      strip_path: false,
      timeout_ms: 5000,
    },
    metadata: {
      team: "platform",
      description: "List users with pagination",
      blocks: ["auth-jwt", "rate-limit"],
    },
  },
  {
    id: ROUTE_IDS.usersPost,
    name: "users-create",
    config: {
      path: "/api/v1/users",
      methods: ["POST"],
      protocol: "rest",
      strip_path: false,
      timeout_ms: 5000,
    },
    metadata: {
      team: "platform",
      description: "Create a new user account",
      blocks: ["auth-jwt", "rate-limit", "dlp-scan"],
    },
  },
  {
    id: ROUTE_IDS.products,
    name: "product-catalog",
    config: {
      path: "/api/v1/products",
      methods: ["GET", "POST", "PUT"],
      protocol: "rest",
      strip_path: false,
      timeout_ms: 3000,
    },
    metadata: {
      team: "commerce",
      description: "Product catalog CRUD",
      blocks: ["auth-jwt", "rate-limit"],
    },
  },
  {
    id: ROUTE_IDS.orders,
    name: "order-service",
    config: {
      path: "/api/v1/orders",
      methods: ["GET", "POST"],
      protocol: "rest",
      strip_path: false,
      timeout_ms: 10000,
    },
    metadata: {
      team: "commerce",
      description: "Order management API",
      blocks: ["auth-jwt", "rate-limit"],
    },
  },
  {
    id: ROUTE_IDS.payments,
    name: "payment-gateway",
    config: {
      path: "/api/v1/payments",
      methods: ["POST"],
      protocol: "rest",
      strip_path: true,
      timeout_ms: 15000,
    },
    metadata: {
      team: "finance",
      description: "PCI-compliant payment processing",
      blocks: ["auth-jwt", "rate-limit", "dlp-scan", "circuit-breaker"],
    },
  },
  {
    id: ROUTE_IDS.auth,
    name: "auth-service",
    config: {
      path: "/api/v1/auth",
      methods: ["POST"],
      protocol: "rest",
      strip_path: false,
      timeout_ms: 5000,
    },
    metadata: {
      team: "security",
      description: "Token exchange and authentication",
      blocks: ["rate-limit"],
    },
  },
  {
    id: ROUTE_IDS.search,
    name: "search-api",
    config: {
      path: "/api/v1/search",
      methods: ["GET", "POST"],
      protocol: "rest",
      strip_path: false,
      timeout_ms: 8000,
    },
    metadata: {
      team: "platform",
      description: "Full-text and semantic search",
      blocks: ["auth-jwt", "rate-limit"],
    },
  },
  {
    id: ROUTE_IDS.notifications,
    name: "notification-service",
    config: {
      path: "/api/v1/notifications",
      methods: ["GET", "POST"],
      protocol: "rest",
      strip_path: false,
      timeout_ms: 5000,
    },
    metadata: {
      team: "platform",
      description: "Push, email, and SMS dispatch",
      blocks: ["auth-jwt", "rate-limit"],
    },
  },
  {
    id: ROUTE_IDS.webhooks,
    name: "webhook-relay",
    config: {
      path: "/api/v1/webhooks",
      methods: ["POST", "PUT", "DELETE"],
      protocol: "rest",
      strip_path: false,
      timeout_ms: 10000,
    },
    metadata: {
      team: "platform",
      description: "Webhook delivery relay with HMAC signing",
      blocks: ["auth-jwt", "rate-limit"],
    },
  },
  {
    id: ROUTE_IDS.analytics,
    name: "analytics-pipeline",
    config: {
      path: "/api/v1/analytics",
      methods: ["POST"],
      protocol: "rest",
      strip_path: false,
      timeout_ms: 20000,
    },
    metadata: {
      team: "data",
      description: "Analytics event ingestion pipeline",
      blocks: ["auth-jwt", "rate-limit"],
    },
  },
  // GraphQL route
  {
    id: ROUTE_IDS.graphql,
    name: "graphql-gateway",
    config: {
      path: "/graphql",
      methods: ["POST", "GET"],
      protocol: "graphql",
      strip_path: false,
      timeout_ms: 30000,
    },
    metadata: {
      team: "platform",
      description: "Federated GraphQL endpoint with schema stitching",
      blocks: ["auth-jwt", "rate-limit", "dlp-scan"],
    },
  },
  // WebSocket route
  {
    id: ROUTE_IDS.wsRealtime,
    name: "ws-realtime-updates",
    config: {
      path: "/ws/realtime-updates",
      methods: ["GET"],
      protocol: "websocket",
      strip_path: false,
      timeout_ms: 0,
    },
    metadata: {
      team: "platform",
      description: "Real-time event stream over WebSocket",
      blocks: ["auth-jwt"],
    },
  },
  // gRPC route
  {
    id: ROUTE_IDS.grpcUser,
    name: "grpc-user-service",
    config: {
      path: "/grpc/UserService",
      methods: ["POST"],
      protocol: "grpc",
      strip_path: false,
      timeout_ms: 10000,
    },
    metadata: {
      team: "platform",
      description: "gRPC UserService with proto transcoding",
      blocks: ["auth-jwt", "rate-limit"],
    },
  },
  // SSE route
  {
    id: ROUTE_IDS.sseEvents,
    name: "sse-event-stream",
    config: {
      path: "/api/v1/events/stream",
      methods: ["GET"],
      protocol: "sse",
      strip_path: false,
      timeout_ms: 0,
    },
    metadata: {
      team: "data",
      description: "Server-sent events for live dashboard updates",
      blocks: ["auth-jwt"],
    },
  },
  // AI routes
  {
    id: ROUTE_IDS.aiCompletions,
    name: "ai-completions",
    config: {
      path: "/api/v1/ai/completions",
      methods: ["POST"],
      protocol: "rest",
      strip_path: true,
      timeout_ms: 120000,
    },
    metadata: {
      team: "ml",
      description: "LLM completion proxy with budget enforcement",
      blocks: ["auth-jwt", "rate-limit", "ai-proxy", "dlp-scan"],
    },
  },
  {
    id: ROUTE_IDS.aiEmbeddings,
    name: "ai-embeddings",
    config: {
      path: "/api/v1/ai/embeddings",
      methods: ["POST"],
      protocol: "rest",
      strip_path: true,
      timeout_ms: 30000,
    },
    metadata: {
      team: "ml",
      description: "Text embedding generation for semantic search",
      blocks: ["auth-jwt", "rate-limit", "ai-proxy"],
    },
  },
  // Shadow routes (undocumented, detected from traffic)
  {
    id: ROUTE_IDS.shadowLegacy,
    name: "shadow-legacy-v1",
    config: {
      path: "/v1/users",
      methods: ["GET", "POST"],
      protocol: "rest",
      strip_path: false,
      timeout_ms: 5000,
    },
    metadata: {
      team: "platform",
      description: "[Shadow] Legacy v1 endpoint detected in traffic",
      shadow: true,
      blocks: [],
    },
  },
  {
    id: ROUTE_IDS.shadowDebug,
    name: "shadow-debug-endpoint",
    config: {
      path: "/debug/metrics",
      methods: ["GET"],
      protocol: "rest",
      strip_path: false,
      timeout_ms: 3000,
    },
    metadata: {
      team: "platform",
      description: "[Shadow] Internal debug metrics exposed externally",
      shadow: true,
      risk: "high",
      blocks: [],
    },
  },
  {
    id: ROUTE_IDS.shadowInternal,
    name: "shadow-internal-api",
    config: {
      path: "/internal/admin",
      methods: ["GET", "POST", "DELETE"],
      protocol: "rest",
      strip_path: false,
      timeout_ms: 5000,
    },
    metadata: {
      team: "security",
      description: "[Shadow] Unauthenticated admin endpoint — critical risk",
      shadow: true,
      risk: "critical",
      blocks: [],
    },
  },
]

const CONSUMERS = [
  // Enterprise tier
  {
    name: "enterprise-corp",
    metadata: {
      description: "Enterprise Corp flagship integration",
      rate_limit_tier: "enterprise",
      team: "partnerships",
      plan: "enterprise",
      contact: "api-team@enterprise-corp.com",
    },
  },
  // Startup tier
  {
    name: "startup-alpha",
    metadata: {
      description: "Alpha Startup — Series A fintech",
      rate_limit_tier: "startup",
      team: "partnerships",
      plan: "startup",
    },
  },
  {
    name: "startup-beta",
    metadata: {
      description: "Beta Startup — B2B SaaS platform",
      rate_limit_tier: "startup",
      team: "partnerships",
      plan: "startup",
    },
  },
  {
    name: "startup-gamma",
    metadata: {
      description: "Gamma Startup — developer tools company",
      rate_limit_tier: "startup",
      team: "partnerships",
      plan: "startup",
    },
  },
  // Free tier
  {
    name: "free-tier-user-1",
    metadata: {
      description: "Individual developer — hobby project",
      rate_limit_tier: "free",
      plan: "free",
    },
  },
  {
    name: "free-tier-user-2",
    metadata: {
      description: "Individual developer — side project",
      rate_limit_tier: "free",
      plan: "free",
    },
  },
  {
    name: "free-tier-user-3",
    metadata: {
      description: "Student — university project",
      rate_limit_tier: "free",
      plan: "free",
    },
  },
  {
    name: "free-tier-user-4",
    metadata: {
      description: "OSS contributor — library integration",
      rate_limit_tier: "free",
      plan: "free",
    },
  },
  {
    name: "free-tier-user-5",
    metadata: {
      description: "Hackathon project",
      rate_limit_tier: "free",
      plan: "free",
    },
  },
  // Internal consumers
  {
    name: "internal-monitoring",
    metadata: {
      description: "Internal health monitoring and alerting",
      rate_limit_tier: "internal",
      team: "platform",
      plan: "internal",
    },
  },
]

const AI_MODELS = [
  // OpenAI
  {
    provider: "openai",
    model_name: "gpt-4o",
    display_name: "GPT-4o",
    input_price_per_token: 0.000005,
    output_price_per_token: 0.000015,
    capabilities: ["chat", "function_calling", "vision", "json_mode"],
    weight: 40,
  },
  {
    provider: "openai",
    model_name: "gpt-4o-mini",
    display_name: "GPT-4o Mini",
    input_price_per_token: 0.00000015,
    output_price_per_token: 0.0000006,
    capabilities: ["chat", "function_calling", "json_mode"],
    weight: 20,
  },
  {
    provider: "openai",
    model_name: "gpt-3.5-turbo",
    display_name: "GPT-3.5 Turbo",
    input_price_per_token: 0.0000005,
    output_price_per_token: 0.0000015,
    capabilities: ["chat", "function_calling"],
    weight: 10,
  },
  // Anthropic
  {
    provider: "anthropic",
    model_name: "claude-opus-4",
    display_name: "Claude Opus 4",
    input_price_per_token: 0.000015,
    output_price_per_token: 0.000075,
    capabilities: ["chat", "function_calling", "long_context", "vision"],
    weight: 5,
  },
  {
    provider: "anthropic",
    model_name: "claude-sonnet-4-6",
    display_name: "Claude Sonnet 4.6",
    input_price_per_token: 0.000003,
    output_price_per_token: 0.000015,
    capabilities: ["chat", "function_calling", "long_context"],
    weight: 15,
  },
  // Google
  {
    provider: "google",
    model_name: "gemini-1.5-pro",
    display_name: "Gemini 1.5 Pro",
    input_price_per_token: 0.00000125,
    output_price_per_token: 0.000005,
    capabilities: ["chat", "function_calling", "long_context", "vision"],
    weight: 7,
  },
  {
    provider: "google",
    model_name: "gemini-flash",
    display_name: "Gemini Flash",
    input_price_per_token: 0.000000075,
    output_price_per_token: 0.0000003,
    capabilities: ["chat", "function_calling"],
    weight: 3,
  },
]

const TOKEN_BUDGETS = [
  // Enterprise
  {
    name: "enterprise-monthly-ai",
    team: "enterprise-corp",
    period: "month" as const,
    max_tokens: 50000000,
    max_cost_usd: 500.0,
    enforcement: "soft" as const,
  },
  // Startup
  {
    name: "startup-monthly-ai",
    team: "startup-tier",
    period: "month" as const,
    max_tokens: 5000000,
    max_cost_usd: 50.0,
    enforcement: "hard" as const,
  },
  // Free tier
  {
    name: "free-monthly-ai",
    team: "free-tier",
    period: "month" as const,
    max_tokens: 500000,
    max_cost_usd: 5.0,
    enforcement: "hard" as const,
  },
  // Global daily circuit breaker
  {
    name: "org-global-daily",
    team: "org-global",
    period: "day" as const,
    max_tokens: 100000000,
    max_cost_usd: 1000.0,
    enforcement: "hard" as const,
  },
  // ML team monthly
  {
    name: "ml-team-monthly",
    team: "ml",
    period: "month" as const,
    max_tokens: 20000000,
    max_cost_usd: 200.0,
    enforcement: "soft" as const,
  },
  // Internal monitoring (unlimited but tracked)
  {
    name: "internal-monitoring-daily",
    team: "internal",
    period: "day" as const,
    max_tokens: 1000000,
    max_cost_usd: 10.0,
    enforcement: "soft" as const,
  },
]

// ---------------------------------------------------------------------------
// Audit entries (40 realistic entries across 30 days)
// ---------------------------------------------------------------------------

function daysAgo(n: number): string {
  const d = new Date()
  d.setDate(d.getDate() - n)
  d.setHours(Math.floor(Math.random() * 23))
  d.setMinutes(Math.floor(Math.random() * 59))
  return d.toISOString()
}

const AUDIT_ENTRIES = [
  // Config changes (day 1-5)
  {
    event_type: "route.created",
    actor: "alice@apiloom.io",
    resource_type: "route",
    resource_id: ROUTE_IDS.graphql,
    details: { name: "graphql-gateway", protocol: "graphql" },
    timestamp: daysAgo(30),
  },
  {
    event_type: "route.created",
    actor: "alice@apiloom.io",
    resource_type: "route",
    resource_id: ROUTE_IDS.wsRealtime,
    details: { name: "ws-realtime-updates", protocol: "websocket" },
    timestamp: daysAgo(29),
  },
  {
    event_type: "route.created",
    actor: "bob@acme.io",
    resource_type: "route",
    resource_id: ROUTE_IDS.sseEvents,
    details: { name: "sse-event-stream", protocol: "sse" },
    timestamp: daysAgo(28),
  },
  {
    event_type: "consumer.created",
    actor: "alice@apiloom.io",
    resource_type: "consumer",
    resource_id: "00000000-0000-0000-0003-000000000001",
    details: { name: "enterprise-corp", plan: "enterprise" },
    timestamp: daysAgo(27),
  },
  {
    event_type: "consumer.created",
    actor: "dave@partnerco.io",
    resource_type: "consumer",
    resource_id: "00000000-0000-0000-0003-000000000002",
    details: { name: "startup-alpha", plan: "startup" },
    timestamp: daysAgo(26),
  },
  // Key rotations (day 6-10)
  {
    event_type: "api_key.rotated",
    actor: "bob@acme.io",
    resource_type: "api_key",
    resource_id: "00000000-0000-0000-0004-000000000001",
    details: { consumer: "enterprise-corp", reason: "scheduled-rotation" },
    timestamp: daysAgo(25),
  },
  {
    event_type: "api_key.rotated",
    actor: "carol@startup.io",
    resource_type: "api_key",
    resource_id: "00000000-0000-0000-0004-000000000002",
    details: { consumer: "startup-alpha", reason: "suspected-leak" },
    timestamp: daysAgo(24),
  },
  {
    event_type: "api_key.created",
    actor: "alice@apiloom.io",
    resource_type: "api_key",
    resource_id: "00000000-0000-0000-0004-000000000003",
    details: { consumer: "startup-beta" },
    timestamp: daysAgo(23),
  },
  {
    event_type: "api_key.revoked",
    actor: "alice@apiloom.io",
    resource_type: "api_key",
    resource_id: "00000000-0000-0000-0004-000000000004",
    details: { consumer: "free-tier-user-1", reason: "abuse-detected" },
    timestamp: daysAgo(22),
  },
  {
    event_type: "api_key.rotated",
    actor: "dave@partnerco.io",
    resource_type: "api_key",
    resource_id: "00000000-0000-0000-0004-000000000005",
    details: { consumer: "startup-gamma", reason: "quarterly-rotation" },
    timestamp: daysAgo(21),
  },
  // Rate limit hits (day 11-15)
  {
    event_type: "rate_limit.exceeded",
    actor: "system",
    resource_type: "consumer",
    resource_id: "00000000-0000-0000-0003-000000000005",
    details: { consumer: "free-tier-user-1", limit: "100/min", actual: "247/min" },
    timestamp: daysAgo(20),
  },
  {
    event_type: "rate_limit.exceeded",
    actor: "system",
    resource_type: "consumer",
    resource_id: "00000000-0000-0000-0003-000000000006",
    details: { consumer: "free-tier-user-2", limit: "100/min", actual: "189/min" },
    timestamp: daysAgo(19),
  },
  {
    event_type: "rate_limit.exceeded",
    actor: "system",
    resource_type: "consumer",
    resource_id: "00000000-0000-0000-0003-000000000002",
    details: { consumer: "startup-alpha", limit: "1000/min", actual: "1243/min" },
    timestamp: daysAgo(18),
  },
  {
    event_type: "rate_limit.exceeded",
    actor: "system",
    resource_type: "consumer",
    resource_id: "00000000-0000-0000-0003-000000000007",
    details: { consumer: "free-tier-user-3", limit: "100/min", actual: "312/min" },
    timestamp: daysAgo(17),
  },
  {
    event_type: "budget.warning",
    actor: "system",
    resource_type: "token_budget",
    resource_id: "00000000-0000-0000-0005-000000000001",
    details: { budget: "startup-monthly-ai", percent_used: 85, cost_usd: 42.5 },
    timestamp: daysAgo(16),
  },
  // Auth failures (day 16-20)
  {
    event_type: "auth.failed",
    actor: "unknown",
    resource_type: "route",
    resource_id: ROUTE_IDS.payments,
    details: { reason: "invalid-jwt", ip: "203.0.113.42" },
    timestamp: daysAgo(15),
  },
  {
    event_type: "auth.failed",
    actor: "unknown",
    resource_type: "route",
    resource_id: ROUTE_IDS.usersGet,
    details: { reason: "expired-token", ip: "198.51.100.17" },
    timestamp: daysAgo(14),
  },
  {
    event_type: "auth.failed",
    actor: "unknown",
    resource_type: "route",
    resource_id: ROUTE_IDS.shadowInternal,
    details: { reason: "no-auth-configured", ip: "185.220.101.7", risk: "critical" },
    timestamp: daysAgo(14),
  },
  {
    event_type: "auth.failed",
    actor: "unknown",
    resource_type: "route",
    resource_id: ROUTE_IDS.shadowDebug,
    details: { reason: "no-auth-configured", ip: "45.33.32.156" },
    timestamp: daysAgo(13),
  },
  {
    event_type: "auth.brute_force_detected",
    actor: "system",
    resource_type: "route",
    resource_id: ROUTE_IDS.auth,
    details: { attempts: 847, ip: "92.118.39.20", blocked: true },
    timestamp: daysAgo(12),
  },
  // Block/plugin changes (day 21-25)
  {
    event_type: "block.enabled",
    actor: "alice@apiloom.io",
    resource_type: "route",
    resource_id: ROUTE_IDS.shadowInternal,
    details: { block: "auth-jwt", route: "shadow-internal-api" },
    timestamp: daysAgo(11),
  },
  {
    event_type: "block.enabled",
    actor: "alice@apiloom.io",
    resource_type: "route",
    resource_id: ROUTE_IDS.shadowDebug,
    details: { block: "auth-jwt", route: "shadow-debug-endpoint" },
    timestamp: daysAgo(10),
  },
  {
    event_type: "block.config_changed",
    actor: "bob@acme.io",
    resource_type: "route",
    resource_id: ROUTE_IDS.aiCompletions,
    details: { block: "rate-limit", old_limit: "100/min", new_limit: "500/min" },
    timestamp: daysAgo(9),
  },
  {
    event_type: "route.updated",
    actor: "bob@acme.io",
    resource_type: "route",
    resource_id: ROUTE_IDS.graphql,
    details: { change: "timeout_ms", old: 15000, new: 30000 },
    timestamp: daysAgo(8),
  },
  {
    event_type: "consumer.plan_upgraded",
    actor: "alice@apiloom.io",
    resource_type: "consumer",
    resource_id: "00000000-0000-0000-0003-000000000002",
    details: { consumer: "startup-alpha", from: "startup", to: "enterprise" },
    timestamp: daysAgo(7),
  },
  // Budget events (day 26-30)
  {
    event_type: "budget.exceeded",
    actor: "system",
    resource_type: "token_budget",
    resource_id: "00000000-0000-0000-0005-000000000003",
    details: { budget: "free-monthly-ai", consumer: "free-tier-user-4", blocked: true },
    timestamp: daysAgo(6),
  },
  {
    event_type: "budget.reset",
    actor: "system",
    resource_type: "token_budget",
    resource_id: "00000000-0000-0000-0005-000000000001",
    details: { budget: "startup-monthly-ai", period_reset: true },
    timestamp: daysAgo(5),
  },
  {
    event_type: "route.deleted",
    actor: "alice@apiloom.io",
    resource_type: "route",
    resource_id: "00000000-0000-0000-0001-000000000099",
    details: { name: "legacy-v0-api", reason: "deprecated" },
    timestamp: daysAgo(4),
  },
  {
    event_type: "compliance.scan_completed",
    actor: "system",
    resource_type: "org",
    resource_id: ORG_ID,
    details: { framework: "SOC2", score: 87, controls_passing: 34, controls_failing: 5 },
    timestamp: daysAgo(3),
  },
  {
    event_type: "compliance.scan_completed",
    actor: "system",
    resource_type: "org",
    resource_id: ORG_ID,
    details: { framework: "GDPR", score: 92, controls_passing: 23, controls_failing: 2 },
    timestamp: daysAgo(2),
  },
  // Recent events (last 2 days)
  {
    event_type: "api_key.created",
    actor: "carol@startup.io",
    resource_type: "api_key",
    resource_id: "00000000-0000-0000-0004-000000000010",
    details: { consumer: "startup-beta" },
    timestamp: daysAgo(1),
  },
  {
    event_type: "route.created",
    actor: "bob@acme.io",
    resource_type: "route",
    resource_id: ROUTE_IDS.grpcUser,
    details: { name: "grpc-user-service", protocol: "grpc" },
    timestamp: daysAgo(1),
  },
  {
    event_type: "block.enabled",
    actor: "bob@acme.io",
    resource_type: "route",
    resource_id: ROUTE_IDS.grpcUser,
    details: { block: "auth-jwt" },
    timestamp: daysAgo(1),
  },
  {
    event_type: "budget.warning",
    actor: "system",
    resource_type: "token_budget",
    resource_id: "00000000-0000-0000-0005-000000000002",
    details: { budget: "ml-team-monthly", percent_used: 78, cost_usd: 156.0 },
    timestamp: daysAgo(0),
  },
  {
    event_type: "auth.failed",
    actor: "unknown",
    resource_type: "route",
    resource_id: ROUTE_IDS.payments,
    details: { reason: "invalid-api-key", ip: "2001:db8::1" },
    timestamp: daysAgo(0),
  },
  {
    event_type: "rate_limit.exceeded",
    actor: "system",
    resource_type: "consumer",
    resource_id: "00000000-0000-0000-0003-000000000001",
    details: { consumer: "enterprise-corp", limit: "10000/min", actual: "10847/min" },
    timestamp: daysAgo(0),
  },
  {
    event_type: "route.updated",
    actor: "alice@apiloom.io",
    resource_type: "route",
    resource_id: ROUTE_IDS.aiEmbeddings,
    details: { change: "block_added", block: "dlp-scan" },
    timestamp: daysAgo(0),
  },
  {
    event_type: "compliance.control_failed",
    actor: "system",
    resource_type: "route",
    resource_id: ROUTE_IDS.shadowLegacy,
    details: { control: "ROUTE-SEC-01", reason: "missing-authentication", severity: "high" },
    timestamp: daysAgo(0),
  },
  {
    event_type: "consumer.suspended",
    actor: "alice@apiloom.io",
    resource_type: "consumer",
    resource_id: "00000000-0000-0000-0003-000000000009",
    details: { consumer: "free-tier-user-5", reason: "tos-violation" },
    timestamp: daysAgo(0),
  },
  {
    event_type: "backup.completed",
    actor: "system",
    resource_type: "org",
    resource_id: ORG_ID,
    details: { size_mb: 47.3, duration_seconds: 12, storage: "s3://apiloom-backups/2026-03" },
    timestamp: daysAgo(0),
  },
]

// ---------------------------------------------------------------------------
// API Key seeding (depends on consumers existing first)
// ---------------------------------------------------------------------------

async function seedAPIKeys(): Promise<SeedResult> {
  const result: SeedResult = { created: 0, skipped: 0, failed: 0 }

  // Consumers that get API keys seeded (enterprise + startups get 2-3 each)
  const keySpecs = [
    { consumer: "enterprise-corp", count: 3 },
    { consumer: "startup-alpha",   count: 2 },
    { consumer: "startup-beta",    count: 2 },
    { consumer: "startup-gamma",   count: 2 },
    { consumer: "internal-monitoring", count: 1 },
  ]

  // Fetch consumer list to get IDs
  const listUrl = `${BASE_URL}/consumers`
  let consumers: { id: string; name: string }[] = []
  try {
    const res = await fetch(listUrl, { headers: HEADERS })
    if (res.ok) {
      const body = await res.json()
      consumers = body.data ?? body ?? []
    }
  } catch {
    console.error("  [!] Could not list consumers for API key seeding")
    result.failed = keySpecs.reduce((sum, s) => sum + s.count, 0)
    return result
  }

  for (const spec of keySpecs) {
    const consumer = consumers.find((c) => c.name === spec.consumer)
    if (!consumer) {
      console.error(`  [!] API Key: consumer "${spec.consumer}" not found, skipping`)
      result.failed += spec.count
      continue
    }

    for (let i = 0; i < spec.count; i++) {
      const keyRes = await post(`/consumers/${consumer.id}/keys`, {
        description: `${spec.consumer}-key-${i + 1}`,
      })
      if (keyRes.ok) {
        const keyData = keyRes.data as { key?: string } | null
        result.created++
        console.log(
          `  [+] API Key (${spec.consumer} #${i + 1}): ${keyData?.key ? keyData.key.substring(0, 12) + "..." : "created"}`
        )
      } else if (keyRes.status === 409) {
        result.skipped++
        console.log(`  [=] API Key (${spec.consumer} #${i + 1}) already exists`)
      } else {
        result.failed++
        console.error(
          `  [!] API Key (${spec.consumer} #${i + 1}) failed (${keyRes.status})`,
          keyRes.data
        )
      }
    }
  }

  return result
}

// ---------------------------------------------------------------------------
// Main
// ---------------------------------------------------------------------------

async function main() {
  console.log("Seeding Apiloom demo data...")
  console.log(`  Control Plane: ${BASE_URL}`)
  console.log(`  Organization:  ${ORG_ID}`)
  console.log()

  const summary: Record<string, SeedResult> = {}

  function printSection(label: string, r: SeedResult) {
    const total = r.created + r.skipped + r.failed
    const pad = label.padEnd(12)
    console.log(
      `  ${pad} Created ${r.created}, Skipped ${r.skipped}, Failed ${r.failed}  (${total} total)`
    )
    summary[label] = r
  }

  // 1. Backends (no dependencies)
  console.log("--- Backends ---")
  const backends = await seedEntities("Backend", "/backends", BACKENDS)
  console.log()

  // 2. Routes (no hard dependency, but backends should exist)
  console.log("--- Routes ---")
  const routes = await seedEntities("Route", "/routes", ROUTES)
  console.log()

  // 3. Consumers
  console.log("--- Consumers ---")
  const consumers = await seedEntities("Consumer", "/consumers", CONSUMERS)
  console.log()

  // 4. API Keys (depends on consumers)
  console.log("--- API Keys ---")
  const apiKeys = await seedAPIKeys()
  console.log()

  // 5. AI Models
  console.log("--- AI Models ---")
  const models = await seedEntities("AI Model", "/ai/models", AI_MODELS)
  console.log()

  // 6. Token Budgets
  console.log("--- Token Budgets ---")
  const budgets = await seedEntities("Budget", "/ai/budgets", TOKEN_BUDGETS)
  console.log()

  // 7. Audit Entries
  console.log("--- Audit Entries ---")
  const audit = await seedEntities("Audit", "/audit", AUDIT_ENTRIES)
  console.log()

  // Summary table
  console.log("=== Summary ===")
  printSection("backends:", backends)
  printSection("routes:", routes)
  printSection("consumers:", consumers)
  printSection("api-keys:", apiKeys)
  printSection("ai-models:", models)
  printSection("budgets:", budgets)
  printSection("audit:", audit)
  console.log()

  const totalFailed = Object.values(summary).reduce((s, r) => s + r.failed, 0)
  if (totalFailed > 0) {
    console.error(`Some entities failed to seed (${totalFailed} failures). Check errors above.`)
    process.exit(1)
  }

  console.log("Done. Portal: http://localhost:13000")
}

main().catch((err) => {
  console.error("Fatal error:", err)
  process.exit(1)
})
