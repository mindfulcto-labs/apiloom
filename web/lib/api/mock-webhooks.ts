import { create } from "zustand"
import type { ClientWebhookEndpoint, ClientWebhookDelivery } from "./types"

// ---------------------------------------------------------------------------
// Event types — mirrors internal/webhook/types.go KnownEvents
// ---------------------------------------------------------------------------

export const WEBHOOK_EVENT_TYPES = [
  "route.created",
  "route.updated",
  "route.deleted",
  "consumer.created",
  "consumer.key.rotated",
  "consumer.key.revoked",
  "plugin.enabled",
  "plugin.disabled",
  "plugin.config.changed",
  "config.version.changed",
] as const

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function randomId(): string {
  return `wh_${Date.now()}_${Math.random().toString(36).slice(2, 8)}`
}

function randomInt(min: number, max: number): number {
  return Math.floor(Math.random() * (max - min + 1)) + min
}

function generateSecret(): string {
  const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
  let suffix = ""
  for (let i = 0; i < 32; i++) {
    suffix += chars[Math.floor(Math.random() * chars.length)]
  }
  return `whsec_${suffix}`
}

function randomDelivery(
  endpointId: string,
  minutesAgo: number
): ClientWebhookDelivery {
  const succeeded = Math.random() > 0.3
  const event =
    WEBHOOK_EVENT_TYPES[randomInt(0, WEBHOOK_EVENT_TYPES.length - 1)]
  const createdAt = new Date(Date.now() - minutesAgo * 60_000).toISOString()
  return {
    id: randomId(),
    endpoint_id: endpointId,
    event,
    status: succeeded ? "success" : "failed",
    response_code: succeeded ? 200 : 500,
    latency_ms: randomInt(50, 500),
    attempts: succeeded ? 1 : randomInt(1, 3),
    max_attempts: 5,
    last_attempted_at: createdAt,
    created_at: createdAt,
  }
}

// ---------------------------------------------------------------------------
// Seed data
// ---------------------------------------------------------------------------

const SEED_ENDPOINT_1: ClientWebhookEndpoint = {
  id: "wh_seed_01",
  url: "https://example.com/webhooks/flexgateway",
  events: ["route.created", "route.updated", "route.deleted"],
  description: "Production route change notifications",
  active: true,
  created_at: "2026-02-15T10:00:00Z",
  updated_at: "2026-03-01T14:30:00Z",
}

const SEED_ENDPOINT_2: ClientWebhookEndpoint = {
  id: "wh_seed_02",
  url: "https://staging.myapp.dev/hooks/gateway",
  events: [
    "consumer.created",
    "consumer.key.rotated",
    "consumer.key.revoked",
  ],
  description: "Staging consumer events",
  active: true,
  created_at: "2026-03-10T08:00:00Z",
  updated_at: "2026-03-10T08:00:00Z",
}

const SEED_DELIVERIES: Record<string, ClientWebhookDelivery[]> = {
  wh_seed_01: [
    randomDelivery("wh_seed_01", 5),
    randomDelivery("wh_seed_01", 30),
    randomDelivery("wh_seed_01", 120),
    randomDelivery("wh_seed_01", 360),
  ],
  wh_seed_02: [],
}

// ---------------------------------------------------------------------------
// Store
// ---------------------------------------------------------------------------

interface WebhookState {
  endpoints: ClientWebhookEndpoint[]
  deliveries: Record<string, ClientWebhookDelivery[]>
  createEndpoint: (
    url: string,
    events: string[],
    description: string
  ) => ClientWebhookEndpoint
  deleteEndpoint: (id: string) => void
  getEndpoint: (id: string) => ClientWebhookEndpoint | undefined
  getDeliveries: (endpointId: string) => ClientWebhookDelivery[]
  sendTestEvent: (endpointId: string) => ClientWebhookDelivery
}

export const useWebhookStore = create<WebhookState>((set, get) => ({
  endpoints: [SEED_ENDPOINT_1, SEED_ENDPOINT_2],
  deliveries: SEED_DELIVERIES,

  createEndpoint: (url, events, description) => {
    const now = new Date().toISOString()
    const endpoint: ClientWebhookEndpoint = {
      id: randomId(),
      url,
      secret: generateSecret(),
      events,
      description,
      active: true,
      created_at: now,
      updated_at: now,
    }
    // Generate 0-3 mock deliveries for the new endpoint
    const count = randomInt(0, 3)
    const newDeliveries: ClientWebhookDelivery[] = []
    for (let i = 0; i < count; i++) {
      newDeliveries.push(randomDelivery(endpoint.id, randomInt(1, 60)))
    }
    set({
      endpoints: [...get().endpoints, endpoint],
      deliveries: { ...get().deliveries, [endpoint.id]: newDeliveries },
    })
    return endpoint
  },

  deleteEndpoint: (id) => {
    const { deliveries, ...rest } = get()
    const newDeliveries = { ...deliveries }
    delete newDeliveries[id]
    set({
      ...rest,
      endpoints: get().endpoints.filter((e) => e.id !== id),
      deliveries: newDeliveries,
    })
  },

  getEndpoint: (id) => {
    const ep = get().endpoints.find((e) => e.id === id)
    if (!ep) return undefined
    // Return without secret — secret only shown once at creation
    const { secret: _secret, ...rest } = ep
    return rest
  },

  getDeliveries: (endpointId) => {
    const items = get().deliveries[endpointId] ?? []
    return [...items].sort(
      (a, b) =>
        new Date(b.created_at).getTime() - new Date(a.created_at).getTime()
    )
  },

  sendTestEvent: (endpointId) => {
    const succeeded = Math.random() > 0.2
    const now = new Date().toISOString()
    const delivery: ClientWebhookDelivery = {
      id: randomId(),
      endpoint_id: endpointId,
      event: "test.event",
      status: succeeded ? "success" : "failed",
      response_code: succeeded ? 200 : 500,
      latency_ms: randomInt(50, 500),
      attempts: 1,
      max_attempts: 5,
      last_attempted_at: now,
      created_at: now,
    }
    const existing = get().deliveries[endpointId] ?? []
    set({
      deliveries: {
        ...get().deliveries,
        [endpointId]: [delivery, ...existing],
      },
    })
    return delivery
  },
}))
