"use client"

import { useCallback, useEffect, useMemo, useState } from "react"
import { useRouter } from "next/navigation"
import { Command } from "cmdk"
import { useAuthStore } from "@/lib/stores/auth-store"
import { useSearchEntities, type SearchResult } from "@/lib/api/hooks"
import { SIDEBAR_NAV } from "./sidebar-nav"
import { cn } from "@/lib/utils"
import {
  Clock,
  FileText,
  Plus,
  Route,
  Search,
  Server,
  Trash2,
  Users,
  Zap,
} from "lucide-react"

// ---------------------------------------------------------------------------
// Recent Searches (localStorage)
// ---------------------------------------------------------------------------

const STORAGE_KEY = "apiloom:recent-searches"
const MAX_RECENT = 5

interface RecentSearch {
  type: "route" | "consumer" | "backend"
  id: string
  name: string
  href: string
  timestamp: number
}

function loadRecent(): RecentSearch[] {
  if (typeof window === "undefined") return []
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    return raw ? (JSON.parse(raw) as RecentSearch[]) : []
  } catch {
    return []
  }
}

function saveRecent(items: RecentSearch[]) {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(items))
  } catch {
    // quota exceeded — silently ignore
  }
}

function addRecent(entry: Omit<RecentSearch, "timestamp">): RecentSearch[] {
  const existing = loadRecent().filter((r) => r.id !== entry.id)
  const updated = [{ ...entry, timestamp: Date.now() }, ...existing].slice(
    0,
    MAX_RECENT
  )
  saveRecent(updated)
  return updated
}

function clearRecent(): RecentSearch[] {
  saveRecent([])
  return []
}

// ---------------------------------------------------------------------------
// Icon helpers
// ---------------------------------------------------------------------------

const TYPE_ICONS = {
  route: Route,
  consumer: Users,
  backend: Server,
} as const

function EntityIcon({
  type,
  className,
}: {
  type: keyof typeof TYPE_ICONS
  className?: string
}) {
  const Icon = TYPE_ICONS[type]
  return <Icon className={className} />
}

// ---------------------------------------------------------------------------
// Shared styles
// ---------------------------------------------------------------------------

const GROUP_HEADING_CLS =
  "[&_[cmdk-group-heading]]:px-2 [&_[cmdk-group-heading]]:py-1.5 [&_[cmdk-group-heading]]:text-xs [&_[cmdk-group-heading]]:font-medium [&_[cmdk-group-heading]]:text-muted-foreground"

const ITEM_CLS = cn(
  "flex cursor-pointer items-center gap-3 rounded-md px-2 py-2 text-sm",
  "aria-selected:bg-accent aria-selected:text-accent-foreground",
  "text-foreground"
)

// ---------------------------------------------------------------------------
// Component
// ---------------------------------------------------------------------------

