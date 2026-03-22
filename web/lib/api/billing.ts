import type {
  BillingPlan,
  BillingSubscription,
  BillingUsage,
  BudgetAlert,
} from "./types"

// ---------------------------------------------------------------------------
// Mock data — mirrors backend domain types for development
// ---------------------------------------------------------------------------

const MOCK_PLANS: BillingPlan[] = [
  {
    id: "plan_community",
    name: "Community",
    slug: "community",
    tier: "community",
    price_monthly: 0,
    request_limit: 10000,
    rate_limit_rps: 10,
    features: {
      support: "Community forums",
      apis: "Public APIs only",
      analytics: "Basic usage stats",
    },
  },
  {
    id: "plan_pro",
    name: "Pro",
    slug: "pro",
    tier: "pro",
    price_monthly: 99,
    request_limit: 500000,
    rate_limit_rps: 100,
    features: {
      support: "Email support (24h SLA)",
      apis: "All APIs",
      analytics: "Advanced analytics + alerts",
      keys: "Scoped API keys",
      webhooks: "Webhook delivery",
    },
  },
  {
    id: "plan_business",
    name: "Business",
    slug: "business",
    tier: "business",
    price_monthly: 499,
    request_limit: 5000000,
    rate_limit_rps: 500,
    features: {
      support: "Priority support (4h SLA)",
      apis: "All APIs + early access",
      analytics: "Full analytics suite",
      keys: "Unlimited scoped keys",
      webhooks: "Guaranteed webhook delivery",
      sso: "SSO / SAML",
    },
  },
  {
    id: "plan_enterprise",
    name: "Enterprise",
    slug: "enterprise",
    tier: "enterprise",
    price_monthly: -1, // Contact us
    request_limit: -1, // Unlimited
    rate_limit_rps: -1, // Custom
    features: {
      support: "Dedicated account manager",
      apis: "All APIs + custom endpoints",
      analytics: "Custom dashboards",
      keys: "Unlimited keys + IP allowlists",
      webhooks: "Guaranteed + retry policies",
      sso: "SSO / SAML / SCIM",
      sla: "99.99% uptime SLA",
      deployment: "Dedicated infrastructure",
    },
  },
]

function generateDailyBreakdown(
  days: number
): { date: string; requests: number; errors: number }[] {
  const result: { date: string; requests: number; errors: number }[] = []
  const now = new Date()
  for (let i = days - 1; i >= 0; i--) {
    const d = new Date(now)
    d.setDate(d.getDate() - i)
    const requests = Math.floor(Math.random() * 15000) + 5000
    const errors = Math.floor(requests * (Math.random() * 0.03 + 0.005))
    result.push({
      date: d.toISOString().split("T")[0],
      requests,
      errors,
    })
  }
  return result
}

const now = new Date()
const periodStart = new Date(now.getFullYear(), now.getMonth(), 1)
const periodEnd = new Date(now.getFullYear(), now.getMonth() + 1, 1)

const MOCK_SUBSCRIPTION: BillingSubscription = {
  id: "sub_mock_001",
  plan: MOCK_PLANS[1], // Pro
  status: "active",
  current_period_start: periodStart.toISOString(),
  current_period_end: periodEnd.toISOString(),
  stripe_customer_id: "cus_mock_001",
}

const dailyBreakdown = generateDailyBreakdown(30)
const currentUsage = dailyBreakdown.reduce((sum, d) => sum + d.requests, 0)
const daysElapsed = Math.max(
  1,
  Math.floor(
    (now.getTime() - periodStart.getTime()) / (1000 * 60 * 60 * 24)
  )
)
const dailyRate = currentUsage / daysElapsed
const daysRemaining = Math.max(
  0,
  Math.floor(
    (periodEnd.getTime() - now.getTime()) / (1000 * 60 * 60 * 24)
  )
)
const estimatedTotal = currentUsage + Math.floor(dailyRate * daysRemaining)

const MOCK_USAGE: BillingUsage = {
  current_usage: currentUsage,
  plan_limit: MOCK_PLANS[1].request_limit,
  daily_breakdown: dailyBreakdown,
  forecast: {
    estimated_total: estimatedTotal,
    days_remaining: daysRemaining,
    daily_rate: Math.round(dailyRate),
    will_exceed_limit: estimatedTotal > MOCK_PLANS[1].request_limit,
  },
}

const MOCK_ALERTS: BudgetAlert[] =
  currentUsage / MOCK_PLANS[1].request_limit >= 0.8
    ? [
        {
          id: "alert_001",
          threshold: 80,
          notified_at: new Date(
            now.getTime() - 2 * 24 * 60 * 60 * 1000
          ).toISOString(),
          period_start: periodStart.toISOString(),
        },
      ]
    : []

// ---------------------------------------------------------------------------
// API functions — swap mock data for real fetch calls in production
// ---------------------------------------------------------------------------

const MOCK_DELAY = 100

function delay(ms: number): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, ms))
}

export async function fetchPlans(): Promise<BillingPlan[]> {
  await delay(MOCK_DELAY)
  return MOCK_PLANS
}

export async function fetchSubscription(): Promise<BillingSubscription | null> {
  await delay(MOCK_DELAY)
  return MOCK_SUBSCRIPTION
}

export async function fetchUsage(): Promise<BillingUsage> {
  await delay(MOCK_DELAY)
  return MOCK_USAGE
}

export async function fetchAlerts(): Promise<BudgetAlert[]> {
  await delay(MOCK_DELAY)
  return MOCK_ALERTS
}

export async function createCheckout(
  planSlug: string
): Promise<{ checkout_url: string }> {
  await delay(MOCK_DELAY)
  // In production: POST /api/v1/billing/subscribe
  return {
    checkout_url: `https://checkout.stripe.com/mock?plan=${planSlug}`,
  }
}

export async function getPortalURL(): Promise<{ portal_url: string }> {
  await delay(MOCK_DELAY)
  // In production: GET /api/v1/billing/portal
  return { portal_url: "https://billing.stripe.com/mock-portal" }
}
