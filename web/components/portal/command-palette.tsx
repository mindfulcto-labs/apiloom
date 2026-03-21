"use client"

import { useCallback, useEffect, useState } from "react"
import { useRouter } from "next/navigation"
import { Command } from "cmdk"
import { useAuthStore } from "@/lib/stores/auth-store"
import { SIDEBAR_NAV } from "./sidebar-nav"
import { cn } from "@/lib/utils"
import { Plus, Search } from "lucide-react"

export function CommandPalette() {
  const [open, setOpen] = useState(false)
  const router = useRouter()
  const user = useAuthStore((s) => s.user)
  const role = user?.role ?? "viewer"

  const navItems = SIDEBAR_NAV.filter((item) => item.roles.includes(role))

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

  function navigateTo(href: string) {
    router.push(href)
    setOpen(false)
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
            >
              <div className="flex items-center border-b border-border px-3">
                <Search className="size-4 shrink-0 text-muted-foreground" />
                <Command.Input
                  placeholder="Type a command or search..."
                  className="flex h-12 w-full bg-transparent py-3 pl-2 text-sm outline-none placeholder:text-muted-foreground"
                  autoFocus
                />
              </div>
              <Command.List className="max-h-[300px] overflow-y-auto p-2">
                <Command.Empty className="py-6 text-center text-sm text-muted-foreground">
                  No results found.
                </Command.Empty>

                <Command.Group
                  heading="Navigation"
                  className="[&_[cmdk-group-heading]]:px-2 [&_[cmdk-group-heading]]:py-1.5 [&_[cmdk-group-heading]]:text-xs [&_[cmdk-group-heading]]:font-medium [&_[cmdk-group-heading]]:text-muted-foreground"
                >
                  {navItems.map((item) => {
                    const Icon = item.icon
                    return (
                      <Command.Item
                        key={item.href}
                        value={item.label}
                        onSelect={() => navigateTo(item.href)}
                        className={cn(
                          "flex cursor-pointer items-center gap-3 rounded-md px-2 py-2 text-sm",
                          "aria-selected:bg-primary/10 aria-selected:text-primary",
                          "text-foreground"
                        )}
                      >
                        <Icon className="size-4 text-muted-foreground" />
                        {item.label}
                      </Command.Item>
                    )
                  })}
                </Command.Group>

                <Command.Separator className="my-2 h-px bg-border" />

                <Command.Group
                  heading="Actions"
                  className="[&_[cmdk-group-heading]]:px-2 [&_[cmdk-group-heading]]:py-1.5 [&_[cmdk-group-heading]]:text-xs [&_[cmdk-group-heading]]:font-medium [&_[cmdk-group-heading]]:text-muted-foreground"
                >
                  <Command.Item
                    value="Create Route"
                    onSelect={() => navigateTo("/routes/new")}
                    className={cn(
                      "flex cursor-pointer items-center gap-3 rounded-md px-2 py-2 text-sm",
                      "aria-selected:bg-primary/10 aria-selected:text-primary",
                      "text-foreground"
                    )}
                  >
                    <Plus className="size-4 text-muted-foreground" />
                    Create Route
                  </Command.Item>
                  <Command.Item
                    value="Add Consumer"
                    onSelect={() => navigateTo("/consumers/new")}
                    className={cn(
                      "flex cursor-pointer items-center gap-3 rounded-md px-2 py-2 text-sm",
                      "aria-selected:bg-primary/10 aria-selected:text-primary",
                      "text-foreground"
                    )}
                  >
                    <Plus className="size-4 text-muted-foreground" />
                    Add Consumer
                  </Command.Item>
                </Command.Group>
              </Command.List>
            </Command>
          </div>
        </div>
      )}
    </>
  )
}
