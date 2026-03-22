"use client"

import { type ColumnDef } from "@tanstack/react-table"
import Link from "next/link"
import { MoreHorizontal, Pencil, Trash2 } from "lucide-react"

import type { Route } from "@/lib/api/types"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { StatusIndicator } from "@/components/ui/status-indicator"
import { DataTableColumnHeader } from "@/components/ui/data-table"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

function formatRelativeTime(dateStr: string): string {
  const now = Date.now()
  const then = new Date(dateStr).getTime()
  const diff = now - then
  const seconds = Math.floor(diff / 1000)
  if (seconds < 60) return "just now"
  const minutes = Math.floor(seconds / 60)
  if (minutes < 60) return `${minutes}m ago`
  const hours = Math.floor(minutes / 60)
  if (hours < 24) return `${hours}h ago`
  const days = Math.floor(hours / 24)
  return `${days}d ago`
}

function extractEndpoint(config: Record<string, unknown>): {
  method: string
  path: string
} {
  const method =
    typeof config.method === "string" ? config.method.toUpperCase() : "GET"
  const path = typeof config.endpoint === "string" ? config.endpoint : "/"
  return { method, path }
}

const METHOD_VARIANT: Record<string, "default" | "secondary" | "info" | "warning" | "success" | "error"> = {
  GET: "info",
  POST: "success",
  PUT: "warning",
  PATCH: "warning",
  DELETE: "error",
}

// ---------------------------------------------------------------------------
// RouteActions — row-level dropdown
// ---------------------------------------------------------------------------

interface RouteActionsProps {
  route: Route
  onEdit?: (route: Route) => void
  onDelete?: (route: Route) => void
  canWrite: boolean
}

function RouteActions({ route, onEdit, onDelete, canWrite }: RouteActionsProps) {
  if (!canWrite) return null

  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={<Button variant="ghost" size="icon-sm" />}
      >
        <MoreHorizontal className="h-4 w-4" />
        <span className="sr-only">Actions</span>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        <DropdownMenuItem onClick={() => onEdit?.(route)}>
          <Pencil className="mr-2 h-3.5 w-3.5" />
          Edit
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem
          variant="destructive"
          onClick={() => onDelete?.(route)}
        >
          <Trash2 className="mr-2 h-3.5 w-3.5" />
          Delete
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

// ---------------------------------------------------------------------------
// Column definitions factory
// ---------------------------------------------------------------------------

interface ColumnOptions {
  onEdit?: (route: Route) => void
  onDelete?: (route: Route) => void
  canWrite: boolean
}

function createRouteColumns({
  onEdit,
  onDelete,
  canWrite,
}: ColumnOptions): ColumnDef<Route>[] {
  const columns: ColumnDef<Route>[] = [
    // Checkbox for row selection
    {
      id: "select",
      header: ({ table }) => (
        <input
          type="checkbox"
          className="h-4 w-4 rounded border-border accent-primary"
          checked={table.getIsAllPageRowsSelected()}
          onChange={(e) => table.toggleAllPageRowsSelected(e.target.checked)}
          aria-label="Select all"
        />
      ),
      cell: ({ row }) => (
        <input
          type="checkbox"
          className="h-4 w-4 rounded border-border accent-primary"
          checked={row.getIsSelected()}
          onChange={(e) => row.toggleSelected(e.target.checked)}
          aria-label="Select row"
        />
      ),
      enableSorting: false,
      enableColumnFilter: false,
    },
    // Name — sortable, links to detail
    {
      accessorKey: "name",
      header: ({ column }) => (
        <DataTableColumnHeader column={column} title="Name" />
      ),
      cell: ({ row }) => (
        <Link
          href={`/routes/${row.original.id}`}
          className="font-medium text-primary hover:underline"
        >
          {row.original.name}
        </Link>
      ),
    },
    // Method + Endpoint
    {
      id: "endpoint",
      header: "Endpoint",
      cell: ({ row }) => {
        const { method, path } = extractEndpoint(row.original.config)
        return (
          <div className="flex items-center gap-2">
            <Badge variant={METHOD_VARIANT[method] ?? "secondary"}>
              {method}
            </Badge>
            <code className="text-xs font-mono text-muted-foreground">
              {path}
            </code>
          </div>
        )
      },
    },
    // Version
    {
      accessorKey: "version",
      header: "Version",
      cell: ({ row }) => (
        <Badge variant="outline">v{row.original.version}</Badge>
      ),
    },
    // Status
    {
      accessorKey: "is_active",
      header: "Status",
      cell: ({ row }) => (
        <StatusIndicator
          status={row.original.is_active ? "healthy" : "down"}
          label={row.original.is_active ? "Active" : "Inactive"}
          size="sm"
        />
      ),
    },
    // Updated
    {
      accessorKey: "updated_at",
      header: ({ column }) => (
        <DataTableColumnHeader column={column} title="Updated" />
      ),
      cell: ({ row }) => (
        <span className="text-sm text-muted-foreground">
          {formatRelativeTime(row.original.updated_at)}
        </span>
      ),
    },
    // Actions
    {
      id: "actions",
      cell: ({ row }) => (
        <RouteActions
          route={row.original}
          onEdit={onEdit}
          onDelete={onDelete}
          canWrite={canWrite}
        />
      ),
    },
  ]

  return columns
}

export { createRouteColumns, RouteActions, formatRelativeTime, extractEndpoint }
