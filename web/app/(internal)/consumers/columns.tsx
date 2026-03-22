"use client"

import Link from "next/link"
import { type ColumnDef } from "@tanstack/react-table"
import { MoreHorizontal, Pencil, Trash2 } from "lucide-react"
import { formatDistanceToNow } from "date-fns"

import type { Consumer } from "@/lib/api/types"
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
// Column definitions for the Consumers DataTable
// ---------------------------------------------------------------------------

export function getConsumerColumns(opts: {
  canWrite: boolean
  onEdit: (consumer: Consumer) => void
  onDelete: (consumer: Consumer) => void
}): ColumnDef<Consumer>[] {
  const columns: ColumnDef<Consumer>[] = [
    {
      accessorKey: "name",
      header: ({ column }) => (
        <DataTableColumnHeader column={column} title="Name" />
      ),
      cell: ({ row }) => (
        <Link
          href={`/consumers/${row.original.id}`}
          className="font-medium text-primary hover:underline"
        >
          {row.getValue("name")}
        </Link>
      ),
    },
    {
      id: "plan",
      header: "Plan",
      cell: ({ row }) => {
        const plan = (row.original.metadata?.plan as string) ?? null
        if (!plan) return <span className="text-muted-foreground">--</span>
        return <Badge variant="secondary">{plan}</Badge>
      },
    },
    {
      accessorKey: "is_active",
      header: "Status",
      cell: ({ row }) => {
        const active = row.getValue("is_active") as boolean
        return (
          <StatusIndicator
            status={active ? "healthy" : "down"}
            label={active ? "Active" : "Inactive"}
            size="sm"
          />
        )
      },
    },
    {
      id: "keys",
      header: "Keys",
      cell: () => (
        <span className="text-muted-foreground">&mdash;</span>
      ),
    },
    {
      accessorKey: "created_at",
      header: ({ column }) => (
        <DataTableColumnHeader column={column} title="Created" />
      ),
      cell: ({ row }) => {
        const date = row.getValue("created_at") as string
        return (
          <span className="text-muted-foreground text-sm">
            {formatDistanceToNow(new Date(date), { addSuffix: true })}
          </span>
        )
      },
    },
  ]

  if (opts.canWrite) {
    columns.push({
      id: "actions",
      cell: ({ row }) => {
        const consumer = row.original
        return (
          <DropdownMenu>
            <DropdownMenuTrigger
              render={<Button variant="ghost" size="icon-xs" />}
            >
              <MoreHorizontal className="h-4 w-4" />
              <span className="sr-only">Actions</span>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem onClick={() => opts.onEdit(consumer)}>
                <Pencil />
                Edit
              </DropdownMenuItem>
              <DropdownMenuSeparator />
              <DropdownMenuItem
                variant="destructive"
                onClick={() => opts.onDelete(consumer)}
              >
                <Trash2 />
                Delete
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        )
      },
    })
  }

  return columns
}
