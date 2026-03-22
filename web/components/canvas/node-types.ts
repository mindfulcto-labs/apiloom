import {
  Monitor,
  Shield,
  Route,
  Server,
  Puzzle,
  Layers,
} from "lucide-react"
import type { LucideIcon } from "lucide-react"

export type ApiNodeType =
  | "client"
  | "gateway"
  | "route"
  | "backend"
  | "plugin"
  | "middleware"

export type NodeTypeConfig = {
  type: ApiNodeType
  label: string
  icon: LucideIcon
  color: string
  borderColor: string
  bgColor: string
  defaultData: {
    label: string
    status: "healthy" | "degraded" | "down"
    config: Record<string, unknown>
  }
}

export const NODE_TYPE_CONFIG: Record<ApiNodeType, NodeTypeConfig> = {
  client: {
    type: "client",
    label: "Client",
    icon: Monitor,
    color: "text-blue-600",
    borderColor: "border-l-blue-500",
    bgColor: "bg-blue-50 dark:bg-blue-950/30",
    defaultData: {
      label: "API Client",
      status: "healthy",
      config: { protocol: "HTTPS", timeout: 30000 },
    },
  },
  gateway: {
    type: "gateway",
    label: "Gateway",
    icon: Shield,
    color: "text-purple-600",
    borderColor: "border-l-purple-500",
    bgColor: "bg-purple-50 dark:bg-purple-950/30",
    defaultData: {
      label: "API Gateway",
      status: "healthy",
      config: { maxConnections: 1000, rateLimitRps: 500 },
    },
  },
  route: {
    type: "route",
    label: "Route",
    icon: Route,
    color: "text-emerald-600",
    borderColor: "border-l-emerald-500",
    bgColor: "bg-emerald-50 dark:bg-emerald-950/30",
    defaultData: {
      label: "/api/v1/resource",
      status: "healthy",
      config: { method: "GET", path: "/api/v1/resource" },
    },
  },
  backend: {
    type: "backend",
    label: "Backend",
    icon: Server,
    color: "text-amber-600",
    borderColor: "border-l-amber-500",
    bgColor: "bg-amber-50 dark:bg-amber-950/30",
    defaultData: {
      label: "Backend Service",
      status: "healthy",
      config: { url: "https://api.example.com", timeout: 5000 },
    },
  },
  plugin: {
    type: "plugin",
    label: "Plugin",
    icon: Puzzle,
    color: "text-rose-600",
    borderColor: "border-l-rose-500",
    bgColor: "bg-rose-50 dark:bg-rose-950/30",
    defaultData: {
      label: "Auth Plugin",
      status: "healthy",
      config: { type: "jwt", issuer: "apiloom" },
    },
  },
  middleware: {
    type: "middleware",
    label: "Middleware",
    icon: Layers,
    color: "text-cyan-600",
    borderColor: "border-l-cyan-500",
    bgColor: "bg-cyan-50 dark:bg-cyan-950/30",
    defaultData: {
      label: "Rate Limiter",
      status: "healthy",
      config: { windowMs: 60000, maxRequests: 100 },
    },
  },
}

export const ALL_NODE_TYPES = Object.keys(NODE_TYPE_CONFIG) as ApiNodeType[]

export const EDGE_STYLES = {
  default: {
    stroke: "#94a3b8",
    strokeWidth: 2,
    animated: true,
  },
  active: {
    stroke: "#3b82f6",
    strokeWidth: 2,
    animated: true,
  },
  error: {
    stroke: "#ef4444",
    strokeWidth: 2,
    animated: false,
  },
}
