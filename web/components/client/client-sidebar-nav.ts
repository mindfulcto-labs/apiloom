import { BookOpen, Key, BarChart3, Rocket } from "lucide-react"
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
    label: "Getting Started",
    href: "/getting-started",
    icon: Rocket,
    roles: ["client"],
  },
]
