import { create } from "zustand"

// ---------------------------------------------------------------------------
// Gateway settings — mock store for demo
// ---------------------------------------------------------------------------

export interface GatewaySettings {
  general: {
    gateway_name: string
    gateway_url: string
    environment: "production" | "staging" | "development"
    log_level: "debug" | "info" | "warn" | "error"
    request_timeout_ms: number
    max_request_body_size: string
    enable_compression: boolean
    maintenance_mode: boolean
  }
  security: {
    cors_enabled: boolean
    cors_allowed_origins: string[]
    cors_allowed_methods: string[]
    rate_limit_enabled: boolean
    rate_limit_requests_per_minute: number
    rate_limit_burst_size: number
    tls_min_version: "1.2" | "1.3"
    hsts_enabled: boolean
    hsts_max_age: number
    ip_allowlist_enabled: boolean
    ip_allowlist: string[]
  }
  notifications: {
    email_alerts_enabled: boolean
    alert_email: string
    webhook_url: string
    alert_on_error_rate: boolean
    error_rate_threshold: number
    alert_on_high_latency: boolean
    latency_threshold_ms: number
    alert_on_downtime: boolean
    daily_digest: boolean
  }
  api: {
    api_version: string
    pagination_default_limit: number
    pagination_max_limit: number
    enable_graphql_playground: boolean
    enable_request_logging: boolean
    log_retention_days: number
    enable_metrics_endpoint: boolean
    metrics_path: string
  }
}

const DEFAULT_SETTINGS: GatewaySettings = {
  general: {
    gateway_name: "FlexGateway Production",
    gateway_url: "https://api.flexgateway.io",
    environment: "production",
    log_level: "info",
    request_timeout_ms: 30000,
    max_request_body_size: "10MB",
    enable_compression: true,
    maintenance_mode: false,
  },
  security: {
    cors_enabled: true,
    cors_allowed_origins: ["https://app.flexgateway.io", "https://docs.flexgateway.io"],
    cors_allowed_methods: ["GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"],
    rate_limit_enabled: true,
    rate_limit_requests_per_minute: 1000,
    rate_limit_burst_size: 50,
    tls_min_version: "1.2",
    hsts_enabled: true,
    hsts_max_age: 31536000,
    ip_allowlist_enabled: false,
    ip_allowlist: [],
  },
  notifications: {
    email_alerts_enabled: true,
    alert_email: "ops@flexgateway.io",
    webhook_url: "",
    alert_on_error_rate: true,
    error_rate_threshold: 5,
    alert_on_high_latency: true,
    latency_threshold_ms: 2000,
    alert_on_downtime: true,
    daily_digest: true,
  },
  api: {
    api_version: "v1",
    pagination_default_limit: 25,
    pagination_max_limit: 100,
    enable_graphql_playground: false,
    enable_request_logging: true,
    log_retention_days: 30,
    enable_metrics_endpoint: true,
    metrics_path: "/metrics",
  },
}

interface SettingsState {
  settings: GatewaySettings
  isDirty: boolean
  updateSection: <K extends keyof GatewaySettings>(
    section: K,
    values: Partial<GatewaySettings[K]>
  ) => void
  replaceSettings: (settings: GatewaySettings) => void
  resetToDefaults: () => void
  markClean: () => void
}

export const useSettingsStore = create<SettingsState>((set, get) => ({
  settings: DEFAULT_SETTINGS,
  isDirty: false,

  updateSection: (section, values) => {
    set({
      settings: {
        ...get().settings,
        [section]: { ...get().settings[section], ...values },
      },
      isDirty: true,
    })
  },

  replaceSettings: (settings) => {
    set({ settings, isDirty: true })
  },

  resetToDefaults: () => {
    set({ settings: DEFAULT_SETTINGS, isDirty: true })
  },

  markClean: () => {
    set({ isDirty: false })
  },
}))

export { DEFAULT_SETTINGS }
