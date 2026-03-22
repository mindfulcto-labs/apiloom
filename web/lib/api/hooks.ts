import {
  useQuery,
  useMutation,
  useQueryClient,
  type UseQueryOptions,
} from "@tanstack/react-query"
import { apiClient, ApiError } from "./client"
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
  ImportApplyRequest,
  ImportApplyResponse,
  ImportPreviewResponse,
  Insight,
  NotificationListParams,
  NotificationListResponse,
  PagedResponse,
  PaginationParams,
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
// Status
// ---------------------------------------------------------------------------

export function useStatus(
  options?: Partial<UseQueryOptions<StatusResponse, ApiError>>
) {
  return useQuery<StatusResponse, ApiError>({
    queryKey: ["status"],
    queryFn: () => apiClient.status.get(),
    ...options,
  })
}

/** Convenience hook returning derived status values. */
export function useApiStatus() {
  const { data, isLoading, error } = useStatus()
  return {
    isHealthy: data?.database.status === "healthy",
    routeCount: data?.resources.routes ?? 0,
    consumerCount: data?.resources.consumers ?? 0,
    backendCount: data?.resources.backends ?? 0,
    version: data?.version,
    isLoading,
    error,
  }
}

// ---------------------------------------------------------------------------
// Routes
// ---------------------------------------------------------------------------

export function useRoutes(params?: PaginationParams) {
  return useQuery<RouteListResponse, ApiError>({
    queryKey: ["routes", params],
    queryFn: () => apiClient.routes.list(params),
  })
}

export function useRoute(id: string | undefined) {
  return useQuery<Route, ApiError>({
    queryKey: ["routes", id],
    queryFn: () => apiClient.routes.get(id!),
    enabled: !!id,
  })
}

export function useCreateRoute() {
  const qc = useQueryClient()
  return useMutation<Route, ApiError, CreateRouteRequest>({
    mutationFn: (data) => apiClient.routes.create(data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["routes"] })
      qc.invalidateQueries({ queryKey: ["status"] })
    },
  })
}

export function useUpdateRoute() {
  const qc = useQueryClient()
  return useMutation<Route, ApiError, { id: string; data: UpdateRouteRequest }>({
    mutationFn: ({ id, data }) => apiClient.routes.update(id, data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["routes"] })
    },
  })
}

export function useDeleteRoute() {
  const qc = useQueryClient()
  return useMutation<void, ApiError, string>({
    mutationFn: (id) => apiClient.routes.delete(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["routes"] })
      qc.invalidateQueries({ queryKey: ["status"] })
    },
  })
}

// ---------------------------------------------------------------------------
// Backends
// ---------------------------------------------------------------------------

export function useBackends(params?: PaginationParams) {
  return useQuery<BackendListResponse, ApiError>({
    queryKey: ["backends", params],
    queryFn: () => apiClient.backends.list(params),
  })
}

export function useBackend(id: string | undefined) {
  return useQuery<Backend, ApiError>({
    queryKey: ["backends", id],
    queryFn: () => apiClient.backends.get(id!),
    enabled: !!id,
  })
}

export function useCreateBackend() {
  const qc = useQueryClient()
  return useMutation<Backend, ApiError, CreateBackendRequest>({
    mutationFn: (data) => apiClient.backends.create(data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["backends"] })
      qc.invalidateQueries({ queryKey: ["status"] })
    },
  })
}

export function useUpdateBackend() {
  const qc = useQueryClient()
  return useMutation<Backend, ApiError, { id: string; data: UpdateBackendRequest }>({
    mutationFn: ({ id, data }) => apiClient.backends.update(id, data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["backends"] })
    },
  })
}

export function useDeleteBackend() {
  const qc = useQueryClient()
  return useMutation<void, ApiError, string>({
    mutationFn: (id) => apiClient.backends.delete(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["backends"] })
      qc.invalidateQueries({ queryKey: ["status"] })
    },
  })
}

// ---------------------------------------------------------------------------
// Consumers
// ---------------------------------------------------------------------------

export function useConsumers(params?: PaginationParams) {
  return useQuery<ConsumerListResponse, ApiError>({
    queryKey: ["consumers", params],
    queryFn: () => apiClient.consumers.list(params),
  })
}

export function useConsumer(id: string | undefined) {
  return useQuery<Consumer, ApiError>({
    queryKey: ["consumers", id],
    queryFn: () => apiClient.consumers.get(id!),
    enabled: !!id,
  })
}

