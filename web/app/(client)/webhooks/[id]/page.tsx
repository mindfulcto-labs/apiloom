"use client"

import { use } from "react"
import Link from "next/link"
import { formatDistanceToNow } from "date-fns"
import { ArrowLeft, Inbox, Loader2, AlertCircle } from "lucide-react"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { useWebhookEndpoint, useWebhookDeliveries } from "@/lib/api/hooks"

// ---------------------------------------------------------------------------
// Status badge helper
// ---------------------------------------------------------------------------

function DeliveryStatusBadge({
  status,
}: {
  status: "pending" | "success" | "failed"
}) {
  const variant =
    status === "success"
      ? "success"
      : status === "failed"
        ? "destructive"
        : "warning"
  return <Badge variant={variant}>{status}</Badge>
}

// ---------------------------------------------------------------------------
// Webhook detail page
// ---------------------------------------------------------------------------

export default function WebhookDetailPage({
  params,
}: {
  params: Promise<{ id: string }>
}) {
  const { id } = use(params)
  const {
    data: endpoint,
    isLoading: endpointLoading,
    error: endpointError,
  } = useWebhookEndpoint(id)
  const { data: deliveriesData, isLoading: deliveriesLoading } =
    useWebhookDeliveries(id)

  const deliveries = deliveriesData?.data ?? []

  if (endpointLoading) {
    return (
      <div className="flex items-center justify-center py-24">
        <Loader2 className="size-6 animate-spin text-muted-foreground" />
      </div>
    )
  }

  if (endpointError) {
    return (
      <div className="space-y-6">
        <Link
          href="/webhooks"
          className="inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground"
        >
          <ArrowLeft className="size-4" />
          Back to Webhooks
        </Link>
        <div className="flex flex-col items-center justify-center gap-3 py-24">
          <AlertCircle className="size-8 text-destructive" />
          <p className="text-sm text-muted-foreground">
            Failed to load webhook endpoint.
          </p>
          <p className="text-xs text-muted-foreground font-mono">
            {endpointError.message}
          </p>
          <Link href="/webhooks">
            <Button variant="outline">Go Back</Button>
          </Link>
        </div>
      </div>
    )
  }

  if (!endpoint) {
    return (
      <div className="space-y-6">
        <Link
          href="/webhooks"
          className="inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground"
        >
          <ArrowLeft className="size-4" />
          Back to Webhooks
        </Link>
        <Card>
          <CardContent className="flex flex-col items-center gap-4 py-12">
            <p className="text-sm text-muted-foreground">
              Webhook endpoint not found.
            </p>
            <Link href="/webhooks">
              <Button variant="outline">Go Back</Button>
            </Link>
          </CardContent>
        </Card>
      </div>
    )
  }

  return (
    <div className="space-y-6">
      {/* Back link */}
      <Link
        href="/webhooks"
        className="inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground"
      >
        <ArrowLeft className="size-4" />
        Back to Webhooks
      </Link>

      {/* Endpoint header */}
      <div className="flex items-start justify-between gap-4">
        <div className="min-w-0 space-y-2">
          <div className="flex items-center gap-3">
            <h1 className="text-xl font-heading font-bold text-foreground truncate">
              {endpoint.url}
            </h1>
            <span
              className={`inline-block h-2.5 w-2.5 rounded-full shrink-0 ${
                endpoint.active ? "bg-emerald-500" : "bg-red-500"
              }`}
            />
          </div>
          {endpoint.description && (
            <p className="text-sm text-muted-foreground">
              {endpoint.description}
            </p>
          )}
          <div className="flex flex-wrap gap-1.5">
            {endpoint.events.map((event) => (
              <Badge key={event} variant="secondary" className="font-mono text-[10px]">
                {event}
              </Badge>
            ))}
          </div>
        </div>
        {/* TODO: Enable when backend supports test event delivery */}
        <Button disabled className="shrink-0" title="Coming soon when backend supports test events">
          Send Test Event
        </Button>
      </div>

      {/* Delivery log */}
      <Card>
        <CardHeader>
          <CardTitle className="text-base">Delivery Log</CardTitle>
        </CardHeader>
        <CardContent className="p-0">
          {deliveriesLoading ? (
            <div className="flex items-center justify-center py-12">
              <Loader2 className="size-5 animate-spin text-muted-foreground" />
            </div>
          ) : deliveries.length === 0 ? (
            <div className="flex flex-col items-center gap-3 py-12">
              <Inbox className="size-8 text-muted-foreground" />
              <p className="text-sm text-muted-foreground">
                No deliveries yet.
              </p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>Event</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Response Code</TableHead>
                  <TableHead>Latency</TableHead>
                  <TableHead>Attempts</TableHead>
                  <TableHead>Time</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {deliveries.map((d) => (
                  <TableRow key={d.id}>
                    <TableCell>
                      <code className="text-xs font-mono">{d.event}</code>
                    </TableCell>
                    <TableCell>
                      <DeliveryStatusBadge status={d.status} />
                    </TableCell>
                    <TableCell>
                      <span className="text-sm tabular-nums">
                        {d.response_code ?? "--"}
                      </span>
                    </TableCell>
                    <TableCell>
                      <span className="text-sm tabular-nums">
                        {d.latency_ms}ms
                      </span>
                    </TableCell>
                    <TableCell>
                      <span className="text-sm tabular-nums">
                        {d.attempts}/{d.max_attempts}
                      </span>
                    </TableCell>
                    <TableCell>
                      <span className="text-xs text-muted-foreground">
                        {formatDistanceToNow(new Date(d.created_at), {
                          addSuffix: true,
                        })}
                      </span>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
