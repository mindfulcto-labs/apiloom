import { useAuthStore } from "@/lib/stores/auth-store"
import type {
  AIModel,
  AIModelListResponse,
  Announcement,
  APIKeyCreateResponse,
  APIKeyListResponse,
  APIVersion,
  AuditListParams,
  AuditListResponse,
  Backend,
  BackendListResponse,
  BillingPlan,
  BillingSubscription,
  BillingUsage,
  BudgetAlert,
  CanaryConfig,
  ClientWebhookDelivery,
  ClientWebhookEndpoint,
  Consumer,
  ConsumerListResponse,
  CreateAIModelRequest,
  CreateBackendRequest,
  CreateConsumerRequest,
  CreateEnvironmentRequest,
  CreateRouteRequest,
  CreateTokenBudgetRequest,
  CreateVersionRequest,
  DiffResponse,
  Environment,
  GraphQueryRequest,
  GraphQueryResponse,
  ImportApplyRequest,
  ImportApplyResponse,
  ImportPreviewResponse,
  Insight,
  NLActionExecuteRequest,
  NLActionExecuteResponse,
  NLQueryHistoryEntry,
  NLQueryRequest,
  NLQueryResponse,
  NLSavedQuery,
  NotificationListParams,
  NotificationListResponse,
  PagedResponse,
  PaginationParams,
  ProblemDetails,
  PromoteResponse,
  RequestLog,
  RequestLogListParams,
  RequestLogListResponse,
  Route,
  RouteListResponse,
  SetCanaryRequest,
  StatusResponse,
  TokenBudget,
  TokenBudgetListResponse,
  TopRoute,
  TrafficMetrics,
  TrafficMetricsParams,
  UpdateAIModelRequest,
  UpdateBackendRequest,
  UpdateConsumerRequest,
  UpdateRouteRequest,
  UpdateTokenBudgetRequest,
} from "./types"

// ---------------------------------------------------------------------------
// API Error
// ---------------------------------------------------------------------------

export class ApiError extends Error {
  status: number
  title: string
  detail: string
  type: string

  constructor(problem: ProblemDetails) {
    super(problem.detail)
    this.name = "ApiError"
    this.status = problem.status
    this.title = problem.title
    this.detail = problem.detail
    this.type = problem.type
  }
}

// ---------------------------------------------------------------------------
// Base fetch wrapper
// ---------------------------------------------------------------------------

// All API calls go through the Next.js server-side proxy at /api/proxy/...
// This eliminates CORS (same origin) and adds X-Organization-ID server-side.
// The proxy route handler forwards to the control plane.
const BASE_URL = "/api/proxy"

function getHeaders(): Record<string, string> {
  const headers: Record<string, string> = {}
  const session = useAuthStore.getState().session
  if (session?.accessToken) {
    headers["Authorization"] = `Bearer ${session.accessToken}`
  }
  return headers
}

// eslint-disable-next-line @typescript-eslint/no-explicit-any
function buildUrl(path: string, params?: any): string {
  const url = new URL(`${BASE_URL}${path}`, window.location.origin)
  if (params) {
    for (const [key, value] of Object.entries(params)) {
      if (value !== undefined && value !== null && value !== "") {
        url.searchParams.set(key, String(value))
      }
    }
  }
  return url.toString()
}

async function request<T>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const res = await fetch(path, {
    ...options,
    headers: {
      "Content-Type": "application/json",
      ...getHeaders(),
      ...options.headers,
    },
  })

  // 204 No Content — return void
  if (res.status === 204) {
    return undefined as T
  }

  const body = await res.json()

  if (!res.ok) {
    throw new ApiError(body as ProblemDetails)
  }

  return body as T
}

// ---------------------------------------------------------------------------
// CRUD helpers
// ---------------------------------------------------------------------------

function crudResource<
  TItem,
  TList,
  TCreate,
  TUpdate,
>(basePath: string) {
  return {
    list: (params?: PaginationParams) =>
      request<TList>(buildUrl(basePath, params)),
    get: (id: string) =>
      request<TItem>(buildUrl(`${basePath}/${id}`)),
    create: (data: TCreate) =>
      request<TItem>(buildUrl(basePath), {
        method: "POST",
        body: JSON.stringify(data),
      }),
    update: (id: string, data: TUpdate) =>
      request<TItem>(buildUrl(`${basePath}/${id}`), {
        method: "PUT",
        body: JSON.stringify(data),
      }),
    delete: (id: string) =>
      request<void>(buildUrl(`${basePath}/${id}`), { method: "DELETE" }),
  }
}

