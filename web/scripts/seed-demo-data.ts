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
    const name = (entity.name as string) ?? (entity.model_name as string) ?? "unknown"
    const res = await post(path, entity)

    if (res.ok) {
      result.created++
      console.log(`  [+] ${label}: ${name}`)
    } else if (res.status === 409) {
      result.skipped++
      console.log(`  [=] ${label}: ${name} (already exists)`)
    } else {
      result.failed++
      console.error(`  [!] ${label}: ${name} failed (${res.status})`, res.data)
    }
  }

  return result
}

// ---------------------------------------------------------------------------
// Seed data definitions
// ---------------------------------------------------------------------------

const ROUTES = [
  {
    name: "user-service",
    config: {
      path: "/api/users",
      methods: ["GET", "POST", "PUT"],
      strip_path: false,
      timeout_ms: 5000,
    },
    metadata: { team: "platform", description: "User management API" },
  },
  {
    name: "order-service",
    config: {
      path: "/api/orders",
      methods: ["GET", "POST"],
      strip_path: false,
      timeout_ms: 10000,
    },
    metadata: { team: "commerce", description: "Order processing API" },
  },
  {
    name: "product-catalog",
    config: {
      path: "/api/products",
      methods: ["GET"],
      strip_path: false,
      timeout_ms: 3000,
    },
    metadata: { team: "commerce", description: "Product catalog read API" },
  },
  {
    name: "payment-gateway",
    config: {
      path: "/api/payments",
      methods: ["POST"],
      strip_path: true,
      timeout_ms: 15000,
    },
    metadata: { team: "finance", description: "Payment processing gateway" },
  },
  {
    name: "notification-service",
    config: {
      path: "/api/notifications",
      methods: ["GET", "POST"],
      strip_path: false,
      timeout_ms: 5000,
    },
    metadata: { team: "platform", description: "Push/email notification dispatch" },
  },
  {
    name: "search-api",
    config: {
      path: "/api/search",
      methods: ["GET", "POST"],
      strip_path: false,
      timeout_ms: 8000,
    },
    metadata: { team: "platform", description: "Full-text search endpoint" },
  },
  {
    name: "analytics-pipeline",
    config: {
      path: "/api/analytics",
      methods: ["POST"],
      strip_path: false,
      timeout_ms: 20000,
    },
    metadata: { team: "data", description: "Analytics event ingestion" },
  },
  {
    name: "auth-service",
    config: {
      path: "/api/auth",
      methods: ["POST"],
      strip_path: false,
      timeout_ms: 5000,
    },
    metadata: { team: "security", description: "Authentication and token exchange" },
  },
  {
    name: "webhook-relay",
    config: {
      path: "/api/webhooks",
      methods: ["POST", "PUT", "DELETE"],
      strip_path: false,
      timeout_ms: 10000,
    },
    metadata: { team: "platform", description: "Webhook delivery relay" },
  },
  {
    name: "ai-completions",
    config: {
      path: "/api/ai/completions",
      methods: ["POST"],
      strip_path: true,
      timeout_ms: 30000,
    },
    metadata: { team: "ml", description: "LLM completion proxy with budget enforcement" },
  },
]

const BACKENDS = [
  {
    name: "users-backend",
    config: { target_url: "https://users.internal:8080", weight: 100, health_check_path: "/healthz" },
    metadata: { tier: "critical", region: "us-east-1" },
  },
  {
    name: "orders-backend",
    config: { target_url: "https://orders.internal:8080", weight: 100, health_check_path: "/healthz" },
    metadata: { tier: "critical", region: "us-east-1" },
  },
  {
    name: "products-backend",
    config: { target_url: "https://products.internal:8080", weight: 100, health_check_path: "/healthz" },
    metadata: { tier: "standard", region: "us-east-1" },
  },
  {
    name: "payments-backend",
    config: { target_url: "https://payments.internal:8080", weight: 100, health_check_path: "/healthz" },
    metadata: { tier: "critical", region: "us-east-1" },
  },
  {
    name: "notifications-backend",
    config: { target_url: "https://notifications.internal:8080", weight: 100, health_check_path: "/healthz" },
    metadata: { tier: "standard", region: "us-west-2" },
  },
]

const CONSUMERS = [
  {
    name: "mobile-app",
    metadata: { description: "iOS/Android mobile application", rate_limit_tier: "premium", team: "mobile" },
  },
  {
    name: "web-dashboard",
    metadata: { description: "Internal web dashboard", rate_limit_tier: "premium", team: "frontend" },
  },
  {
    name: "partner-acme",
    metadata: { description: "ACME Corp partner integration", rate_limit_tier: "standard", team: "partnerships" },
  },
  {
    name: "internal-tools",
    metadata: { description: "Internal automation and tooling", rate_limit_tier: "standard", team: "devops" },
  },
  {
    name: "analytics-bot",
    metadata: { description: "Automated analytics data collector", rate_limit_tier: "basic", team: "data" },
  },
]

