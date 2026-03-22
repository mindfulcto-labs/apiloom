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
} from "lucide-react"
import type { Role } from "@/lib/auth/types"

export type NavItem = {
  label: string
  href: string
  icon: LucideIcon
  roles: Role[]
  badge?: string
}

export const SIDEBAR_NAV: NavItem[] = [
  {
    label: "Dashboard",
    href: "/dashboard",
    icon: LayoutDashboard,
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
    label: "Traffic",
    href: "/traffic",
    icon: Activity,
    roles: ["owner", "admin", "developer", "viewer"],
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
    label: "Audit Log",
    href: "/audit",
    icon: Shield,
    roles: ["owner", "admin"],
  },
  {
    label: "Compliance",
    href: "/compliance",
    icon: ShieldCheck,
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
    label: "Settings",
    href: "/settings",
    icon: Settings,
    roles: ["owner", "admin"],
  },
]
