import { BookOpen, Key, BarChart3, Building2, Webhook, Rocket } from "lucide-react"
import type { NavItem } from "@/components/portal/sidebar-nav"

export const CLIENT_SIDEBAR_NAV: NavItem[] = [
  {
    label: "Catalog",
    href: "/catalog",
    icon: BookOpen,
    roles: ["client"],
  },
  {
    label: "My Keys",
    href: "/keys",
    icon: Key,
    roles: ["client"],
  },
  {
    label: "Usage",
    href: "/usage",
    icon: BarChart3,
    roles: ["client"],
  },
  {
    label: "Organization",
    href: "/org",
    icon: Building2,
    roles: ["client"],
  },
  {
    label: "Webhooks",
    href: "/webhooks",
    icon: Webhook,
    roles: ["client"],
  },
  {
    label: "Getting Started",
    href: "/getting-started",
    icon: Rocket,
    roles: ["client"],
  },
]
