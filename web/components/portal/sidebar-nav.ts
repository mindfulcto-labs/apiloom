import type { LucideIcon } from "lucide-react"
import {
  LayoutDashboard,
  Route,
  Users,
  Activity,
  Brain,
  FileText,
  Shield,
  ShieldCheck,
  Puzzle,
  Layers,
  Network,
  Settings,
  Store,
  DollarSign,
  Workflow,
  CheckSquare,
  Link2,
  BarChart3,
  GitBranch,
  Grid3x3,
  Cpu,
  Bell,
  PanelTop,
  Server,
  ClipboardList,
  Tag,
  Flag,
} from "lucide-react"
import type { Role } from "@/lib/auth/types"

export type NavItem = {
  label: string
  href: string
  icon: LucideIcon
  roles: Role[]
  badge?: string
}

export type NavSection = {
  label: string
  items: NavItem[]
}

export const SIDEBAR_NAV: NavItem[] = [
  {
    label: "Dashboard",
    href: "/dashboard",
    icon: LayoutDashboard,
    roles: ["owner", "admin", "developer", "viewer"],
  },
  {
    label: "Traffic",
    href: "/traffic",
    icon: Activity,
    roles: ["owner", "admin", "developer", "viewer"],
  },
  {
    label: "Routes",
    href: "/routes",
    icon: Route,
    roles: ["owner", "admin", "developer"],
  },
  {
    label: "Environments",
    href: "/environments",
    icon: Layers,
    roles: ["owner", "admin", "developer"],
  },
  {
    label: "Consumers",
    href: "/consumers",
    icon: Users,
    roles: ["owner", "admin", "developer"],
  },
  {
    label: "Intelligence",
    href: "/intelligence",
    icon: Network,
    roles: ["owner", "admin", "developer"],
    badge: "Beta",
  },
  {
    label: "AI Gateway",
    href: "/ai-gateway",
    icon: Brain,
    roles: ["owner", "admin", "developer"],
    badge: "Beta",
  },
  {
    label: "Request Logs",
    href: "/logs",
    icon: FileText,
    roles: ["owner", "admin", "developer"],
  },
  {
    label: "Traces",
    href: "/observability/traces",
    icon: GitBranch,
    roles: ["owner", "admin", "developer"],
  },
  {
    label: "Heatmap",
    href: "/observability/heatmap",
    icon: Grid3x3,
    roles: ["owner", "admin", "developer"],
  },
  {
    label: "AI Observability",
    href: "/observability/ai",
    icon: Cpu,
    roles: ["owner", "admin", "developer"],
  },
  {
    label: "Alerts",
    href: "/observability/alerts",
    icon: Bell,
    roles: ["owner", "admin", "developer"],
  },
  {
    label: "Service Map",
    href: "/observability/service-map",
    icon: Network,
    roles: ["owner", "admin", "developer"],
  },
  {
    label: "Dashboards",
    href: "/observability/dashboards",
    icon: PanelTop,
    roles: ["owner", "admin", "developer"],
  },
  {
    label: "Audit Log",
    href: "/audit",
    icon: Shield,
    roles: ["owner", "admin"],
  },
  {
    label: "Marketplace",
    href: "/marketplace",
    icon: Store,
    roles: ["owner", "admin", "developer"],
  },
  {
    label: "Revenue",
    href: "/revenue",
    icon: DollarSign,
    roles: ["owner", "admin"],
  },
  {
    label: "Plugins",
    href: "/plugins",
    icon: Puzzle,
    roles: ["owner", "admin"],
  },
  {
    label: "API Canvas",
    href: "/canvas",
    icon: Workflow,
    roles: ["owner", "admin", "developer"],
    badge: "Beta",
  },
  {
    label: "Compliance",
    href: "/compliance",
    icon: ShieldCheck,
    roles: ["owner", "admin"],
  },
  {
    label: "Approval Queue",
    href: "/agents/approvals",
    icon: CheckSquare,
    roles: ["owner", "admin"],
  },
  {
    label: "A2A Policies",
    href: "/agents/a2a-policies",
    icon: Link2,
    roles: ["owner", "admin"],
  },
  {
    label: "Behavioral Profiles",
    href: "/agents/behavioral-profiles",
    icon: BarChart3,
    roles: ["owner", "admin"],
  },
  {
    label: "Federation",
    href: "/federation",
    icon: Server,
    roles: ["owner", "admin"],
  },
  {
    label: "Governance Scorecards",
    href: "/governance/scorecards",
    icon: ClipboardList,
    roles: ["owner", "admin"],
  },
  {
    label: "Naming Inconsistencies",
    href: "/governance/naming",
    icon: Tag,
    roles: ["owner", "admin"],
  },
  {
    label: "Settings",
    href: "/settings",
    icon: Settings,
    roles: ["owner", "admin"],
  },
  {
    label: "Feature Flags",
    href: "/settings/feature-flags",
    icon: Flag,
    roles: ["owner", "admin"],
  },
]