export function CommandPalette() {
  const [open, setOpen] = useState(false)
  const [query, setQuery] = useState("")
  const [recent, setRecent] = useState<RecentSearch[]>([])
  const router = useRouter()
  const user = useAuthStore((s) => s.user)
  const role = user?.role ?? "viewer"

  const navItems = useMemo(
    () => SIDEBAR_NAV.filter((item) => item.roles.includes(role)),
    [role]
  )

  const { routes, consumers, backends, isLoading } = useSearchEntities(query)
  const hasResults = routes.length > 0 || consumers.length > 0 || backends.length > 0
  const showSearch = query.length >= 2

  // Load recent on mount / open
  useEffect(() => {
    if (open) {
      setRecent(loadRecent())
      setQuery("")
    }
  }, [open])

  // Keyboard shortcut
  const handleKeyDown = useCallback((e: KeyboardEvent) => {
    if ((e.metaKey || e.ctrlKey) && e.key === "k") {
      e.preventDefault()
      setOpen((prev) => !prev)
    }
  }, [])

  useEffect(() => {
    document.addEventListener("keydown", handleKeyDown)
    return () => document.removeEventListener("keydown", handleKeyDown)
  }, [handleKeyDown])

  // Navigation
  function navigateTo(href: string) {
    router.push(href)
    setOpen(false)
  }

  function selectSearchResult(result: SearchResult) {
    const updated = addRecent({
      type: result.type,
      id: result.id,
      name: result.name,
      href: result.href,
    })
    setRecent(updated)
    navigateTo(result.href)
  }

  function selectRecent(item: RecentSearch) {
    navigateTo(item.href)
  }

  return (
    <>
      {/* Trigger button for header */}
      <button
        onClick={() => setOpen(true)}
        className="flex h-9 w-full max-w-sm items-center gap-2 rounded-md border border-input bg-background px-3 text-sm text-muted-foreground transition-colors hover:bg-accent hover:text-accent-foreground"
      >
        <Search className="size-4" />
        <span className="flex-1 text-left">Search...</span>
        <kbd className="pointer-events-none hidden h-5 select-none items-center gap-0.5 rounded border border-border bg-muted px-1.5 font-mono text-[10px] font-medium text-muted-foreground sm:flex">
          <span className="text-xs">&#x2318;</span>K
        </kbd>
      </button>

      {/* Command palette dialog */}
      {open && (
        <div className="fixed inset-0 z-50">
          <div
            className="fixed inset-0 bg-black/50 supports-backdrop-filter:backdrop-blur-xs"
            onClick={() => setOpen(false)}
          />
          <div className="fixed left-1/2 top-[20%] z-50 w-full max-w-lg -translate-x-1/2">
            <Command
              className="rounded-xl border border-border bg-popover text-popover-foreground shadow-2xl"
              label="Command Palette"
              shouldFilter={!showSearch}
            >
              <div className="flex items-center border-b border-border px-3">
                <Search className="size-4 shrink-0 text-muted-foreground" />
                <Command.Input
                  placeholder="Type a command or search..."
                  className="flex h-12 w-full bg-transparent py-3 pl-2 text-sm outline-none placeholder:text-muted-foreground"
                  autoFocus
                  value={query}
                  onValueChange={setQuery}
                />
              </div>
              <Command.List className="max-h-[300px] overflow-y-auto p-2">
                <Command.Empty className="py-6 text-center text-sm text-muted-foreground">
                  {isLoading ? "Searching..." : "No results found."}
                </Command.Empty>

                {/* Quick Actions — visible when no query */}
                {!showSearch && (
                  <Command.Group heading="Quick Actions" className={GROUP_HEADING_CLS}>
                    <Command.Item
                      value="Create Route"
                      onSelect={() => navigateTo("/routes?create=true")}
                      className={ITEM_CLS}
                    >
                      <Plus className="size-4 text-muted-foreground" />
                      Create Route
                    </Command.Item>
                    <Command.Item
                      value="Create Consumer"
                      onSelect={() => navigateTo("/consumers?create=true")}
                      className={ITEM_CLS}
                    >
                      <Plus className="size-4 text-muted-foreground" />
                      Create Consumer
                    </Command.Item>
                    <Command.Item
                      value="View Audit Log"
                      onSelect={() => navigateTo("/audit")}
                      className={ITEM_CLS}
                    >
                      <FileText className="size-4 text-muted-foreground" />
                      View Audit Log
                    </Command.Item>
                    <Command.Item
                      value="View Traffic"
                      onSelect={() => navigateTo("/traffic")}
                      className={ITEM_CLS}
                    >
                      <Zap className="size-4 text-muted-foreground" />
                      View Traffic
                    </Command.Item>
                  </Command.Group>
                )}

                {/* Recent Searches — visible when no query and recent exists */}
                {!showSearch && recent.length > 0 && (
                  <>
                    <Command.Separator className="my-2 h-px bg-border" />
                    <Command.Group
                      heading={
                        <span className="flex items-center justify-between">
                          Recent Searches
                          <button
                            type="button"
                            className="inline-flex items-center gap-1 text-[10px] text-muted-foreground hover:text-foreground"
                            onClick={(e) => {
                              e.stopPropagation()
                              setRecent(clearRecent())
                            }}
                          >
                            <Trash2 className="size-3" />
                            Clear
                          </button>
                        </span>
                      }
                      className={GROUP_HEADING_CLS}
                    >
                      {recent.map((item) => (
                        <Command.Item
                          key={`recent-${item.id}`}
                          value={`recent ${item.name}`}
                          onSelect={() => selectRecent(item)}
                          className={ITEM_CLS}
                        >
                          <EntityIcon
                            type={item.type}
                            className="size-4 text-muted-foreground"
                          />
                          <span className="flex-1 truncate">{item.name}</span>
                          <Clock className="size-3 text-muted-foreground" />
                        </Command.Item>
                      ))}
                    </Command.Group>
                  </>
                )}

                {/* Search Results — visible when query >= 2 chars */}
                {showSearch && hasResults && (
                  <>
                    {routes.length > 0 && (
                      <Command.Group heading="Routes" className={GROUP_HEADING_CLS}>
                        {routes.map((r) => (
                          <Command.Item
                            key={r.id}
                            value={r.name}
                            onSelect={() => selectSearchResult(r)}
                            className={ITEM_CLS}
                          >
                            <Route className="size-4 text-muted-foreground" />
                            <span className="flex-1 truncate">{r.name}</span>
                            {r.subtitle && (
                              <span className="text-xs text-muted-foreground">
                                {r.subtitle}
                              </span>
                            )}
                          </Command.Item>
                        ))}
                      </Command.Group>
                    )}

                    {consumers.length > 0 && (
                      <Command.Group heading="Consumers" className={GROUP_HEADING_CLS}>
                        {consumers.map((c) => (
                          <Command.Item
                            key={c.id}
                            value={c.name}
                            onSelect={() => selectSearchResult(c)}
                            className={ITEM_CLS}
                          >
                            <Users className="size-4 text-muted-foreground" />
                            <span className="flex-1 truncate">{c.name}</span>
                          </Command.Item>
                        ))}
                      </Command.Group>
                    )}

                    {backends.length > 0 && (
                      <Command.Group heading="Backends" className={GROUP_HEADING_CLS}>
                        {backends.map((b) => (
                          <Command.Item
                            key={b.id}
                            value={b.name}
                            onSelect={() => selectSearchResult(b)}
                            className={ITEM_CLS}
                          >
                            <Server className="size-4 text-muted-foreground" />
                            <span className="flex-1 truncate">{b.name}</span>
                          </Command.Item>
                        ))}
                      </Command.Group>
                    )}
                  </>
                )}

                {/* Navigation — always at bottom */}
                <Command.Separator className="my-2 h-px bg-border" />
                <Command.Group heading="Navigation" className={GROUP_HEADING_CLS}>
                  {navItems.map((item) => {
                    const Icon = item.icon
                    return (
                      <Command.Item
                        key={item.href}
                        value={item.label}
                        onSelect={() => navigateTo(item.href)}
                        className={ITEM_CLS}
                      >
                        <Icon className="size-4 text-muted-foreground" />
                        {item.label}
                      </Command.Item>
                    )
                  })}
                </Command.Group>
              </Command.List>
            </Command>
          </div>
        </div>
      )}
    </>
  )
}