const AI_MODELS = [
  {
    provider: "openai",
    model_name: "gpt-4o",
    display_name: "GPT-4o",
    input_price_per_token: 0.000005,
    output_price_per_token: 0.000015,
    capabilities: ["chat", "function_calling", "vision"],
    weight: 50,
  },
  {
    provider: "anthropic",
    model_name: "claude-3.5-sonnet",
    display_name: "Claude 3.5 Sonnet",
    input_price_per_token: 0.000003,
    output_price_per_token: 0.000015,
    capabilities: ["chat", "function_calling", "long_context"],
    weight: 30,
  },
  {
    provider: "google",
    model_name: "gemini-pro",
    display_name: "Gemini Pro",
    input_price_per_token: 0.0000005,
    output_price_per_token: 0.0000015,
    capabilities: ["chat", "function_calling"],
    weight: 20,
  },
]

const TOKEN_BUDGETS = [
  {
    team: "team-ml-monthly",
    period: "month" as const,
    max_tokens: 500000,
    max_cost_usd: 50.0,
    enforcement: "soft" as const,
  },
  {
    team: "org-global-daily",
    period: "day" as const,
    max_tokens: 1000000,
    max_cost_usd: 100.0,
    enforcement: "hard" as const,
  },
]

// ---------------------------------------------------------------------------
// API Key seeding (depends on consumers existing first)
// ---------------------------------------------------------------------------

async function seedAPIKeys(): Promise<SeedResult> {
  const result: SeedResult = { created: 0, skipped: 0, failed: 0 }
  const consumerNames = ["mobile-app", "web-dashboard", "partner-acme"]

  // First, list existing consumers to get their IDs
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
    result.failed = consumerNames.length
    return result
  }

  for (const name of consumerNames) {
    const consumer = consumers.find((c: { name: string }) => c.name === name)
    if (!consumer) {
      console.error(`  [!] API Key: consumer "${name}" not found, skipping`)
      result.failed++
      continue
    }

    const keyRes = await post(`/consumers/${consumer.id}/keys`, {})
    if (keyRes.ok) {
      const keyData = keyRes.data as { key?: string } | null
      result.created++
      console.log(`  [+] API Key for ${name}: ${keyData?.key ? keyData.key.substring(0, 12) + "..." : "created"}`)
    } else if (keyRes.status === 409) {
      result.skipped++
      console.log(`  [=] API Key for ${name} (already exists)`)
    } else {
      result.failed++
      console.error(`  [!] API Key for ${name} failed (${keyRes.status})`, keyRes.data)
    }
  }

  return result
}

// ---------------------------------------------------------------------------
// Main
// ---------------------------------------------------------------------------

async function main() {
  console.log("=== FlexGateway Demo Data Seeder ===")
  console.log(`Control Plane: ${BASE_URL}`)
  console.log(`Organization:  ${ORG_ID}`)
  console.log()

  const totals: SeedResult = { created: 0, skipped: 0, failed: 0 }

  function accumulate(r: SeedResult) {
    totals.created += r.created
    totals.skipped += r.skipped
    totals.failed += r.failed
  }

  // 1. Routes
  console.log("--- Routes ---")
  accumulate(await seedEntities("Route", "/routes", ROUTES))
  console.log()

  // 2. Backends
  console.log("--- Backends ---")
  accumulate(await seedEntities("Backend", "/backends", BACKENDS))
  console.log()

  // 3. Consumers
  console.log("--- Consumers ---")
  accumulate(await seedEntities("Consumer", "/consumers", CONSUMERS))
  console.log()

  // 4. API Keys (depend on consumers)
  console.log("--- API Keys ---")
  accumulate(await seedAPIKeys())
  console.log()

  // 5. AI Models
  console.log("--- AI Models ---")
  accumulate(await seedEntities("AI Model", "/ai/models", AI_MODELS))
  console.log()

  // 6. Token Budgets
  console.log("--- Token Budgets ---")
  accumulate(await seedEntities("Budget", "/ai/budgets", TOKEN_BUDGETS))
  console.log()

  // Summary
  console.log("=== Summary ===")
  console.log(`  Created: ${totals.created}`)
  console.log(`  Skipped: ${totals.skipped} (already existed)`)
  console.log(`  Failed:  ${totals.failed}`)
  console.log()

  if (totals.failed > 0) {
    console.error("Some entities failed to seed. Check errors above.")
    process.exit(1)
  }

  console.log("Demo data seeded successfully.")
}

main().catch((err) => {
  console.error("Fatal error:", err)
  process.exit(1)
})