export function useCreateConsumer() {
  const qc = useQueryClient()
  return useMutation<Consumer, ApiError, CreateConsumerRequest>({
    mutationFn: (data) => apiClient.consumers.create(data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["consumers"] })
      qc.invalidateQueries({ queryKey: ["status"] })
    },
  })
}

export function useUpdateConsumer() {
  const qc = useQueryClient()
  return useMutation<Consumer, ApiError, { id: string; data: UpdateConsumerRequest }>({
    mutationFn: ({ id, data }) => apiClient.consumers.update(id, data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["consumers"] })
    },
  })
}

export function useDeleteConsumer() {
  const qc = useQueryClient()
  return useMutation<void, ApiError, string>({
    mutationFn: (id) => apiClient.consumers.delete(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["consumers"] })
      qc.invalidateQueries({ queryKey: ["status"] })
    },
  })
}

// ---------------------------------------------------------------------------
// Consumer API Keys
// ---------------------------------------------------------------------------

export function useConsumerKeys(consumerId: string | undefined, params?: PaginationParams) {
  return useQuery<APIKeyListResponse, ApiError>({
    queryKey: ["consumers", consumerId, "keys", params],
    queryFn: () => apiClient.consumers.keys.list(consumerId!, params),
    enabled: !!consumerId,
  })
}

export function useCreateKey(consumerId: string) {
  const qc = useQueryClient()
  return useMutation<APIKeyCreateResponse, ApiError, void>({
    mutationFn: () => apiClient.consumers.keys.create(consumerId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["consumers", consumerId, "keys"] })
    },
  })
}

export function useRotateKey() {
  const qc = useQueryClient()
  return useMutation<APIKeyCreateResponse, ApiError, { consumerId: string; keyId: string }>({
    mutationFn: ({ consumerId, keyId }) =>
      apiClient.consumers.keys.rotate(consumerId, keyId),
    onSuccess: (_data, { consumerId }) => {
      qc.invalidateQueries({ queryKey: ["consumers", consumerId, "keys"] })
    },
  })
}

export function useRevokeKey() {
  const qc = useQueryClient()
  return useMutation<void, ApiError, { consumerId: string; keyId: string }>({
    mutationFn: ({ consumerId, keyId }) =>
      apiClient.consumers.keys.revoke(consumerId, keyId),
    onSuccess: (_data, { consumerId }) => {
      qc.invalidateQueries({ queryKey: ["consumers", consumerId, "keys"] })
    },
  })
}

// ---------------------------------------------------------------------------
// AI Models
// ---------------------------------------------------------------------------

export function useAIModels(params?: PaginationParams) {
  return useQuery<AIModelListResponse, ApiError>({
    queryKey: ["ai-models", params],
    queryFn: () => apiClient.ai.models.list(params),
  })
}

export function useAIModel(id: string | undefined) {
  return useQuery<AIModel, ApiError>({
    queryKey: ["ai-models", id],
    queryFn: () => apiClient.ai.models.get(id!),
    enabled: !!id,
  })
}

export function useCreateAIModel() {
  const qc = useQueryClient()
  return useMutation<AIModel, ApiError, CreateAIModelRequest>({
    mutationFn: (data) => apiClient.ai.models.create(data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["ai-models"] })
    },
  })
}

export function useUpdateAIModel() {
  const qc = useQueryClient()
  return useMutation<AIModel, ApiError, { id: string; data: UpdateAIModelRequest }>({
    mutationFn: ({ id, data }) => apiClient.ai.models.update(id, data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["ai-models"] })
    },
  })
}

export function useDeleteAIModel() {
  const qc = useQueryClient()
  return useMutation<void, ApiError, string>({
    mutationFn: (id) => apiClient.ai.models.delete(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["ai-models"] })
    },
  })
}

// ---------------------------------------------------------------------------
// Token Budgets
// ---------------------------------------------------------------------------

export function useTokenBudgets(params?: PaginationParams) {
  return useQuery<TokenBudgetListResponse, ApiError>({
    queryKey: ["token-budgets", params],
    queryFn: () => apiClient.ai.budgets.list(params),
  })
}

export function useTokenBudget(id: string | undefined) {
  return useQuery<TokenBudget, ApiError>({
    queryKey: ["token-budgets", id],
    queryFn: () => apiClient.ai.budgets.get(id!),
    enabled: !!id,
  })
}

export function useCreateTokenBudget() {
  const qc = useQueryClient()
  return useMutation<TokenBudget, ApiError, CreateTokenBudgetRequest>({
    mutationFn: (data) => apiClient.ai.budgets.create(data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["token-budgets"] })
    },
  })
}

