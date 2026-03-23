"use client"

import * as React from "react"
import { Shield, Clock, CheckCircle, XCircle, Loader2 } from "lucide-react"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { Card, CardContent, CardHeader } from "@/components/ui/card"
import { toast } from "sonner"

import {
  type PendingApproval,
  type RiskLevel,
  riskColors,
  riskBgColors,
} from "@/lib/types/governance"

interface ApprovalCardProps {
  approval: PendingApproval
  onDecide: (id: string, decision: "approve" | "reject", reason: string) => void
}

// RiskBadge renders a color-coded risk level badge.
// Uses explicit Tailwind class maps — no dynamic class construction.
function RiskBadge({ level }: { level: RiskLevel }) {
  const colorClass = riskColors[level]
  return (
    <Badge variant="outline" className={`capitalize ${colorClass}`}>
      {level}
    </Badge>
  )
}

// formatExpiry returns "expires in Xh Ym" or "expired" if past.
function formatExpiry(expiresAt: string): string {
  const diff = new Date(expiresAt).getTime() - Date.now()
  if (diff <= 0) return "expired"
  const totalMin = Math.floor(diff / 60_000)
  const h = Math.floor(totalMin / 60)
  const m = totalMin % 60
  return `expires in ${h}h ${m}m`
}

// formatTime returns a short ISO-like time string.
function formatTime(iso: string): string {
  return new Date(iso).toLocaleString()
}

export function ApprovalCard({ approval, onDecide }: ApprovalCardProps) {
  const [showApprove, setShowApprove] = React.useState(false)
  const [showReject, setShowReject] = React.useState(false)
  const [reason, setReason] = React.useState("")
  const [loading, setLoading] = React.useState(false)

  const handleDecide = async (decision: "approve" | "reject") => {
    if (decision === "reject" && !reason.trim()) {
      toast.error("Rejection reason is required")
      return
    }
    setLoading(true)
    try {
      const url = `/api/v1/approvals/${approval.id}/${decision}`
      const res = await fetch(url, {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ reason: reason.trim() }),
      })
      if (!res.ok) {
        const err = await res.json().catch(() => ({ detail: "Unknown error" }))
        toast.error(err.detail ?? "Request failed")
        return
      }
      toast.success(`Approval ${decision === "approve" ? "approved" : "rejected"}`)
      onDecide(approval.id, decision, reason)
    } catch (e) {
      toast.error("Network error")
    } finally {
      setLoading(false)
      setShowApprove(false)
      setShowReject(false)
      setReason("")
    }
  }

  const bgClass = riskBgColors[approval.risk_level] ?? ""

  return (
    <Card className={`border ${bgClass}`}>
      <CardHeader className="pb-3">
        <div className="flex items-start justify-between gap-3">
          <div className="flex items-center gap-2">
            <Shield className="h-4 w-4 text-muted-foreground" />
            <span className="font-medium text-sm">
              {approval.action_type}
            </span>
            <RiskBadge level={approval.risk_level} />
          </div>
          <div className="flex items-center gap-1 text-xs text-muted-foreground">
            <Clock className="h-3 w-3" />
            <span>{formatExpiry(approval.expires_at)}</span>
          </div>
        </div>
      </CardHeader>
      <CardContent className="space-y-3">
        <div className="grid grid-cols-2 gap-2 text-sm">
          <div>
            <p className="text-muted-foreground text-xs">Resource</p>
            <p className="font-mono text-xs truncate">{approval.resource_id || "—"}</p>
          </div>
          <div>
            <p className="text-muted-foreground text-xs">Requested by</p>
            <p className="text-xs truncate">{approval.requested_by}</p>
          </div>
          <div>
            <p className="text-muted-foreground text-xs">Reason</p>
            <p className="text-xs">{approval.reason || "—"}</p>
          </div>
          <div>
            <p className="text-muted-foreground text-xs">Requested at</p>
            <p className="text-xs">{formatTime(approval.created_at)}</p>
          </div>
        </div>

        {approval.status === "pending" && !showApprove && !showReject && (
          <div className="flex gap-2 pt-1">
            <Button
              size="sm"
              variant="outline"
              className="text-green-600 border-green-600 hover:bg-green-600/10"
              onClick={() => { setShowApprove(true); setShowReject(false) }}
              disabled={loading}
            >
              <CheckCircle className="h-3 w-3 mr-1" />
              Approve
            </Button>
            <Button
              size="sm"
              variant="outline"
              className="text-red-500 border-red-500 hover:bg-red-500/10"
              onClick={() => { setShowReject(true); setShowApprove(false) }}
              disabled={loading}
            >
              <XCircle className="h-3 w-3 mr-1" />
              Reject
            </Button>
          </div>
        )}

        {(showApprove || showReject) && (
          <div className="space-y-2 pt-1">
            <textarea
              placeholder={showReject ? "Rejection reason (required)" : "Approval reason (optional)"}
              value={reason}
              onChange={(e: React.ChangeEvent<HTMLTextAreaElement>) => setReason(e.target.value)}
              rows={2}
              className="w-full rounded-md border bg-background px-3 py-2 text-sm resize-none"
            />
            <div className="flex gap-2">
              <Button
                size="sm"
                onClick={() => handleDecide(showApprove ? "approve" : "reject")}
                disabled={loading}
                className={showApprove
                  ? "bg-green-600 hover:bg-green-700"
                  : "bg-red-600 hover:bg-red-700"}
              >
                {loading && <Loader2 className="h-3 w-3 mr-1 animate-spin" />}
                {showApprove ? "Confirm Approval" : "Confirm Rejection"}
              </Button>
              <Button
                size="sm"
                variant="ghost"
                onClick={() => { setShowApprove(false); setShowReject(false); setReason("") }}
                disabled={loading}
              >
                Cancel
              </Button>
            </div>
          </div>
        )}

        {approval.status !== "pending" && (
          <div className="text-xs text-muted-foreground">
            <span className="capitalize font-medium">{approval.status}</span>
            {approval.decided_by && ` by ${approval.decided_by}`}
            {approval.decided_at && ` at ${formatTime(approval.decided_at)}`}
          </div>
        )}
      </CardContent>
    </Card>
  )
}
