import { useAuthStore } from "@/lib/stores/auth-store"
import type {
  AIModel,
  AIModelListResponse,
  APIKeyCreateResponse,
  APIKeyListResponse,
  Backend,
  BackendListResponse,
  Consumer,
  ConsumerListResponse,
  CreateAIModelRequest,
  CreateBackendRequest,
  CreateConsumerRequest,
  CreateRouteRequest,
  CreateTokenBudgetRequest,
  PaginationParams,
  ProblemDetails,
  Route,
  RouteListResponse,
  StatusResponse,
  TokenBudget,
  TokenBudgetListResponse,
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

const BASE_URL =
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:18081/api/v1"

function getAuthHeader(): Record<string, string> {
  const session = useAuthStore.getState().session
  if (session?.accessToken) {
    return { Authorization: `Bearer ${session.accessToken}` }
  }
  return {}
}

function buildUrl(path: string, params?: PaginationParams): string {
  const url = new URL(`${BASE_URL}${path}`, window.location.origin)
  if (params?.cursor) url.searchParams.set("cursor", params.cursor)
  if (params?.limit) url.searchParams.set("limit", String(params.limit))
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
      ...getAuthHeader(),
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
}