export function useUpdateTokenBudget() {
  const qc = useQueryClient()
  return useMutation<TokenBudget, ApiError, { id: string; data: UpdateTokenBudgetRequest }>({
    mutationFn: ({ id, data }) => apiClient.ai.budgets.update(id, data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["token-budgets"] })
    },
  })
}

export function useDeleteTokenBudget() {
  const qc = useQueryClient()
  return useMutation<void, ApiError, string>({
    mutationFn: (id) => apiClient.ai.budgets.delete(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["token-budgets"] })
    },
  })
}

// ---------------------------------------------------------------------------
// Import
// ---------------------------------------------------------------------------

export function useImportPreview() {
  const qc = useQueryClient()
  return useMutation<ImportPreviewResponse, ApiError, { file: File; prefix?: string }>({
    mutationFn: ({ file, prefix }) => apiClient.import.preview(file, prefix),
    onSuccess: () => {
      // No cache invalidation needed for preview
    },
  })
}

export function useImportApply() {
  const qc = useQueryClient()
  return useMutation<ImportApplyResponse, ApiError, ImportApplyRequest>({
    mutationFn: (data) => apiClient.import.apply(data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["routes"] })
      qc.invalidateQueries({ queryKey: ["backends"] })
      qc.invalidateQueries({ queryKey: ["status"] })
    },
  })
}

// ---------------------------------------------------------------------------
// Environments
// ---------------------------------------------------------------------------

export function useEnvironments() {
  return useQuery<Environment[], ApiError>({
    queryKey: ["environments"],
    queryFn: () => apiClient.environments.list(),
  })
}

export function useCreateEnvironment() {
  const qc = useQueryClient()
  return useMutation<Environment, ApiError, CreateEnvironmentRequest>({
    mutationFn: (data) => apiClient.environments.create(data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["environments"] })
    },
  })
}

export function useDeleteEnvironment() {
  const qc = useQueryClient()
  return useMutation<void, ApiError, string>({
    mutationFn: (id) => apiClient.environments.delete(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["environments"] })
    },
  })
}

export function usePromoteEnvironment() {
  const qc = useQueryClient()
  return useMutation<PromoteResponse, ApiError, { sourceId: string; targetId: string }>({
    mutationFn: ({ sourceId, targetId }) =>
      apiClient.environments.promote(sourceId, targetId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["environments"] })
    },
  })
}

// ---------------------------------------------------------------------------
// API Versions
// ---------------------------------------------------------------------------

export function useRouteVersions(routeId: string | undefined) {
  return useQuery<APIVersion[], ApiError>({
    queryKey: ["routes", routeId, "versions"],
    queryFn: () => apiClient.versions.list(routeId!),
    enabled: !!routeId,
  })
}

export function useCreateVersion(routeId: string) {
  const qc = useQueryClient()
  return useMutation<APIVersion, ApiError, CreateVersionRequest>({
    mutationFn: (data) => apiClient.versions.create(routeId, data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["routes", routeId, "versions"] })
    },
  })
}

export function useVersionDiff(routeId: string, vid: string, compareTo: string) {
  return useQuery<DiffResponse, ApiError>({
    queryKey: ["routes", routeId, "versions", vid, "diff", compareTo],
    queryFn: () => apiClient.versions.diff(routeId, vid, compareTo),
    enabled: !!vid && !!compareTo,
  })
}

// ---------------------------------------------------------------------------
// Canary
// ---------------------------------------------------------------------------

export function useCanaryConfig(routeId: string | undefined) {
  return useQuery<CanaryConfig | null, ApiError>({
    queryKey: ["routes", routeId, "canary"],
    queryFn: () => apiClient.canary.get(routeId!),
    enabled: !!routeId,
  })
}

export function useSetCanary(routeId: string) {
  const qc = useQueryClient()
  return useMutation<CanaryConfig, ApiError, SetCanaryRequest>({
    mutationFn: (data) => apiClient.canary.set(routeId, data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["routes", routeId, "canary"] })
    },
  })
}

export function useClearCanary(routeId: string) {
  const qc = useQueryClient()
  return useMutation<void, ApiError, void>({
    mutationFn: () => apiClient.canary.clear(routeId),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["routes", routeId, "canary"] })
    },
  })
}

// ---------------------------------------------------------------------------
// Billing
// ---------------------------------------------------------------------------

export function useBillingPlans() {
  return useQuery<BillingPlan[], ApiError>({
    queryKey: ["billing", "plans"],
    queryFn: () => apiClient.billing.plans(),
  })
}