// ---------------------------------------------------------------------------
// API client
// ---------------------------------------------------------------------------

export const apiClient = {
  status: {
    get: () => request<StatusResponse>(buildUrl("/status")),
  },

  routes: crudResource<Route, RouteListResponse, CreateRouteRequest, UpdateRouteRequest>(
    "/routes"
  ),

  backends: crudResource<Backend, BackendListResponse, CreateBackendRequest, UpdateBackendRequest>(
    "/backends"
  ),

  consumers: {
    ...crudResource<Consumer, ConsumerListResponse, CreateConsumerRequest, UpdateConsumerRequest>(
      "/consumers"
    ),
    keys: {
      list: (consumerId: string, params?: PaginationParams) =>
        request<APIKeyListResponse>(
          buildUrl(`/consumers/${consumerId}/keys`, params)
        ),
      create: (consumerId: string) =>
        request<APIKeyCreateResponse>(
          buildUrl(`/consumers/${consumerId}/keys`),
          { method: "POST" }
        ),
      rotate: (consumerId: string, keyId: string) =>
        request<APIKeyCreateResponse>(
          buildUrl(`/consumers/${consumerId}/keys/${keyId}/rotate`),
          { method: "POST" }
        ),
      revoke: (consumerId: string, keyId: string) =>
        request<void>(
          buildUrl(`/consumers/${consumerId}/keys/${keyId}`),
          { method: "DELETE" }
        ),
    },
  },

  ai: {
    models: crudResource<AIModel, AIModelListResponse, CreateAIModelRequest, UpdateAIModelRequest>(
      "/ai/models"
    ),
    budgets: crudResource<TokenBudget, TokenBudgetListResponse, CreateTokenBudgetRequest, UpdateTokenBudgetRequest>(
      "/ai/budgets"
    ),
  },

  environments: {
    list: () => request<Environment[]>(buildUrl("/environments")),
    create: (data: CreateEnvironmentRequest) =>
      request<Environment>(buildUrl("/environments"), {
        method: "POST",
        body: JSON.stringify(data),
      }),
    delete: (id: string) =>
      request<void>(buildUrl(`/environments/${id}`), { method: "DELETE" }),
    promote: (sourceId: string, targetId: string) =>
      request<PromoteResponse>(buildUrl(`/environments/${sourceId}/promote`), {
        method: "POST",
        body: JSON.stringify({ target_environment_id: targetId }),
      }),
  },

  versions: {
    list: (routeId: string) =>
      request<APIVersion[]>(buildUrl(`/routes/${routeId}/versions`)),
    create: (routeId: string, data: CreateVersionRequest) =>
      request<APIVersion>(buildUrl(`/routes/${routeId}/versions`), {
        method: "POST",
        body: JSON.stringify(data),
      }),
    diff: (routeId: string, vid: string, compareTo: string) =>
      request<DiffResponse>(
        buildUrl(`/routes/${routeId}/versions/${vid}/diff?compare_to=${compareTo}`)
      ),
  },

  canary: {
    get: (routeId: string) =>
      request<CanaryConfig | null>(buildUrl(`/routes/${routeId}/canary`)),
    set: (routeId: string, data: SetCanaryRequest) =>
      request<CanaryConfig>(buildUrl(`/routes/${routeId}/canary`), {
        method: "PUT",
        body: JSON.stringify(data),
      }),
    clear: (routeId: string) =>
      request<void>(buildUrl(`/routes/${routeId}/canary`), { method: "DELETE" }),
  },

  import: {
    preview: async (file: File, prefix?: string): Promise<ImportPreviewResponse> => {
      const formData = new FormData()
      formData.append("file", file)
      const url = new URL(`${BASE_URL}/import/preview`, window.location.origin)
      if (prefix) url.searchParams.set("prefix", prefix)
      const res = await fetch(url.toString(), {
        method: "POST",
        headers: { ...getHeaders() },
        body: formData,
      })
      const body = await res.json()
      if (!res.ok) throw new ApiError(body as ProblemDetails)
      return body as ImportPreviewResponse
    },
    apply: (data: ImportApplyRequest) =>
      request<ImportApplyResponse>(buildUrl("/import/apply"), {
        method: "POST",
        body: JSON.stringify(data),
      }),
  },

  billing: {
    plans: () => request<BillingPlan[]>(buildUrl("/billing/plans")),
    subscription: () =>
      request<BillingSubscription | null>(buildUrl("/billing/subscription")),
    usage: () => request<BillingUsage>(buildUrl("/billing/usage")),
    alerts: () => request<BudgetAlert[]>(buildUrl("/billing/alerts")),
    subscribe: (planSlug: string) =>
      request<{ checkout_url: string }>(buildUrl("/billing/subscribe"), {
        method: "POST",
        body: JSON.stringify({ plan_slug: planSlug }),
      }),
    portal: () =>
      request<{ portal_url: string }>(buildUrl("/billing/portal")),
  },

  webhooks: {
    list: (params?: PaginationParams) =>
      request<PagedResponse<ClientWebhookEndpoint>>(
        buildUrl("/webhooks", params)
      ),
    get: (id: string) =>
      request<ClientWebhookEndpoint>(buildUrl(`/webhooks/${id}`)),
    create: (data: { url: string; events: string[]; description: string }) =>
      request<ClientWebhookEndpoint>(buildUrl("/webhooks"), {
        method: "POST",
        body: JSON.stringify(data),
      }),
    delete: (id: string) =>
      request<void>(buildUrl(`/webhooks/${id}`), { method: "DELETE" }),
    deliveries: (id: string, params?: PaginationParams) =>
      request<PagedResponse<ClientWebhookDelivery>>(
        buildUrl(`/webhooks/${id}/deliveries`, params)
      ),
  },

  audit: {
    list: (params?: AuditListParams) =>
      request<AuditListResponse>(buildUrl("/audit", params)),
  },

  logs: {
    list: (params?: RequestLogListParams) =>
      request<RequestLogListResponse>(buildUrl("/logs", params)),
    get: (id: string) =>
      request<RequestLog>(buildUrl(`/logs/${id}`)),
  },

  traffic: {
    metrics: (params?: TrafficMetricsParams) =>
      request<TrafficMetrics>(buildUrl("/traffic/metrics", params)),
    topRoutes: (params?: TrafficMetricsParams) =>
      request<TopRoute[]>(buildUrl("/traffic/top-routes", params)),
  },

  graph: {
    query: (data: GraphQueryRequest) =>
      request<GraphQueryResponse>(buildUrl("/graph/query"), {
        method: "POST",
        body: JSON.stringify(data),
      }),
  },

  nl: {
    // POST /api/proxy/nl/query
    query: (req: NLQueryRequest) =>
      request<NLQueryResponse>(buildUrl("/nl/query"), {
        method: "POST",
        body: JSON.stringify(req),
      }),

    // POST /api/proxy/nl/actions/execute
    executeAction: (req: NLActionExecuteRequest) =>
      request<NLActionExecuteResponse>(buildUrl("/nl/actions/execute"), {
        method: "POST",
        body: JSON.stringify(req),
      }),

    // POST /api/proxy/nl/queries/save
    saveQuery: (req: { name: string; question: string }) =>
      request<NLSavedQuery>(buildUrl("/nl/queries/save"), {
        method: "POST",
        body: JSON.stringify(req),
      }),

    // GET /api/proxy/nl/queries/history
    history: () =>
      request<NLQueryHistoryEntry[]>(buildUrl("/nl/queries/history")),
  },

  insights: {
    list: async (params?: PaginationParams & { status?: string }) => {
      const resp = await request<{ data: Insight[]; next_cursor?: string; has_more: boolean }>(buildUrl("/insights", params))
      return resp.data ?? []
    },
    dismiss: (id: string) =>
      request<void>(buildUrl(`/insights/${id}/dismiss`), { method: "POST" }),
  },

  notifications: {
    list: (params?: NotificationListParams) =>
      request<NotificationListResponse>(buildUrl("/notifications", params)),
    markRead: (id: string) =>
      request<void>(buildUrl(`/notifications/${id}/read`), { method: "POST" }),
    markAllRead: () =>
      request<void>(buildUrl("/notifications/read-all"), { method: "POST" }),
    unreadCount: () =>
      request<{ count: number }>(buildUrl("/notifications/unread-count")),
  },

  announcements: {
    active: () =>
      request<Announcement[]>(buildUrl("/announcements/active")),
    dismiss: (id: string) =>
      request<void>(buildUrl(`/announcements/${id}/dismiss`), { method: "POST" }),
  },
}
