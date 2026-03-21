"use client"

import { type ColumnDef } from "@tanstack/react-table"
import { Users, Zap, AlertTriangle } from "lucide-react"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog"
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
  SheetTrigger,
} from "@/components/ui/sheet"
import { toast } from "sonner"
import { Label } from "@/components/ui/label"
import {
  DataTable,
  DataTableColumnHeader,
} from "@/components/ui/data-table"
import { MetricCard } from "@/components/ui/metric-card"
import { StatusIndicator } from "@/components/ui/status-indicator"
import { LineChart, BarChart } from "@/components/ui/charts"

// -- Mock data for Charts -----------------------------------------------------

const mockTrafficData = [
  { day: "Mon", requests: 12400, errors: 45 },
  { day: "Tue", requests: 14200, errors: 62 },
  { day: "Wed", requests: 13800, errors: 38 },
  { day: "Thu", requests: 15600, errors: 71 },
  { day: "Fri", requests: 16200, errors: 55 },
  { day: "Sat", requests: 9800, errors: 22 },
  { day: "Sun", requests: 8400, errors: 18 },
]

// -- Mock data for DataTable --------------------------------------------------

type Route = {
  name: string
  method: string
  path: string
  status: string
  latency: string
}

const mockRoutes: Route[] = [
  { name: "Get Users", method: "GET", path: "/api/users", status: "healthy", latency: "12ms" },
  { name: "Create Order", method: "POST", path: "/api/orders", status: "healthy", latency: "45ms" },
  { name: "Auth Token", method: "POST", path: "/api/auth/token", status: "degraded", latency: "230ms" },
  { name: "Get Products", method: "GET", path: "/api/products", status: "healthy", latency: "18ms" },
  { name: "Webhook", method: "POST", path: "/api/webhooks", status: "down", latency: "—" },
]

const routeColumns: ColumnDef<Route>[] = [
  {
    accessorKey: "name",
    header: ({ column }) => (
      <DataTableColumnHeader column={column} title="Name" />
    ),
  },
  {
    accessorKey: "method",
    header: "Method",
    cell: ({ row }) => (
      <Badge variant="outline">{row.getValue("method")}</Badge>
    ),
  },
  {
    accessorKey: "path",
    header: ({ column }) => (
      <DataTableColumnHeader column={column} title="Path" />
    ),
    cell: ({ row }) => (
      <code className="font-mono text-xs">{row.getValue("path")}</code>
    ),
  },
  {
    accessorKey: "status",
    header: "Status",
  },
  {
    accessorKey: "latency",
    header: ({ column }) => (
      <DataTableColumnHeader column={column} title="P99 Latency" />
    ),
  },
]