export function useBillingSubscription() {
  return useQuery<BillingSubscription | null, ApiError>({
    queryKey: ["billing", "subscription"],
    queryFn: () => apiClient.billing.subscription(),
  })
}

export function useBillingUsage() {
  return useQuery<BillingUsage, ApiError>({
    queryKey: ["billing", "usage"],
    queryFn: () => apiClient.billing.usage(),
  })
}

export function useBillingAlerts() {
  return useQuery<BudgetAlert[], ApiError>({
    queryKey: ["billing", "alerts"],
    queryFn: () => apiClient.billing.alerts(),
  })
}

export function useCreateCheckout() {
  const qc = useQueryClient()
  return useMutation<{ checkout_url: string }, ApiError, string>({
    mutationFn: (planSlug) => apiClient.billing.subscribe(planSlug),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["billing", "subscription"] })
    },
  })
}

export function useGetPortalURL() {
  return useMutation<{ portal_url: string }, ApiError, void>({
    mutationFn: () => apiClient.billing.portal(),
  })
}

// ---------------------------------------------------------------------------
// Webhooks
// ---------------------------------------------------------------------------

export function useWebhookEndpoints(params?: PaginationParams) {
  return useQuery<PagedResponse<ClientWebhookEndpoint>, ApiError>({
    queryKey: ["webhooks", params],
    queryFn: () => apiClient.webhooks.list(params),
  })
}

export function useWebhookEndpoint(id: string | undefined) {
  return useQuery<ClientWebhookEndpoint, ApiError>({
    queryKey: ["webhooks", id],
    queryFn: () => apiClient.webhooks.get(id!),
    enabled: !!id,
  })
}

export function useWebhookDeliveries(
  id: string | undefined,
  params?: PaginationParams
) {
  return useQuery<PagedResponse<ClientWebhookDelivery>, ApiError>({
    queryKey: ["webhooks", id, "deliveries", params],
    queryFn: () => apiClient.webhooks.deliveries(id!, params),
    enabled: !!id,
  })
}

export function useCreateWebhookEndpoint() {
  const qc = useQueryClient()
  return useMutation<
    ClientWebhookEndpoint,
    ApiError,
    { url: string; events: string[]; description: string }
  >({
    mutationFn: (data) => apiClient.webhooks.create(data),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["webhooks"] })
    },
  })
}

export function useDeleteWebhookEndpoint() {
  const qc = useQueryClient()
  return useMutation<void, ApiError, string>({
    mutationFn: (id) => apiClient.webhooks.delete(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["webhooks"] })
    },
  })
}

// ---------------------------------------------------------------------------
// Audit Log
// ---------------------------------------------------------------------------

export function useAuditLog(params?: AuditListParams) {
  return useQuery<AuditListResponse, ApiError>({
    queryKey: ["audit", params],
    queryFn: () => apiClient.audit.list(params),
  })
}

// ---------------------------------------------------------------------------
// Request Logs
// ---------------------------------------------------------------------------

export function useRequestLogs(params?: RequestLogListParams) {
  return useQuery<RequestLogListResponse, ApiError>({
    queryKey: ["logs", params],
    queryFn: () => apiClient.logs.list(params),
  })
}

export function useRequestLog(id: string | undefined) {
  return useQuery<RequestLog, ApiError>({
    queryKey: ["logs", id],
    queryFn: () => apiClient.logs.get(id!),
    enabled: !!id,
  })
}

// ---------------------------------------------------------------------------
// Traffic Metrics
// ---------------------------------------------------------------------------

export function useTrafficMetrics(params?: TrafficMetricsParams) {
  return useQuery<TrafficMetrics, ApiError>({
    queryKey: ["traffic", "metrics", params],
    queryFn: () => apiClient.traffic.metrics(params),
  })
}

export function useTopRoutes(params?: TrafficMetricsParams) {
  return useQuery<TopRoute[], ApiError>({
    queryKey: ["traffic", "top-routes", params],
    queryFn: () => apiClient.traffic.topRoutes(params),
  })
}

// ---------------------------------------------------------------------------
// Insights
// ---------------------------------------------------------------------------

export function useInsights(params?: PaginationParams & { status?: string }) {
  return useQuery<Insight[], ApiError>({
    queryKey: ["insights", params],
    queryFn: () => apiClient.insights.list(params),
  })
}

export function useDismissInsight() {
  const qc = useQueryClient()
  return useMutation<void, ApiError, string>({
    mutationFn: (id) => apiClient.insights.dismiss(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["insights"] })
    },
  })
}

