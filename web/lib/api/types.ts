// ---------------------------------------------------------------------------
// API types mirroring OpenAPI spec at api/openapi/v1.yaml
// ---------------------------------------------------------------------------

// --- Pagination ---

export interface PagedResponse<T> {
  data: T[]
  next_cursor?: string
  has_more: boolean
}

export interface PaginationParams {
  cursor?: string
  limit?: number
}

// --- Error (RFC 7807) ---

export interface ProblemDetails {
  type: string
  title: string
  status: number
  detail: string
}

// --- Status ---

export interface DatabaseStatus {
  status: "healthy" | "unhealthy"
  latency_ms: number
}

export interface ResourceCounts {
  routes: number
  backends: number
  consumers: number
}

export interface StatusResponse {
  version: string
  uptime_seconds: number
  database: DatabaseStatus
  resources: ResourceCounts
}

// --- Route ---

export interface Route {
  id: string
  name: string
  version: number
  config: Record<string, unknown>
  metadata?: Record<string, unknown>
  checksum: string
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface CreateRouteRequest {
  name: string
  config: Record<string, unknown>
  metadata?: Record<string, unknown>
}

export interface UpdateRouteRequest {
  name: string
  config: Record<string, unknown>
  metadata?: Record<string, unknown>
}

export type RouteListResponse = PagedResponse<Route>

// --- Backend ---

export interface Backend {
  id: string
  name: string
  config: Record<string, unknown>
  metadata?: Record<string, unknown>
  created_at: string
  updated_at: string
}

export interface CreateBackendRequest {
  name: string
  config: Record<string, unknown>
  metadata?: Record<string, unknown>
}

export interface UpdateBackendRequest {
  name: string
  config: Record<string, unknown>
  metadata?: Record<string, unknown>
}

export type BackendListResponse = PagedResponse<Backend>

// --- Consumer ---

export interface Consumer {
  id: string
  name: string
  metadata?: Record<string, unknown>
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface CreateConsumerRequest {
  name: string
  metadata?: Record<string, unknown>
}

export interface UpdateConsumerRequest {
  name: string
  metadata?: Record<string, unknown>
}

export type ConsumerListResponse = PagedResponse<Consumer>

// --- API Key ---

export interface APIKey {
  id: string
  consumer_id: string
  key_prefix: string
  is_active: boolean
  deprecated_at?: string
  expires_at?: string
  last_used_at?: string
  rate_limit_override?: Record<string, unknown>
  created_at: string
}

export interface APIKeyCreateResponse {
  key: string
  api_key: APIKey
}

export type APIKeyListResponse = PagedResponse<APIKey>

// --- AI Model ---

export interface AIModel {
  id: string
  provider: string
  model_name: string
  display_name?: string
  input_price_per_token?: number
  output_price_per_token?: number
  capabilities?: string[]
  is_active: boolean
  weight: number
  created_at: string
  updated_at: string
}

export interface CreateAIModelRequest {
  provider: string
  model_name: string
  display_name?: string
  input_price_per_token?: number
  output_price_per_token?: number
  capabilities?: string[]
  weight?: number
}

export interface UpdateAIModelRequest {
  provider: string
  model_name: string
  display_name?: string
  input_price_per_token?: number
  output_price_per_token?: number
  capabilities?: string[]
  is_active?: boolean
  weight?: number
}

export type AIModelListResponse = PagedResponse<AIModel>

// --- Token Budget ---

export interface TokenBudget {
  id: string
  consumer_id?: string
  team?: string
  period: "hour" | "day" | "month"
  max_tokens?: number
  max_cost_usd?: number
  current_tokens: number
  current_cost_usd: number
  period_start: string
  enforcement: "hard" | "soft"
  created_at: string
  updated_at: string
}

export interface CreateTokenBudgetRequest {
  consumer_id?: string
  team?: string
  period: "hour" | "day" | "month"
  max_tokens?: number
  max_cost_usd?: number
  enforcement?: "hard" | "soft"
}

export interface UpdateTokenBudgetRequest {
  consumer_id?: string
  team?: string
  period: "hour" | "day" | "month"
  max_tokens?: number
  max_cost_usd?: number
  enforcement?: "hard" | "soft"
}

export type TokenBudgetListResponse = PagedResponse<TokenBudget>

// --- Published API (Client Catalog) ---

export interface PublishedAPI {
  id: string
  name: string
  description: string
  version: string
  category: string
  health_score: number // 0-100
  openapi_spec_url: string // URL to the OpenAPI spec JSON/YAML
  base_url: string
  is_free_tier: boolean
  rate_limit: string // e.g., "100 req/min"
  created_at: string
  updated_at: string
}

export type PublishedAPIListResponse = PagedResponse<PublishedAPI>

export interface Subscription {
  id: string
  api_id: string
  consumer_id: string
  tier: "free" | "pro" | "enterprise"
  status: "active" | "suspended" | "cancelled"
  created_at: string
}

export interface UsageSummary {
  api_id: string
  api_name: string
  total_requests: number
  error_count: number
  avg_latency_ms: number
  period: string // ISO date range
}

export interface ClientAPIKey {
  id: string
  key_prefix: string
  full_key?: string // only present on creation
  type: "test" | "production"
  is_active: boolean
  permissions?: string[] // null/undefined = unrestricted, non-empty = restricted scopes
  created_at: string
  last_used_at?: string
}

// --- Webhook ---

/** Known webhook event types — mirrors internal/webhook/types.go KnownEvents */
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

export interface ClientWebhookEndpoint {
  id: string
  url: string
  secret?: string // only present on creation
  events: string[]
  description: string
  active: boolean
  created_at: string
  updated_at: string
}

export interface ClientWebhookDelivery {
  id: string
  endpoint_id: string
  event: string
  status: "pending" | "success" | "failed"
  response_code?: number
  latency_ms: number
  attempts: number
  max_attempts: number
  last_attempted_at?: string
  created_at: string
}

// --- Billing ---

export interface BillingPlan {
  id: string
  name: string
  slug: string
  tier: string
  price_monthly: number
  request_limit: number
  rate_limit_rps: number
  features: Record<string, string>
}

export interface BillingSubscription {
  id: string
  plan: BillingPlan
  status: string
  current_period_start: string
  current_period_end: string
  stripe_customer_id: string
}

export interface BillingUsage {
  current_usage: number
  plan_limit: number
  daily_breakdown: { date: string; requests: number; errors: number }[]
  forecast: {
    estimated_total: number
    days_remaining: number
    daily_rate: number
    will_exceed_limit: boolean
  }
}

export interface BudgetAlert {
  id: string
  threshold: number
  notified_at: string | null
  period_start: string
}

// --- Organization ---

export interface Organization {
  id: string
  name: string
  slug: string
  billing_email: string
  logo_url?: string
  accent_color?: string
  created_at: string
  updated_at: string
}

export interface Team {
  id: string
  org_id: string
  name: string
  description: string
  created_at: string
}

export interface OrgMember {
  id: string
  org_id: string
  email: string
  name: string
  role: "owner" | "admin" | "member"
  status: "active" | "invited"
  invited_at: string
  joined_at?: string
}

// --- Import ---

export interface ImportRouteSpec {
  name: string
  config: Record<string, unknown>
  metadata?: Record<string, unknown>
}

export interface ImportBackendSpec {
  name: string
  config: Record<string, unknown>
  metadata?: Record<string, unknown>
}

export interface ImportPreviewResponse {
  routes: ImportRouteSpec[]
  backends: ImportBackendSpec[]
  warnings: string[]
}

export interface ImportApplyRequest {
  routes: ImportRouteSpec[]
  backends: ImportBackendSpec[]
  prefix?: string
}

export interface ImportApplyResponse {
  created: number
  skipped: number
}

// --- Environment ---

export interface Environment {
  id: string
  organization_id: string
  name: string
  slug: string
  description: string
  is_production: boolean
  sort_order: number
  route_count?: number
  created_at: string
  updated_at: string
}

export interface CreateEnvironmentRequest {
  name: string
  description?: string
  is_production?: boolean
  sort_order?: number
}

export interface PromoteRequest {
  target_environment_id: string
}

export interface PromoteResponse {
  routes_created: number
  routes_updated: number
  backends_created: number
  backends_updated: number
}

// --- API Version ---

export interface APIVersion {
  id: string
  route_id: string
  version_tag: string
  config: Record<string, unknown>
  changelog: string
  is_breaking: boolean
  created_at: string
  created_by: string
}

export interface ConfigDiff {
  added: string[]
  removed: string[]
  changed: { field: string; old_value: string; new_value: string }[]
}

export interface DiffResponse {
  diff: ConfigDiff
  migration_notes: string[]
  is_breaking: boolean
}

export interface CreateVersionRequest {
  version_tag: string
  config?: Record<string, unknown>
  changelog?: string
  created_by?: string
}

export interface CanaryConfig {
  route_id: string
  primary_version_id: string
  canary_version_id: string
  canary_weight: number
  created_at: string
  updated_at: string
}

export interface SetCanaryRequest {
  canary_version_id: string
  weight: number
}

// --- Audit ---

export interface AuditEntry {
  id: string
  timestamp: string
  actor_name: string
  actor_email: string
  action: string
  resource_type: string
  resource_name: string
  details?: string
  ip?: string
}

export type AuditListResponse = PagedResponse<AuditEntry>

export interface AuditListParams extends PaginationParams {
  search?: string
  action?: string
  resource_type?: string
  actor?: string
  start_date?: string
  end_date?: string
}

// --- Request Logs ---

export interface RequestLog {
  id: string
  timestamp: string
  method: string
  path: string
  status: number
  latency_ms: number
  route_id?: string
  route_name?: string
  consumer_id?: string
  consumer_name?: string
  request_size?: number
  response_size?: number
  request_id?: string
  ip?: string
  user_agent?: string
  request_headers?: Record<string, string>
  request_body?: unknown
  response_headers?: Record<string, string>
  response_body?: unknown
  error?: string
}

export type RequestLogListResponse = PagedResponse<RequestLog>

export interface RequestLogListParams extends PaginationParams {
  status?: string
  route_id?: string
  consumer_id?: string
  start_date?: string
  end_date?: string
}

// --- Traffic Metrics ---

export interface TrafficMetrics {
  total_requests: number
  error_rate: number
  avg_latency_ms: number
  p99_latency_ms: number
  requests_per_second: number
  time_series: Array<{
    timestamp: string
    requests: number
    errors: number
    latency_ms: number
  }>
}

export interface TrafficMetricsParams {
  route_id?: string
  consumer_id?: string
  period?: string
  start_date?: string
  end_date?: string
}

export interface TopRoute {
  route_id: string
  route_name: string
  request_count: number
  error_count: number
  avg_latency_ms: number
}

// --- Graph Query ---

export interface GraphQueryRequest {
  query: string
  context?: Record<string, unknown>
}

export interface GraphQueryResponse {
  answer: string
  sources?: string[]
}

// --- Notifications ---

export type NotificationCategory = "system" | "billing" | "security"
export type NotificationPriority = "low" | "medium" | "high" | "critical"

export interface Notification {
  id: string
  category: NotificationCategory
  priority: NotificationPriority
  title: string
  message: string
  read: boolean
  created_at: string
  action_url?: string
  action_label?: string
}

export type NotificationListResponse = PagedResponse<Notification>

export interface NotificationListParams extends PaginationParams {
  category?: NotificationCategory
}

// --- Announcements ---

export interface Announcement {
  id: string
  title: string
  message: string
  type: "info" | "warning" | "success"
  active: boolean
  created_at: string
  expires_at?: string
}

// --- Natural Language Interface ---

export type NLActionType =
  | "config_change"
  | "key_rotation"
  | "rate_limit_update"
  | "consumer_suspend"
  | "route_deploy"

export type NLRiskLevel = "low" | "medium" | "high"

export interface NLSuggestedAction {
  id: string
  label: string
  action_type: NLActionType
  payload: Record<string, unknown>
  undo_payload: Record<string, unknown>
  risk_level: NLRiskLevel
}

export interface NLQueryRequest {
  question: string
  context?: Record<string, string>
  turn_id?: string // omit on first turn, set on follow-up
}

export interface NLQueryResponse {
  answer: string
  query_type: "graph" | "metric" | "hybrid"
  confidence: number // 0.0 - 1.0
  sources?: string[]
  suggested_actions: NLSuggestedAction[]
  turn_id: string // UUID to use in follow-up queries
}

export interface NLActionExecuteRequest {
  action_id: string
  payload: Record<string, unknown>
}

export interface NLActionExecuteResponse {
  status: "queued" | "executed" | "failed"
  action_id: string
  message?: string
}

export interface NLQueryHistoryEntry {
  id: string
  question: string
  answer: NLQueryResponse
  created_at: string
}

export interface NLSavedQuery {
  id: string
  name: string
  question: string
  created_at: string
}

// --- Insights ---

export interface Insight {
  id: string
  org_id: string
  type: string
  severity: "info" | "warning" | "critical"
  title: string
  description: string
  recommendation: string
  action_url?: string
  node_id?: string
  node_type?: string
  created_at: string
}