export default function DashboardPage() {
  return (
    <div className="min-h-screen bg-background p-8">
      <div className="mx-auto max-w-4xl space-y-8">
        <div>
          <h1 className="text-3xl font-bold text-foreground">
            FlexGateway Design System
          </h1>
          <p className="mt-2 text-muted-foreground">
            Component preview — dark-first theme with #326CE5 accent
          </p>
        </div>

        {/* Buttons */}
        <Card>
          <CardHeader>
            <CardTitle>Buttons</CardTitle>
            <CardDescription>All button variants</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="flex flex-wrap gap-3">
              <Button>Primary</Button>
              <Button variant="secondary">Secondary</Button>
              <Button variant="outline">Outline</Button>
              <Button variant="ghost">Ghost</Button>
              <Button variant="destructive">Destructive</Button>
              <Button variant="ghost-destructive">Ghost Destructive</Button>
              <Button variant="link">Link</Button>
            </div>
          </CardContent>
        </Card>

        {/* Badges */}
        <Card>
          <CardHeader>
            <CardTitle>Badges</CardTitle>
            <CardDescription>Status variants for gateway health states</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="flex flex-wrap gap-3">
              <Badge>Default</Badge>
              <Badge variant="secondary">Secondary</Badge>
              <Badge variant="outline">Outline</Badge>
              <Badge variant="destructive">Destructive</Badge>
              <Badge variant="success">Healthy</Badge>
              <Badge variant="warning">Degraded</Badge>
              <Badge variant="error">Down</Badge>
              <Badge variant="info">Info</Badge>
            </div>
          </CardContent>
        </Card>

        {/* Input & Select */}
        <Card>
          <CardHeader>
            <CardTitle>Form Controls</CardTitle>
            <CardDescription>Input and select components</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="grid gap-4 sm:grid-cols-2">
              <div className="grid gap-2">
                <Label htmlFor="api-name">API Name</Label>
                <Input id="api-name" placeholder="Enter API name..." />
              </div>
              <div className="grid gap-2">
                <Label htmlFor="env">Environment</Label>
                <Select>
                  <SelectTrigger id="env">
                    <SelectValue placeholder="Select environment" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="production">Production</SelectItem>
                    <SelectItem value="staging">Staging</SelectItem>
                    <SelectItem value="development">Development</SelectItem>
                  </SelectContent>
                </Select>
              </div>
            </div>
          </CardContent>
        </Card>

        {/* Dialog & Sheet */}
        <Card>
          <CardHeader>
            <CardTitle>Overlays</CardTitle>
            <CardDescription>Dialog and sheet components</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="flex gap-3">
              <Dialog>
                <DialogTrigger render={<Button variant="outline" />}>
                  Open Dialog
                </DialogTrigger>
                <DialogContent>
                  <DialogHeader>
                    <DialogTitle>Confirm Action</DialogTitle>
                    <DialogDescription>
                      This is a sample dialog for the FlexGateway portal.
                    </DialogDescription>
                  </DialogHeader>
                  <div className="flex justify-end gap-2 pt-4">
                    <Button variant="outline">Cancel</Button>
                    <Button>Confirm</Button>
                  </div>
                </DialogContent>
              </Dialog>

              <Sheet>
                <SheetTrigger render={<Button variant="outline" />}>
                  Open Sheet
                </SheetTrigger>
                <SheetContent>
                  <SheetHeader>
                    <SheetTitle>API Details</SheetTitle>
                    <SheetDescription>
                      Slide-out panel for detailed views.
                    </SheetDescription>
                  </SheetHeader>
                  <div className="py-4">
                    <p className="text-sm text-muted-foreground">
                      Sheet content goes here.
                    </p>
                  </div>
                </SheetContent>
              </Sheet>

              <Button
                variant="outline"
                onClick={() => toast.success("Gateway deployed successfully")}
              >
                Show Toast
              </Button>
            </div>
          </CardContent>
        </Card>

        {/* Typography */}
        <Card>
          <CardHeader>
            <CardTitle>Typography</CardTitle>
            <CardDescription>Inter + JetBrains Mono</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-3">
              <p className="text-foreground">
                Body text in Inter — the quick brown fox jumps over the lazy dog.
              </p>
              <p className="text-muted-foreground">
                Muted text for secondary information and descriptions.
              </p>
              <code className="rounded bg-muted px-2 py-1 font-mono text-sm text-foreground">
                const gateway = new FlexGateway()
              </code>
            </div>
          </CardContent>
        </Card>

        {/* Metric Cards */}
        <Card>
          <CardHeader>
            <CardTitle>Metric Cards</CardTitle>
            <CardDescription>Dashboard KPI display</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              <MetricCard
                title="Requests / sec"
                value="12,847"
                trend={{ value: 12.5, direction: "up" }}
                description="vs last hour"
                icon={Zap}
              />
              <MetricCard
                title="Active Consumers"
                value={342}
                trend={{ value: -2.1, direction: "down" }}
                description="vs yesterday"
                icon={Users}
              />
              <MetricCard
                title="Error Rate"
                value="0.03%"
                trend={{ value: 0, direction: "flat" }}
                description="last 24h"
                icon={AlertTriangle}
              />
            </div>
          </CardContent>
        </Card>

        {/* Status Indicators */}
        <Card>
          <CardHeader>
            <CardTitle>Status Indicators</CardTitle>
            <CardDescription>Health state display for routes and backends</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="flex flex-wrap gap-6">
              <StatusIndicator status="healthy" label="Healthy" />
              <StatusIndicator status="degraded" label="Degraded" />
              <StatusIndicator status="down" label="Down" />
              <StatusIndicator status="unknown" label="Unknown" />
              <StatusIndicator status="healthy" label="Small" size="sm" />
            </div>
          </CardContent>
        </Card>

        {/* DataTable */}
        <Card>
          <CardHeader>
            <CardTitle>DataTable</CardTitle>
            <CardDescription>Sortable, filterable route list</CardDescription>
          </CardHeader>
          <CardContent>
            <DataTable
              columns={routeColumns}
              data={mockRoutes}
              searchKey="name"
              searchPlaceholder="Filter routes..."
            />
          </CardContent>
        </Card>

        {/* Charts */}
        <Card>
          <CardHeader>
            <CardTitle>Charts</CardTitle>
            <CardDescription>Line and bar chart variants with dark theme</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="grid gap-6 lg:grid-cols-2">
              <div>
                <p className="mb-2 text-sm font-medium text-muted-foreground">
                  Traffic (Line Chart)
                </p>
                <LineChart
                  data={mockTrafficData}
                  dataKeys={["requests", "errors"]}
                  xAxisKey="day"
                  height={250}
                  labels={{ requests: "Requests", errors: "Errors" }}
                />
              </div>
              <div>
                <p className="mb-2 text-sm font-medium text-muted-foreground">
                  Traffic (Bar Chart)
                </p>
                <BarChart
                  data={mockTrafficData}
                  dataKeys={["requests"]}
                  xAxisKey="day"
                  height={250}
                  labels={{ requests: "Requests" }}
                />
              </div>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  )
}
