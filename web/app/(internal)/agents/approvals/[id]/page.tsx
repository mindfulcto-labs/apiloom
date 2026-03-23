"use client"

import * as React from "react"
import Link from "next/link"
import { useParams } from "next/navigation"
import { ArrowLeft, Shield } from "lucide-react"
import { Badge } from "@/components/ui/badge"
import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card"
import { ApprovalCard } from "@/components/governance/ApprovalCard"
import { riskColors } from "@/lib/types/governance"
import type { PendingApproval } from "@/lib/types/governance"
import { useRouter } from "next/navigation"

export default function ApprovalDetailPage() {
  const params = useParams()
  const router = useRouter()
  const [approval, setApproval] = React.useState<PendingApproval | null>(null)
  const [loading, setLoading] = React.useState(true)
  const [error, setError] = React.useState<string | null>(null)

  React.useEffect(() => {
    if (!params.id) return
    setLoading(true)
    fetch(`/api/proxy?url=/api/v1/approvals/${params.id}`, {
      headers: { "X-Organization-ID": "00000000-0000-0000-0000-000000000001" },
    })
      .then(async (res) => {
        if (!res.ok) { setError("Approval not found"); return }
        setApproval(await res.json())
      })
      .catch(() => setError("Failed to load approval"))
      .finally(() => setLoading(false))
  }, [params.id])

  const handleDecide = React.useCallback(() => {
    router.push("/agents/approvals")
  }, [router])

  if (loading) {
    return (
      <div className="p-6">
        <div className="h-64 rounded-lg bg-muted animate-pulse" />
      </div>
    )
  }

  if (error || !approval) {
    return (
      <div className="p-6">
        <p className="text-muted-foreground">{error ?? "Approval not found"}</p>
        <Link href="/agents/approvals" className="text-sm text-primary hover:underline flex items-center gap-1 mt-2">
          <ArrowLeft className="h-4 w-4" /> Back to queue
        </Link>
      </div>
    )
  }

  return (
    <div className="p-6 max-w-2xl space-y-6">
      <div className="flex items-center gap-3">
        <Link href="/agents/approvals" className="text-sm text-muted-foreground hover:text-foreground flex items-center gap-1">
          <ArrowLeft className="h-4 w-4" /> Approval Queue
        </Link>
      </div>

      <div className="flex items-center gap-2">
        <Shield className="h-5 w-5 text-muted-foreground" />
        <h1 className="text-xl font-semibold">Approval Detail</h1>
        <Badge variant="outline" className={`ml-2 capitalize ${riskColors[approval.risk_level]}`}>
          {approval.risk_level}
        </Badge>
      </div>

      <ApprovalCard approval={approval} onDecide={handleDecide} />

      <Card>
        <CardHeader>
          <CardTitle className="text-sm">Full Details</CardTitle>
        </CardHeader>
        <CardContent className="grid grid-cols-2 gap-3 text-sm">
          <div><p className="text-muted-foreground text-xs">ID</p><p className="font-mono text-xs">{approval.id}</p></div>
          <div><p className="text-muted-foreground text-xs">Agent ID</p><p className="font-mono text-xs">{approval.agent_id ?? "—"}</p></div>
          <div><p className="text-muted-foreground text-xs">Org ID</p><p className="font-mono text-xs">{approval.org_id}</p></div>
          <div><p className="text-muted-foreground text-xs">Status</p><p className="capitalize">{approval.status}</p></div>
          {approval.decided_by && (
            <div><p className="text-muted-foreground text-xs">Decided by</p><p className="text-xs">{approval.decided_by}</p></div>
          )}
          {approval.decided_at && (
            <div><p className="text-muted-foreground text-xs">Decided at</p><p className="text-xs">{new Date(approval.decided_at).toLocaleString()}</p></div>
          )}
        </CardContent>
      </Card>
    </div>
  )
}