export const SIDEBAR_SECTIONS: NavSection[] = [
  {
    label: "Overview",
    items: [
      SIDEBAR_NAV.find((i) => i.label === "Dashboard")!,
      SIDEBAR_NAV.find((i) => i.label === "Traffic")!,
    ],
  },
  {
    label: "API Management",
    items: [
      SIDEBAR_NAV.find((i) => i.label === "Routes")!,
      SIDEBAR_NAV.find((i) => i.label === "Environments")!,
      SIDEBAR_NAV.find((i) => i.label === "Consumers")!,
      SIDEBAR_NAV.find((i) => i.label === "API Canvas")!,
    ],
  },
  {
    label: "Intelligence",
    items: [
      SIDEBAR_NAV.find((i) => i.label === "Intelligence")!,
      SIDEBAR_NAV.find((i) => i.label === "AI Gateway")!,
    ],
  },
  {
    label: "Observability",
    items: [
      SIDEBAR_NAV.find((i) => i.label === "Request Logs")!,
      SIDEBAR_NAV.find((i) => i.label === "Traces")!,
      SIDEBAR_NAV.find((i) => i.label === "Heatmap")!,
      SIDEBAR_NAV.find((i) => i.label === "AI Observability")!,
      SIDEBAR_NAV.find((i) => i.label === "Alerts")!,
      SIDEBAR_NAV.find((i) => i.label === "Service Map")!,
      SIDEBAR_NAV.find((i) => i.label === "Dashboards")!,
      SIDEBAR_NAV.find((i) => i.label === "Audit Log")!,
    ],
  },
  {
    label: "Platform",
    items: [
      SIDEBAR_NAV.find((i) => i.label === "Marketplace")!,
      SIDEBAR_NAV.find((i) => i.label === "Revenue")!,
      SIDEBAR_NAV.find((i) => i.label === "Plugins")!,
      SIDEBAR_NAV.find((i) => i.label === "Compliance")!,
      SIDEBAR_NAV.find((i) => i.label === "Federation")!,
    ],
  },
  {
    label: "Governance",
    items: [
      SIDEBAR_NAV.find((i) => i.label === "Governance Scorecards")!,
      SIDEBAR_NAV.find((i) => i.label === "Naming Inconsistencies")!,
    ],
  },
  {
    label: "Agents",
    items: [
      SIDEBAR_NAV.find((i) => i.label === "Approval Queue")!,
      SIDEBAR_NAV.find((i) => i.label === "A2A Policies")!,
      SIDEBAR_NAV.find((i) => i.label === "Behavioral Profiles")!,
    ],
  },
  {
    label: "System",
    items: [
      SIDEBAR_NAV.find((i) => i.label === "Settings")!,
      SIDEBAR_NAV.find((i) => i.label === "Feature Flags")!,
    ],
  },
]

export function getNavForRole(role: Role): NavSection[] {
  return SIDEBAR_SECTIONS.map((section) => ({
    ...section,
    items: section.items.filter((item) => item.roles.includes(role)),
  })).filter((section) => section.items.length > 0)
}
