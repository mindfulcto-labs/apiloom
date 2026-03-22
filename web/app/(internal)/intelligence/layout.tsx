"use client"

import Link from "next/link"
import { usePathname } from "next/navigation"
import { cn } from "@/lib/utils"
import { Network, GitCompare, Eye } from "lucide-react"

const TABS = [
  { href: "/intelligence", label: "Graph", icon: Network },
  { href: "/intelligence/drift", label: "Drift", icon: GitCompare },
  { href: "/intelligence/shadow", label: "Shadow APIs", icon: Eye },
] as const

export default function IntelligenceLayout({
  children,
}: {
  children: React.ReactNode
}) {
  const pathname = usePathname()

  return (
    <div className="space-y-4">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Apiloom Intelligence</h1>
        <p className="text-muted-foreground">
          API ecosystem intelligence and dependency analysis
        </p>
      </div>

      {/* Tab navigation */}
      <div className="flex gap-1 rounded-lg border border-border bg-muted/50 p-1">
        {TABS.map((tab) => {
          const isActive =
            tab.href === "/intelligence"
              ? pathname === "/intelligence"
              : pathname?.startsWith(tab.href)
          return (
            <Link
              key={tab.href}
              href={tab.href}
              className={cn(
                "flex items-center gap-1.5 rounded-md px-3 py-1.5 text-sm font-medium transition-colors",
                isActive
                  ? "bg-background text-foreground shadow-sm"
                  : "text-muted-foreground hover:text-foreground"
              )}
            >
              <tab.icon className="h-3.5 w-3.5" />
              {tab.label}
            </Link>
          )
        })}
      </div>

      {children}
    </div>
  )
}
