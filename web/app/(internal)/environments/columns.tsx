"use client"

import { type ColumnDef } from "@tanstack/react-table"
import { MoreHorizontal, ArrowUpRight, Trash2 } from "lucide-react"

import type { Environment } from "@/lib/api/types"
import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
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

// ---------------------------------------------------------------------------
// EnvironmentActions — row-level dropdown
// ---------------------------------------------------------------------------

interface EnvironmentActionsProps {
  env: Environment
  onPromote?: (env: Environment) => void
  onDelete?: (env: Environment) => void
  canWrite: boolean
}

function EnvironmentActions({
  env,
  onPromote,
  onDelete,
  canWrite,
}: EnvironmentActionsProps) {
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
        <DropdownMenuItem onClick={() => onPromote?.(env)}>
          <ArrowUpRight className="mr-2 h-3.5 w-3.5" />
          Promote
        </DropdownMenuItem>
        {!env.is_production && (
          <>
            <DropdownMenuSeparator />
            <DropdownMenuItem
              variant="destructive"
              onClick={() => onDelete?.(env)}
            >
              <Trash2 className="mr-2 h-3.5 w-3.5" />
              Delete
            </DropdownMenuItem>
          </>
        )}
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

// ---------------------------------------------------------------------------
// Column definitions factory
// ---------------------------------------------------------------------------

interface ColumnOptions {
  onPromote?: (env: Environment) => void
  onDelete?: (env: Environment) => void
  canWrite: boolean
}

export function createEnvironmentColumns({
  onPromote,
  onDelete,
  canWrite,
}: ColumnOptions): ColumnDef<Environment>[] {
  return [
    // Name with production badge
    {
      accessorKey: "name",
      header: ({ column }) => (
        <DataTableColumnHeader column={column} title="Name" />
      ),
      cell: ({ row }) => (
        <div className="flex items-center gap-2">
          <span className="font-medium">{row.original.name}</span>
          {row.original.is_production && (
            <Badge variant="warning">Production</Badge>
          )}
        </div>
      ),
    },
    // Description
    {
      accessorKey: "description",
      header: "Description",
      cell: ({ row }) => (
        <span className="text-sm text-muted-foreground">
          {row.original.description || "-"}
        </span>
      ),
    },
    // Route count
    {
      accessorKey: "route_count",
      header: ({ column }) => (
        <DataTableColumnHeader column={column} title="Routes" />
      ),
      cell: ({ row }) => (
        <Badge variant="outline">{row.original.route_count ?? 0}</Badge>
      ),
    },
    // Created
    {
      accessorKey: "created_at",
      header: ({ column }) => (
        <DataTableColumnHeader column={column} title="Created" />
      ),
      cell: ({ row }) => (
        <span className="text-sm text-muted-foreground">
          {formatRelativeTime(row.original.created_at)}
        </span>
      ),
    },
    // Actions
    {
      id: "actions",
      cell: ({ row }) => (
        <EnvironmentActions
          env={row.original}
          onPromote={onPromote}
          onDelete={onDelete}
          canWrite={canWrite}
        />
      ),
    },
  ]
}

export { EnvironmentActions, formatRelativeTime }