// ---------------------------------------------------------------------------
// Notifications
// ---------------------------------------------------------------------------

export function useNotifications(params?: NotificationListParams) {
  return useQuery<NotificationListResponse, ApiError>({
    queryKey: ["notifications", params],
    queryFn: async () => {
      try {
        return await apiClient.notifications.list(params)
      } catch (err) {
        if (err instanceof ApiError && err.status === 404) {
          return { data: [], has_more: false }
        }
        throw err
      }
    },
    refetchInterval: 30_000,
  })
}

export function useUnreadCount() {
  return useQuery<{ count: number }, ApiError>({
    queryKey: ["unread-count"],
    queryFn: async () => {
      try {
        return await apiClient.notifications.unreadCount()
      } catch (err) {
        if (err instanceof ApiError && err.status === 404) {
          return { count: 0 }
        }
        throw err
      }
    },
    refetchInterval: 15_000,
  })
}

export function useMarkRead() {
  const qc = useQueryClient()
  return useMutation<void, ApiError, string>({
    mutationFn: (id) => apiClient.notifications.markRead(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["notifications"] })
      qc.invalidateQueries({ queryKey: ["unread-count"] })
    },
  })
}

export function useMarkAllRead() {
  const qc = useQueryClient()
  return useMutation<void, ApiError, void>({
    mutationFn: () => apiClient.notifications.markAllRead(),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["notifications"] })
      qc.invalidateQueries({ queryKey: ["unread-count"] })
    },
  })
}

// ---------------------------------------------------------------------------
// Entity Search (Command Palette)
// ---------------------------------------------------------------------------

export interface SearchResult {
  type: "route" | "consumer" | "backend"
  id: string
  name: string
  subtitle?: string
  href: string
}

export function useSearchEntities(query: string) {
  const routesQuery = useQuery<RouteListResponse, ApiError>({
    queryKey: ["routes", { search: query }],
    queryFn: () => apiClient.routes.list({ limit: 50 }),
    enabled: query.length >= 2,
    staleTime: 30_000,
  })

  const consumersQuery = useQuery<ConsumerListResponse, ApiError>({
    queryKey: ["consumers", { search: query }],
    queryFn: () => apiClient.consumers.list({ limit: 50 }),
    enabled: query.length >= 2,
    staleTime: 30_000,
  })

  const backendsQuery = useQuery<BackendListResponse, ApiError>({
    queryKey: ["backends", { search: query }],
    queryFn: () => apiClient.backends.list({ limit: 50 }),
    enabled: query.length >= 2,
    staleTime: 30_000,
  })

  const lowerQuery = query.toLowerCase()

  const routes: SearchResult[] = (routesQuery.data?.data ?? [])
    .filter((r) => r.name.toLowerCase().includes(lowerQuery))
    .map((r) => ({
      type: "route" as const,
      id: r.id,
      name: r.name,
      subtitle: `v${r.version}`,
      href: `/routes/${r.id}`,
    }))

  const consumers: SearchResult[] = (consumersQuery.data?.data ?? [])
    .filter((c) => c.name.toLowerCase().includes(lowerQuery))
    .map((c) => ({
      type: "consumer" as const,
      id: c.id,
      name: c.name,
      href: `/consumers/${c.id}`,
    }))

  const backends: SearchResult[] = (backendsQuery.data?.data ?? [])
    .filter((b) => b.name.toLowerCase().includes(lowerQuery))
    .map((b) => ({
      type: "backend" as const,
      id: b.id,
      name: b.name,
      href: `/backends/${b.id}`,
    }))

  return {
    routes,
    consumers,
    backends,
    isLoading:
      routesQuery.isLoading || consumersQuery.isLoading || backendsQuery.isLoading,
  }
}

// ---------------------------------------------------------------------------
// Announcements
// ---------------------------------------------------------------------------

export function useActiveAnnouncements() {
  return useQuery<Announcement[], ApiError>({
    queryKey: ["announcements"],
    queryFn: async () => {
      try {
        return await apiClient.announcements.active()
      } catch (err) {
        if (err instanceof ApiError && err.status === 404) {
          return []
        }
        throw err
      }
    },
    refetchInterval: 60_000,
  })
}

export function useDismissAnnouncement() {
  const qc = useQueryClient()
  return useMutation<void, ApiError, string>({
    mutationFn: (id) => apiClient.announcements.dismiss(id),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ["announcements"] })
    },
  })
}
